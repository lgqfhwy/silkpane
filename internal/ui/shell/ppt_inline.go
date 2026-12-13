package shell

import (
	"math"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/silkpane/internal/engine/ppt"
)

// The native text client and MyGo's shaped text both use UTF-16 positions.
// Convert to byte offsets only at the DrawingML editing boundary.
type inlineState struct {
	body   ppt.TextBody
	anchor int
	caret  ui.TextCaretPosition
	typing *ppt.TextRun
}

type pptInline struct {
	inlineState
	original             ppt.TextBody
	undo, redo           []inlineState
	mark                 *ui.TextInputRange
	shape, preview       *ppt.Shape
	slide                *ppt.Slide
	row, col             int
	ins                  ppt.TextInsets
	vertical             ppt.VAnchor
	text                 string
	box                  ui.Rect
	layout               slideTextLayout
	scale                float32
	focus, drag, changed bool
	blink                time.Time
}

func (d *TabDoc) beginInline(sh *ppt.Shape, scale float32) *pptInline {
	e := &pptInline{
		shape: sh, preview: sh.Clone(), slide: d.Deck.Slides[d.SlideIdx],
		row: d.SelTableRow, col: d.SelTableCol, focus: true,
	}
	if sh.Kind == ppt.ShapeTable {
		cell := sh.Table.Cell(e.row, e.col)
		if cell == nil {
			return nil
		}
		e.body, e.ins, e.vertical = cell.Paragraphs, cell.Insets, cell.Anchor
	} else {
		e.body, e.ins, e.vertical = sh.TextBox()
	}
	if len(e.body) == 0 {
		e.body = ppt.TextBody{{Runs: []ppt.TextRun{{FontSize: 18, Alpha: 255}}}}
	}
	e.original = e.body
	e.reflow(scale)
	d.gesture, d.inline = nil, e
	return e
}

// Keep the original object untouched until commit. Thumbnails and the main
// canvas both paint the draft, while Esc and one deck undo remain lossless.
func (d *TabDoc) previewSlide(s *ppt.Slide) *ppt.Slide {
	e := d.inline
	if e == nil || s != e.slide || !e.changed {
		return s
	}
	cp := *s
	cp.Shapes = slices.Clone(s.Shapes)
	for i, sh := range cp.Shapes {
		if sh == e.shape {
			cp.Shapes[i] = e.preview
			break
		}
	}
	return &cp
}

func (d *TabDoc) finishInline(commit bool) {
	if commit {
		d.commitInline()
	}
	d.inline = nil
}

// Saving checkpoints the draft without routing the next keystroke (in
// particular Backspace) to the selected object instead of its text.
func (d *TabDoc) commitInline() {
	e := d.inline
	if e == nil || !e.changed {
		return
	}
	d.history.Push(d.Deck)
	sh := e.shape
	sh.X, sh.Y, sh.H = e.preview.X, e.preview.Y, e.preview.H
	if sh.Kind == ppt.ShapeTable {
		sh.Table.Cell(e.row, e.col).Paragraphs = e.body
		sh.Table.Rows[e.row].Height = e.preview.Table.Rows[e.row].Height
	} else {
		sh.SetTextBody(e.body)
	}
	e.original, e.changed = e.body, false
	e.slide.Dirty, d.Deck.Dirty, d.Dirty = true, true, true
	d.headings = nil
}

func (e *pptInline) reflow(scale float32) {
	e.scale = scale
	e.text = e.body.String()
	e.changed = !e.original.Equal(e.body)
	sh, src := e.preview, e.shape
	sh.X, sh.Y, sh.H = src.X, src.Y, src.H
	box := shapeRect(sh)
	if sh.Kind == ppt.ShapeTable {
		sh.Table.Rows[e.row].Height = src.Table.Rows[e.row].Height
		sh.Table.Cell(e.row, e.col).Paragraphs = e.body
		x, y := tableGrid(box, sh.Table, 1)
		box = cellBounds(sh.Table, e.row, e.col, x, y)
	} else {
		sh.SetTextBody(e.body)
	}
	e.box = canvasRect(box, ui.Rect{}, scale)
	e.layout = layoutSlideText(e.box, e.body, e.ins, e.vertical, scale)
	// Grow below the original top edge, including on rotated objects.
	// Cell row heights are weights normalized by tableGrid to the shape.
	extra := e.layout.height - e.box.H
	if extra > 0 && e.changed {
		dh := float32(math.Ceil(float64(extra/scale)*100)) / 100
		if sh.Table != nil {
			var total float32
			for _, r := range sh.Table.Rows {
				total += r.Height
			}
			sh.Table.Rows[e.row].Height += dh * total / max(1, src.H)
		}
		dx, dy := rotate(0, dh/2, sh.Rotation)
		sh.X += dx
		sh.Y += dy - dh/2
		sh.H += dh
		e.box.X += dx * scale
		e.box.Y += (dy - dh/2) * scale
		e.box.H += dh * scale
	}
	e.blink = time.Time{}
}

func (e *pptInline) saveStep() {
	if len(e.undo) >= 100 {
		e.undo = slices.Delete(e.undo, 0, 1)
	}
	e.undo = append(e.undo, e.inlineState)
	e.redo = nil
}

func (e *pptInline) travel(redo bool) {
	from, to := &e.undo, &e.redo
	if redo {
		from, to = to, from
	}
	n := len(*from)
	if n == 0 {
		return
	}
	*to = append(*to, e.inlineState)
	e.inlineState = (*from)[n-1]
	*from = (*from)[:n-1]
	e.mark = nil
	e.reflow(e.scale)
}

func (e *pptInline) Selection() ui.TextInputSelection {
	a, z := e.anchor, e.caret.Index
	return ui.TextInputSelection{Range: ui.TextInputRange{Start: min(a, z), End: max(a, z)}, Reversed: z < a}
}

func (e *pptInline) move(pos ui.TextCaretPosition, extend bool) {
	if !extend {
		e.anchor = pos.Index
	}
	e.caret = pos
	e.typing = nil
	e.blink = time.Time{}
}

func (e *pptInline) byteRange(r ui.TextInputRange) (int, int) {
	return ui.UTF16ByteOffset(e.text, min(r.Start, r.End)), ui.UTF16ByteOffset(e.text, max(r.Start, r.End))
}

func (e *pptInline) TextForRange(r ui.TextInputRange) (string, ui.TextInputRange) {
	a, b := e.byteRange(r)
	return e.text[a:b], ui.TextInputRange{Start: ui.UTF16Len(e.text[:a]), End: ui.UTF16Len(e.text[:b])}
}

func (e *pptInline) SetTextSelection(r ui.TextInputRange) {
	_, r = e.TextForRange(r)
	e.anchor = r.Start
	e.move(ui.TextCaretPosition{Index: r.End}, true)
}

func (e *pptInline) MarkedRange() (ui.TextInputRange, bool) {
	if e.mark != nil {
		return *e.mark, true
	}
	return ui.TextInputRange{}, false
}
func (e *pptInline) UnmarkText() { e.mark = nil }

func (e *pptInline) style() ppt.TextRun {
	if e.typing != nil {
		return *e.typing
	}
	a, b := e.byteRange(e.Selection().Range)
	return e.body.StyleAt(a, a != b)
}

func (e *pptInline) replace(r *ui.TextInputRange, text string, soft bool) ui.TextInputRange {
	if r == nil {
		r = e.mark
	}
	sel := e.Selection().Range
	if r != nil {
		_, sel = e.TextForRange(*r)
	}
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	if e.mark == nil {
		e.saveStep()
	}
	e.mark = nil
	a, b := e.byteRange(sel)
	style := e.style()
	e.body = e.body.Replace(a, b, text, style, soft)
	end := sel.Start + ui.UTF16Len(text)
	e.move(ui.TextCaretPosition{Index: end}, false)
	if text != "" {
		e.typing = &style
	}
	e.reflow(e.scale)
	return ui.TextInputRange{Start: sel.Start, End: end}
}

func (e *pptInline) ReplaceText(r *ui.TextInputRange, text string) {
	e.replace(r, text, false)
}

func (e *pptInline) SetMarkedText(r *ui.TextInputRange, text string, selection ui.TextInputRange) {
	mark := e.replace(r, text, false)
	if text != "" {
		e.mark = &mark
	}
	e.SetTextSelection(ui.TextInputRange{Start: mark.Start + selection.Start, End: mark.Start + selection.End})
}

func (e *pptInline) format(fn func(*ppt.TextRun)) {
	a, b := e.byteRange(e.Selection().Range)
	if a == b {
		style := e.style()
		fn(&style)
		e.typing = &style
		return
	}
	e.saveStep()
	e.body = e.body.Format(a, b, fn)
	e.reflow(e.scale)
}

func (e *pptInline) align(align ppt.TextAlign) {
	a, b := e.byteRange(e.Selection().Range)
	e.saveStep()
	e.body = e.body.AlignRange(a, b, align)
	e.reflow(e.scale)
}
