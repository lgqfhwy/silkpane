package excel

import (
	"bytes"
	"encoding/xml"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/lgqfhwy/my_office/internal/core/ooxml"
)

func TestStylesAndPointerFreeTiles(t *testing.T) {
	typ := reflect.TypeOf(tile{})
	if typ.NumField() != 4 {
		t.Fatal(typ)
	}
	for i := range typ.NumField() {
		f := typ.Field(i)
		if f.Type.Kind() != reflect.Array || f.Type.Len() != TileSize {
			t.Fatal(f)
		}
		switch f.Type.Elem().Kind() {
		case reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Float64:
		default:
			t.Fatal("GC-scanned field", f)
		}
	}
	wb := NewWorkbook()
	for i, want := range []string{"-1234.5", "-1,235", "-1,234.50", "-123450.0%", "-¥1,234.50", "-$1,234.50"} {
		v := CellValue{Kind: KindNumber, Num: -1234.5}
		if got := FormatDisplay(v, CellStyle{NumFmt: NumberFormat(i)}); got != want {
			t.Errorf("format %d = %q, want %q", i, got, want)
		}
	}
	st := CellStyle{Bold: true, HasTextRGB: true, TextRGB: [3]byte{0, 17, 42}}
	wb.UpdateRangeStyle(0, 260, 17, 255, 15, func(s *CellStyle) { *s = st })
	if len(wb.StyleTable) != 2 || wb.GetCellStyle(0, 255, 15) != st || wb.GetCellStyle(0, 260, 17) != st {
		t.Fatal("cross-tile style interning")
	}
	wb.SetRaw(0, 255, 15, "42")
	wb.ClearRange(0, 255, 15, 260, 17)
	if wb.GetCellStyle(0, 255, 15) != st {
		t.Fatal("clear lost format")
	}
}

func TestStructuralEditsAndReferences(t *testing.T) {
	wb := NewWorkbook()
	s := wb.Sheets[0]
	other := wb.AddSheet("Report")
	wb.SetRaw(0, 1, 1, "9")
	wb.SetRaw(other, 0, 0, `=Sheet1!$B$2+Sheet1!B$2+Sheet1!$B2`)
	wb.SetRaw(other, 1, 0, `="B2" & Sheet1!B2`)
	wb.SetRaw(0, 4, 4, "=SUM($A1:C$4)")
	wb.SetCellStyle(0, 1, 1, CellStyle{Italic: true})
	s.SetRowHeight(1, 47)
	s.SetColWidth(1, 133)
	s.FreezeRow, s.FreezeCol = 2, 2
	wb.MergeCells(0, 1, 1, 3, 2)
	wb.MergeCells(0, 2, 2, 4, 4)
	if len(s.Merges) != 1 {
		t.Fatal(s.Merges)
	}
	wb.InsertRow(0, 1)
	wb.InsertCol(0, 1)
	check := func(si, r, c int, want string) {
		t.Helper()
		if got := wb.GetInputText(si, r, c); got != want {
			t.Fatalf("sheet %d %s = %q want %q", si, CellName(r, c), got, want)
		}
	}
	check(other, 0, 0, "=Sheet1!$C$3+Sheet1!C$3+Sheet1!$C3")
	check(other, 1, 0, `="B2" & Sheet1!C3`)
	check(0, 5, 5, "=SUM($A1:D$5)")
	m, ok := wb.FindMerge(0, 3, 3)
	if !ok || m != (MergeRange{2, 2, 4, 3}) || s.ColWidth(2) != 133 || s.RowHeight(2) != 47 || s.FreezeCol != 3 || s.FreezeRow != 3 || !wb.GetCellStyle(0, 2, 2).Italic {
		t.Fatal(m, s)
	}
	wb.SetRaw(0, 2, 2, "10")
	if wb.GetValue(other, 0, 0).Num != 30 {
		t.Fatal("cross-sheet dependencies")
	}
	wb.DeleteCol(0, 2)
	check(other, 0, 0, "=#REF!+#REF!+#REF!")
	if x := wb.GetValue(other, 0, 0).Display(); x != "#REF!" {
		t.Fatal(x)
	}
	wb.DeleteRow(0, 0)
	check(0, 4, 4, "=SUM($A1:C$4)")
	if s.FreezeRow != 2 || s.FreezeCol != 2 {
		t.Fatal("freeze")
	}
	wb.UnmergeCells(0, 2, 2, 2, 2)
	if len(s.Merges) != 0 {
		t.Fatal(s.Merges)
	}
}

func TestSheetNamesAndHistory(t *testing.T) {
	w := NewWorkbook()
	i := w.AddSheet("O'Brien 2")
	w.SetRaw(i, 0, 0, "5")
	w.SetRaw(0, 0, 0, "='O''Brien 2'!$A1")
	var h ExcelHistory
	h.Push(w)
	w.SetCellStyle(i, 0, 0, CellStyle{Bold: true})
	w.MergeCells(i, 0, 0, 1, 1)
	s := w.Sheets[i]
	s.SetColWidth(0, 211)
	s.SetRowHeight(0, 60)
	s.FreezeCol = 1
	if !w.RenameSheet(i, "Tom's data") || w.GetFormula(0, 0, 0) != "='Tom''s data'!$A1" || w.GetValue(0, 0, 0).Num != 5 || w.RenameSheet(i, "Sheet1") || w.RenameSheet(i, "x/y") {
		t.Fatal("rename")
	}
	h.Push(w)
	if !w.DeleteSheet(i) || w.GetValue(0, 0, 0).Str != "#REF!" || w.DeleteSheet(0) {
		t.Fatal("delete")
	}
	if !h.Undo(w) || w.Sheets[i].Name != "Tom's data" || w.Sheets[i].ColWidth(0) != 211 || len(w.Sheets[i].Merges) != 1 || !w.GetCellStyle(i, 0, 0).Bold {
		t.Fatal("undo delete")
	}
	if !h.Undo(w) || w.Sheets[i].RowHeight(0) == 60 || w.GetCellStyle(i, 0, 0).Bold || w.Sheets[i].FreezeCol != 0 || len(w.Sheets[i].Merges) != 0 {
		t.Fatal("snapshot alias")
	}
	if !h.Redo(w) || w.Sheets[i].FreezeCol != 1 || w.GetValue(0, 0, 0).Num != 5 {
		t.Fatal("redo state")
	}
	for n := range 55 {
		h.Push(w)
		w.SetRaw(i, 0, 0, CellName(n, 0))
	}
	for range 50 {
		if !h.Undo(w) {
			t.Fatal("history too short")
		}
	}
	if h.Undo(w) {
		t.Fatal("history exceeds 50")
	}
	h.Push(w)
	if h.Redo(w) {
		t.Fatal("stale redo branch")
	}
}

func TestRangeOperations(t *testing.T) {
	w := NewWorkbook()
	r, c := w.PasteRangeTSV(0, 0, 0, "3\t=C1\t30\r\n1\t=C2\t10\r\n2\t=C3\t20")
	if r != 2 || c != 2 {
		t.Fatal(r, c)
	}
	w.SetCellStyle(0, 0, 1, CellStyle{Bold: true})
	w.SortRangeByCol(0, 0, 0, 2, 2, 0, true)
	if w.CopyRangeTSV(0, 0, 0, 2, 2) != "1\t10\t10\n2\t20\t20\n3\t30\t30" || w.GetFormula(0, 2, 1) != "=C3" || !w.GetCellStyle(0, 2, 1).Bold {
		t.Fatal("ascending sort or formula relocation")
	}
	w.SortRangeByCol(0, 0, 0, 2, 2, 0, false)
	if w.GetValue(0, 0, 1).Num != 30 || !w.GetCellStyle(0, 0, 1).Bold {
		t.Fatal("descending sort")
	}
	w.FillRange(0, 0, 0, 1, 0, 0, 0, 4, 0)
	if w.GetValue(0, 4, 0).Num != -1 {
		t.Fatal("vertical series")
	}
	w.SetRaw(0, 7, 1, "2")
	w.SetRaw(0, 7, 2, "4")
	w.FillRange(0, 7, 1, 7, 2, 7, 0, 7, 4)
	if w.GetValue(0, 7, 4).Num != 8 || w.GetValue(0, 7, 0).Num != 0 {
		t.Fatal("horizontal series")
	}
	w.SetRaw(0, 8, 0, "=$A1+B$2+$C$3")
	w.SetCellStyle(0, 8, 0, CellStyle{Italic: true})
	w.FillRange(0, 8, 0, 8, 0, 9, 1, 9, 1)
	if w.GetFormula(0, 9, 1) != "=$A2+C$2+$C$3" || !w.GetCellStyle(0, 9, 1).Italic {
		t.Fatal("mixed-reference fill")
	}
	w.PasteRangeTSV(0, 12, 0, "\"one\ttwo\"\tthree\r\n\r\n\"a\nb\"\t=1+2")
	if v := w.CopyRangeTSV(0, 12, 0, 14, 1); v != "\"one\ttwo\"\tthree\n\t\n\"a\nb\"\t3" {
		t.Fatal(v)
	}
	count, n, sum, avg := w.RangeStats(0, 14, 1, 12, 0)
	if count != 4 || n != 1 || sum != 3 || avg != 3 {
		t.Fatal(count, n, sum, avg)
	}
	hits := w.FindCells(0, "THRe", 1)
	if !slices.Equal(hits, [][2]int{{12, 1}}) {
		t.Fatal(hits)
	}
}

func TestAutoSum(t *testing.T) {
	w := NewWorkbook()
	w.PasteRangeTSV(0, 0, 0, "1\t4\n2\t5")
	for _, tc := range []struct {
		sel  MergeRange
		r, c int
		sum  float64
	}{{MergeRange{0, 0, 1, 0}, 2, 0, 3}, {MergeRange{0, 0, 0, 1}, 0, 2, 5}, {MergeRange{2, 1, 2, 1}, 2, 1, 9}} {
		s := tc.sel
		r, c, ok := w.AutoSum(0, s.R1, s.C1, s.R2, s.C2)
		if !ok || r != tc.r || c != tc.c || w.GetValue(0, r, c).Num != tc.sum {
			t.Fatal(r, c, ok, w.GetValue(0, r, c))
		}
	}
	if _, _, ok := w.AutoSum(0, 0, 9, 0, 9); ok {
		t.Fatal("no operands")
	}
}

func TestSpreadsheetMLRoundTrip(t *testing.T) {
	w := NewWorkbook()
	w.SetRaw(0, 0, 0, "1234.25")
	w.SetRaw(0, 1, 0, "=A1*2")
	w.SetRaw(0, 2, 0, "spaces & <text>")
	s := w.Sheets[0]
	s.FreezeCol, s.FreezeRow = 1, 2
	s.SetColWidth(300, 188.5)
	s.SetRowHeight(27, 48.5)
	w.MergeCells(0, 3, 3, 4, 5)
	style := CellStyle{Bold: true, Italic: true, TextRGB: [3]uint8{0, 128, 255}, HasTextRGB: true, FillRGB: [3]uint8{254, 13, 24}, HasFillRGB: true, Align: AlignRight}
	for i := range fmtCodes {
		st := style
		st.NumFmt = NumberFormat(i)
		w.SetCellStyle(0, i, 0, st)
	}
	path := filepath.Join(t.TempDir(), "roundtrip.xlsx")
	if err := w.SaveXLSX(path); err != nil {
		t.Fatal(err)
	}
	p, err := ooxml.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	// Turn the output into an external workbook with a drawing and a theme whose relationship IDs collide with naive numbering schemes.
	opaque := map[string]string{"xl/drawings/drawing1.xml": `<xdr:wsDr xmlns:xdr="http://schemas.openxmlformats.org/drawingml/2006/spreadsheetDrawing"/>`, "xl/theme/theme1.xml": "<theme/>", "xl/charts/chart1.xml": "<chart/>", "xl/worksheets/_rels/sheet1.xml.rels": `<Relationships xmlns="` + packageRels + `"><Relationship Id="rId7" Type="` + officeRels + `/drawing" Target="../drawings/drawing1.xml"/></Relationships>`}
	for n, v := range opaque {
		p.SetPart(n, []byte(v))
	}
	inject := func(name, end, extra string) {
		raw, _ := p.ReadPart(name)
		p.SetPart(name, bytes.Replace(raw, []byte(end), []byte(extra+end), 1))
	}
	inject("xl/worksheets/sheet1.xml", "</worksheet>", `<drawing xmlns:r="`+officeRels+`" r:id="rId7"/>`)
	inject(bookRelsPart, "</Relationships>", `<Relationship Id="rId4" Type="`+officeRels+`/theme" Target="theme/theme1.xml"/>`)
	inject("[Content_Types].xml", "</Types>", `<Override PartName="/xl/charts/chart1.xml" ContentType="application/vnd.openxmlformats-officedocument.drawingml.chart+xml"/>`)
	if err = p.Save(path); err != nil {
		t.Fatal(err)
	}
	w, err = OpenXLSX(path)
	if err != nil {
		t.Fatal(err)
	}
	w.AddSheet("Next")
	w.SetCellStyle(0, 0, 4, CellStyle{HasTextRGB: true, TextRGB: [3]byte{13, 200, 18}})
	if err = w.SaveXLSX(path); err != nil {
		t.Fatal(err)
	}
	reopened, err := OpenXLSX(path)
	if err != nil {
		t.Fatal(err)
	}
	s = reopened.Sheets[0]
	if s.FreezeRow != 2 || s.FreezeCol != 1 || s.ColWidth(300) != 188.5 || s.RowHeight(27) != 48.5 || !slices.Equal(s.Merges, []MergeRange{{3, 3, 4, 5}}) || reopened.GetValue(0, 1, 0).Num != 2468.5 || reopened.GetFormula(0, 1, 0) != "=A1*2" || reopened.GetValue(0, 2, 0).Str != "spaces & <text>" {
		t.Fatal("worksheet round-trip")
	}
	for i := range fmtCodes {
		st := style
		st.NumFmt = NumberFormat(i)
		if got := reopened.GetCellStyle(0, i, 0); got != st {
			t.Fatalf("style %d: %+v", i, got)
		}
	}
	p = reopened.Pkg
	for name, v := range opaque {
		raw, e := p.ReadPart(name)
		if e != nil || string(raw) != v {
			t.Fatal(name, e)
		}
	}
	for name, marker := range map[string]string{"[Content_Types].xml": "charts/chart1.xml", "xl/worksheets/sheet1.xml": `r:id="rId7"`, bookRelsPart: `Target="theme/theme1.xml"`} {
		raw, _ := p.ReadPart(name)
		if !strings.Contains(string(raw), marker) {
			t.Error(name, marker)
		}
	}
	raw, _ := p.ReadPart("xl/styles.xml")
	_, _, sections := parts(raw)
	last := -1
	for _, section := range sections {
		pos := slices.Index(strings.Fields(styleOrder), section.Name.Local)
		if pos <= last {
			t.Fatal("stylesheet element order")
		}
		last = pos
		_, _, records := parts(section.raw)
		if count := attr(section.StartElement, "count"); count != "" && atoi(count) != len(records) {
			t.Error(section.Name.Local, count, len(records))
		}
	}
	if schema := os.Getenv("MYOFFICE_SML_XSD"); schema != "" {
		for _, name := range []string{"xl/workbook.xml", "xl/styles.xml", "xl/sharedStrings.xml", "xl/worksheets/sheet1.xml", "xl/worksheets/sheet2.xml"} {
			data, _ := p.ReadPart(name)
			cmd := exec.Command("xmllint", "--nonet", "--noout", "--schema", schema, "-")
			cmd.Stdin = bytes.NewReader(data)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%s: %s", name, out)
			}
		}
	}
	for _, name := range p.ListParts() {
		if strings.HasSuffix(name, ".xml") {
			raw, _ := p.ReadPart(name)
			var n struct{ XMLName xml.Name }
			if err := xml.Unmarshal(raw, &n); err != nil {
				t.Fatal(name, err)
			}
		}
	}
}

func TestDelimitedFilesAndSparseLimits(t *testing.T) {
	for _, ext := range []string{".csv", ".tsv"} {
		t.Run(ext[1:], func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "sheet"+ext)
			data := "first\r\n\r\n\"multiple\nlines\"\r\n=1+2\r\n"
			if err := os.WriteFile(path, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
			w, err := OpenCSV(path)
			if err != nil {
				t.Fatal(err)
			}
			if got := w.GetValue(0, 2, 0).Str; got != "multiple\nlines" {
				t.Fatalf("blank row or quoted newline lost: %q", got)
			}
			if w.GetValue(0, 3, 0).Num != 3 {
				t.Fatal("formula import")
			}
			if err = w.SaveCSV(0, path); err != nil {
				t.Fatal(err)
			}
			w, err = OpenCSV(path)
			if err != nil || w.GetValue(0, 3, 0).Num != 3 || w.GetValue(0, 2, 0).Str != "multiple\nlines" {
				t.Fatal("delimited round-trip", err)
			}
		})
	}
	w := NewWorkbook()
	w.SetRaw(0, MaxRows-1, MaxCols-1, "7")
	w.SetRaw(0, 0, 0, "5")
	count, n, sum, avg := w.RangeStats(0, 0, 0, MaxRows-1, MaxCols-1)
	if count != 2 || n != 2 || sum != 12 || avg != 6 {
		t.Fatal(count, n, sum, avg)
	}
	w.ClearRange(0, 0, 0, MaxRows-1, MaxCols-1)
	w.PasteRangeTSV(0, 0, 0, "A\n\"\"")
	dest := NewWorkbook()
	dest.SetRaw(0, 1, 0, "X")
	r, _ := dest.PasteRangeTSV(0, 0, 0, w.CopyRangeTSV(0, 0, 0, 1, 0))
	if r != 1 || dest.GetValue(0, 1, 0).Kind != KindEmpty {
		t.Fatal("trailing blank clipboard record")
	}
}

func TestImportedSharedFormulasAndOpaqueSheet(t *testing.T) {
	w := NewWorkbook()
	w.AddSheet("Archive")
	w.SetRaw(1, 0, 0, "original")
	path := filepath.Join(t.TempDir(), "external.xlsx")
	if err := w.SaveXLSX(path); err != nil {
		t.Fatal(err)
	}
	p, _ := ooxml.Open(path)
	raw, _ := p.ReadPart("xl/worksheets/sheet2.xml")
	raw = bytes.Replace(raw, []byte(`<row r="1">`), []byte(`<row r="1" hidden="1">`), 1)
	p.SetPart("xl/worksheets/sheet2.xml", raw)
	p.SetPart("xl/worksheets/sheet1.xml", []byte(`<x:worksheet xmlns:x="`+smlNS+`"><x:sheetData>
 <x:row r="1"><x:c r="A1"><x:v>5</x:v></x:c><x:c r="B1"><x:f t="shared" si="0" ref="B1:B2">A1+$A$1</x:f><x:v>10</x:v></x:c></x:row>
 <x:row r="2"><x:c r="A2"><x:v>6</x:v></x:c><x:c r="B2"><x:f t="shared" si="0"/><x:v>11</x:v></x:c></x:row></x:sheetData></x:worksheet>`))
	w, err := openXLSXPackage(p, path)
	if err != nil {
		t.Fatal(err)
	}
	if f := w.GetFormula(0, 1, 1); f != "=A2+$A$1" {
		t.Fatal(f)
	}
	w.SetRaw(0, 0, 0, "7")
	w.SetRaw(0, 2, 0, "extra")
	if err = w.SaveXLSX(path); err != nil {
		t.Fatal(err)
	}
	w, err = OpenXLSX(path)
	if err != nil || w.GetValue(0, 1, 1).Num != 13 || w.GetValue(1, 0, 0).Str != "original" {
		t.Fatal("shared formula/string table", err)
	}
	got, _ := w.Pkg.ReadPart("xl/worksheets/sheet2.xml")
	if !bytes.Equal(raw, got) {
		t.Fatal("untouched worksheet rewritten")
	}
	got, _ = w.Pkg.ReadPart("xl/worksheets/sheet1.xml")
	_, _, kids := parts(got)
	for _, k := range kids {
		if k.Name.Space != smlNS {
			t.Fatalf("%s in namespace %q", k.Name.Local, k.Name.Space)
		}
	}
}

// The independent XlsxWriter fixture includes an embedded chart, chart sheet,
// theme and hidden worksheet. Exercise their actual OPC relationships on save.
func TestChartWorkbookInteroperability(t *testing.T) {
	w, err := OpenXLSX("testdata/chart.xlsx")
	if err != nil {
		t.Fatal(err)
	}
	if len(w.Sheets) != 2 {
		t.Fatalf("editable worksheets = %d", len(w.Sheets))
	}
	st := w.GetCellStyle(0, 2, 1)
	if !st.Bold || !st.Italic || st.Align != AlignCenter || st.NumFmt != FmtUSD || st.TextRGB != [3]byte{0x13, 0x57, 0x9b} || st.FillRGB != [3]byte{0xfe, 0xdc, 0xba} {
		t.Fatalf("external style %+v", st)
	}
	old := w.Pkg
	w.SetRaw(0, 1, 1, "130")
	if w.GetValue(0, 2, 1).Num != 155 {
		t.Fatal("dependent formula")
	}
	w.AddSheet("Forecast")
	path := filepath.Join(t.TempDir(), "charts.xlsx")
	if err = w.SaveXLSX(path); err != nil {
		t.Fatal(err)
	}
	w, err = OpenXLSX(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range old.ListParts() {
		switch {
		case strings.HasPrefix(name, "xl/drawings/"), strings.HasPrefix(name, "xl/charts"), strings.HasPrefix(name, "xl/theme/"), strings.HasPrefix(name, "xl/worksheets/_rels/"), name == "xl/worksheets/sheet2.xml":
			before, _ := old.ReadPart(name)
			after, e := w.Pkg.ReadPart(name)
			if e != nil || !bytes.Equal(before, after) {
				t.Errorf("changed opaque part %s", name)
			}
		}
	}
	ss := bookSheets(w.Pkg)
	if len(ss) != 4 || attr(ss[1].StartElement, "name") != "Chart" || attr(ss[2].StartElement, "state") != "hidden" {
		t.Fatal("chart sheet order or sheet visibility lost")
	}
	raw, _ := w.Pkg.ReadPart("xl/worksheets/sheet1.xml")
	if !bytes.Contains(raw, []byte("<drawing ")) {
		t.Fatal("worksheet drawing disconnected")
	}
}
