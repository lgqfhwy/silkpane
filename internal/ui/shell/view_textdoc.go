package shell

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/lgqfhwy/silkpane/internal/core/highlight"
	"github.com/lgqfhwy/silkpane/internal/theme"
)

// --- TXT / LOG View (Normal Editor + 120fps mmap SWAR Virtual Canvas for GB-scale files) ---

func (a *App) renderTXTView(c *ui.Context, doc *TabDoc, pal theme.Palette) {
	if doc.LargeText != nil {
		a.renderLargeTextCanvas(c, doc, pal)
		return
	}
	if doc.Editor == nil {
		return
	}
	st := doc.Editor
	st.SoftWrap = doc.SoftWrap
	st.NoActiveLine, st.NoFolding, st.NoIndentGuides = true, true, true
	st.LineNumbers = editor.LineNumbersOff
	if doc.lines {
		st.LineNumbers = editor.LineNumbersOn
	}
	st.Font = ui.Font{Family: "sans-serif", Size: bodySize}
	st.LineHeight = leading
	if doc.mono {
		st.Font.Family = "monospace"
	}
	st.Theme = syntaxTheme(c, pal)
	if doc.Editor.Buffer.Version() > 0 && doc.Editor.Buffer.Modified() {
		doc.Dirty = true
	}
	if doc.logView {
		st.FitContent = false
		st.Font.Size = 13.5
		st.LineHeight = 1.65
		highlightLog(st, pal)
		editor.View(c.Key(doc.ID), st).Grow(1).FillWidth().AutoFocus()
		return
	}
	centeredEditor(c.Key(pageScrollKey{"txt-scroll", doc.ID}), doc, pal)
}

func highlightLog(st *editor.State, p theme.Palette) {
	st.LineBackgrounds = st.LineBackgrounds[:0]
	first, last := st.VisibleLines()
	for i := max(0, first-1); i < min(last+2, st.Buffer.LineCount()); i++ {
		line := st.Buffer.Line(i)
		if color, ok := logColor(line, p); ok {
			st.LineBackgrounds = append(st.LineBackgrounds, editor.LineBackground{First: i, Last: i, Color: color})
		}
	}
}

func logColor(line string, p theme.Palette) (ui.Color, bool) {
	if strings.Contains(line, "ERROR") || strings.Contains(line, "FATAL") {
		return p.Danger.Alpha(.055), true
	}
	if strings.Contains(line, "WARN") {
		return ui.RGBA(222, 155, 50, .07), true
	}
	return ui.Color{}, false
}

type pageScrollKey struct {
	view string
	tab  int
}

func centeredEditor(c *ui.Context, doc *TabDoc, pal theme.Palette) {
	doc.Editor.FitContent = true
	scroll := ui.Scroll(c).TrackScroll(&doc.pageScroll).Height(0).Grow(1).FillWidth().AlignItems(ui.Center).Background(pal.PaperBg)
	scroll.Children(func() {
		ui.Column(c).FillWidth().MaxWidth(readingWidth+72).Shrink(0).Padding(24, 36, 100, 36).Children(func() {
			// Keep the blank page below short documents clickable for editing.
			editor.View(c, doc.Editor).FillWidth().MinHeight(max(0, scroll.Bounds().H-24-100)).
				AutoFocus(ui.FocusOptions{PreventScroll: true})
		})
	})
}

func (a *App) renderLargeTextCanvas(c *ui.Context, doc *TabDoc, pal theme.Palette) {
	const rowH float32 = 22
	const gutterW float32 = 72
	idx := doc.LargeText
	totalH := float32(idx.LineCount())*rowH + 40
	lang := highlight.Detect(doc.Path)
	if !a.palette.Open && !a.filterFocused {
		if c.Shortcut(ui.Cmd, ui.KeyF) {
			doc.jumpToLine = false
			doc.findOpen = true
			doc.findFocus = true
		}
		if c.Shortcut(ui.Cmd, ui.KeyG) {
			doc.jumpToLine = true
			doc.findOpen = true
			doc.findFocus = true
		}
	}
	ui.Column(c).Grow(1).FillWidth().Background(pal.PaperBg).Children(func() {
		ui.Scroll(c.Key("ltxt-scroll")).TrackScroll(&doc.LargeScroll).Grow(1).FillWidth().Children(func() {
			canvas := ui.Box(c).Label("Text lines").FillWidth().Height(totalH).Cursor(ui.CursorPointer).Draw(func(p *ui.Painter, r ui.Rect) {
				vis := p.Visible()
				first := max(0, int((vis.Y-r.Y)/rowH)-1)
				last := min(idx.LineCount(), int((vis.Y+vis.H-r.Y)/rowH)+2)
				var scratch [64]highlight.Span
				spans := scratch[:0]
				for i := first; i < last; i++ {
					y := r.Y + float32(i)*rowH
					line := idx.PreviewLine(i, 300)
					if len(doc.FindHits) > 0 && i == doc.FindHits[doc.hit] {
						p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: rowH}, pal.AccentSoft, 0)
					} else if doc.logView {
						if color, ok := logColor(line, pal); ok {
							p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: rowH}, color, 0)
						}
					}
					p.Glyphs(ui.Shape(fmt.Sprintf("%7d", i+1), ui.Font{Size: 12, Family: "monospace"}), r.X+8, y+16, pal.TextMuted)

					spans = highlight.HighlightLine(lang, line, spans)
					x := r.X + gutterW
					for _, sp := range spans {
						seg := line[sp.Start:sp.End]
						if seg == "" {
							continue
						}
						glyphs := ui.Shape(seg, ui.Font{Family: "monospace", Size: 13})
						p.Glyphs(glyphs, x, y+16, pal.ColorFor(sp.Kind))
						if n := len(glyphs); n > 0 {
							x += glyphs[n-1].X + glyphs[n-1].Advance
						}
					}
				}
			})
			if canvas.Clicked() {
				_, y, _ := canvas.PointerPosition()
				if i := int(y / rowH); i >= 0 && i < idx.LineCount() {
					doc.logLine = idx.Line(i)
					doc.logExpanded = true
				}
			}
		})
		ui.Row(c).FillWidth().Padding(2, 12).Gap(8).AlignItems(ui.Center).Children(func() {
			if quiet(c, pal, "Go to line", formatCount(idx.LineCount())+" lines", false).Clicked() {
				doc.findOpen = true
				doc.findFocus = true
				doc.jumpToLine = true
				doc.FindQuery = ""
			}
			ui.Text(c, idx.Encoding()).FontSize(11).TextColor(pal.TextMuted)
			ui.Box(c).Grow(1)
			ui.Text(c, "Click a row for the full line").FontSize(11).TextColor(pal.TextMuted)
		})
		if doc.findOpen {
			floatingFind(c, pal).Children(func() {
				label := "Search lines"
				if doc.jumpToLine {
					label = "Go to line"
				}
				inp := ui.TextInput(c.Key("ltxt-find"), &doc.FindQuery).Label(label).Placeholder(label).Grow(1).Width(0)
				if doc.findFocus {
					inp.Focus()
					doc.findFocus = false
				}
				if inp.Changed() {
					doc.FindHits = nil
					doc.logSearch = ""
				}
				prev := !doc.jumpToLine && (quiet(c, pal, "Previous match", "↑", false).Clicked() || inp.Submitted() && c.Modifiers()&ui.Shift != 0)
				next := !doc.jumpToLine && quiet(c, pal, "Next match", "↓", false).Clicked()
				if inp.Submitted() || prev || next {
					if doc.jumpToLine {
						n, err := strconv.Atoi(doc.FindQuery)
						if err == nil && n > 0 && n <= idx.LineCount() {
							doc.LargeScroll.Y = float32(n-1) * rowH
							doc.findOpen = false
							doc.FindQuery = ""
						} else {
							c.Toast("Enter a valid line number")
						}
					} else {
						if doc.logSearch != doc.FindQuery {
							doc.FindHits = idx.Search(doc.FindQuery, 201)
							doc.hit = 0
							doc.logSearch = doc.FindQuery
						} else if n := min(200, len(doc.FindHits)); n > 0 {
							if prev {
								doc.hit = (doc.hit + n - 1) % n
							} else {
								doc.hit = (doc.hit + 1) % n
							}
						}
						if len(doc.FindHits) > 0 {
							doc.LargeScroll.Y = float32(doc.FindHits[doc.hit]) * rowH
						}
					}
				}
				if doc.logSearch != "" && !doc.jumpToLine {
					label := "No matches"
					if n := len(doc.FindHits); n > 0 {
						label = fmt.Sprintf("%d / %d", doc.hit+1, n)
						if n > 200 {
							label = fmt.Sprintf("%d · first 200", doc.hit+1)
						}
					}
					ui.Text(c, label).FontSize(12).TextColor(pal.TextMuted)
				}
				if quiet(c, pal, "Close find", "×", false).Clicked() || c.Shortcut(0, ui.KeyEscape) {
					doc.findOpen = false
				}
			})
		}
		if doc.logExpanded {
			ui.Modal(c.Key("log-row"), &doc.logExpanded, func() {
				w, h := c.Size()
				ui.Column(c).Width(min(760, w-90)).Gap(10).Children(func() {
					ui.Scroll(c.Key("log-content")).FillWidth().MaxHeight(h - 180).Children(func() { ui.Text(c, doc.logLine).Selectable().Font("monospace").FontSize(14) })
					ui.Row(c).Gap(10).Children(func() {
						if ui.Button(c, "Copy line").Clicked() {
							c.WriteClipboard(doc.logLine)
						}
						if ui.Button(c, "Done").Clicked() {
							doc.logExpanded = false
						}
					})
				})
			})
			if !doc.logExpanded {
				doc.logLine = ""
			}
		}
	})
}
