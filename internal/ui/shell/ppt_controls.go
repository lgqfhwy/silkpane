package shell

import (
	"fmt"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/silkpane/internal/engine/ppt"
	"github.com/lgqfhwy/silkpane/internal/theme"
)

func (d *TabDoc) selectSlide(i int) {
	d.finishInline(true)
	d.SlideIdx = min(max(0, i), len(d.Deck.Slides)-1)
	d.SelShapeID, d.SelTableRow, d.SelTableCol = 0, 0, 0
	d.gesture, d.ActiveGuides, d.picker = nil, nil, ""
}

func (d *TabDoc) edit(fn func()) {
	d.headings = nil
	d.finishInline(true)
	d.history.Push(d.Deck)

	d.Deck.Dirty, d.Dirty = true, true
	fn()
}

func (d *TabDoc) travel(redo bool) {
	if d.inline != nil {
		d.inline.travel(redo)
		return
	}
	action := d.history.Undo
	if redo {
		action = d.history.Redo
	}
	if action(d.Deck) {
		d.headings = nil
		i, id := d.SlideIdx, d.SelShapeID
		d.selectSlide(i)
		if d.Deck.Slides[d.SlideIdx].FindShape(id) != nil {
			d.SelShapeID = id
		}
		d.Dirty = true
	}
}

func (d *TabDoc) duplicate() {
	d.edit(func() { d.SelShapeID = d.Deck.DuplicateShape(d.SlideIdx, d.SelShapeID).ID })
}

func (d *TabDoc) removeShape() {
	d.edit(func() { d.Deck.DeleteShape(d.SlideIdx, d.SelShapeID); d.SelShapeID = 0; d.picker = "" })
}

func (a *App) pptKeys(c *ui.Context, d *TabDoc) {
	sh := d.Deck.Slides[d.SlideIdx].FindShape(d.SelShapeID)
	if d.Presenting || sh == nil {
		switch {
		case c.Shortcut(0, ui.KeyPageDown), c.Shortcut(0, ui.KeyRight):
			d.selectSlide(d.SlideIdx + 1)
			return
		case c.Shortcut(0, ui.KeyPageUp), c.Shortcut(0, ui.KeyLeft):
			d.selectSlide(d.SlideIdx - 1)
			return
		case d.Presenting && c.Shortcut(0, ui.KeyEscape):
			d.Presenting = false
			return
		}
		if d.Presenting {
			return
		}
	}
	switch {
	case c.Shortcut(ui.Cmd|ui.Shift, ui.KeyZ):
		d.travel(true)
	case c.Shortcut(ui.Cmd, ui.KeyZ):
		d.travel(false)
	case a.pptClipboard != nil && c.Shortcut(ui.Cmd, ui.KeyV):
		d.edit(func() { d.SelShapeID = d.Deck.PasteShape(d.SlideIdx, a.pptClipboard).ID })
	case sh == nil:
		return
	case c.Shortcut(ui.Cmd, ui.KeyC):
		a.pptClipboard = sh.Clone()
	case c.Shortcut(ui.Cmd, ui.KeyD):
		d.duplicate()
	case c.Shortcut(0, ui.KeyDelete), c.Shortcut(0, ui.KeyBackspace):
		d.removeShape()
	default:
		for i, key := range []ui.Key{ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown} {
			step := float32(1)
			if c.Shortcut(ui.Shift, key) {
				step = 10
			} else if !c.Shortcut(0, key) {
				continue
			}
			if i%2 == 0 {
				step = -step
			}
			d.edit(func() {
				d.Deck.Slides[d.SlideIdx].Dirty = true
				if i < 2 {
					sh.X += step
				} else {
					sh.Y += step
				}
			})
			return
		}
	}
}

func stripButton(c *ui.Context, label string) ui.Element {
	p := theme.Default()
	b := chromeButton(c.Key(label), p, label).PaddingX(6).Radius(5)
	b.Children(func() {
		t := ui.Text(c, label).SingleLine().FontSize(12).TextColor(p.Text)
		switch label {
		case "B":
			t.Bold()
		case "I":
			t.Italic()
		case "U":
			t.Underline()
		}
	})
	return b
}

func strip(c *ui.Context, pal theme.Palette, background ui.Color, fn func()) {
	ui.Row(c).FillWidth().Wrap().Shrink(0).Padding(5, 10).Gap(4).AlignItems(ui.Center).Background(background).BorderWidth(0, 0, 1, 0).BorderColor(pal.Border).Children(fn)
}

func picker(c *ui.Context, d *TabDoc, label string, items []string, choose func(int), colors [][3]uint8) {
	button := stripButton(c, label)
	if d.Kind == KindWord || d.inline != nil {
		button.KeepFocus()
	}
	if button.Clicked() {
		if d.picker == label {
			d.picker = ""
		} else {
			d.picker = label
		}
	}
	open := d.picker == label
	if !open {
		return
	}
	ui.Popover(c, button, &open, func() {
		ui.Column(c).Padding(3).Gap(1).Children(func() {
			for i, item := range items {
				b := stripButton(c, item).FillWidth()
				if d.Kind == KindWord || d.inline != nil {
					b.KeepFocus()
				}
				if i < len(colors) {
					v := colors[i]
					b.BorderWidth(0, 0, 0, 5).BorderColor(ui.RGB(v[0], v[1], v[2]))
				}
				if b.Clicked() {
					open = false
					choose(i)
					if d.Kind == KindWord {
						d.focusEditor = true
					} else if d.inline != nil {
						d.inline.focus = true
					}
				}
			}
		})
	})
	if !open {
		d.picker = ""
	}
}

var swatchNames = []string{"White", "Mist", "Slate", "Ink", "Blue", "Sage", "Rose"}
var swatches = [][3]uint8{{255, 255, 255}, {241, 245, 249}, {71, 85, 105}, {25, 32, 44}, {59, 106, 204}, {107, 153, 130}, {207, 127, 139}}

func (d *TabDoc) addSlide() {
	d.edit(func() {
		d.Deck.AddSlide(fmt.Sprintf("Slide %d", len(d.Deck.Slides)+1), "")
		d.selectSlide(len(d.Deck.Slides) - 1)
	})
}
func (a *App) pptToolbar(c *ui.Context, d *TabDoc, pal theme.Palette) {
	strip(c, pal, pal.HeaderBg, func() {
		if a.compact && stripButton(c, "New slide").Clicked() {
			d.addSlide()
		}
		if stripButton(c, "+ Text").Clicked() {
			var sh *ppt.Shape
			d.edit(func() {
				sh = d.Deck.AddShape(d.SlideIdx, ppt.ShapeText)
				d.SelShapeID = sh.ID
			})
			e := d.beginInline(sh, 1)
			e.SetTextSelection(ui.TextInputRange{End: ui.UTF16Len(e.text)})
		}
		picker(c, d, "+ Shape ▾", []string{"Card", "Rect", "Circle", "Line", "Right Arrow", "Down Arrow", "Triangle", "Diamond"}, func(i int) {
			presets := [...]string{"roundRect", "rect", "ellipse", "line", "rightArrow", "downArrow", "triangle", "diamond"}
			d.edit(func() { d.SelShapeID = d.Deck.AddPresetShape(d.SlideIdx, presets[i]).ID })
		}, nil)
		if stripButton(c, "+ Image").Clicked() {
			a.pickPPTImage(d)
		}
		if stripButton(c, "+ Table").Clicked() {
			d.edit(func() { d.SelShapeID = d.Deck.InsertTable(d.SlideIdx, 3, 3).ID; d.SelTableRow, d.SelTableCol = 0, 0 })
		}
		picker(c, d, "Bg ▾", swatchNames, func(i int) { d.edit(func() { d.Deck.SetSlideBg(d.SlideIdx, swatches[i]) }) }, swatches)
		if stripButton(c, "↶").Label("Undo").KeepFocus().Clicked() {
			d.travel(false)
		}
		if stripButton(c, "↷").Label("Redo").KeepFocus().Clicked() {
			d.travel(true)
		}

	})
}

func (d *TabDoc) insertImage(name string, data []byte) error {
	d.finishInline(true)
	// Keep failed imports out of undo history.
	before := d.Deck.Snapshot()
	sh, err := d.Deck.InsertImage(d.SlideIdx, name, data)
	if err != nil {
		return err
	}
	d.history.Record(before)
	d.Dirty = true
	d.SelShapeID = sh.ID
	return nil
}

func (a *App) pickPPTImage(d *TabDoc) {
	win := a.Win
	if win == nil {
		return
	}
	slide := d.Deck.Slides[d.SlideIdx]
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: win, Title: "Insert Image", Filters: []mygo.FileFilter{{Name: "Images", Extensions: []string{"png", "jpg", "jpeg"}}}})
		if err != nil || len(paths) == 0 {
			return
		}
		data, err := os.ReadFile(paths[0])
		win.Update(func() {
			if a.activeDoc() != d || d.Deck.Slides[d.SlideIdx] != slide {
				return
			}
			if err == nil {
				err = d.insertImage(paths[0], data)
			}
			if err != nil {
				a.fail(err.Error())
			}
		})
	}()
}

func (a *App) pptInspector(c *ui.Context, d *TabDoc, sh *ppt.Shape, pal theme.Palette) {
	ui.Row(c).FillWidth().Wrap().Padding(6).Gap(4).AlignItems(ui.Center).Children(func() {
		if d.inline != nil {
			pptTextControls(c, d, sh)
			return
		}
		switch sh.Kind {
		case ppt.ShapeTable:
			t := sh.Table
			r, col := d.SelTableRow, d.SelTableCol
			if cell := t.Cell(r, col); cell != nil {
				ui.Textf(c, "Cell [%d,%d]", r+1, col+1).SingleLine().FontSize(12)
				val := cell.Text()
				if ui.TextArea(c.Key("ppt-cell-text"), &val).Label("Cell text").Width(150).Height(50).Changed() {
					d.edit(func() { ppt.TableSetCellText(t, r, col, val) })
				}
			}
			if stripButton(c, "+Row").Clicked() {
				d.edit(func() { ppt.TableAddRow(t); d.SelTableRow = len(t.Rows) - 1 })
			}
			if stripButton(c, "-Row").Clicked() && len(t.Rows) > 1 {
				d.edit(func() { ppt.TableDeleteRow(t, r); d.SelTableRow = min(r, len(t.Rows)-1) })
			}
			if stripButton(c, "+Col").Clicked() {
				d.edit(func() { ppt.TableAddCol(t); d.SelTableCol = len(t.ColWidths) - 1 })
			}
			if stripButton(c, "-Col").Clicked() && len(t.ColWidths) > 1 {
				d.edit(func() { ppt.TableDeleteCol(t, col); d.SelTableCol = min(col, len(t.ColWidths)-1) })
			}
		case ppt.ShapeImage:
			ui.Textf(c, "%.0f × %.0f pt", sh.W, sh.H).SingleLine().FontSize(12)
		default:
			pptTextControls(c, d, sh)
			for _, label := range []string{"Fill ▾", "Border ▾"} {
				picker(c, d, label, append(swatchNames, "None"), func(i int) {
					d.edit(func() {
						d.Deck.Slides[d.SlideIdx].Dirty = true
						has := i < len(swatches)
						if label == "Fill ▾" {
							sh.HasFill = has
							if has {
								sh.FillRGB = swatches[i]
								sh.FillAlpha = 255
							}
						} else {
							sh.HasStroke = has
							if has {
								sh.StrokeRGB = swatches[i]
								sh.StrokeAlpha = 255
								if sh.StrokeWidth == 0 {
									sh.StrokeWidth = 1
								}
							}
						}
					})
				}, swatches)
			}
			if stripButton(c, "↻").Clicked() {
				d.edit(func() { d.Deck.Slides[d.SlideIdx].Dirty = true; sh.Rotation = float32(int(sh.Rotation+15) % 360) })
			}
		}
		if sh.Kind != ppt.ShapeTable {
			for i, label := range []string{"↓", "↑"} {
				if stripButton(c, label).Clicked() {
					d.edit(func() { d.Deck.MoveShapeLayer(d.SlideIdx, sh.ID, 2*i-1) })
				}
			}
			if stripButton(c, "Dup").Clicked() {
				d.duplicate()
			}
		}
		if stripButton(c, "Delete").Clicked() {
			d.removeShape()
		}
	})
}

func (d *TabDoc) slideMenu(m *ui.Menu, i int) {
	if m.Item("Duplicate slide").Chosen() {
		d.edit(func() { d.selectSlide(d.Deck.DuplicateSlide(i)) })
	}
	for k, label := range []string{"Move slide up", "Move slide down"} {
		to := i + 2*k - 1
		if m.Item(label).Disabled(to < 0 || to >= len(d.Deck.Slides)).Chosen() {
			d.edit(func() { d.Deck.MoveSlide(i, to); d.selectSlide(to) })
		}
	}
	if m.Item("Delete slide").Disabled(len(d.Deck.Slides) <= 1).Chosen() {
		d.edit(func() { d.Deck.DeleteSlide(i); d.selectSlide(i) })
	}
}

func pptTextControls(c *ui.Context, d *TabDoc, sh *ppt.Shape) {
	e := d.inline
	var style ppt.TextRun
	if e != nil {
		style = e.style()
	} else {
		body, _, _ := sh.TextBox()
		style = body.StyleAt(0, true)
	}
	change := func(fn func(*ppt.TextRun)) {
		if e != nil {
			e.format(fn)
			return
		}
		d.edit(func() {
			body, _, _ := sh.TextBox()
			sh.SetTextBody(body.Format(0, len(body.String()), fn))
		})
	}
	button := func(label string) bool { return stripButton(c, label).KeepFocus().Clicked() }
	if button("A−") {
		change(func(r *ppt.TextRun) { r.FontSize = max(1, r.FontSize-1) })
	}
	ui.Textf(c, "%.0f pt", style.FontSize).SingleLine().FontSize(11)
	if button("A+") {
		change(func(r *ppt.TextRun) { r.FontSize = min(400, r.FontSize+1) })
	}
	if button("B") {
		change(func(r *ppt.TextRun) { r.Bold = !style.Bold })
	}
	if button("I") {
		change(func(r *ppt.TextRun) { r.Italic = !style.Italic })
	}
	if button("U") {
		change(func(r *ppt.TextRun) { r.Underline = !style.Underline })
	}
	for i, label := range []string{"L", "C", "R"} {
		if button(label) {
			v := ppt.TextAlign(i)
			if e != nil {
				e.align(v)
			} else {
				d.edit(func() { ppt.ApplyTextStyle(sh, ppt.TextStyle{Align: &v}) })
			}
		}
	}
	picker(c, d, "Text ▾", swatchNames, func(i int) {
		change(func(r *ppt.TextRun) { r.RGB = swatches[i]; r.Alpha = 255 })
	}, swatches)
}
