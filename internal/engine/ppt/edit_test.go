package ppt

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func picture(t *testing.T, format string) []byte {
	t.Helper()
	var b bytes.Buffer
	im := image.NewRGBA(image.Rect(0, 0, 800, 300))
	var err error
	if format == "png" {
		err = png.Encode(&b, im)
	} else {
		err = jpeg.Encode(&b, im, nil)
	}
	if err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func saveOpen(t *testing.T, d *Deck) *Deck {
	t.Helper()
	p := filepath.Join(t.TempDir(), "saved.pptx")
	if err := d.SavePPTX(p); err != nil {
		t.Fatal(err)
	}
	result, err := OpenPPTX(p)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestImageInsertion(t *testing.T) {
	d := NewDeck()
	for _, format := range []string{"png", "jpg"} {
		t.Run(format, func(t *testing.T) {
			data := picture(t, format)
			sh, err := d.InsertImage(0, "picture", data)
			if err != nil {
				t.Fatal(err)
			}
			if sh.Kind != ShapeImage || sh.W != 480 || sh.H != 180 || sh.X != 240 || sh.Y != 180 || !strings.HasSuffix(sh.ImagePart, "."+format) || !bytes.Equal(sh.ImageBytes, data) {
				t.Fatalf("unexpected image %s %.1fx%.1f at %.1f,%.1f", sh.ImagePart, sh.W, sh.H, sh.X, sh.Y)
			}
			twin, err := d.InsertImage(0, "picture", data)
			if err != nil || sh.ImagePart == twin.ImagePart {
				t.Fatal("image part collision", err)
			}
			data[0] ^= 1
			if bytes.Equal(data, sh.ImageBytes) {
				t.Fatal("mutable caller buffer retained")
			}
		})
	}
	before := len(d.Slides[0].Shapes)
	if _, err := d.InsertImage(0, "bad", []byte("not a picture")); err == nil || len(d.Slides[0].Shapes) != before {
		t.Fatal("invalid image changed slide")
	}
}

func TestNativeTableEditing(t *testing.T) {
	d := NewDeck()
	sh := d.InsertTable(0, 0, 0)
	tbl := sh.Table
	if len(tbl.Rows) != 3 || len(tbl.ColWidths) != 3 {
		t.Fatal("default table size")
	}
	TableSetCellText(tbl, 1, 1, "North\nSouth")
	TableAddRow(tbl)
	TableAddCol(tbl)
	if !TableDeleteRow(tbl, 2) || !TableDeleteCol(tbl, 2) || tbl.Cell(1, 1).Text() != "North\nSouth" {
		t.Fatal("table edit lost content")
	}
	out := saveOpen(t, d)
	tbl = out.Slides[0].Shapes[2].Table
	for r := range tbl.Rows {
		for c, cell := range tbl.Rows[r].Cells {
			if !cell.HasFill || !cell.BorderB.Visible || !cell.BorderT.Visible || !cell.BorderL.Visible || !cell.BorderR.Visible || cell.Anchor != AnchorMiddle || cell.Paragraphs[0].Runs[0].Bold != (r == 0) {
				t.Fatalf("table[%d,%d] lost style", r, c)
			}
		}
	}
	TableSetCellText(tbl, 0, 1, "Header edited")
	if !out.Slides[0].Dirty || saveOpen(t, out).Slides[0].Shapes[2].Table.Cell(0, 1).Text() != "Header edited" {
		t.Fatal("cell edit after load did not persist")
	}
	for TableDeleteRow(tbl, 0) {
	}
	for TableDeleteCol(tbl, 0) {
	}
	if len(tbl.Rows) != 1 || len(tbl.ColWidths) != 1 {
		t.Fatal("empty table")
	}
}

func TestPresetsSlideOrderAndLayers(t *testing.T) {
	d := NewDeck()
	for _, p := range []string{"rect", "roundRect", "ellipse", "line", "rightArrow", "downArrow", "triangle", "diamond"} {
		if sh := d.AddPresetShape(0, p); sh == nil || sh.PresetGeom != p {
			t.Fatal(p)
		}
	}
	top := d.Slides[0].Shapes[9]
	cp := d.DuplicateShape(0, top.ID)
	d.MoveShapeLayer(0, cp.ID, -100)
	if d.Slides[0].Shapes[0] != cp || cp.ID == top.ID {
		t.Fatal("send to back")
	}
	d.MoveShapeLayer(0, cp.ID, 100)
	if d.Slides[0].Shapes[10] != cp || !d.DeleteShape(0, cp.ID) {
		t.Fatal("bring to front/delete")
	}
	i := d.DuplicateSlide(0)
	if i != 1 || d.Slides[1].Shapes[0].ID == d.Slides[0].Shapes[0].ID {
		t.Fatal("duplicate IDs")
	}
	d.SetSlideBg(1, [3]uint8{1, 2, 3})
	second := d.Slides[1].Part
	d.AddSlide("third", "")
	if !d.MoveSlide(1, 0) || !d.DeleteSlide(2) {
		t.Fatal("move/delete failed")
	}
	out := saveOpen(t, d)
	if out.Slides[0].Part != second || out.Slides[0].BgRGB != [3]uint8{1, 2, 3} || len(out.Slides) != 2 {
		t.Fatal("wrong order")
	}
	if !out.DeleteSlide(0) || out.DeleteSlide(0) || out.MoveSlide(0, 1) {
		t.Fatal("boundary checks")
	}
	for i, p := range []string{"rightArrow", "downArrow", "triangle", "diamond"} {
		if out.Slides[0].Shapes[i+6].PresetGeom != p {
			t.Fatal(p)
		}
	}
}

func TestDeckHistory(t *testing.T) {
	d := NewDeck()
	img, _ := d.InsertImage(0, "a", picture(t, "png"))
	tbl := d.InsertTable(0, 2, 2)
	var h DeckUndoStack
	h.Push(d)
	TableSetCellText(tbl.Table, 0, 0, "New")
	d.SetSlideBg(0, [3]uint8{4, 5, 6})
	d.DuplicateSlide(0)
	if !h.Undo(d) || len(d.Slides) != 1 || d.Slides[0].BgRGB != [3]uint8{255, 255, 255} || d.Slides[0].Shapes[3].Table.Cell(0, 0).Text() == "New" {
		t.Fatal("undo did not restore independent slide")
	}
	if &d.Slides[0].Shapes[2].ImageBytes[0] != &img.ImageBytes[0] {
		t.Fatal("history copied immutable media")
	}
	if !h.Redo(d) || len(d.Slides) != 2 || d.Slides[0].Shapes[3].Table.Cell(0, 0).Text() != "New" {
		t.Fatal("redo")
	}
	h.Undo(d)
	h.Push(d)
	if h.Redo(d) {
		t.Fatal("branch retained old redo")
	}
	for i := 0; i < 75; i++ {
		h.Push(d)
		d.Slides[0].Shapes[0].X++
	}
	count := 0
	for h.Undo(d) {
		count++
	}
	if count != 50 {
		t.Fatalf("%d undo steps", count)
	}
}

func compressedPart(t *testing.T, file, name string) []byte {
	t.Helper()
	z, err := zip.OpenReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	for _, f := range z.File {
		if f.Name == name {
			r, err := f.OpenRaw()
			if err != nil {
				t.Fatal(err)
			}
			data, err := io.ReadAll(r)
			if err != nil {
				t.Fatal(err)
			}
			return data
		}
	}
	t.Fatalf("missing part %s", name)
	return nil
}

// quarterly.pptx is an independently authored two-slide fixture from python-pptx.
// It includes a cropped picture, table, mixed runs, slide layout, notes and hyperlink.
func TestExternalPresentationRoundTrip(t *testing.T) {
	input := "testdata/quarterly.pptx"
	d, err := OpenPPTX(input)
	if err != nil {
		t.Fatal(err)
	}
	s := d.Slides[0]
	if len(s.Shapes) != 4 || len(d.Slides) != 2 {
		t.Fatal("fixture structure")
	}
	text, img, table, arrow := s.Shapes[0], s.Shapes[1], s.Shapes[2], s.Shapes[3]
	if text.Paragraphs[0].Runs[0].FontSize != 26 || img.SrcRect[1] != .1 || arrow.PresetGeom != "rightArrow" {
		t.Fatal("fixture import")
	}
	origRel, _ := d.Pkg.ReadPart(relPath(s.Part))
	TableSetCellText(table.Table, 1, 1, "A & B <3")
	SetShapeText(text, "Spring report\nResults")
	italic := true
	ApplyTextStyle(text, TextStyle{Italic: &italic})
	img.X += 12
	img.FlipV = true
	img.Rotation = 12.5
	img.SrcRect[2] = .2
	out := saveOpen(t, d)
	s = out.Slides[0]
	for _, name := range []string{out.Slides[1].Part, relPath(out.Slides[1].Part), relPath(s.Part), presentation, relPath(presentation), "[Content_Types].xml", img.ImagePart, "ppt/notesSlides/notesSlide1.xml"} {
		if !bytes.Equal(compressedPart(t, input, name), compressedPart(t, out.Path, name)) {
			t.Fatalf("raw ZIP member changed: %s", name)
		}
	}
	runs := s.Shapes[0].Paragraphs[0].Runs
	if len(s.Shapes[0].Paragraphs) != 2 || s.Shapes[0].Paragraphs[1].Runs[0].Text != "Results" || len(runs) != 2 || !runs[0].Bold || !runs[0].Italic || runs[1].FontSize != 19 || runs[1].RGB != [3]uint8{130, 50, 90} || s.Shapes[0].Paragraphs[0].Align != AlignRight {
		t.Fatalf("rich text lost: %+v", s.Shapes[0].Paragraphs)
	}
	if pic := s.Shapes[1]; !bytes.Equal(img.ImageBytes, pic.ImageBytes) || pic.SrcRect != img.SrcRect || pic.X != img.X || !pic.FlipV || pic.Rotation != 12.5 {
		t.Fatal("picture round-trip")
	}
	if s.Shapes[2].Table.Cell(1, 1).Text() != "A & B <3" || s.Shapes[3].PresetGeom != "rightArrow" || s.BgRGB != [3]uint8{232, 242, 250} {
		t.Fatal("table/geometry/background round-trip")
	}
	raw, _ := out.Pkg.ReadPart(s.Part)
	if !bytes.Contains(raw, []byte("hlinkClick")) {
		t.Fatal("non-modelled hyperlink lost")
	}
	rel, _ := out.Pkg.ReadPart(relPath(s.Part))
	if !bytes.Equal(origRel, rel) {
		t.Fatal("slide relationships changed")
	}
	checkArchive(t, out)

	// Reorder and duplicate the loaded slide, keeping its notes and presentation dimensions.
	n := out.DuplicateSlide(0)
	out.MoveSlide(n, 0)
	out.DeleteSlide(1)
	out = saveOpen(t, out)
	checkArchive(t, out)
	if out.SlideW != 800 || out.SlideH != 500 || out.Slides[0].Shapes[2].Table.Cell(1, 1).Text() != "A & B <3" {
		t.Fatal("structural edit lost slide")
	}
	for _, r := range parseRels(out.Pkg, out.Slides[0].Part) {
		if strings.HasSuffix(r.Type, "/notesSlide") {
			for _, back := range parseRels(out.Pkg, r.Target) {
				if strings.HasSuffix(back.Type, "/slide") && back.Target != out.Slides[0].Part {
					t.Fatal("notes reference incorrect slide")
				}
			}
		}
	}
}

func checkArchive(t *testing.T, d *Deck) {
	t.Helper()
	for _, part := range d.Pkg.ListParts() {
		if !strings.HasSuffix(part, ".xml") && !strings.HasSuffix(part, ".rels") {
			continue
		}
		raw, err := d.Pkg.ReadPart(part)
		if err != nil {
			t.Fatal(err)
		}
		dec := xml.NewDecoder(bytes.NewReader(raw))
		for {
			_, err := dec.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("%s: %v", part, err)
			}
		}
		if strings.HasSuffix(part, ".rels") {
			owner := strings.TrimSuffix(strings.Replace(part, "/_rels/", "/", 1), ".rels")
			if part == "_rels/.rels" {
				owner = ""
			}
			for _, n := range parseXMLTree(raw).children("Relationship") {
				if n.attrVal("TargetMode") != "External" && !d.Pkg.HasPart(resolveRelTarget(owner, n.attrVal("Target"))) {
					t.Fatalf("dangling relationship from %s to %s", part, n.attrVal("Target"))
				}
			}
		}
	}
}

func TestNewDrawingMLRoundTrip(t *testing.T) {
	d := NewDeck()
	pic, _ := d.InsertImage(0, "blue", picture(t, "jpg"))
	pic.SrcRect = [4]float32{.1, .15, .2, .25}
	pic.Rotation = 20
	pic.FlipH = true
	s := d.Slides[0]
	s.BgImagePart, s.BgImageData, s.BgSrcRect = pic.ImagePart, pic.ImageBytes, pic.SrcRect
	sh := d.AddPresetShape(0, "diamond")
	sh.HasInsets = true
	sh.Insets = TextInsets{11, 7, 8, 5}
	sh.Anchor = AnchorBottom
	sh.FillAlpha, sh.StrokeAlpha, sh.StrokeWidth, sh.Dashed = 140, 210, 2.25, true
	sh.Paragraphs = []TextParagraph{{Align: AlignCenter, SpaceAft: 3, SpaceBef: 2, LineHeight: 1.3, Runs: []TextRun{{Text: "West", Bold: true, Italic: true, Underline: true, LatinFont: "Arial", EastAsianFont: "SimSun", FontSize: 22, RGB: [3]uint8{2, 3, 4}, Alpha: 180}}}, {Runs: []TextRun{{Text: "East", FontSize: 15}}}}
	out := saveOpen(t, d)
	checkArchive(t, out)
	s = out.Slides[0]
	sh = s.Shapes[3]
	if s.BgImagePart != pic.ImagePart || !bytes.Equal(s.BgImageData, pic.ImageBytes) || s.BgSrcRect != pic.SrcRect || !s.Shapes[2].FlipH || s.Shapes[2].Rotation != 20 {
		t.Fatal("background/picture round-trip")
	}
	r := sh.Paragraphs[0].Runs[0]
	if sh.FillAlpha != 140 || sh.StrokeAlpha != 210 || sh.StrokeWidth != 2.25 || !sh.Dashed || sh.Anchor != AnchorBottom || sh.Insets.Left != 11 || r.LatinFont != "Arial" || r.EastAsianFont != "SimSun" || !r.Underline || r.Alpha != 180 || sh.Paragraphs[0].SpaceAft != 3 || sh.Paragraphs[0].SpaceBef != 2 || sh.Paragraphs[0].LineHeight != 1.3 {
		t.Fatalf("style changed: %+v, %+v", sh, r)
	}
	types, _ := out.Pkg.ReadPart("[Content_Types].xml")
	for _, e := range []string{`Extension="jpg"`, `Extension="jpeg"`} {
		if !bytes.Contains(types, []byte(e)) {
			t.Fatal("missing image type", e)
		}
	}
}

func TestSaveFailureAndHistoryAfterSave(t *testing.T) {
	d, err := OpenPPTX("testdata/quarterly.pptx")
	if err != nil {
		t.Fatal(err)
	}
	var h DeckUndoStack
	h.Push(d)
	removed := d.Slides[0].Part
	d.DeleteSlide(0)
	if err := d.SavePPTX(t.TempDir()); err == nil || !d.Dirty {
		t.Fatal("failed write discarded pending changes")
	}
	out := saveOpen(t, d)
	if out.Pkg.HasPart(removed) {
		t.Fatal("deleted part remains")
	}
	h.Undo(d)
	out = saveOpen(t, d)
	checkArchive(t, out)
	if !slices.Equal(compressedPart(t, out.Path, removed), compressedPart(t, "testdata/quarterly.pptx", removed)) {
		t.Fatal("undo across save changed original slide")
	}
}

func TestCopiedShapeKeepsItsSlideRelationships(t *testing.T) {
	d, err := OpenPPTX("testdata/quarterly.pptx")
	if err != nil {
		t.Fatal(err)
	}
	dest := d.AddSlide("", "")
	d.PasteShape(2, d.Slides[0].Shapes[3])
	d.PasteShape(2, d.Slides[0].Shapes[1])
	out := saveOpen(t, d)
	checkArchive(t, out)
	pic := out.Slides[2].Shapes[1]
	if pic.Kind != ShapeImage || !bytes.Equal(pic.ImageBytes, d.Slides[0].Shapes[1].ImageBytes) {
		t.Fatal("copied picture")
	}
	raw, _ := out.Pkg.ReadPart(dest.Part)
	link := parseXMLTree(raw).find("hlinkClick")
	rels := partRoot(out.Pkg, relPath(dest.Part), "")
	for _, r := range rels.Children {
		if r.attrVal("Id") == link.attrNS("id") && r.attrVal("TargetMode") == "External" && r.attrVal("Target") == "https://example.org/slides" {
			return
		}
	}
	t.Fatal("copied arrow lost its external hyperlink")
}

func TestDeleteThroughMergedTable(t *testing.T) {
	for _, row := range []int{0, 1} {
		d := NewDeck()
		tbl := d.InsertTable(0, 3, 3).Table
		tbl.Cell(0, 0).GridSpan, tbl.Cell(0, 0).RowSpan = 2, 2
		tbl.Cell(0, 1).HMerge, tbl.Cell(0, 1).RowSpan = true, 2
		tbl.Cell(1, 0).VMerge, tbl.Cell(1, 0).GridSpan = true, 2
		tbl.Cell(1, 1).HMerge, tbl.Cell(1, 1).VMerge = true, true
		TableSetCellText(tbl, 0, 0, "Merged label")
		TableDeleteRow(tbl, row)
		if tbl.Cell(0, 0).Text() != "Merged label" || tbl.Cell(0, 0).GridSpan != 2 || tbl.Cell(0, 0).RowSpan != 1 || tbl.Cell(0, 1).VMerge {
			t.Fatal("invalid horizontal merge")
		}
		TableDeleteCol(tbl, 0)
		if cell := tbl.Cell(0, 0); cell.Text() != "Merged label" || cell.GridSpan != 1 || cell.RowSpan != 1 || cell.HMerge || cell.VMerge {
			t.Fatal("invalid remaining cell")
		}
	}
}

func TestGroupedShapePreservesUnmodelledXML(t *testing.T) {
	d, err := OpenPPTX("testdata/quarterly.pptx")
	if err != nil {
		t.Fatal(err)
	}
	part := d.Slides[0].Part
	group := `<p:grpSp><p:nvGrpSpPr><p:cNvPr id="70" name="Group"/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr><p:grpSpPr><a:xfrm><a:off x="1270000" y="254000"/><a:ext cx="2540000" cy="2540000"/><a:chOff x="0" y="0"/><a:chExt cx="1270000" cy="1270000"/></a:xfrm></p:grpSpPr>`
	effects := `<a:effectLst><a:glow rad="12700"><a:srgbClr val="112233"/></a:glow></a:effectLst>`
	unknown := `<p:graphicFrame><p:nvGraphicFramePr><p:cNvPr id="72" name="Unsupported"/><p:cNvGraphicFramePr/><p:nvPr/></p:nvGraphicFramePr><p:xfrm><a:off x="0" y="0"/><a:ext cx="120" cy="120"/></p:xfrm><a:graphic><a:graphicData uri="urn:myoffice-test"><v:data xmlns:v="urn:myoffice-test">opaque</v:data></a:graphicData></a:graphic></p:graphicFrame>`
	shape := `<p:sp><p:nvSpPr><p:cNvPr id="71" name="Glow"/><p:cNvSpPr/><p:nvPr/></p:nvSpPr><p:spPr><a:xfrm><a:off x="127000" y="127000"/><a:ext cx="635000" cy="254000"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom><a:solidFill><a:srgbClr val="112233"/></a:solidFill>` + effects + `</p:spPr></p:sp>`
	raw, _ := d.Pkg.ReadPart(part)
	d.Pkg.SetPart(part, bytes.Replace(raw, []byte("</p:spTree>"), []byte(group+shape+"</p:grpSp>"+unknown+"</p:spTree>"), 1))
	data, err := d.Pkg.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	d, err = OpenPPTXBytes(data)
	if err != nil {
		t.Fatal(err)
	}
	last := d.Slides[0].Shapes[4]
	if last.X != 120 || last.W != 100 {
		t.Fatal("group transform")
	}
	last.X += 20
	last.HasStroke = true
	last.StrokeWidth = 2
	last.StrokeRGB = [3]uint8{1, 2, 3}
	d.Slides[0].Dirty = true
	out := saveOpen(t, d)
	got := out.Slides[0].Shapes[4]
	if got.X != 140 || got.W != 100 || !got.HasStroke {
		t.Fatal("group edit changed stage coordinates")
	}
	raw, _ = out.Pkg.ReadPart(part)
	if !bytes.Contains(raw, []byte(unknown)) || !bytes.Contains(raw, []byte(effects)) || !bytes.Contains(raw, []byte(`id="71" name="Glow"`)) {
		t.Fatal("opaque DrawingML changed")
	}
	if spPr := parseXMLTree(raw).find("grpSp").child("sp").child("spPr"); spPr.child("ln").start > spPr.child("effectLst").start {
		t.Fatal("stroke inserted outside schema order")
	}
}
