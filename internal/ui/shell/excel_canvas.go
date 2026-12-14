package shell

import (
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/silkpane/internal/engine/excel"
	"github.com/lgqfhwy/silkpane/internal/theme"
)

const (
	gridRowHeaderW float32 = 52
	gridColHeaderH float32 = 28
)

type gridGesture struct {
	kind         string
	col          int
	start, width float32
	source       excel.MergeRange
	moved        bool
}

type cellLabel struct {
	numeric      bool
	number       float64
	format       excel.NumberFormat
	text         string
	bold, italic bool
	size         float32
}

type cellGlyphs struct {
	glyphs                 []ui.Glyph
	width, ascent, descent float32
}

func (d *TabDoc) drawLabel(p *ui.Painter, box ui.Rect, key cellLabel, align excel.CellAlign, color ui.Color) {
	if d.xl.glyphs == nil {
		d.xl.glyphs = make(map[cellLabel]cellGlyphs)
	}
	layout, ok := d.xl.glyphs[key]
	if !ok {
		if len(d.xl.glyphs) >= 2048 {
			clear(d.xl.glyphs)
		}
		font := ui.Font{Size: key.size, Italic: key.italic}
		if key.bold {
			font.Weight = 700
		}
		metrics := font.Metrics()
		display := key.text
		if key.numeric {
			display = excel.FormatDisplay(excel.CellValue{Kind: excel.KindNumber, Num: key.number}, excel.CellStyle{NumFmt: key.format})
		}
		layout = cellGlyphs{glyphs: ui.Shape(display, font), ascent: metrics.Ascent, descent: metrics.Descent}
		for _, g := range layout.glyphs {
			layout.width = max(layout.width, g.X+g.Advance)
		}
		d.xl.glyphs[key] = layout
	}
	w, h := layout.width, layout.ascent+layout.descent
	x := box.X + 6
	switch align {
	case excel.AlignRight:
		x = max(x, box.X+box.W-w-6)
	case excel.AlignCenter:
		x = max(x, box.X+(box.W-w)/2)
	}
	y := box.Y + (box.H-h)/2 + layout.ascent
	if w+12 > box.W || h > box.H {
		p.Clip(box, 0, func() { p.Glyphs(layout.glyphs, x, y, color) })
		return
	}
	p.Glyphs(layout.glyphs, x, y, color)
}

type gridAxis struct {
	pos            []float32
	header, scroll float32
	freeze         int
}

func (a gridAxis) n() int { return len(a.pos) - 1 }

func (a gridAxis) index(x float32) int {
	return min(a.n()-1, sort.Search(a.n(), func(i int) bool { return a.pos[i+1] > x }))
}

func (a gridAxis) hit(view float32) int {
	x := view - a.header
	if x >= a.pos[a.freeze] {
		x += a.scroll
	}
	return a.index(x)
}

func (a gridAxis) start(i int) float32 {
	x := a.header + a.pos[i]
	if i >= a.freeze {
		x -= a.scroll
	}
	return x
}

func (a gridAxis) reveal(i int, view float32) float32 {
	if i < a.freeze {
		return a.scroll
	}
	lo := a.header + a.pos[a.freeze]
	x := a.start(i)
	end := x + a.pos[i+1] - a.pos[i]
	if x < lo {
		return max(0, a.scroll+x-lo)
	}
	if end > view {
		return max(0, min(a.pos[i]-a.pos[a.freeze], a.scroll+end-view))
	}
	return a.scroll
}

func layoutAxis(old []float32, n int, size func(int) float32) []float32 {
	if len(old) > n {
		return old
	}
	if len(old) == 0 {
		old = make([]float32, 1, n+1)
	}
	for i := len(old) - 1; i < n; i++ {
		old = append(old, old[i]+size(i))
	}
	return old
}

type axisBand struct {
	from, to       int
	origin, lo, hi float32
}

func (a gridAxis) bands(origin, length float32) [2]axisBand {
	split := min(length, a.header+a.pos[a.freeze])
	start := origin + a.header
	return [2]axisBand{{0, min(a.freeze, a.index(length)+1), start, start, origin + split}, {max(a.freeze, a.index(a.scroll+split-a.header)), min(a.n(), a.index(a.scroll+length-a.header)+1), start - a.scroll, origin + split, origin + length}}
}

func (d *TabDoc) visualRange() excel.MergeRange {
	b := d.selection()
	if b.R1 == b.R2 && b.C1 == b.C2 {
		if m, ok := d.Workbook.FindMerge(d.SheetIdx, b.R1, b.C1); ok {
			return m
		}
	}
	return b
}

func (d *TabDoc) excelGrid(c *ui.Context, pal theme.Palette, keys bool) {
	s := d.Workbook.Sheets[d.SheetIdx]
	state := &d.xl
	if state.layoutSheet != s || state.geometry != s.GeometryVersion() {
		state.geometry = s.GeometryVersion()
		state.cols, state.rows = nil, nil
		state.layoutSheet = s
	}
	nr := min(excel.MaxRows, max(200, s.UsedRows()+80, max(d.SelRow, d.SelAnchorRow)+2, s.FreezeRow+2))
	nc := min(excel.MaxCols, max(26, s.UsedCols()+10, max(d.SelCol, d.SelAnchorCol)+2, s.FreezeCol+2))
	scroll := ui.ScrollBoth(c.Key("xl-scroll")).TrackScroll(&d.GridScroll).Grow(1).Height(0).FillWidth()
	view := scroll.Bounds()
	// Grow an empty sheet ahead of the viewport without materializing any cells.
	if len(state.cols) > 0 && d.GridScroll.X > 0 && d.GridScroll.X+view.W+108 > state.cols[len(state.cols)-1] {
		nc = min(excel.MaxCols, max(nc, len(state.cols)+16))
	}
	if len(state.rows) > 0 && d.GridScroll.Y > 0 && d.GridScroll.Y+view.H+28 > state.rows[len(state.rows)-1] {
		nr = min(excel.MaxRows, max(nr, len(state.rows)+128))
	}
	state.cols = layoutAxis(state.cols, nc, s.ColWidth)
	state.rows = layoutAxis(state.rows, nr, s.RowHeight)
	x := gridAxis{state.cols, gridRowHeaderW, d.GridScroll.X, min(s.FreezeCol, len(state.cols)-1)}
	y := gridAxis{state.rows, gridColHeaderH, d.GridScroll.Y, min(s.FreezeRow, len(state.rows)-1)}
	if state.reveal && view.W > 0 {
		d.GridScroll.X, d.GridScroll.Y = x.reveal(d.SelCol, view.W), y.reveal(d.SelRow, view.H)
		x.scroll, y.scroll = d.GridScroll.X, d.GridScroll.Y
		state.reveal = false
	}
	scroll.Children(func() {
		canvas := ui.Box(c.Key("xl-canvas")).Focusable().Label("Spreadsheet grid").Width(x.header + x.pos[x.n()]).Height(y.header + y.pos[y.n()]).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
			// The scroll viewport clips the translated canvas. Its origin anchors frozen panes.
			if s != d.Workbook.Sheets[d.SheetIdx] {
				return
			}
			vis := p.Visible()
			d.paintGrid(p, vis, x, y, pal)
		})
		if state.focusGrid {
			canvas.Focus(ui.FocusOptions{PreventScroll: true})
			state.focusGrid = false
		}
		px, py, over := canvas.PointerPosition()
		vx, vy := px-x.scroll, py-y.scroll
		col, row := x.hit(vx), y.hit(vy)
		if vy < y.header && vx >= x.header || vx < x.header && vy >= y.header {
			canvas.ContextMenu(func(m *ui.Menu) {
				action := func(label, key string) {
					if m.Item(label).Chosen() {
						d.finishCell(true)
						d.selectCell(row, col, false)
						d.excelAction(c, key)
					}
				}
				if vy < y.header {
					action("Insert column", "+Col")
					action("Delete column", "−Col")
				} else {
					action("Insert row", "+Row")
					action("Delete row", "−Row")
				}
			})
		}
		selection := d.visualRange()
		edge := func(a gridAxis, i int) float32 { return a.start(i) + a.pos[i+1] - a.pos[i] }
		onHandle := absGrid(vx-edge(x, selection.C2)) <= 5 && absGrid(vy-edge(y, selection.R2)) <= 5 && vx >= x.header && vy >= y.header
		divider := -1
		if vy >= 0 && vy < y.header && vx >= x.header {
			if absGrid(vx-edge(x, col)) <= 4 {
				divider = col
			} else if col > 0 && absGrid(vx-x.start(col)) <= 4 {
				divider = col - 1
			}
		}
		if divider >= 0 || state.gesture != nil && state.gesture.kind == "resize" {
			canvas.Cursor(ui.CursorResizeEW)
		}
		_, _, pressed := canvas.Dragged()
		if pressed && state.gesture == nil && over {
			d.finishCell(true)
			d.picker = ""
			g := &gridGesture{}
			switch {
			case divider >= 0:
				g.kind, g.col, g.start, g.width = "resize", divider, px, s.ColWidth(divider)
			case onHandle:
				g.kind, g.source = "fill", selection
			case vx >= x.header && vy >= y.header:
				g.kind = "select"
				d.selectCell(row, col, c.Modifiers()&ui.Shift != 0)
			default:
				g.kind = "header"
			}
			state.gesture = g
		}
		if g := state.gesture; g != nil {
			if pressed {
				switch g.kind {
				case "resize":
					if px != g.start || g.moved {
						if !g.moved {
							state.history.Push(d.Workbook)
							g.moved = true
						}
						s.SetColWidth(g.col, g.width+px-g.start)
						d.xlChanged()
					}
				case "select":
					if m, ok := d.Workbook.FindMerge(d.SheetIdx, row, col); ok {
						row, col = m.R1, m.C1
					}
					d.selectCell(row, col, true)
				case "fill":
					if row != g.source.R2 || col != g.source.C2 {
						g.moved = true
						d.SelAnchorRow, d.SelAnchorCol = g.source.R1, g.source.C1
						d.selectCell(row, col, true)
					}
				}
			} else {
				if g.kind == "fill" && g.moved {
					b := g.source
					dest := excel.MergeRange{R1: min(b.R1, d.SelRow), C1: min(b.C1, d.SelCol), R2: max(b.R2, d.SelRow), C2: max(b.C2, d.SelCol)}
					d.xlEdit(func() { d.Workbook.FillRange(d.SheetIdx, b.R1, b.C1, b.R2, b.C2, dest.R1, dest.C1, dest.R2, dest.C2) })
					d.SelAnchorRow, d.SelAnchorCol = dest.R1, dest.C1
					d.selectCell(dest.R2, dest.C2, true)
				}
				state.gesture = nil
			}
		}
		if keys && !d.EditingCell && !state.rename && !(state.find && state.findFocused) && canvas.Shortcut(0, ui.KeyEnter) {
			d.CellInput = d.Workbook.GetInputText(d.SheetIdx, d.SelRow, d.SelCol)
			d.EditingCell, state.inline = true, true
		}
		if canvas.DoubleClicked() && vx >= x.header && vy >= y.header && !onHandle {
			d.selectCell(row, col, false)
			d.CellInput = d.Workbook.GetInputText(d.SheetIdx, d.SelRow, d.SelCol)
			d.EditingCell, state.inline = true, true
		}
		if d.EditingCell && state.inline {
			canvas.Children(func() {
				r, col := d.SelRow, d.SelCol
				ed := ui.TextInput(c.Key("cell-inline"), &d.CellInput).Label("Edit cell").Absolute().Left(x.start(col) + x.scroll).Top(y.start(r) + y.scroll).Width(max(140, x.pos[col+1]-x.pos[col])).Height(y.pos[r+1] - y.pos[r]).AutoFocus()
				d.cellEditor(ed)
			})
		}
	})
}

func absGrid(x float32) float32 { return float32(math.Abs(float64(x))) }

func sheetRGB(rgb [3]uint8) ui.Color { return ui.RGB(rgb[0], rgb[1], rgb[2]) }

func (d *TabDoc) paintGrid(p *ui.Painter, vis ui.Rect, x, y gridAxis, pal theme.Palette) {
	wb, si := d.Workbook, d.SheetIdx
	s := wb.Sheets[si]
	sel := d.visualRange()
	p.Fill(vis, pal.PaperBg, 0)
	xb, yb := x.bands(vis.X, vis.W), y.bands(vis.Y, vis.H)
	for _, rows := range yb {
		for _, cols := range xb {
			clip := ui.Rect{X: cols.lo, Y: rows.lo, W: cols.hi - cols.lo, H: rows.hi - rows.lo}
			if clip.W <= 0 || clip.H <= 0 {
				continue
			}
			box := func(r1, c1, r2, c2 int) ui.Rect {
				return ui.Rect{X: cols.origin + x.pos[c1], Y: rows.origin + y.pos[r1], W: x.pos[c2+1] - x.pos[c1], H: y.pos[r2+1] - y.pos[r1]}
			}
			drawCell := func(r, c int, b ui.Rect) {
				st := wb.GetCellStyle(si, r, c)
				if st.HasFillRGB {
					p.Fill(b, sheetRGB(st.FillRGB), 0)
				}
				v := wb.GetValue(si, r, c)
				if v.Kind == excel.KindEmpty {
					return
				}
				color := pal.Text
				if v.Kind == excel.KindError {
					color = pal.Danger
				}
				if st.HasTextRGB {
					color = sheetRGB(st.TextRGB)
				}
				align := st.Align
				if align == excel.AlignAuto && v.Kind == excel.KindNumber {
					align = excel.AlignRight
				}
				label := cellLabel{bold: st.Bold, italic: st.Italic, size: 13}
				if v.Kind == excel.KindNumber {
					label.numeric, label.number, label.format = true, v.Num, st.NumFmt
				} else {
					label.text, _, _ = strings.Cut(v.Display(), "\n")
				}
				d.drawLabel(p, b, label, align, color)
			}
			// Filter once per pane, including merges whose anchor is offscreen.
			var visible []excel.MergeRange
			for _, m := range s.Merges {
				if m.R2 >= rows.from && m.R1 < rows.to && m.C2 >= cols.from && m.C1 < cols.to {
					visible = append(visible, m)
				}
			}
			p.Clip(clip, 0, func() {
				for r := rows.from; r < min(rows.to, s.UsedRows()); r++ {
				cells:
					for c := cols.from; c < min(cols.to, s.UsedCols()); c++ {
						for _, m := range visible {
							if r >= m.R1 && r <= m.R2 && c >= m.C1 && c <= m.C2 {
								c = m.C2
								continue cells
							}
						}
						drawCell(r, c, box(r, c, r, c))
					}
				}
				for r := rows.from; r < rows.to; r++ {
					v := rows.origin + y.pos[r+1]
					p.Line(cols.lo, v, cols.hi, v, 1, pal.GridLine)
				}
				for c := cols.from; c < cols.to; c++ {
					v := cols.origin + x.pos[c+1]
					p.Line(v, rows.lo, v, rows.hi, 1, pal.GridLine)
				}
				for _, m := range visible {
					b := box(m.R1, m.C1, m.R2, m.C2)
					p.Fill(b, pal.PaperBg, 0)
					drawCell(m.R1, m.C1, b)
					p.Stroke(b, pal.GridLine, 0, 1)
				}
				if sel.R1 < rows.to && sel.R2 >= rows.from && sel.C1 < cols.to && sel.C2 >= cols.from {
					b := box(sel.R1, sel.C1, sel.R2, sel.C2)
					p.Stroke(b, pal.Accent, 0, 2)
					p.Fill(ui.Rect{X: b.X + b.W - 4, Y: b.Y + b.H - 4, W: 7, H: 7}, pal.Accent, 0)
				}
			})
		}
	}
	for _, cols := range xb {
		b := ui.Rect{X: cols.lo, Y: vis.Y, W: cols.hi - cols.lo, H: y.header}
		if b.W <= 0 {
			continue
		}
		p.Clip(b, 0, func() {
			p.Fill(b, pal.HeaderBg, 0)
			for c := cols.from; c < cols.to; c++ {
				cell := ui.Rect{X: cols.origin + x.pos[c], Y: vis.Y, W: x.pos[c+1] - x.pos[c], H: y.header}
				if c >= sel.C1 && c <= sel.C2 {
					p.Fill(cell, pal.AccentSoft, 0)
				}
				p.Line(cell.X+cell.W, cell.Y, cell.X+cell.W, cell.Y+cell.H, 1, pal.Border)
				d.drawLabel(p, cell, cellLabel{text: excel.ColName(c), size: 12}, excel.AlignCenter, pal.TextMuted)
			}
		})
	}
	for _, rows := range yb {
		b := ui.Rect{X: vis.X, Y: rows.lo, W: x.header, H: rows.hi - rows.lo}
		if b.H <= 0 {
			continue
		}
		p.Clip(b, 0, func() {
			p.Fill(b, pal.HeaderBg, 0)
			for r := rows.from; r < rows.to; r++ {
				cell := ui.Rect{X: vis.X, Y: rows.origin + y.pos[r], W: x.header, H: y.pos[r+1] - y.pos[r]}
				if r >= sel.R1 && r <= sel.R2 {
					p.Fill(cell, pal.AccentSoft, 0)
				}
				p.Line(cell.X, cell.Y+cell.H, cell.X+cell.W, cell.Y+cell.H, 1, pal.Border)
				d.drawLabel(p, cell, cellLabel{text: strconv.Itoa(r + 1), size: 12}, excel.AlignCenter, pal.TextMuted)
			}
		})
	}
	p.Fill(ui.Rect{X: vis.X, Y: vis.Y, W: x.header, H: y.header}, pal.HeaderBg, 0)
}
