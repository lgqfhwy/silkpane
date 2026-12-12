package shell

import (
	"fmt"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/my_office/internal/engine/ppt"
	"github.com/lgqfhwy/my_office/internal/theme"
)

func (d *TabDoc) selectSlide(i int) {
	d.finishInline(true)
	d.SlideIdx = min(max(0, i), len(d.Deck.Slides)-1)
	d.SelShapeID, d.SelTableRow, d.SelTableCol = 0, 0, 0
	d.gesture, d.ActiveGuides, d.picker = nil, nil, ""
}

func (d *TabDoc) edit(fn func()) {
	d.finishInline(true)
	d.history.Push(d.Deck)

	d.Deck.Dirty, d.Dirty = true, true
	fn()
}

func (d *TabDoc) travel(redo bool) {
	d.finishInline(true)
	action := d.history.Undo
	if redo {
		action = d.history.Redo
	}
	if action(d.Deck) {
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
	return ui.Button(c.Key(label), label).SingleLine().FontSize(12).Padding(3, 6).Shrink(0)
}

func strip(c *ui.Context, pal theme.Palette, background ui.Color, fn func()) {
	ui.ScrollHorizontal(c).ScrollbarAxes(true, false).ScrollbarStyle(ui.ScrollbarStyle{TrackWidth: 5, ThumbWidth: 3}).FillWidth().Height(34).Basis(34).Shrink(0).Padding(3, 8).Gap(4).AlignItems(ui.Center).Background(background).BorderWidth(0, 0, 1, 0).BorderColor(pal.Border).Children(fn)
}

func picker(c *ui.Context, d *TabDoc, label string, items []string, choose func(int), colors [][3]uint8) {
	button := stripButton(c, label)
	if d.Kind == KindWord {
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
				if d.Kind == KindWord {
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
						d.wordFocus = true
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

func (a *App) pptToolbar(c *ui.Context, d *TabDoc, pal theme.Palette) {
	strip(c, pal, pal.HeaderBg, func() {
		if stripButton(c, "+ Slide").Clicked() {
			d.edit(func() {
				d.Deck.AddSlide(fmt.Sprintf("Slide %d", len(d.Deck.Slides)+1), "")
				d.selectSlide(len(d.Deck.Slides) - 1)
			})
		}
		if stripButton(c, "+ Text").Clicked() {
			d.edit(func() { d.SelShapeID = d.Deck.AddShape(d.SlideIdx, ppt.ShapeText).ID })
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
		if stripButton(c, "↶").Label("Undo").Clicked() {
			d.travel(false)
		}
		if stripButton(c, "↷").Label("Redo").Clicked() {
			d.travel(true)
		}
		ui.Box(c).Grow(1)
		if stripButton(c, "◀").Clicked() {
			d.selectSlide(d.SlideIdx - 1)
		}
		ui.Textf(c, "%d / %d", d.SlideIdx+1, len(d.Deck.Slides)).SingleLine().FontSize(12)
		if stripButton(c, "▶").Clicked() {
			d.selectSlide(d.SlideIdx + 1)
		}
		if stripButton(c, "Slides").Role(ui.RoleToggleButton).Checked(d.ShowSlides).Clicked() {
			d.ShowSlides = !d.ShowSlides
		}
		if stripButton(c, "▶ Present").Clicked() {
			d.finishInline(true)
			d.picker = ""
			d.Presenting = true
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
				a.statusNote = err.Error()
			}
		})
	}()
}

func (a *App) pptInspector(c *ui.Context, d *TabDoc, sh *ppt.Shape, pal theme.Palette) {
	strip(c, pal, pal.PaperBg, func() {
		switch sh.Kind {
		case ppt.ShapeTable:
			t := sh.Table
			r, col := d.SelTableRow, d.SelTableCol
			if cell := t.Cell(r, col); cell != nil {
				ui.Textf(c, "Cell [%d,%d]", r+1, col+1).SingleLine().FontSize(12)
				val := cell.Text()
				if ui.TextInput(c.Key("ppt-cell-text"), &val).Label("Cell text").Width(150).Changed() {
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
			val := sh.EditableText()
			if ui.TextInput(c.Key("ppt-shape-text"), &val).Label("Shape text").Width(130).Changed() {
				d.edit(func() { ppt.SetShapeText(sh, val) })
			}
			style := func(st ppt.TextStyle) { d.edit(func() { ppt.ApplyTextStyle(sh, st) }) }
			if stripButton(c, "A−").Clicked() {
				v := max(1, sh.FontSize-1)
				style(ppt.TextStyle{Size: &v})
			}
			ui.Textf(c, "%.0f pt", sh.FontSize).SingleLine().FontSize(11)
			if stripButton(c, "A+").Clicked() {
				v := min(400, sh.FontSize+1)
				style(ppt.TextStyle{Size: &v})
			}
			if stripButton(c, "B").Bold().Clicked() {
				v := !sh.Bold
				style(ppt.TextStyle{Bold: &v})
			}
			if stripButton(c, "I").Italic().Clicked() {
				v := !sh.Italic
				style(ppt.TextStyle{Italic: &v})
			}
			for i, label := range []string{"L", "C", "R"} {
				if stripButton(c, label).Clicked() {
					v := ppt.TextAlign(i)
					style(ppt.TextStyle{Align: &v})
				}
			}
			picker(c, d, "Text ▾", swatchNames, func(i int) { style(ppt.TextStyle{Color: &swatches[i]}) }, swatches)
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

func (a *App) pptSlideActions(c *ui.Context, d *TabDoc) {
	ui.Row(c.Key("slide-actions")).FillWidth().Wrap().Padding(5).Gap(3).Children(func() {
		i := d.SlideIdx
		if stripButton(c, "Duplicate").Label("Duplicate slide").Clicked() {
			d.edit(func() { d.selectSlide(d.Deck.DuplicateSlide(i)) })
		}
		for k, label := range []string{"↑", "↓"} {
			to := i + 2*k - 1
			if stripButton(c, label).Label([]string{"Move slide up", "Move slide down"}[k]).Clicked() && to >= 0 && to < len(d.Deck.Slides) {
				d.edit(func() { d.Deck.MoveSlide(i, to); d.selectSlide(to) })
			}
		}
		if stripButton(c, "Delete").Label("Delete slide").Clicked() && len(d.Deck.Slides) > 1 {
			d.edit(func() { d.Deck.DeleteSlide(i); d.selectSlide(i) })
		}
	})
}
