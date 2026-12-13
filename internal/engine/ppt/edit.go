package ppt

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"path"
	"slices"
	"strings"
)

func (d *Deck) valid(i int) bool { return i >= 0 && i < len(d.Slides) }

func (d *Deck) newSlidePart() string {
	for {
		d.nextPart++
		name := fmt.Sprintf("ppt/slides/slide%d.xml", d.nextPart)
		if (d.Pkg == nil || !d.Pkg.HasPart(name)) && (d.original == nil || !d.original.HasPart(name)) {
			return name
		}
	}
}

func (d *Deck) AddPresetShape(i int, preset string) *Shape {
	kind := ShapePreset
	switch preset {
	case "rect":
		kind = ShapeRect
	case "roundRect":
		kind = ShapeRoundRect
	case "ellipse":
		kind = ShapeEllipse
	case "line":
		kind = ShapeLine
	case "rightArrow", "downArrow", "triangle", "diamond":
	default:
		return nil
	}
	sh := d.AddShape(i, kind)
	if sh != nil {
		sh.PresetGeom = preset
	}
	return sh
}

func (d *Deck) InsertImage(i int, filename string, data []byte) (*Shape, error) {
	if !d.valid(i) {
		return nil, fmt.Errorf("invalid slide %d", i)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filename, err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || (format != "png" && format != "jpeg") {
		return nil, fmt.Errorf("%s: expected PNG or JPEG", filename)
	}
	ext := "png"
	if format == "jpeg" {
		ext = "jpg"
	}
	sh := d.addShape(i, ShapeImage)
	sh.ImagePart = d.newMediaPart(ext)
	w, h := d.StageSize()
	scale := min(1, float64(min(480, w*0.9))/float64(cfg.Width), float64(min(320, h*0.9))/float64(cfg.Height))
	sh.W, sh.H = float32(float64(cfg.Width)*scale), float32(float64(cfg.Height)*scale)
	sh.X, sh.Y = (w-sh.W)/2, (h-sh.H)/2
	sh.ImageBytes = bytes.Clone(data)
	return sh, nil
}

func (d *Deck) liveImage(part string) []byte {
	for _, s := range d.Slides {
		if s.BgImagePart == part && len(s.BgImageData) > 0 {
			return s.BgImageData
		}
		for _, sh := range s.Shapes {
			if sh.ImagePart == part && len(sh.ImageBytes) > 0 {
				return sh.ImageBytes
			}
		}
	}
	return nil
}

func (d *Deck) newMediaPart(ext string) string {
	for {
		d.nextMedia++
		name := fmt.Sprintf("ppt/media/img_%d.%s", d.nextMedia, ext)
		if (d.Pkg == nil || !d.Pkg.HasPart(name)) && d.liveImage(name) == nil {
			return name
		}
	}
}

func (s *Slide) changed() {
	if s != nil {
		if s.deck != nil {
			s.deck.Dirty = true
		}
		s.Dirty = true
	}
}

func (sh *Shape) attach(s *Slide) {
	sh.owner = s
	if sh.Table != nil {
		sh.Table.owner = s
	}
}

func newCell(header bool) TableCell {
	fg, bg := [3]uint8{30, 41, 59}, [3]uint8{255, 255, 255}
	if header {
		fg, bg = bg, fg
	}
	border := TableBorder{true, 0.75, [3]uint8{203, 213, 225}, 255}
	return TableCell{Anchor: AnchorMiddle, Insets: TextInsets{8, 4, 8, 4}, HasFill: true, FillRGB: bg, FillAlpha: 255,
		BorderL: border, BorderR: border, BorderT: border, BorderB: border, GridSpan: 1, RowSpan: 1,
		Paragraphs: []TextParagraph{{Runs: []TextRun{{FontSize: 16, RGB: fg, Bold: header, Alpha: 255}}}}}
}

func (d *Deck) InsertTable(i, rows, cols int) *Shape {
	if rows <= 0 {
		rows = 3
	}
	if cols <= 0 {
		cols = 3
	}
	sh := d.addShape(i, ShapeTable)
	if sh == nil {
		return nil
	}
	w, h := d.StageSize()
	sh.W, sh.H = min(w*.85, 160*float32(cols)), min(h*.8, 44*float32(rows))
	sh.X, sh.Y = (w-sh.W)/2, (h-sh.H)/2
	t := &Table{ColWidths: make([]float32, cols), Rows: make([]TableRow, rows)}
	for c := range t.ColWidths {
		t.ColWidths[c] = sh.W / float32(cols)
	}
	for r := range t.Rows {
		t.Rows[r] = TableRow{Height: sh.H / float32(rows), Cells: make([]TableCell, cols)}
		for c := range t.Rows[r].Cells {
			cell := newCell(r == 0)
			if r == 0 {
				cell.Paragraphs[0].Runs[0].Text = fmt.Sprintf("Column %d", c+1)
			}
			t.Rows[r].Cells[c] = cell
		}
	}
	sh.Table = t
	t.owner = sh.owner
	return sh
}

func TableAddRow(t *Table) {
	if t == nil || len(t.Rows) == 0 {
		return
	}
	row := TableRow{Height: t.Rows[len(t.Rows)-1].Height, Cells: make([]TableCell, len(t.ColWidths))}
	for c := range row.Cells {
		row.Cells[c] = newCell(false)
	}
	t.owner.changed()
	t.Rows = append(t.Rows, row)
}

func TableDeleteRow(t *Table, r int) bool {
	if t == nil || len(t.Rows) <= 1 || r < 0 || r >= len(t.Rows) {
		return false
	}
	t.owner.changed()
	t.shrinkMerges(r, -1)
	t.Rows = slices.Delete(t.Rows, r, r+1)
	return true
}

func TableAddCol(t *Table) {
	if t == nil || len(t.ColWidths) == 0 {
		return
	}
	t.owner.changed()
	if t.sourceCols != nil {
		t.sourceCols = append(t.sourceCols, 0)
	}
	t.ColWidths = append(t.ColWidths, t.ColWidths[len(t.ColWidths)-1])
	for i := range t.Rows {
		t.Rows[i].Cells = append(t.Rows[i].Cells, newCell(i == 0))
	}
}

func TableDeleteCol(t *Table, c int) bool {
	if t == nil || len(t.ColWidths) <= 1 || c < 0 || c >= len(t.ColWidths) {
		return false
	}
	t.owner.changed()
	t.shrinkMerges(-1, c)
	if c < len(t.sourceCols) {
		t.sourceCols = slices.Delete(t.sourceCols, c, c+1)
	}
	t.ColWidths = slices.Delete(t.ColWidths, c, c+1)
	for i := range t.Rows {
		if c < len(t.Rows[i].Cells) {
			t.Rows[i].Cells = slices.Delete(t.Rows[i].Cells, c, c+1)
		}
	}
	return true
}

// Shorten merges intersecting a deleted band. If the anchor is deleted,
// transfer its text and style to the first surviving cell of the merge.
func (t *Table) shrinkMerges(row, col int) {
	for r := range t.Rows {
		for c := range t.Rows[r].Cells {
			anchor := t.Cell(r, c)
			if anchor.HMerge || anchor.VMerge {
				continue
			}
			h, w := max(1, anchor.RowSpan), max(1, anchor.GridSpan)
			dropRow := h > 1 && row >= r && row < r+h
			dropCol := w > 1 && col >= c && col < c+w
			if !dropRow && !dropCol {
				continue
			}
			ar, ac := r, c
			if row == r {
				ar++
			}
			if col == c {
				ac++
			}
			if dest := t.Cell(ar, ac); dest != nil {
				*dest = *anchor
			}
			for y := r; y < min(r+h, len(t.Rows)); y++ {
				for x := c; x < min(c+w, len(t.Rows[y].Cells)); x++ {
					if y == row || x == col {
						continue
					}
					cell := t.Cell(y, x)
					cell.HMerge, cell.VMerge = x != ac, y != ar
					cell.GridSpan, cell.RowSpan = 1, 1
					if x == ac {
						cell.GridSpan = w
						if dropCol {
							cell.GridSpan--
						}
					}
					if y == ar {
						cell.RowSpan = h
						if dropRow {
							cell.RowSpan--
						}
					}
				}
			}
		}
	}
}

func (t *Table) Cell(r, c int) *TableCell {
	if t == nil || r < 0 || r >= len(t.Rows) || c < 0 || c >= len(t.Rows[r].Cells) {
		return nil
	}
	return &t.Rows[r].Cells[c]
}

func TableSetCellText(t *Table, r, c int, text string) {
	if cell := t.Cell(r, c); cell != nil {
		t.owner.changed()
		cell.Paragraphs = replaceText(cell.Paragraphs, text)
	}
}

func (cell *TableCell) Text() string { return paragraphText(cell.Paragraphs) }

func paragraphText(pp []TextParagraph) string {
	var b strings.Builder
	for i, p := range pp {
		if i > 0 {
			b.WriteByte('\n')
		}
		for _, r := range p.Runs {
			b.WriteString(r.Text)
		}
	}
	return b.String()
}

func paragraphs(sh *Shape) []TextParagraph {
	if len(sh.Paragraphs) > 0 {
		return sh.Paragraphs
	}
	p := TextParagraph{Align: sh.Align, Runs: []TextRun{{Bold: sh.Bold, Italic: sh.Italic, RGB: sh.TextRGB, FontSize: sh.FontSize, Alpha: 255}}}
	return replaceText([]TextParagraph{p}, sh.Text)
}

func (sh *Shape) EditableText() string {
	if len(sh.Paragraphs) > 0 {
		return paragraphText(sh.Paragraphs)
	}
	return sh.Text
}

// Preserve the styling of unchanged prefixes and suffixes when replacing a run of text.
func replaceText(pp []TextParagraph, text string) []TextParagraph {
	lines := strings.Split(text, "\n")
	out := make([]TextParagraph, len(lines))
	for i, line := range lines {
		var p TextParagraph
		if len(pp) > 0 {
			p = pp[min(i, len(pp)-1)]
		}
		if len(p.Runs) == 0 {
			p.Runs = []TextRun{{FontSize: 18, Alpha: 255}}
		}
		old := []rune(paragraphText([]TextParagraph{p}))
		next := []rune(line)
		if string(old) == line {
			out[i] = p
			continue
		}
		a, b := 0, 0
		for a < len(old) && a < len(next) && old[a] == next[a] {
			a++
		}
		for b < len(old)-a && b < len(next)-a && old[len(old)-1-b] == next[len(next)-1-b] {
			b++
		}
		runs := p.Runs
		p.Runs = nil
		at := 0
		inserted := false
		for j, run := range runs {
			rs := []rune(run.Text)
			end := at + len(rs)
			var s strings.Builder
			s.WriteString(string(rs[:max(0, min(a-at, len(rs)))]))
			if !inserted && (a < end || j == len(runs)-1) {
				s.WriteString(string(next[a : len(next)-b]))
				inserted = true
			}
			s.WriteString(string(rs[min(len(rs), max(0, len(old)-b-at)):]))
			if s.Len() > 0 || len(next) == 0 && j == 0 {
				run.Text = s.String()
				p.Runs = append(p.Runs, run)
			}
			at = end
		}
		out[i] = p
	}
	return out
}

func materializeText(sh *Shape) {
	if len(sh.Paragraphs) == 0 && !sh.HasInsets {
		sh.Insets = TextInsets{10, 8, 10, 8}
		sh.HasInsets = true
		if sh.Kind == ShapeRoundRect && !strings.Contains(sh.Text, "\n") {
			sh.Anchor = AnchorMiddle
		}
	}
	sh.Paragraphs = paragraphs(sh)
}

func SetShapeText(sh *Shape, text string) {
	sh.owner.changed()
	materializeText(sh)
	sh.Paragraphs = replaceText(sh.Paragraphs, text)
	syncFlatTextFromParagraphs(sh)
}

type TextStyle struct {
	Size         *float32
	Bold, Italic *bool
	Align        *TextAlign
	Color        *[3]uint8
}

func ApplyTextStyle(sh *Shape, style TextStyle) {
	sh.owner.changed()
	materializeText(sh)
	for i := range sh.Paragraphs {
		p := &sh.Paragraphs[i]
		if style.Align != nil {
			p.Align = *style.Align
		}
		for j := range p.Runs {
			r := &p.Runs[j]
			if style.Size != nil {
				r.FontSize = *style.Size
			}
			if style.Bold != nil {
				r.Bold = *style.Bold
			}
			if style.Italic != nil {
				r.Italic = *style.Italic
			}
			if style.Color != nil {
				r.RGB = *style.Color
			}
		}
	}
	syncFlatTextFromParagraphs(sh)
}

func (d *Deck) DuplicateSlide(i int) int {
	if !d.valid(i) {
		return -1
	}
	s := cloneSlide(d.Slides[i])
	s.Part = d.newSlidePart()
	s.Dirty = true
	for _, sh := range s.Shapes {
		sh.ID = d.allocID()
	}
	d.Slides = slices.Insert(d.Slides, i+1, s)
	d.Dirty = true
	return i + 1
}

func (d *Deck) DeleteSlide(i int) bool {
	if !d.valid(i) || len(d.Slides) == 1 {
		return false
	}
	d.Slides = slices.Delete(d.Slides, i, i+1)
	d.Dirty = true
	return true
}

func (d *Deck) MoveSlide(from, to int) bool {
	if !d.valid(from) || !d.valid(to) || from == to {
		return false
	}
	reorder(d.Slides, from, to)
	d.Dirty = true
	return true
}

func reorder[T any](items []T, from, to int) {
	v := items[from]
	if from < to {
		copy(items[from:to], items[from+1:to+1])
	} else {
		copy(items[to+1:from+1], items[to:from])
	}
	items[to] = v
}

func (d *Deck) SetSlideBg(i int, rgb [3]uint8) {
	if d.valid(i) {
		s := d.Slides[i]
		s.bgEdited = true
		s.BgRGB = rgb
		s.BgImageData = nil
		s.BgImagePart = ""
		s.BgSrcRect = [4]float32{}
		s.Dirty, d.Dirty = true, true
	}
}

func (s *Slide) FindShape(id int) *Shape {
	for _, sh := range s.Shapes {
		if sh.ID == id {
			return sh
		}
	}
	return nil
}

func (d *Deck) DuplicateShape(i, id int) *Shape {
	if !d.valid(i) {
		return nil
	}
	return d.PasteShape(i, d.Slides[i].FindShape(id))
}

func (d *Deck) PasteShape(i int, sh *Shape) *Shape {
	if !d.valid(i) || sh == nil {
		return nil
	}
	cp := sh.Clone()
	cp.attach(d.Slides[i])
	cp.copied = true
	// A pasted picture may come from a different deck with identical media filenames.
	if cp.Kind == ShapeImage {
		if sh.source == nil || sh.source.slide == nil || (sh.source.slide.pkg != d.Pkg && sh.source.slide.pkg != d.original) {
			cp.VideoPart = ""
		}
		data := d.liveImage(sh.ImagePart)
		if data == nil && d.Pkg != nil {
			data, _ = d.Pkg.ReadPart(sh.ImagePart)
		}
		if data != nil && !bytes.Equal(data, cp.ImageBytes) {
			cp.ImagePart = d.newMediaPart(strings.TrimPrefix(path.Ext(sh.ImagePart), "."))
		}
	}
	cp.ID = d.allocID()
	cp.X += 12
	cp.Y += 12
	s := d.Slides[i]
	s.Shapes = append(s.Shapes, cp)
	s.Dirty, d.Dirty = true, true
	return cp
}

func (d *Deck) DeleteShape(i, id int) bool {
	if !d.valid(i) {
		return false
	}
	s := d.Slides[i]
	for j, sh := range s.Shapes {
		if sh.ID == id {
			s.Shapes = slices.Delete(s.Shapes, j, j+1)
			s.Dirty, d.Dirty = true, true
			return true
		}
	}
	return false
}

func (d *Deck) MoveShapeLayer(i, id, delta int) {
	if !d.valid(i) {
		return
	}
	s := d.Slides[i]
	for j, sh := range s.Shapes {
		if sh.ID == id {
			reorder(s.Shapes, j, j+max(-j, min(delta, len(s.Shapes)-1-j)))
			s.Dirty, d.Dirty = true, true
			return
		}
	}
}

func cloneParagraphs(p []TextParagraph) []TextParagraph {
	cp := slices.Clone(p)
	for i := range cp {
		cp[i].Runs = slices.Clone(cp[i].Runs)
	}
	return cp
}

func (sh *Shape) Clone() *Shape {
	cp := *sh
	cp.owner = nil
	cp.Paragraphs = cloneParagraphs(sh.Paragraphs)
	if t := sh.Table; t != nil {
		tc := &Table{sourceCols: slices.Clone(t.sourceCols), ColWidths: slices.Clone(t.ColWidths), Rows: slices.Clone(t.Rows)}
		for r := range tc.Rows {
			tc.Rows[r].Cells = slices.Clone(t.Rows[r].Cells)
			for c := range tc.Rows[r].Cells {
				cell := &tc.Rows[r].Cells[c]
				cell.Paragraphs = cloneParagraphs(cell.Paragraphs)
			}
		}
		cp.Table = tc
	}
	return &cp
}

func cloneSlide(s *Slide) *Slide {
	cp := *s
	cp.Shapes = make([]*Shape, len(s.Shapes))
	for i, sh := range s.Shapes {
		cp.Shapes[i] = sh.Clone()
		cp.Shapes[i].attach(&cp)
	}
	return &cp
}

type SlideSnapshot struct{ slides []*Slide }
type DeckUndoStack struct{ undo, redo []SlideSnapshot }

func snapshot(d *Deck) SlideSnapshot {
	s := SlideSnapshot{make([]*Slide, len(d.Slides))}
	for i, sl := range d.Slides {
		s.slides[i] = cloneSlide(sl)
	}
	return s
}

func (h *DeckUndoStack) Push(d *Deck)   { h.Record(d.Snapshot()) }
func (d *Deck) Snapshot() SlideSnapshot { return snapshot(d) }
func (h *DeckUndoStack) Record(s SlideSnapshot) {
	if len(h.undo) == 50 {
		h.undo = slices.Delete(h.undo, 0, 1)
	}
	h.undo = append(h.undo, s)
	h.redo = nil
}

func restore(d *Deck, from, to *[]SlideSnapshot) bool {
	if len(*from) == 0 {
		return false
	}
	*to = append(*to, snapshot(d))
	i := len(*from) - 1
	d.Slides = (*from)[i].slides
	*from = slices.Delete(*from, i, i+1)
	d.Dirty = true
	return true
}

func (h *DeckUndoStack) Undo(d *Deck) bool { return restore(d, &h.undo, &h.redo) }
func (h *DeckUndoStack) Redo(d *Deck) bool { return restore(d, &h.redo, &h.undo) }
