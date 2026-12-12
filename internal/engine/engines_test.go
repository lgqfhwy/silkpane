package engine_test

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/lgqfhwy/my_office/internal/core/export"
	"github.com/lgqfhwy/my_office/internal/core/highlight"
	"github.com/lgqfhwy/my_office/internal/core/ooxml"
	"github.com/lgqfhwy/my_office/internal/engine/excel"
	"github.com/lgqfhwy/my_office/internal/engine/markdown"
	"github.com/lgqfhwy/my_office/internal/engine/pdfview"
	"github.com/lgqfhwy/my_office/internal/engine/ppt"
	"github.com/lgqfhwy/my_office/internal/engine/textdoc"
	"github.com/lgqfhwy/my_office/internal/engine/word"
	"github.com/lgqfhwy/my_office/internal/platform/osutil"
)

func TestSWARLineIndex(t *testing.T) {
	data := []byte("alpha\nbeta\r\ngamma\ndelta")
	if got := osutil.CountNewlines(data); got != 3 {
		t.Fatalf("CountNewlines = %d, want 3", got)
	}
	offs := osutil.IndexLines(data)
	if len(offs) != 4 {
		t.Fatalf("IndexLines len = %d, want 4", len(offs))
	}
	want := []string{"alpha", "beta", "gamma", "delta"}
	for i, w := range want {
		if got := string(osutil.LineSlice(data, offs, i)); got != w {
			t.Fatalf("line %d = %q, want %q", i, got, w)
		}
	}
}

func TestLightweightHighlighter(t *testing.T) {
	spans := highlight.HighlightLine(highlight.LangJSON, `  "speed": 120, "ok": true`, nil)
	hasKey, hasNum, hasLit := false, false, false
	for _, s := range spans {
		switch s.Kind {
		case highlight.Key:
			hasKey = true
		case highlight.Number:
			hasNum = true
		case highlight.Literal:
			hasLit = true
		}
	}
	if !hasKey || !hasNum || !hasLit {
		t.Fatalf("expected JSON key/number/literal tokens, got %+v", spans)
	}
}

func TestOOXMLLosslessRoundTrip(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "sample.docx")

	doc := word.NewSampleDocument()
	// Inject an unknown custom XML part to verify byte-for-byte preservation.
	customPayload := []byte("<smartArt preserved=\"100%\"/>")
	doc.Pkg.SetPart("customXml/item1.xml", customPayload)
	if err := doc.SaveDOCX(path); err != nil {
		t.Fatalf("SaveDOCX: %v", err)
	}

	reopened, err := word.OpenDOCX(path)
	if err != nil {
		t.Fatalf("OpenDOCX: %v", err)
	}
	if !strings.Contains(reopened.Text.PlainText(), "MyOffice") {
		t.Fatalf("expected sample text after reopen, got %q", reopened.Text.PlainText())
	}
	path2 := filepath.Join(tmp, "resaved.docx")
	if err := reopened.SaveDOCX(path2); err != nil {
		t.Fatalf("resave DOCX: %v", err)
	}
	pkg2, err := ooxml.Open(path2)
	if err != nil {
		t.Fatalf("reopen pkg2: %v", err)
	}
	got, err := pkg2.ReadPart("customXml/item1.xml")
	if err != nil || !bytes.Equal(got, customPayload) {
		t.Fatalf("lossless round-trip failed: got %q, err %v", got, err)
	}
}

func TestExcelDAGAndRoundTrip(t *testing.T) {
	wb := excel.NewSampleWorkbook()
	// Check live formula evaluation: B2:E2 = 128000+164000+215000+298000 = 805000
	if got := wb.GetValue(0, 1, 5).Num; got != 805000 {
		t.Fatalf("F2 = %v, want 805000", got)
	}
	if got := wb.GetValue(0, 1, 6).Display(); got != "Beat" {
		t.Fatalf("G2 = %q, want Beat", got)
	}
	// Mutate B2 and confirm incremental DAG propagates to F2 and F6 (grand total).
	oldTotal := wb.GetValue(0, 5, 5).Num
	wb.SetRaw(0, 1, 1, "228000") // +100000
	if got := wb.GetValue(0, 1, 5).Num; got != 905000 {
		t.Fatalf("after edit F2 = %v, want 905000", got)
	}
	if got := wb.GetValue(0, 5, 5).Num; got != oldTotal+100000 {
		t.Fatalf("after edit F6 = %v, want %v", got, oldTotal+100000)
	}

	// Cycle detection
	wb.SetRaw(0, 10, 0, "=B11")
	wb.SetRaw(0, 10, 1, "=A11")
	if got := wb.GetValue(0, 10, 0).Display(); got != "#CYCLE!" {
		t.Fatalf("cycle cell = %q, want #CYCLE!", got)
	}

	// XLSX round-trip
	tmp := t.TempDir()
	xlsxPath := filepath.Join(tmp, "rev.xlsx")
	if err := wb.SaveXLSX(xlsxPath); err != nil {
		t.Fatalf("SaveXLSX: %v", err)
	}
	wb2, err := excel.OpenXLSX(xlsxPath)
	if err != nil {
		t.Fatalf("OpenXLSX: %v", err)
	}
	if got := wb2.GetValue(0, 1, 5).Num; got != 905000 {
		t.Fatalf("reopened F2 = %v, want 905000", got)
	}
}

func TestPPTRoundTripAndSnap(t *testing.T) {
	deck := ppt.NewSampleDeck()
	tmp := t.TempDir()
	p := filepath.Join(tmp, "deck.pptx")
	if err := deck.SavePPTX(p); err != nil {
		t.Fatalf("SavePPTX: %v", err)
	}
	deck2, err := ppt.OpenPPTX(p)
	if err != nil {
		t.Fatalf("OpenPPTX: %v", err)
	}
	if len(deck2.Slides) != 2 {
		t.Fatalf("reopened slides = %d, want 2", len(deck2.Slides))
	}
	// Smart alignment snapping test
	sh := deck2.Slides[0].Shapes[0]
	sh.X = ppt.StageW/2 - sh.W/2 + 3
	dx, _, guides := ppt.SnapPosition(deck2.Slides[0], sh, 6)
	if dx != -3 || len(guides) == 0 {
		t.Fatalf("expected center snap dx=-3, got dx=%v guides=%+v", dx, guides)
	}
}

func TestMarkdownJSONHTMLAndText(t *testing.T) {
	md := "# Title\n\n你好世界 hello\n\n## Section 2\n\n| A | B |\n| --- | --- |\n| 1 | 2 |\n"
	outline := markdown.ExtractOutline(md)
	if len(outline) != 2 || outline[0].Text != "Title" || outline[1].Level != 2 {
		t.Fatalf("unexpected outline: %+v", outline)
	}
	st := markdown.ComputeStats(md)
	if st.Words < 6 {
		t.Fatalf("unexpected CJK word stats: %+v", st)
	}

	j := `[{"name":"Alpha","score":99},{"name":"Beta","score":87}]`
	if ok, _, _, _ := textdoc.ValidateJSON(j); !ok {
		t.Fatal("valid JSON reported invalid")
	}
	if val, ok := textdoc.QueryJSON(j, "0.name"); !ok || val != "Alpha" {
		t.Fatalf("QueryJSON got %q, %v", val, ok)
	}
	hdrs, rows, ok := textdoc.JSONArrayToTable(j)
	if !ok || len(hdrs) != 2 || len(rows) != 2 {
		t.Fatalf("JSONArrayToTable failed: %v %v %v", hdrs, rows, ok)
	}

	htmlSrc := `<html><head><title>Doc</title></head><body><h1>Hello</h1><p>Pure Go <b>HTML</b>.</p></body></html>`
	mdOut := textdoc.HTMLToMarkdown(htmlSrc)
	if !strings.Contains(mdOut, "# Hello") || !strings.Contains(mdOut, "Pure Go HTML.") {
		t.Fatalf("HTMLToMarkdown got %q", mdOut)
	}
}

func TestPDFExportAndNativeView(t *testing.T) {
	tmp := t.TempDir()
	pdfPath := filepath.Join(tmp, "out.pdf")
	err := export.ExportDocumentPDF(pdfPath, "Test PDF", []export.Block{
		{Heading: 1, Text: "MyOffice Vector PDF Export", Bold: true},
		{Text: "Rendered cleanly with zero bundled fonts and opened via OS-native PDF engine."},
		{Table: [][]string{{"Engine", "Size"}, {"CoreGraphics", "0 MB"}}},
	})
	if err != nil {
		t.Fatalf("ExportDocumentPDF: %v", err)
	}
	info, err := os.Stat(pdfPath)
	if err != nil || info.Size() < 500 {
		t.Fatalf("unexpected PDF file size: %v, %v", info, err)
	}

	if runtime.GOOS == "darwin" {
		doc, err := pdfview.Open(pdfPath, nil)
		if err != nil {
			t.Fatalf("pdfview.Open on macOS: %v", err)
		}
		defer doc.Close()
		if doc.PageCount() != 1 {
			t.Fatalf("PageCount = %d, want 1", doc.PageCount())
		}
		sz := doc.PageSize(0)
		if sz.Width < 500 || sz.Height < 800 {
			t.Fatalf("unexpected A4 size: %+v", sz)
		}
		img, err := doc.RenderSync(0, 1.5)
		if err != nil {
			t.Fatalf("RenderSync: %v", err)
		}
		// Verify rasterized image has both white paper and dark rendered ink pixels!
		darkPixels := 0
		for i := 0; i+3 < len(img.Pix); i += 4 {
			if img.Pix[i] < 180 && img.Pix[i+1] < 180 && img.Pix[i+2] < 180 {
				darkPixels++
			}
		}
		if darkPixels < 100 {
			t.Fatalf("expected rendered text pixels in PDF bitmap, got only %d dark pixels", darkPixels)
		}
		t.Logf("macOS CoreGraphics PDF render verified: %dx%d px, %d ink pixels, backend=%s",
			img.Bounds().Dx(), img.Bounds().Dy(), darkPixels, doc.BackendName())
	}
}

func TestPPTXRichDrawingML(t *testing.T) {
	pkg := ooxml.NewPackage()
	pkg.SetPart("ppt/presentation.xml", []byte(`<?xml version="1.0" encoding="utf-8"?>
<p:presentation xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
  <p:sldIdLst><p:sldId id="256" r:id="rId1"/></p:sldIdLst>
  <p:sldSz cx="12192000" cy="6858000"/>
</p:presentation>`))
	pkg.SetPart("ppt/_rels/presentation.xml.rels", []byte(`<?xml version="1.0" encoding="utf-8"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/slide" Target="slides/slide1.xml"/>
</Relationships>`))
	pkg.SetPart("ppt/theme/theme1.xml", []byte(`<?xml version="1.0" encoding="utf-8"?>
<a:theme xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"><a:themeElements>
  <a:clrScheme name="Test"><a:accent1><a:srgbClr val="187C82"/></a:accent1></a:clrScheme>
</a:themeElements></a:theme>`))
	pkg.SetPart("ppt/media/img1.png", []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a})
	pkg.SetPart("ppt/slides/_rels/slide1.xml.rels", []byte(`<?xml version="1.0" encoding="utf-8"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rImg" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="/ppt/media/img1.png"/>
</Relationships>`))
	pkg.SetPart("ppt/slides/slide1.xml", []byte(`<?xml version="1.0" encoding="utf-8"?>
<p:sld xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main">
  <p:cSld>
    <p:bg><p:bgPr><a:solidFill><a:srgbClr val="10333E"/></a:solidFill></p:bgPr></p:bg>
    <p:spTree>
      <p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr><p:grpSpPr/>
      <p:pic>
        <p:nvPicPr><p:cNvPr id="2" name="bg"/><p:cNvPicPr/><p:nvPr/></p:nvPicPr>
        <p:blipFill><a:blip r:embed="rImg"/><a:srcRect l="0" t="2500" r="0" b="2500"/></p:blipFill>
        <p:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="12192000" cy="6858000"/></a:xfrm></p:spPr>
      </p:pic>
      <p:sp>
        <p:nvSpPr><p:cNvPr id="3" name="arrow"/><p:cNvSpPr/><p:nvPr/></p:nvSpPr>
        <p:spPr>
          <a:xfrm><a:off x="127000" y="127000"/><a:ext cx="76200" cy="190500"/></a:xfrm>
          <a:prstGeom prst="downArrow"><a:avLst/></a:prstGeom>
          <a:solidFill><a:schemeClr val="accent1"/></a:solidFill>
          <a:ln w="0"><a:noFill/></a:ln>
        </p:spPr>
      </p:sp>
      <p:sp>
        <p:nvSpPr><p:cNvPr id="4" name="title"/><p:cNvSpPr/><p:nvPr/></p:nvSpPr>
        <p:spPr><a:xfrm><a:off x="609600" y="400050"/><a:ext cx="5080000" cy="635000"/></a:xfrm><a:noFill/></p:spPr>
        <p:txBody>
          <a:bodyPr lIns="0" tIns="0" rIns="0" bIns="0" anchor="t"/>
          <a:lstStyle/>
          <a:p><a:pPr algn="ctr"><a:lnSpc><a:spcPct val="117000"/></a:lnSpc></a:pPr><a:r><a:rPr sz="2400" b="1"><a:solidFill><a:srgbClr val="FFFFFF"/></a:solidFill><a:ea typeface="Heiti SC"/></a:rPr><a:t>测试标题</a:t></a:r></a:p>
        </p:txBody>
      </p:sp>
      <p:graphicFrame>
        <p:nvGraphicFramePr><p:cNvPr id="5" name="tbl"/><p:cNvGraphicFramePr/><p:nvPr/></p:nvGraphicFramePr>
        <p:xfrm><a:off x="609600" y="2000000"/><a:ext cx="6350000" cy="1270000"/></p:xfrm>
        <a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/table"><a:tbl>
          <a:tblGrid><a:gridCol w="2540000"/><a:gridCol w="3810000"/></a:tblGrid>
          <a:tr h="635000">
            <a:tc><a:txBody><a:bodyPr/><a:lstStyle/><a:p><a:r><a:rPr sz="1600" b="1"><a:solidFill><a:srgbClr val="FFFFFF"/></a:solidFill></a:rPr><a:t>列A</a:t></a:r></a:p></a:txBody><a:tcPr anchor="ctr"><a:lnR w="9525"><a:solidFill><a:srgbClr val="D9E3E2"/></a:solidFill></a:lnR><a:solidFill><a:srgbClr val="10333E"/></a:solidFill></a:tcPr></a:tc>
            <a:tc><a:txBody><a:bodyPr/><a:lstStyle/><a:p><a:r><a:rPr sz="1600"><a:solidFill><a:srgbClr val="163641"/></a:solidFill></a:rPr><a:t>列B</a:t></a:r></a:p></a:txBody><a:tcPr anchor="ctr"><a:solidFill><a:srgbClr val="FFFFFF"/></a:solidFill></a:tcPr></a:tc>
          </a:tr>
        </a:tbl></a:graphicData></a:graphic>
      </p:graphicFrame>
    </p:spTree>
  </p:cSld>
</p:sld>`))

	tmp := filepath.Join(t.TempDir(), "rich.pptx")
	if err := pkg.Save(tmp); err != nil {
		t.Fatalf("save synthetic pptx: %v", err)
	}
	deck, err := ppt.OpenPPTX(tmp)
	if err != nil {
		t.Fatalf("OpenPPTX: %v", err)
	}
	if len(deck.Slides) != 1 {
		t.Fatalf("slides = %d, want 1", len(deck.Slides))
	}
	sl := deck.Slides[0]
	if sl.BgRGB != [3]uint8{0x10, 0x33, 0x3E} {
		t.Fatalf("BgRGB = %#v, want #10333E", sl.BgRGB)
	}
	if len(sl.Shapes) != 4 {
		t.Fatalf("shapes = %d, want 4", len(sl.Shapes))
	}
	if sl.Shapes[0].Kind != ppt.ShapeImage || sl.Shapes[0].SrcRect[1] < 0.02 || len(sl.Shapes[0].ImageBytes) == 0 {
		t.Fatalf("unexpected image shape: %+v", sl.Shapes[0])
	}
	if sl.Shapes[1].Kind != ppt.ShapePreset || sl.Shapes[1].PresetGeom != "downArrow" || sl.Shapes[1].FillRGB != [3]uint8{0x18, 0x7C, 0x82} || sl.Shapes[1].HasStroke {
		t.Fatalf("unexpected arrow shape: %+v", sl.Shapes[1])
	}
	if sl.Shapes[2].Paragraphs[0].Align != ppt.AlignCenter || sl.Shapes[2].Insets.Left != 0 || sl.Shapes[2].Paragraphs[0].Runs[0].FontFamily != "Heiti SC" {
		t.Fatalf("unexpected rich text shape: %+v", sl.Shapes[2])
	}
	if sl.Shapes[3].Kind != ppt.ShapeTable || sl.Shapes[3].Table == nil || len(sl.Shapes[3].Table.Rows) != 1 || len(sl.Shapes[3].Table.Rows[0].Cells) != 2 || !sl.Shapes[3].Table.Rows[0].Cells[0].BorderR.Visible {
		t.Fatalf("unexpected table shape: %+v", sl.Shapes[3])
	}
}

func BenchmarkSWARIndex10MB(b *testing.B) {
	chunk := bytes.Repeat([]byte("2026-12-09 21:30:00 INFO myoffice fast swar line scanner test payload\n"), 150_000)
	b.SetBytes(int64(len(chunk)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = osutil.IndexLines(chunk)
	}
}

func BenchmarkExcel100kRowsLoad(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		wb := excel.NewWorkbook()
		for r := 0; r < 100_000; r++ {
			wb.SetLiteralFast(0, r, 0, "Category")
			wb.SetLiteralFast(0, r, 1, "1234.56")
		}
	}
}
