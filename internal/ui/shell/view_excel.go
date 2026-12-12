package shell

import (
	"fmt"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/my_office/internal/engine/excel"
	"github.com/lgqfhwy/my_office/internal/theme"
)

type excelViewState struct {
	geometry                     uint64
	findFocused                  bool
	history                      excel.ExcelHistory
	inline, focusGrid, reveal    bool
	find, rename                 bool
	query, searchText, sheetName string
	hits                         [][2]int
	hit                          int
	gesture                      *gridGesture
	layoutSheet                  *excel.Sheet
	cols, rows                   []float32
	glyphs                       map[cellLabel]cellGlyphs
	statsRange                   excel.MergeRange
	stats                        string
}

func (d *TabDoc) selection() excel.MergeRange {
	return excel.MergeRange{R1: min(d.SelRow, d.SelAnchorRow), C1: min(d.SelCol, d.SelAnchorCol), R2: max(d.SelRow, d.SelAnchorRow), C2: max(d.SelCol, d.SelAnchorCol)}
}

func (d *TabDoc) selectCell(r, c int, extend bool) {
	d.SelRow = max(0, min(r, excel.MaxRows-1))
	d.SelCol = max(0, min(c, excel.MaxCols-1))
	if !extend {
		if m, ok := d.Workbook.FindMerge(d.SheetIdx, d.SelRow, d.SelCol); ok {
			d.SelRow, d.SelCol = m.R1, m.C1
		}
		d.SelAnchorRow, d.SelAnchorCol = d.SelRow, d.SelCol
	}
}

func (d *TabDoc) xlChanged() {
	d.Dirty = true
	d.Workbook.Dirty = true
	d.xl.stats = ""
	d.xl.searchText = ""

}

func (d *TabDoc) xlEdit(fn func()) {
	d.finishCell(true)
	d.xl.history.Push(d.Workbook)
	fn()
	d.xlChanged()
}

func (d *TabDoc) finishCell(commit bool) {
	if !d.EditingCell {
		return
	}
	d.EditingCell, d.xl.inline = false, false
	if commit && d.CellInput != d.Workbook.GetInputText(d.SheetIdx, d.SelRow, d.SelCol) {
		d.xl.history.Push(d.Workbook)
		d.Workbook.SetRaw(d.SheetIdx, d.SelRow, d.SelCol, d.CellInput)
		d.xlChanged()
	}
}

func (d *TabDoc) cellEditor(e ui.Element) {
	switch {
	case e.Shortcut(0, ui.KeyEscape):
		d.finishCell(false)
		d.xl.focusGrid = true
	case e.Submitted():
		d.finishCell(true)
		d.selectCell(d.SelRow+1, d.SelCol, false)
		d.xl.focusGrid, d.xl.reveal = true, true
	case e.FocusLeft():
		d.finishCell(true)
	}
}

func (d *TabDoc) switchSheet(si int) {
	d.finishCell(true)
	d.SheetIdx = si
	d.selectCell(0, 0, false)
	d.GridScroll.X, d.GridScroll.Y = 0, 0
	d.xl.rename = false
	d.xl.searchText = ""
	d.xl.stats = ""
	d.xl.focusGrid = true
}

func (d *TabDoc) applyStyle(fn func(*excel.CellStyle)) {
	b := d.selection()
	d.xlEdit(func() { d.Workbook.UpdateRangeStyle(d.SheetIdx, b.R1, b.C1, b.R2, b.C2, fn) })
}

func (d *TabDoc) excelAction(c *ui.Context, label string) {
	d.finishCell(true)
	w, si := d.Workbook, d.SheetIdx
	b := d.selection()
	s := w.Sheets[si]
	switch label {
	case "↶", "↷":
		var changed bool
		if label == "↶" {
			changed = d.xl.history.Undo(w)
		} else {
			changed = d.xl.history.Redo(w)
		}
		if changed {
			d.SheetIdx = min(si, len(w.Sheets)-1)
			d.xlChanged()
		}
	case "B", "I", "L", "C", "R":
		st := w.GetCellStyle(si, d.SelRow, d.SelCol)
		d.applyStyle(func(v *excel.CellStyle) {
			switch label {
			case "B":
				v.Bold = !st.Bold
			case "I":
				v.Italic = !st.Italic
			case "L":
				v.Align = excel.AlignLeft
			case "C":
				v.Align = excel.AlignCenter
			case "R":
				v.Align = excel.AlignRight
			}
		})
	case "Find":
		d.xl.find = !d.xl.find
		d.xl.searchText = ""
		d.xl.rename = false
	case "Copy MD":
		c.WriteClipboard(w.ExportMarkdownTable(si, 100, 20))
	case "copy", "cut":
		c.WriteClipboard(w.CopyRangeTSV(si, b.R1, b.C1, b.R2, b.C2))
		if label == "cut" {
			d.excelAction(c, "clear")
		}
	case "paste":
		if t := c.ReadClipboard(); t != "" {
			d.xlEdit(func() {
				d.SelAnchorRow, d.SelAnchorCol = b.R1, b.C1
				d.SelRow, d.SelCol = w.PasteRangeTSV(si, b.R1, b.C1, t)
			})
		}
	default:
		d.xlEdit(func() {
			switch label {
			case "clear":
				w.ClearRange(si, b.R1, b.C1, b.R2, b.C2)
			case "Merge":
				for _, m := range s.Merges {
					if m.R1 <= b.R2 && m.R2 >= b.R1 && m.C1 <= b.C2 && m.C2 >= b.C1 {
						w.UnmergeCells(si, b.R1, b.C1, b.R2, b.C2)
						return
					}
				}
				w.MergeCells(si, b.R1, b.C1, b.R2, b.C2)
			case "+Row":
				w.InsertRow(si, b.R1)
			case "−Row":
				w.DeleteRow(si, b.R1)
			case "+Col":
				w.InsertCol(si, b.C1)
			case "−Col":
				w.DeleteCol(si, b.C1)
			case "∑ Sum":
				if r, c, ok := w.AutoSum(si, b.R1, b.C1, b.R2, b.C2); ok {
					d.selectCell(r, c, false)
				}
			case "A→Z", "Z→A":
				w.SortRangeByCol(si, b.R1, b.C1, b.R2, b.C2, d.SelAnchorCol, label == "A→Z")
			case "Freeze":
				if s.FreezeRow+s.FreezeCol > 0 {
					s.FreezeRow, s.FreezeCol = 0, 0
				} else {
					s.FreezeRow, s.FreezeCol = b.R1, b.C1
					if b.R1+b.C1 == 0 {
						s.FreezeRow = 1
					}
				}
			}
		})
	}
}

func (a *App) excelKeys(c *ui.Context, d *TabDoc) {
	if a.palette.Open || a.filterFocused || d.EditingCell || d.xl.rename {
		return
	}
	if c.Shortcut(ui.Cmd, ui.KeyF) {
		d.excelAction(c, "Find")
		return
	}
	if d.xl.find && d.xl.findFocused {
		return
	}
	for _, cmd := range []struct {
		mod   ui.Modifiers
		k     ui.Key
		label string
	}{{ui.Cmd | ui.Shift, ui.KeyZ, "↷"}, {ui.Cmd, ui.KeyZ, "↶"}, {ui.Cmd, ui.KeyC, "copy"}, {ui.Cmd, ui.KeyX, "cut"}, {ui.Cmd, ui.KeyV, "paste"}, {ui.Cmd, ui.KeyB, "B"}, {ui.Cmd, ui.KeyI, "I"}, {0, ui.KeyDelete, "clear"}, {0, ui.KeyBackspace, "clear"}} {
		if c.Shortcut(cmd.mod, cmd.k) {
			d.excelAction(c, cmd.label)
			return
		}
	}
	if c.Shortcut(0, ui.KeyEnter) {
		d.CellInput = d.Workbook.GetInputText(d.SheetIdx, d.SelRow, d.SelCol)
		d.EditingCell, d.xl.inline = true, true
		return
	}
	for _, m := range []struct {
		k      ui.Key
		dr, dc int
	}{{ui.KeyUp, -1, 0}, {ui.KeyDown, 1, 0}, {ui.KeyLeft, 0, -1}, {ui.KeyRight, 0, 1}, {ui.KeyTab, 0, 1}} {
		extend := c.Shortcut(ui.Shift, m.k)
		if extend || c.Shortcut(0, m.k) {
			r, col := d.SelRow, d.SelCol
			if merge, ok := d.Workbook.FindMerge(d.SheetIdx, r, col); ok {
				if m.dr > 0 {
					r = merge.R2
				}
				if m.dc > 0 {
					col = merge.C2
				}
			}
			d.selectCell(r+m.dr, col+m.dc, extend)
			d.xl.reveal = true
			return
		}
	}
}

var excelFormats = []string{"General", "1,234", "1,234.00", "0.0%", "¥", "$"}
var excelColors = append(append([]string{}, swatchNames...), "Automatic")

func (a *App) renderExcelView(c *ui.Context, d *TabDoc, pal theme.Palette) {
	if d.Workbook == nil || len(d.Workbook.Sheets) == 0 {
		return
	}
	d.SheetIdx = min(d.SheetIdx, len(d.Workbook.Sheets)-1)
	a.excelKeys(c, d)
	ui.Column(c).Grow(1).FillWidth().Background(pal.PaperBg).Children(func() {
		strip(c, pal, pal.HeaderBg, func() {
			st := d.Workbook.GetCellStyle(d.SheetIdx, d.SelRow, d.SelCol)
			for _, label := range []string{"↶", "↷", "B", "I", "L", "C", "R", "Text ▾", "Fill ▾", "Fmt ▾", "Merge", "+Row", "−Row", "+Col", "−Col", "∑ Sum", "A→Z", "Z→A", "Freeze", "Find", "Copy MD"} {
				switch label {
				case "Text ▾", "Fill ▾":
					picker(c, d, label, excelColors, func(i int) {
						d.applyStyle(func(s *excel.CellStyle) {
							var rgb [3]uint8
							on := i < len(swatches)
							if on {
								rgb = swatches[i]
							}
							if label == "Text ▾" {
								s.TextRGB, s.HasTextRGB = rgb, on
							} else {
								s.FillRGB, s.HasFillRGB = rgb, on
							}
						})
					}, swatches)
				case "Fmt ▾":
					picker(c, d, label, excelFormats, func(i int) { d.applyStyle(func(s *excel.CellStyle) { s.NumFmt = excel.NumberFormat(i) }) }, nil)
				default:
					button := stripButton(c, label)
					if label == "B" && st.Bold || label == "I" && st.Italic || label == "L" && st.Align == excel.AlignLeft || label == "C" && st.Align == excel.AlignCenter || label == "R" && st.Align == excel.AlignRight {
						button.Background(pal.AccentSoft)
					}
					if button.Clicked() {
						d.excelAction(c, label)
						if label != "Find" {
							d.xl.focusGrid = true
						}
					}
				}
			}
		})
		ui.Row(c).FillWidth().Height(32).Shrink(0).Padding(2, 10).Gap(8).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(pal.Border).Children(func() {
			ui.Text(c, excel.CellName(d.SelRow, d.SelCol)).Width(56).FontSize(12).TextColor(pal.Text)
			ui.Text(c, "fx").Italic().FontSize(12).TextColor(pal.TextMuted)
			if !d.EditingCell {
				d.CellInput = d.Workbook.GetInputText(d.SheetIdx, d.SelRow, d.SelCol)
			}
			input := ui.TextInput(c.Key("fx-input"), &d.CellInput).Label("Formula bar").Grow(1).Height(25)
			if !d.xl.inline {
				if input.Focused() && !d.xl.focusGrid {
					d.EditingCell = true
				}
				d.cellEditor(input)
			}
		})
		if d.xl.find {
			d.findBar(c, pal)
		}
		d.excelGrid(c, pal, !a.palette.Open && !a.filterFocused)
		d.sheetBar(c, pal)
	})
}

func (d *TabDoc) findBar(c *ui.Context, pal theme.Palette) {
	x := &d.xl
	ui.Row(c).FillWidth().Height(30).Padding(2, 10).Gap(6).AlignItems(ui.Center).Children(func() {
		field := ui.TextInput(c.Key("excel-search"), &x.query).Placeholder("Find cells").Label("Find cells").AutoFocus()
		x.findFocused = field.Focused()
		jump := func() {
			if len(x.hits) > 0 {
				p := x.hits[x.hit]
				d.selectCell(p[0], p[1], false)
				x.reveal = true
			}
		}
		if x.query != x.searchText || x.query == "" && len(x.hits) > 0 {
			x.searchText = x.query
			x.hits = d.Workbook.FindCells(d.SheetIdx, x.query, 10000)
			x.hit = 0
			jump()
		}
		if stripButton(c, "Previous").Clicked() && len(x.hits) > 0 {
			x.hit = (x.hit + len(x.hits) - 1) % len(x.hits)
			jump()
		}
		if (stripButton(c, "Next").Clicked() || field.Submitted()) && len(x.hits) > 0 {
			x.hit = (x.hit + 1) % len(x.hits)
			jump()
		}
		ui.Textf(c, "%d matches", len(x.hits)).FontSize(11).TextColor(pal.TextMuted)
		if stripButton(c, "Close find").Clicked() || c.Shortcut(0, ui.KeyEscape) {
			x.find = false
			x.focusGrid = true
		}
	})
}

func (d *TabDoc) newSheet() {
	d.xlEdit(func() {
		n := len(d.Workbook.Sheets) + 1
		for d.Workbook.SheetIndex("Sheet"+strconv.Itoa(n)) >= 0 {
			n++
		}
		d.switchSheet(d.Workbook.AddSheet("Sheet" + strconv.Itoa(n)))
	})
}

func (d *TabDoc) sheetBar(c *ui.Context, pal theme.Palette) {
	wb := d.Workbook
	s := wb.Sheets[d.SheetIdx]
	ui.Row(c).FillWidth().Height(32).Shrink(0).Padding(2, 8).Gap(6).AlignItems(ui.Center).Background(pal.HeaderBg).Children(func() {
		ui.ScrollHorizontal(c.Key("sheet-tabs")).Grow(1).Width(0).Height(28).AlignItems(ui.Center).Gap(4).Children(func() {
			for i, s := range wb.Sheets {
				tab := ui.Button(c.Key(i), s.Name).SingleLine().Padding(2, 8).Shrink(0)
				if i == d.SheetIdx {
					tab.Background(pal.AccentSoft)
				}
				if tab.Clicked() {
					d.switchSheet(i)
				}
			}
			if stripButton(c, "+").Clicked() {
				d.newSheet()
			}
			if d.xl.rename {
				field := ui.TextInput(c.Key("rename-sheet"), &d.xl.sheetName).Label("Sheet name").Width(126).AutoFocus()
				if field.Submitted() {
					d.xlEdit(func() {
						if wb.RenameSheet(d.SheetIdx, d.xl.sheetName) {
							d.xl.rename = false
							d.xl.focusGrid = true
						} else {
							c.Toast("Choose a unique, valid sheet name")
						}
					})
				}
				if c.Shortcut(0, ui.KeyEscape) {
					d.xl.rename = false
				}
			} else if stripButton(c, "Rename").Clicked() {
				d.finishCell(true)
				d.xl.rename = true
				d.xl.sheetName = s.Name
				d.xl.find = false
			}
			if stripButton(c, "Delete sheet").Disabled(len(wb.Sheets) == 1).Clicked() {
				d.xlEdit(func() { wb.DeleteSheet(d.SheetIdx); d.switchSheet(min(d.SheetIdx, len(wb.Sheets)-1)) })
			}
		})
		b := d.selection()
		if b.R1 != b.R2 || b.C1 != b.C2 {
			if b != d.xl.statsRange || d.xl.stats == "" {
				count, _, sum, avg := wb.RangeStats(d.SheetIdx, b.R1, b.C1, b.R2, b.C2)
				d.xl.statsRange = b
				d.xl.stats = fmt.Sprintf("SUM %g · AVG %.6g · COUNT %d", sum, avg, count)
			}
			ui.Text(c, d.xl.stats).FontSize(11).TextColor(pal.Text)
		}
		ui.Textf(c, "%d rows × %d cols", s.UsedRows(), s.UsedCols()).FontSize(11).TextColor(pal.TextMuted)
	})
}
