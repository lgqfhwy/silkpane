package excel

import (
	"bytes"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/lgqfhwy/silkpane/internal/core/ooxml"
)

func TestRecalcMixedRangeDependencies(t *testing.T) {
	w := NewWorkbook()
	si := w.AddSheet("Data")
	w.SetLiteralFast(0, 0, 0, "=SUM(Data!A1:B2)")
	w.SetLiteralFast(0, 1, 0, "=SUM(Data!A1:A500)")
	w.SetLiteralFast(si, 0, 0, "=B2*2")
	w.SetLiteralFast(si, 1, 0, "=A1+1")
	w.SetLiteralFast(si, 1, 1, "5")
	for i := 0; i < 24; i++ {
		w.SetLiteralFast(si, i, 3, "=1+2")
	}
	check := func(a, b float64) {
		t.Helper()
		if x, y := w.GetValue(0, 0, 0).Num, w.GetValue(0, 1, 0).Num; x != a || y != b {
			t.Fatalf("got %g, %g; want %g, %g", x, y, a, b)
		}
	}
	w.RecalcAll()
	check(26, 21)
	w.SetRaw(si, 1, 1, "6")
	check(31, 25)
	w.SetRaw(si, 0, 0, "7")
	w.RecalcAll()
	check(21, 15)
}

func BenchmarkRecalcSmallRanges(b *testing.B) {
	w := NewWorkbook()
	for i := range 4000 {
		w.SetLiteralFast(0, i, 0, "2")
		w.SetLiteralFast(0, i, 1, "4")
		w.SetLiteralFast(0, i, 2, fmt.Sprintf("=SUM(A%d:B%d)", i+1, i+1))
	}
	b.ReportAllocs()
	for b.Loop() {
		w.RecalcAll()
	}
	if w.GetValue(0, 3999, 2).Num != 6 {
		b.Fatal("incorrect result")
	}
}

func TestWorksheetEnvelopeAndOriginalParts(t *testing.T) {
	file := filepath.Join(t.TempDir(), "data.xlsx")
	w := NewWorkbook()
	w.AddSheet("Other")
	w.SetRaw(0, 0, 0, "1")
	w.SetRaw(1, 0, 0, "2")
	if err := w.SaveXLSX(file); err != nil {
		t.Fatal(err)
	}
	pkg, err := ooxml.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	read := func(pkg *ooxml.Package, sheet int) []byte {
		t.Helper()
		raw, err := pkg.ReadPart(fmt.Sprintf("xl/worksheets/sheet%d.xml", sheet))
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	before := []byte(`<!-- custom sheet metadata -->`)
	after := []byte(`<extLst><ext uri="urn:example"><custom:payload xmlns:custom="urn:custom">opaque</custom:payload></ext></extLst>`)
	for i := 1; i <= 2; i++ {
		raw := bytes.Replace(read(pkg, i), []byte("<sheetData>"), append(bytes.Clone(before), "<sheetData>"...), 1)
		raw = bytes.Replace(raw, []byte("</worksheet>"), append(bytes.Clone(after), "</worksheet>"...), 1)
		pkg.SetPart(fmt.Sprintf("xl/worksheets/sheet%d.xml", i), raw)
	}
	untouched := read(pkg, 2)
	w, err = openXLSXPackage(pkg, file)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(w.Sheets[0].sourceXML, []byte("<row")) {
		t.Fatal("old rows retained")
	}
	w.SetRaw(0, 0, 0, `="A&B<C"`)
	w.SetRaw(0, 1, 0, "<&>")
	if err = w.SaveXLSX(file); err != nil {
		t.Fatal(err)
	}
	round, err := OpenXLSX(file)
	if err != nil {
		t.Fatal(err)
	}
	raw := read(round.Pkg, 1)
	if !bytes.Contains(raw, before) || !bytes.Contains(raw, after) || !bytes.Contains(raw, []byte("<v>A&amp;B&lt;C</v>")) || !bytes.Equal(read(round.Pkg, 2), untouched) || round.GetValue(0, 1, 0).Str != "<&>" {
		t.Fatalf("lost sheet metadata, original part or escaped text: %s", raw)
	}
}
