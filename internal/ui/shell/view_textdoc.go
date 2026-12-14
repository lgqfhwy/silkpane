package shell

import (
	"context"
	"fmt"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/silkpane/internal/core/highlight"
	"github.com/lgqfhwy/silkpane/internal/theme"
)

type pageScrollKey struct {
	view string
	tab  int
}

type lineSearch struct {
	query  string
	cancel context.CancelFunc
	done   chan []int
}

func (d *TabDoc) cancelLineSearch() {
	if d.lineSearch != nil {
		d.lineSearch.cancel()
		d.lineSearch = nil
	}
}

func (d *TabDoc) searchLines(wake func()) {
	d.cancelLineSearch()
	d.FindHits, d.lastSearch, d.hit = nil, "", 0
	if d.FindQuery == "" {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	job := &lineSearch{d.FindQuery, cancel, make(chan []int, 1)}
	d.lineSearch = job
	idx := d.LargeText
	go func() {
		hits := idx.SearchContext(ctx, job.query, 201)
		if ctx.Err() == nil {
			job.done <- hits
			wake()
		}
	}()
}

// Only the current request may publish a result on the UI thread.
func (d *TabDoc) pollLineSearch(rowH float32) {
	job := d.lineSearch
	if job == nil {
		return
	}
	if !d.findOpen || d.jumpToLine || job.query != d.FindQuery {
		d.cancelLineSearch()
		return
	}
	select {
	case hits := <-job.done:
		d.cancelLineSearch()
		d.lastSearch, d.FindHits, d.hit = job.query, hits, 0
		if len(hits) > 0 {
			d.LargeScroll.Y = float32(hits[0]) * rowH
		}
	default:
	}
}

func (a *App) renderLargeTextCanvas(c *ui.Context, doc *TabDoc, pal theme.Palette) {
	const rowH float32 = 22
	const gutterW float32 = 72
	idx := doc.LargeText
	totalH := float32(idx.LineCount())*rowH + 40
	lang := doc.largeSyntax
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
	doc.pollLineSearch(rowH)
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
					doc.expandedLine = idx.Line(i)
					doc.lineExpanded = true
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
					doc.cancelLineSearch()
					doc.FindHits = nil
					doc.lastSearch = ""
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
						if doc.lastSearch != doc.FindQuery {
							doc.searchLines(c.Services().Invalidate)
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
				if doc.lineSearch != nil {
					ui.Text(c, "Searching…").FontSize(12).TextColor(pal.TextMuted)
				} else if doc.lastSearch != "" && !doc.jumpToLine {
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
					doc.cancelLineSearch()
					doc.findOpen = false
				}
			})
		}
		if doc.lineExpanded {
			ui.Modal(c.Key("large-row"), &doc.lineExpanded, func() {
				w, h := c.Size()
				ui.Column(c).Width(min(760, w-90)).Gap(10).Children(func() {
					ui.Scroll(c.Key("large-content")).FillWidth().MaxHeight(h - 180).Children(func() { ui.Text(c, doc.expandedLine).Selectable().Font("monospace").FontSize(14) })
					ui.Row(c).Gap(10).Children(func() {
						if ui.Button(c, "Copy line").Clicked() {
							c.WriteClipboard(doc.expandedLine)
						}
						if ui.Button(c, "Done").Clicked() {
							doc.lineExpanded = false
						}
					})
				})
			})
			if !doc.lineExpanded {
				doc.expandedLine = ""
			}
		}
	})
}
