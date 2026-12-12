package shell

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/my_office/internal/engine/ppt"
	"github.com/lgqfhwy/my_office/internal/theme"
)

type pptGesture struct {
	startX, startY float32 // window coordinates at pointer down
	rect           ui.Rect
	handle         int // -1 moves the shape
	moved          bool
}
type pptInline struct {
	shape          *ppt.Shape
	slide          *ppt.Slide
	row, col       int
	text, original string
}

func (d *TabDoc) finishInline(commit bool) {
	edit := d.inline
	d.inline = nil
	if edit == nil || !commit || edit.text == edit.original {
		return
	}
	d.history.Push(d.Deck)
	if edit.shape.Kind == ppt.ShapeTable {
		ppt.TableSetCellText(edit.shape.Table, edit.row, edit.col, edit.text)
	} else {
		ppt.SetShapeText(edit.shape, edit.text)
	}
	edit.slide.Dirty, d.Deck.Dirty, d.Dirty = true, true, true
}

var handles = [8][2]int{{-1, -1}, {0, -1}, {1, -1}, {1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}}

func handlePoint(r ui.Rect, i int) (float32, float32) {
	v := handles[i]
	return r.X + r.W*float32(v[0]+1)/2, r.Y + r.H*float32(v[1]+1)/2
}

func rotate(x, y, degrees float32) (float32, float32) {
	s, c := math.Sincos(float64(degrees) * math.Pi / 180)
	return float32(c)*x - float32(s)*y, float32(s)*x + float32(c)*y
}

func shapeRect(sh *ppt.Shape) ui.Rect { return ui.Rect{X: sh.X, Y: sh.Y, W: sh.W, H: sh.H} }
func canvasRect(r ui.Rect, stage ui.Rect, scale float32) ui.Rect {
	return ui.Rect{X: stage.X + r.X*scale, Y: stage.Y + r.Y*scale, W: r.W * scale, H: r.H * scale}
}

func localPoint(sh *ppt.Shape, x, y float32) (float32, float32) {
	cx, cy := sh.X+sh.W/2, sh.Y+sh.H/2
	x, y = rotate(x-cx, y-cy, -sh.Rotation)
	return cx + x, cy + y
}

func hitHandle(sh *ppt.Shape, x, y, scale float32) int {
	if sh == nil {
		return -1
	}
	x, y = localPoint(sh, x, y)
	r := shapeRect(sh)
	best := -1
	dist := float32(64) / (scale * scale)
	for i := range handles {
		hx, hy := handlePoint(r, i)
		dx, dy := x-hx, y-hy
		if d := dx*dx + dy*dy; d < dist {
			best, dist = i, d
		}
	}
	return best
}

func hitShape(s *ppt.Slide, x, y, scale float32) *ppt.Shape {
	for i := len(s.Shapes) - 1; i >= 0; i-- {
		sh := s.Shapes[i]
		px, py := localPoint(sh, x, y)
		padding := float32(0)
		if sh.Kind == ppt.ShapeLine {
			padding = 4 / scale
		}
		if px >= sh.X-padding && px <= sh.X+sh.W+padding && py >= sh.Y-padding && py <= sh.Y+sh.H+padding {
			return sh
		}
	}
	return nil
}

func resize(sh *ppt.Shape, start ui.Rect, index int, dx, dy float32, shift bool) {
	h := handles[index]
	dx, dy = rotate(dx, dy, -sh.Rotation)
	minW, minH := float32(24), float32(16)
	if sh.Kind == ppt.ShapeLine {
		if start.W >= start.H {
			minW, minH = 12, 0
		} else {
			minW, minH = 0, 12
		}
	}
	w, height := start.W, start.H
	if h[0] != 0 {
		w = max(minW, start.W+float32(h[0])*dx)
	}
	if h[1] != 0 {
		height = max(minH, start.H+float32(h[1])*dy)
	}
	if h[0]*h[1] != 0 && (shift || sh.Kind == ppt.ShapeImage) && start.W > 0 && start.H > 0 {
		f := w / start.W
		if math.Abs(float64(dy/start.H)) > math.Abs(float64(dx/start.W)) {
			f = height / start.H
		}
		f = max(f, minW/start.W, minH/start.H)
		w, height = start.W*f, start.H*f
	}
	// Keep the opposite handle fixed in slide space, including on rotated shapes.
	cx, cy := rotate(float32(h[0])*(w-start.W)/2, float32(h[1])*(height-start.H)/2, sh.Rotation)
	sh.X, sh.Y = start.X+(start.W-w)/2+cx, start.Y+(start.H-height)/2+cy
	sh.W, sh.H = w, height
}

func drawSelection(p *ui.Painter, stage ui.Rect, sh *ppt.Shape, scale float32, pal theme.Palette) {
	r := canvasRect(shapeRect(sh), stage, scale)
	p.Transform(ui.Rotation(sh.Rotation), r.X+r.W/2, r.Y+r.H/2, func() {
		p.Stroke(r, pal.Accent, 1, 1)
		for i := range handles {
			x, y := handlePoint(r, i)
			h := ui.Rect{X: x - 3, Y: y - 3, W: 6, H: 6}
			p.Fill(h, pal.PaperBg, 0)
			p.Stroke(h, pal.Accent, 0, 1)
		}
	})
}

func cellBounds(t *ppt.Table, row, col int, x, y []float32) ui.Rect {
	cell := t.Cell(row, col)
	if cell == nil || col+1 >= len(x) || row+1 >= len(y) {
		return ui.Rect{}
	}
	return ui.Rect{X: x[col], Y: y[row], W: x[min(len(x)-1, col+max(1, cell.GridSpan))] - x[col], H: y[min(len(y)-1, row+max(1, cell.RowSpan))] - y[row]}
}

func selectedBox(d *TabDoc, sh *ppt.Shape) ui.Rect {
	r := shapeRect(sh)
	if sh.Kind == ppt.ShapeTable {
		x, y := tableGrid(r, sh.Table, 1)
		return cellBounds(sh.Table, d.SelTableRow, d.SelTableCol, x, y)
	}
	return r
}

func selectCell(d *TabDoc, sh *ppt.Shape, px, py float32) {
	px, py = localPoint(sh, px, py)
	x, y := tableGrid(shapeRect(sh), sh.Table, 1)
	for r, row := range sh.Table.Rows {
		for c, cell := range row.Cells {
			if cell.HMerge || cell.VMerge {
				continue
			}
			b := cellBounds(sh.Table, r, c, x, y)
			if px >= b.X && px <= b.X+b.W && py >= b.Y && py <= b.Y+b.H {
				d.SelTableRow, d.SelTableCol = r, c
				return
			}
		}
	}
}

func (a *App) pptCanvas(c *ui.Context, d *TabDoc, s *ppt.Slide, pal theme.Palette, scale, w, h float32) {
	stage := ui.Box(c.Key("ppt-stage")).Width(w).Height(h).Focusable().Label("Slide canvas").Draw(func(p *ui.Painter, r ui.Rect) {
		p.Shadow(r, 4, 0, 8, 24, 0, ui.RGBA(0, 0, 0, .12))
		drawSlideStage(p, r, s, d.SlideImages, scale, d.SelShapeID, d.ActiveGuides, pal, false)
		if sh := s.FindShape(d.SelShapeID); sh != nil && sh.Kind == ppt.ShapeTable {
			rect := canvasRect(shapeRect(sh), r, scale)
			p.Transform(ui.Rotation(sh.Rotation), rect.X+rect.W/2, rect.Y+rect.H/2, func() { p.Stroke(canvasRect(selectedBox(d, sh), r, scale), pal.Accent, 0, 2) })
		}
	})
	sh := s.FindShape(d.SelShapeID)
	px, py, over := stage.PointerPosition()
	x, y := px/scale, py/scale
	bounds := stage.Bounds()
	wx, wy := px+bounds.X, py+bounds.Y
	handle := hitHandle(sh, x, y, scale)
	if g := d.gesture; g != nil {
		handle = g.handle
	}
	if handle >= 0 && sh != nil {
		direction := (handle + int(math.Round(float64(sh.Rotation)/45))%8 + 8) % 4
		stage.Cursor([4]ui.Cursor{ui.CursorResizeNWSE, ui.CursorResizeNS, ui.CursorResizeNESW, ui.CursorResizeEW}[direction])
	}
	pressed := stage.Pressed()
	if pressed && d.gesture == nil && over {
		d.finishInline(true)
		d.picker = ""
		if handle < 0 {
			sh = hitShape(s, x, y, scale)
		}
		d.SelShapeID = 0
		if sh != nil {
			d.SelShapeID = sh.ID
			if sh.Kind == ppt.ShapeTable && handle < 0 {
				selectCell(d, sh, x, y)
			}
			d.gesture = &pptGesture{startX: wx, startY: wy, rect: shapeRect(sh), handle: handle}
		}
	}
	if g := d.gesture; g != nil {
		if pressed && sh != nil {
			dx, dy := (wx-g.startX)/scale, (wy-g.startY)/scale
			if d.inline == nil && (g.moved || dx != 0 || dy != 0) {
				if !g.moved {
					d.history.Push(d.Deck)
					g.moved = true
				}
				if g.handle < 0 {
					sh.X, sh.Y = g.rect.X+dx, g.rect.Y+dy
					sx, sy, guides := d.Deck.SnapPosition(s, sh, 5/scale)
					sh.X += sx
					sh.Y += sy
					d.ActiveGuides = guides
				} else {
					resize(sh, g.rect, g.handle, dx, dy, c.Modifiers()&ui.Shift != 0)
				}
				d.Dirty, s.Dirty, d.Deck.Dirty = true, true, true
			}
		} else {
			d.gesture = nil
			d.ActiveGuides = nil
		}
	}
	if stage.DoubleClicked() && sh != nil && sh.Kind != ppt.ShapeImage && handle < 0 {
		val := sh.EditableText()
		if sh.Kind == ppt.ShapeTable {
			cell := sh.Table.Cell(d.SelTableRow, d.SelTableCol)
			if cell == nil {
				return
			}
			val = cell.Text()
		}
		d.inline = &pptInline{shape: sh, slide: s, row: d.SelTableRow, col: d.SelTableCol, text: val, original: val}
	}
	if e := d.inline; e != nil && e.slide == s {
		r := selectedBox(d, e.shape)
		cx, cy := e.shape.X+e.shape.W/2, e.shape.Y+e.shape.H/2
		x, y := rotate(r.X+r.W/2-cx, r.Y+r.H/2-cy, e.shape.Rotation)
		r.X, r.Y = cx+x-r.W/2, cy+y-r.H/2
		stage.Children(func() {
			input := ui.TextInput(c.Key("ppt-inline"), &e.text).Absolute().Top(r.Y * scale).Left(r.X * scale).Width(max(36, r.W*scale)).Label("Inline slide text").AutoFocus()
			switch {
			case input.Shortcut(0, ui.KeyEscape):
				d.finishInline(false)
				stage.Focus()
			case input.Submitted():
				d.finishInline(true)
				stage.Focus()
			case input.FocusLeft():
				d.finishInline(true)
			}
		})
	}
}
