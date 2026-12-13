package shell

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/silkpane/internal/theme"
)

func (e *pptInline) paragraph(at int) slideParagraph {
	for _, p := range e.layout.paras {
		if at <= p.end {
			return p
		}
	}
	return e.layout.paras[len(e.layout.paras)-1]
}

func (p slideParagraph) local(at int) int {
	return p.prefix + max(0, min(at, p.end)-p.start)
}

func (e *pptInline) caretRect(pos ui.TextCaretPosition) ui.Rect {
	p := e.paragraph(pos.Index)
	r := ui.Rect{W: 1, H: p.height}
	if p.layout != nil {
		pos.Index = p.local(pos.Index)
		r = p.layout.CaretAt(pos)
	}
	r.X += e.box.X + p.x
	r.Y += e.box.Y + p.y
	return r
}

func (e *pptInline) at(x, y float32) ui.TextCaretPosition {
	ps := e.layout.paras
	for i, p := range ps {
		if i+1 < len(ps) && y-e.box.Y >= (p.y+p.height+ps[i+1].y)/2 {
			continue
		}
		if p.layout == nil {
			return ui.TextCaretPosition{Index: p.start}
		}
		pos := p.layout.PositionAt(ui.Point{X: x - e.box.X - p.x, Y: y - e.box.Y - p.y})
		pos.Index = min(p.end, p.start+max(0, pos.Index-p.prefix))
		return pos
	}
	return ui.TextCaretPosition{}
}

// Rotate around the whole shape even when editing a cell inside a table.
func (e *pptInline) center() (float32, float32) {
	sh := e.preview
	return (sh.X + sh.W/2) * e.scale, (sh.Y + sh.H/2) * e.scale
}

func (e *pptInline) local(x, y float32) (float32, float32) {
	cx, cy := e.center()
	x, y = rotate(x-cx, y-cy, -e.preview.Rotation)
	return x + cx, y + cy
}

func (e *pptInline) inside(x, y float32) bool {
	x, y = e.local(x, y)
	return x >= e.box.X && x <= e.box.X+e.box.W && y >= e.box.Y && y <= e.box.Y+max(e.box.H, e.layout.height)
}

func (e *pptInline) IndexForPoint(p ui.Point) (int, bool) {
	return e.at(e.local(p.X, p.Y)).Index, true
}

func (e *pptInline) BoundsForRange(r ui.TextInputRange) (ui.Rect, ui.TextInputRange, bool) {
	_, r = e.TextForRange(r)
	pos := ui.TextCaretPosition{Index: r.Start}
	if pos.Index == e.caret.Index {
		pos = e.caret
	}
	rect := e.caretRect(pos)
	cx, cy := e.center()
	x, y := rotate(rect.X-cx, rect.Y+rect.H/2-cy, e.preview.Rotation)
	rect.X, rect.Y = cx+x, cy+y-rect.H/2
	r.End = r.Start
	return rect, r, true
}

func (e *pptInline) next(at, dir int) int {
	p := e.paragraph(at)
	if dir < 0 {
		if at == p.start {
			return max(0, at-1)
		}
		return max(p.start, p.start+p.layout.PreviousBoundary(p.local(at))-p.prefix)
	}
	if at == p.end {
		return min(ui.UTF16Len(e.text), at+1)
	}
	return min(p.end, p.start+p.layout.NextBoundary(p.local(at))-p.prefix)
}

func (e *pptInline) navigation(key ui.Key, mods ui.Modifiers) {
	extend := mods&ui.Shift != 0
	s := e.Selection().Range
	pos := e.caret
	r := e.caretRect(pos)
	switch key {
	case ui.KeyLeft, ui.KeyRight:
		dir := -1
		if key == ui.KeyRight {
			dir = 1
		}
		if !extend && s.Start != s.End {
			pos = ui.TextCaretPosition{Index: s.Start}
			if dir > 0 {
				pos.Index = s.End
			}
		} else if mods&ui.Cmd != 0 {
			pos = e.at(e.box.X+float32(dir)*e.box.W*2, r.Y+r.H/2)
		} else {
			p := e.paragraph(pos.Index)
			next := pos
			if p.layout != nil {
				next.Index = p.local(pos.Index)
				next = p.layout.MoveCaret(next, dir)
				next.Index = p.start + max(0, next.Index-p.prefix)
			}
			if next == pos {
				next = ui.TextCaretPosition{Index: e.next(pos.Index, dir)}
			}
			pos = next
		}
	case ui.KeyHome:
		pos = e.at(e.box.X, r.Y+r.H/2)
	case ui.KeyEnd:
		pos = e.at(e.box.X+e.box.W, r.Y+r.H/2)
	case ui.KeyUp, ui.KeyDown:
		if mods&ui.Cmd != 0 {
			pos = ui.TextCaretPosition{}
			if key == ui.KeyDown {
				pos.Index = ui.UTF16Len(e.text)
			}
			break
		}
		p := e.paragraph(pos.Index)
		y := r.Y - 1
		if key == ui.KeyDown {
			y = r.Y + r.H + 1
			if y >= e.box.Y+p.y+p.height && p.end < ui.UTF16Len(e.text) {
				y = e.box.Y + e.paragraph(p.end+1).y + 1
			}
		} else if y <= e.box.Y+p.y && p.start > 0 {
			prev := e.paragraph(p.start - 1)
			y = e.box.Y + prev.y + prev.height - 1
		}
		pos = e.at(r.X, y)
	}
	e.move(pos, extend)
}

func (e *pptInline) showCaret(c *ui.Context) bool {
	if e.blink.IsZero() {
		e.blink = c.Now()
	}
	if e.anchor != e.caret.Index {
		return false
	}
	const interval = 530 * time.Millisecond
	elapsed := c.Now().Sub(e.blink)
	c.After(interval - elapsed%interval)
	return elapsed/interval%2 == 0
}

func (e *pptInline) paint(p *ui.Painter, stage ui.Rect, pal theme.Palette, show bool) {
	cx, cy := e.center()
	p.Transform(ui.Rotation(e.preview.Rotation), stage.X+cx, stage.Y+cy, func() {
		paintRange := func(sel ui.TextInputRange, marked bool) {
			for _, para := range e.layout.paras {
				if sel.End <= para.start || sel.Start > para.end {
					continue
				}
				x, y := stage.X+e.box.X+para.x, stage.Y+e.box.Y+para.y
				if para.layout != nil {
					for _, r := range para.layout.SelectionRects(ui.TextInputRange{Start: para.local(sel.Start), End: para.local(sel.End)}) {
						r.X += x
						r.Y += y
						if marked {
							p.Line(r.X, r.Y+r.H-1, r.X+r.W, r.Y+r.H-1, 1, pal.Accent)
						} else {
							p.Fill(r, pal.Accent.Alpha(.25), 0)
						}
					}
				}
				if sel.End > para.end && !marked {
					r := e.caretRect(ui.TextCaretPosition{Index: para.end})
					r.X += stage.X
					r.Y += stage.Y
					r.W = 4
					p.Fill(r, pal.Accent.Alpha(.25), 0)
				}
			}
		}
		if e.anchor != e.caret.Index {
			paintRange(e.Selection().Range, false)
		}
		if e.mark != nil {
			paintRange(*e.mark, true)
		}
		if show {
			r := e.caretRect(e.caret)
			r.X += stage.X
			r.Y += stage.Y
			r.W = 1.5
			p.Fill(r, pal.Accent, 0)
		}
	})
}
