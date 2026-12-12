package word

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"

	"github.com/lgqfhwy/my_office/internal/core/ooxml"
)

func imageFixture(t *testing.T, ext string) *richtext.Attachment {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 624, 312))
	var b bytes.Buffer
	var err error
	if ext == "png" {
		err = png.Encode(&b, img)
	} else {
		err = jpeg.Encode(&b, img, nil)
	}
	if err != nil {
		t.Fatal(err)
	}
	a, err := NewImageAttachment("a & b."+ext, b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if a.Width != 520 || a.Height != 260 || a.Image == nil {
		t.Fatalf("bad display size %v × %v", a.Width, a.Height)
	}
	return a
}

func part(t *testing.T, pkg *ooxml.Package, key string) string {
	t.Helper()
	b, err := pkg.ReadPart(key)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func paragraphs(text richtext.Text) []richtext.Paragraph {
	var ps []richtext.Paragraph
	for _, p := range text.Paragraphs() {
		ps = append(ps, p)
	}
	return ps
}

func TestWordprocessingMLRoundTrip(t *testing.T) {
	full := richtext.Attributes{Weight: 700, Italic: true, Underline: true, Strikethrough: true, Code: true, Font: "Courier New", Size: 18, Color: ui.Hex("#143A52"), Background: ui.Hex("#FFF0AA"), Link: "https://example.org/a?q=A&B=2"}
	var ps []richtext.Paragraph
	for i := 1; i <= 6; i++ {
		ps = append(ps, richtext.Paragraph{Style: richtext.ParagraphStyle{Heading: i, Indent: i % 3, Align: []ui.Align{ui.Start, ui.Center, ui.End}[i%3]}, Runs: []richtext.Run{{Text: fmt.Sprintf("Heading %d", i)}}})
	}
	add := func(s richtext.ParagraphStyle, runs ...richtext.Run) {
		ps = append(ps, richtext.Paragraph{Style: s, Runs: runs})
	}
	for _, s := range []richtext.ParagraphStyle{{List: richtext.Bullets}, {List: richtext.Numbers, Indent: 2}, {List: richtext.Tasks}, {List: richtext.Tasks, Checked: true}, {Quote: true}, {CodeBlock: true}, {Align: ui.Stretch}} {
		add(s, richtext.Run{Text: "  Rich <&> ", Attributes: full})
	}
	add(richtext.ParagraphStyle{Row: richtext.HeaderRow, Columns: "cr"}, richtext.Run{Text: "Name\tPrice", Attributes: richtext.Attributes{Weight: 700}})
	add(richtext.ParagraphStyle{Row: richtext.BodyRow, Columns: "cr"}, richtext.Run{Text: "Text\t"}, richtext.Run{Text: "$19", Attributes: full})
	add(richtext.ParagraphStyle{}, richtext.Run{Text: "prefix "})
	images := []*richtext.Attachment{imageFixture(t, "png"), imageFixture(t, "jpg")}
	for _, a := range images {
		ps[len(ps)-1].Runs = append(ps[len(ps)-1].Runs, richtext.Run{Text: string(richtext.ObjectReplacement), Attributes: richtext.Attributes{Attachment: a}}, richtext.Run{Text: " suffix "})
	}
	d := NewDocument()
	d.Text = richtext.TextOf(ps...)
	for _, name := range []string{"word/header1.xml", "word/footer1.xml", "word/comments.xml", "customXml/item1.xml", "word/theme/theme1.xml"} {
		d.Pkg.SetPart(name, []byte(`<?xml version="1.0"?><preserved/>`))
	}
	d.Pkg.SetPart(relPart, []byte(strings.Replace(defaultDocxDocRels, "</Relationships>", `<Relationship Id="rId3" Type="`+relNS+`/header" Target="header1.xml"/></Relationships>`, 1)))
	dir := t.TempDir()
	file := filepath.Join(dir, "office.docx")
	if err := d.SaveDOCX(file); err != nil {
		t.Fatal(err)
	}
	raw := part(t, d.Pkg, documentPart)
	for _, s := range []string{"<w:tbl>", "<w:tblGrid>", `w:fill="F1F5F9"`, `w:color="CBD5E1"`, "<w:drawing>", `<w:sz w:val="27"/>`, `<w:szCs w:val="27"/>`, `<w:ind w:left="1440"/>`, `w:val="both"`} {
		if !strings.Contains(raw, s) {
			t.Errorf("missing %s", s)
		}
	}
	rel := part(t, d.Pkg, relPart)
	types := part(t, d.Pkg, typesPart)
	if strings.Count(rel, `TargetMode="External"`) != 1 || !strings.Contains(rel, `Target="header1.xml"`) {
		t.Fatal(rel)
	}
	for _, ext := range []string{"png", "jpeg", "jpg"} {
		if !strings.Contains(types, `Extension="`+ext+`"`) {
			t.Fatal(types)
		}
	}
	for _, key := range d.Pkg.ListParts() {
		if strings.HasSuffix(key, ".xml") || strings.HasSuffix(key, ".rels") {
			dec := xml.NewDecoder(strings.NewReader(part(t, d.Pkg, key)))
			for {
				_, err := dec.Token()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatalf("%s: %v", key, err)
				}
			}
		}
	}
	// Run against the published ECMA-376 Transitional XSDs when supplied.
	if schemas := os.Getenv("WORD_SCHEMA"); schemas != "" {
		for _, key := range []string{documentPart, "word/styles.xml", "word/numbering.xml", relPart, "_rels/.rels", typesPart} {
			cmd := exec.Command("xmllint", "--nonet", "--noout", "--schema", schemas, "-")
			cmd.Stdin = strings.NewReader(part(t, d.Pkg, key))
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%s: %v: %s", key, err, out)
			}
		}
	}
	before := part(t, d.Pkg, "word/numbering.xml")
	if err := d.SaveDOCX(file); err != nil {
		t.Fatal(err)
	}
	if part(t, d.Pkg, "word/numbering.xml") != before || part(t, d.Pkg, relPart) != rel {
		t.Fatal("repeated save grew package metadata")
	}
	reopened, err := OpenDOCX(file)
	if err != nil {
		t.Fatal(err)
	}
	got := paragraphs(reopened.Text)
	if len(got) != len(ps) {
		t.Fatalf("got %d paragraphs, want %d", len(got), len(ps))
	}
	for i, p := range got {
		style := p.Style
		style.ID = ""
		if style != ps[i].Style {
			t.Errorf("paragraph %d style %+v want %+v", i, style, ps[i].Style)
		}
		if i == len(got)-1 {
			if len(p.Runs) != 5 {
				t.Fatalf("mixed drawing runs %+v", p.Runs)
			}
			for j, a := range images {
				img := p.Runs[1+2*j].Attributes.Attachment
				if img == nil {
					t.Fatal("missing drawing")
				}
				data := img.Data.(*ImageData)
				if !strings.HasPrefix(data.Part, "word/media/") || !bytes.Equal(data.Bytes, a.Data.(*ImageData).Bytes) || img.Width != 520 || img.Height != 260 || img.Name != a.Name {
					t.Fatalf("image %d payload or placement changed", j)
				}
			}
		} else if p.Style.Row == richtext.HeaderRow {
			cells := SplitCells(p.Runs)
			if len(cells) != 2 || !cells[0][0].Attributes.Bold() || !cells[1][0].Attributes.Bold() {
				t.Fatal(cells)
			}
		} else if !slices.Equal(p.Runs, ps[i].Runs) {
			t.Errorf("paragraph %d runs %+v, want %+v", i, p.Runs, ps[i].Runs)
		}
	}
	for _, key := range []string{"word/header1.xml", "word/footer1.xml", "word/comments.xml", "customXml/item1.xml", "word/theme/theme1.xml"} {
		if part(t, reopened.Pkg, key) != part(t, d.Pkg, key) {
			t.Fatal(key)
		}
	}
	pdf := filepath.Join(dir, "table.pdf")
	if err := reopened.ExportPDF(pdf); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(pdf)
	if err != nil || !bytes.HasPrefix(b, []byte("%PDF-")) {
		t.Fatal("invalid PDF")
	}
}

func TestImportedMarkupAndAnchoredImage(t *testing.T) {
	img := imageFixture(t, "png")
	pkg := ooxml.NewPackage()
	pkg.SetPart("word/media/image.png", img.Data.(*ImageData).Bytes)
	pkg.SetPart(relPart, []byte(`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="image" Type="`+relNS+`/image" Target="/word/media/image.png"/><Relationship Id="list" Type="`+relNS+`/numbering" Target="lists/imported.xml"/></Relationships>`))
	pkg.SetPart("word/lists/imported.xml", []byte(`<w:numbering xmlns:w="`+wNS+`"><w:abstractNum w:abstractNumId="13"><w:lvl w:ilvl="1"><w:numFmt w:val="decimal"/></w:lvl></w:abstractNum><w:num w:numId="89"><w:abstractNumId w:val="13"/></w:num></w:numbering>`))
	const field = `<w:r><w:instrText> PAGE </w:instrText></w:r>`
	raw := `<w:document xmlns:w="` + wNS + `" xmlns:r="` + relNS + `" xmlns:wp="` + wpNS + `" xmlns:a="` + aNS + `"><w:body><w:p w:rsidR="0000ABCD"><w:pPr><w:numPr><w:ilvl w:val="1"/><w:numId w:val="89"/></w:numPr><w:spacing w:after="100"/></w:pPr><w:bookmarkStart w:id="1" w:name="Bookmark"/><w:r><w:rPr><w:highlight w:val="cyan"/><w:lang w:val="en-US"/></w:rPr><w:t>first</w:t></w:r>` + field + `<w:bookmarkEnd w:id="1"/></w:p><w:p><w:r><w:drawing><wp:anchor><wp:extent cx="952500" cy="190500"/><a:blip r:embed="image"/></wp:anchor></w:drawing></w:r></w:p><w:sectPr/></w:body></w:document>`
	pkg.SetPart(documentPart, []byte(raw))
	d, err := openFromPackage(pkg, "")
	if err != nil {
		t.Fatal(err)
	}
	ps := paragraphs(d.Text)
	if ps[0].Style.List != richtext.Numbers || ps[0].Style.Indent != 1 || ps[0].Runs[0].Attributes.Background != ui.RGB(0, 255, 255) {
		t.Fatal(ps[0])
	}
	att := ps[1].Runs[0].Attributes.Attachment
	if att == nil || att.Width != 100 || att.Height != 20 {
		t.Fatal(att)
	}
	dest := filepath.Join(t.TempDir(), "edited.docx")
	if err := d.SaveDOCX(dest); err != nil {
		t.Fatal(err)
	}
	if part(t, d.Pkg, documentPart) != raw {
		t.Fatal("unchanged save rewrote source XML")
	}
	d.Text = d.Text.ReplaceString(1, 3, "XX", ps[0].Runs[0].Attributes)
	if err := d.SaveDOCX(dest); err != nil {
		t.Fatal(err)
	}
	edited := part(t, d.Pkg, documentPart)
	for _, snippet := range []string{field, `w:name="Bookmark"`, `w:rsidR="0000ABCD"`, `w:lang w:val="en-US"`, `<w:spacing w:after="100"/>`, `<wp:anchor>`, "fXXst"} {
		if !strings.Contains(edited, snippet) {
			t.Errorf("lost %s in %s", snippet, edited)
		}
	}
	if part(t, d.Pkg, "word/lists/imported.xml") != part(t, pkg, "word/lists/imported.xml") {
		t.Fatal("original numbering was rewritten")
	}
}

func TestMarkdownNativeTables(t *testing.T) {
	d := FromMarkdown("| Col | Value |\n| :--- | ---: |\n| **A** | [B](https://example.org) |\n\nEnd")
	p := paragraphs(d.Text)
	if len(p) != 3 || p[0].Style.Row != richtext.HeaderRow || p[1].Style.Row != richtext.BodyRow || p[0].Style.Columns != "lr" {
		t.Fatal(p)
	}
	cells := SplitCells(p[1].Runs)
	if !cells[0][0].Attributes.Bold() || cells[1][0].Attributes.Link != "https://example.org" {
		t.Fatal(cells)
	}
}

func TestWordInvalidInputAndFailedSave(t *testing.T) {
	if _, err := NewImageAttachment("empty.png", nil); err == nil {
		t.Fatal("invalid image accepted")
	}
	pkg := ooxml.NewPackage()
	pkg.SetPart(documentPart, []byte(`<w:document xmlns:w="`+wNS+`"><w:body><w:p><w:r></w:p></w:body></w:document>`))
	if _, err := openFromPackage(pkg, ""); err == nil {
		t.Fatal("malformed run accepted")
	}
	d := NewDocument()
	d.Dirty = true
	if err := d.SaveDOCX(t.TempDir()); err == nil || !d.Dirty || d.Pkg.HasPart(documentPart) {
		t.Fatal("failed save committed staged package")
	}
}

func TestEditedImportedCellPreservesWordMarkup(t *testing.T) {
	pkg := ooxml.NewPackage()
	const cellProps = `<w:tcPr><w:tcW w:w="2500" w:type="dxa"/><w:shd w:fill="FDEACC"/><w:vAlign w:val="center"/></w:tcPr>`
	const kept = `<w:tc><w:p><w:bookmarkStart w:id="2" w:name="Keep"/><w:r><w:t>Right</w:t></w:r><w:bookmarkEnd w:id="2"/></w:p></w:tc>`
	const tableProps = `<w:tblPr><w:tblStyle w:val="TableGrid"/></w:tblPr><w:tblGrid><w:gridCol w:w="2500"/><w:gridCol w:w="6000"/></w:tblGrid>`
	xml := `<w:document xmlns:w="` + wNS + `"><w:body><w:sdt><w:sdtPr><w:tag w:val="retain-me"/></w:sdtPr><w:sdtContent><w:tbl>` + tableProps + `<w:tr><w:tc>` + cellProps + `<w:p><w:r><w:rPr><w:highlight w:val="yellow"/><w:lang w:val="en-GB"/></w:rPr><w:t>Hello</w:t></w:r></w:p></w:tc>` + kept + `</w:tr></w:tbl></w:sdtContent></w:sdt></w:body></w:document>`
	pkg.SetPart(documentPart, []byte(xml))
	d, err := openFromPackage(pkg, "")
	if err != nil {
		t.Fatal(err)
	}
	if d.Text.String() != "Hello\tRight" {
		t.Fatal(d.Text.String())
	}
	d.Text = d.Text.Format(0, 5, func(a *richtext.Attributes) { a.Background = ui.Hex("#CADBEE"); a.Italic = true })
	file := filepath.Join(t.TempDir(), "edited.docx")
	if err := d.SaveDOCX(file); err != nil {
		t.Fatal(err)
	}
	raw := part(t, d.Pkg, documentPart)
	for _, s := range []string{cellProps, kept, tableProps, `w:tag w:val="retain-me"`, `w:lang w:val="en-GB"`} {
		if !strings.Contains(raw, s) {
			t.Fatalf("lost %s in %s", s, raw)
		}
	}
	result, err := OpenDOCX(file)
	if err != nil {
		t.Fatal(err)
	}
	a := result.Text.AttributesAt(0)
	if a.Background != ui.Hex("#CADBEE") || !a.Italic || strings.Contains(raw, "w:highlight") {
		t.Fatal(raw)
	}
}

func TestWordNativeCheckbox(t *testing.T) {
	pkg := ooxml.NewPackage()
	pkg.SetPart(documentPart, []byte(`<w:document xmlns:w="`+wNS+`" xmlns:w14="`+checkboxNS+`"><w:body><w:p><w:sdt><w:sdtPr><w14:checkbox><w14:checked w14:val="0"/></w14:checkbox></w:sdtPr><w:sdtContent><w:r><w:t>☐</w:t></w:r></w:sdtContent></w:sdt><w:r><w:t>Review draft</w:t></w:r></w:p></w:body></w:document>`))
	d, err := openFromPackage(pkg, "")
	if err != nil {
		t.Fatal(err)
	}
	rt := richtext.NewDocument(d.Text)
	rt.ToggleChecked(0)
	d.Text = rt.Text()
	file := filepath.Join(t.TempDir(), "check.docx")
	if err := d.SaveDOCX(file); err != nil {
		t.Fatal(err)
	}
	raw := part(t, d.Pkg, documentPart)
	if strings.Contains(raw, "<w:numPr>") || !strings.Contains(raw, "☑") {
		t.Fatal(raw)
	}
	result, err := OpenDOCX(file)
	if err != nil {
		t.Fatal(err)
	}
	s := result.Text.ParagraphStyleAt(0)
	if !s.Checked || s.List != richtext.Tasks || result.Text.String() != "Review draft" {
		t.Fatal(s, result.Text.String())
	}
}

func TestLongNativeTablePDF(t *testing.T) {
	value := strings.Repeat("A complete cell with multiple words. ", 180)
	d := FromMarkdown("| Name | Details |\n|---|---|\n| Long | " + value + "|\n\n| Second | Table |\n|---|---|\n| B | C |")
	blocks := d.exportBlocks()
	if len(blocks) != 2 || strings.TrimSpace(value) != blocks[0].Table[1][1] || blocks[1].Table[1][0] != "B" {
		t.Fatal("table grouping or long cell text changed")
	}
	file := filepath.Join(t.TempDir(), "long.pdf")
	if err := d.ExportPDF(file); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(raw, []byte("/Type /Page")) < 3 {
		t.Fatal("long cell did not flow onto a second PDF page")
	}
}

func TestImportedStylesAndDrawingFallback(t *testing.T) {
	const custom = `<w:style w:type="paragraph" w:styleId="Caption"><w:name w:val="Caption"/></w:style>`
	a := imageFixture(t, "jpg")
	pkg := ooxml.NewPackage()
	pkg.SetPart("word/styles.xml", []byte(`<w:styles xmlns:w="`+wNS+`">`+custom+`</w:styles>`))
	pkg.SetPart(relPart, []byte(strings.Replace(defaultDocxDocRels, "</Relationships>", `<Relationship Id="rId8" Type="`+relNS+`/image" Target="media/j.jpg"/></Relationships>`, 1)))
	pkg.SetPart("word/media/j.jpg", a.Data.(*ImageData).Bytes)
	pkg.SetPart(documentPart, []byte(`<w:document xmlns:w="`+wNS+`" xmlns:wp="`+wpNS+`" xmlns:a="`+aNS+`" xmlns:r="`+relNS+`"><w:body><w:p><w:r><w:t>Caption</w:t><w:drawing><wp:anchor><wp:docPr id="8" name="Keep"/><a:blip r:embed="rId8"/></wp:anchor></w:drawing></w:r></w:p></w:body></w:document>`))
	d, err := openFromPackage(pkg, "")
	if err != nil {
		t.Fatal(err)
	}
	img := d.Text.AttributesAt(7).Attachment
	if img == nil || img.Width != 520 || img.Height != 260 {
		t.Fatal(img)
	}
	d.Text = d.Text.FormatParagraphs(0, 0, func(s *richtext.ParagraphStyle) { s.Heading = 5 })
	d.Text = d.Text.Format(0, 7, func(a *richtext.Attributes) { a.Underline = true })
	if err := d.SaveDOCX(filepath.Join(t.TempDir(), "fallback.docx")); err != nil {
		t.Fatal(err)
	}
	styles := part(t, d.Pkg, "word/styles.xml")
	if !strings.Contains(styles, custom) || !strings.Contains(styles, `w:styleId="Heading5"`) || strings.Contains(styles, `w:styleId="Heading6"`) {
		t.Fatalf("unexpected style edits: %s", styles)
	}
	if raw := part(t, d.Pkg, documentPart); !strings.Contains(raw, `<wp:anchor><wp:docPr id="8" name="Keep"/>`) {
		t.Fatalf("formatting the image caption changed the anchor: %s", raw)
	}
}
