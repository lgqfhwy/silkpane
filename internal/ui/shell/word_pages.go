package shell

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/lgqfhwy/silkpane/internal/engine/word"
	"github.com/lgqfhwy/silkpane/internal/theme"
)

const pageGap float32 = 18

type wordPagination struct {
	paper         word.PageLayout
	heights, gaps []float32
	version       uint64
	caret         int
	ready         bool
	mark          wordMatch
}

// Use the editor's line layout, so page breaks don't change the document,
// selection offsets, undo history, or text wrapping. A paragraph taller
// than a page gets an extended sheet instead of losing its last lines.
func (p *wordPagination) paginate(boxes []richtext.ParagraphBox) bool {
	sheet := p.paper
	heights := []float32{sheet.Height}
	gaps := make([]float32, len(boxes))
	var origin, delta float32
	for i, b := range boxes {
		if i < len(p.gaps) {
			delta -= p.gaps[i]
		}
		top := b.Top + delta
		if i > 0 && top+b.Height > origin+sheet.Height-sheet.Top-sheet.Bottom {
			origin += heights[len(heights)-1] + pageGap
			heights = append(heights, sheet.Height)
			gaps[i] = max(0, origin-top)
			if i < len(p.gaps) && gaps[i]-p.gaps[i] < .05 && p.gaps[i]-gaps[i] < .05 {
				gaps[i] = p.gaps[i]
			}
			top += gaps[i]
			delta += gaps[i]
		}
		heights[len(heights)-1] = max(sheet.Height, heights[len(heights)-1], top-origin+b.Height+sheet.Top+sheet.Bottom)
	}
	changed := !slices.Equal(gaps, p.gaps) || !slices.Equal(heights, p.heights)
	p.gaps, p.heights = gaps, heights
	return changed
}

func (a *App) wordPaper(c *ui.Context, d *TabDoc, pal theme.Palette) {
	rt, p := d.WordRT, &d.wordPages
	if p.paper.Width == 0 {
		p.paper = d.WordDoc.PageLayout()
		p.heights = []float32{p.paper.Height}
	}
	sheet := p.paper
	scale := min(float32(1), max(120, a.paneWidth-36)/sheet.Width)
	v := rt.Version()
	changed := p.version != v
	if changed {
		p.ready = false
		p.version = v
	}
	var minHeight float32
	if !p.ready {
		h, ok := rt.ContentHeight()
		boxes := rt.VisibleParagraphs()
		if ok && len(boxes) > 0 && boxes[0].Index == 0 && len(boxes) == rt.Text().ParagraphCount() {
			p.ready = !p.paginate(boxes)
		} else {
			minHeight = h + 2
		}
		if !p.ready {
			c.Invalidate()
		}
	}
	total := -pageGap
	for _, h := range p.heights {
		total += h + pageGap
	}
	total = max(total, minHeight+sheet.Top+sheet.Bottom)
	scroll := ui.Scroll(c.Key(pageScrollKey{"word", d.ID})).TrackScroll(&d.WordScroll).Height(0).Grow(1).FillWidth().Background(ui.RGB(231, 233, 235))
	viewport := scroll.Bounds()
	scroll.Children(func() {
		ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(18, 0, 24, 0).Children(func() {
			ui.Box(c).Size(sheet.Width*scale, total*scale).Shrink(0).Children(func() {
				ui.Box(c).Absolute().Top(0).Left(0).Size(sheet.Width, total).TransformOrigin(0, 0).Scale(scale, scale).Children(func() {
					var y float32
					// Preserve the complete editable text and page geometry. Only build
					// paper backgrounds and shadows near the current viewport.
					for i, h := range p.heights {
						if viewport.H > 0 && p.ready {
							top := 18 + y*scale - d.WordScroll.Y
							if top > 2*viewport.H {
								break
							}
							if top+h*scale < -viewport.H {
								y += h + pageGap
								continue
							}
						}
						ui.Box(c.Key(pageScrollKey{"paper", i})).Label("Document page").Absolute().Top(y).Left(0).Size(sheet.Width, h).Background(pal.PaperBg).Border(1, pal.Border).Shadow(0, 1, 4, 0, ui.RGBA(0, 0, 0, .09))
						y += h + pageGap
					}
					gaps := p.gaps
					opts := richtext.EditorOptions{
						Label: "Word Document", NoMarkdown: true, NoScrollbar: true,
						Font:  ui.Font{Size: 11 * 96.0 / 72, LineHeight: 1.15},
						Theme: &richtext.Theme{Text: ui.RGB(34, 34, 34), Link: ui.RGB(35, 91, 160), ParagraphSpacing: .6, TableBorder: ui.RGB(141, 149, 156)},
						Space: func(i int) float32 {
							if i < len(gaps) {
								return gaps[i]
							}
							return 0
						},
					}
					if d.findOpen && d.matchCount > 0 && p.mark.end > p.mark.start && v == p.mark.version {
						opts.Spans = p.mark.highlight
						opts.SpansVersion = p.mark.revision
					}
					ed := richtext.EditorBase(c.Key(d.ID), rt, opts).Absolute().Left(sheet.Left).Top(sheet.Top).Width(sheet.Width - sheet.Left - sheet.Right).Height(total - sheet.Top - sheet.Bottom)
					if ed.Changed() {
						d.WordDoc.Text = rt.Text()
						d.Dirty = true
					}
					if !d.tools && !d.findOpen {
						a.wordSelection(c, d, pal, ed, scale, viewport)
					}
					_, caret := rt.Selection()
					if caret != p.caret || changed || d.focusEditor {
						if r, ok := rt.CaretRect(); ok && viewport.H > 0 {
							top := 18 + (sheet.Top+r.Y)*scale
							bottom := top + r.H*scale
							if top < d.WordScroll.Y+12 || bottom > d.WordScroll.Y+viewport.H-12 {
								d.WordScroll.Y = max(0, top-viewport.H*.35)
								c.Invalidate()
							}
							if p.ready {
								p.caret = caret
							}
						}
					}
					if d.focusEditor {
						ed.Focus(ui.FocusOptions{PreventScroll: true})
						d.focusEditor = false
					}
				})
			})
		})
	})
}
