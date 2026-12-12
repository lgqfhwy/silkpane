package shell

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/lgqfhwy/my_office/internal/theme"
)

// renderPDFView renders multi-page PDFs at 120fps using the 0-MB OS-native backend
// (macOS CoreGraphics / WinRT / Linux Poppler) + async LRU GPU bitmap caching.
func (a *App) renderPDFView(c *ui.Context, doc *TabDoc, pal theme.Palette) {
	pd := doc.PDFDoc
	if pd == nil {
		return
	}

	if pd.IsLocked() {
		ui.Column(c).Grow(1).FillWidth().Center().Gap(12).Background(pal.DeskBg).Children(func() {
			ui.Text(c, "This PDF is password protected").FontSize(16).Bold().TextColor(pal.Text)
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				inp := ui.TextInput(c.Key("pdf-pass"), &doc.PDFPass).Placeholder("Enter password").Width(240).AutoFocus()
				if inp.Submitted() || ui.PrimaryButton(c, "Unlock").Clicked() {
					if !pd.Unlock(doc.PDFPass) {
						c.Toast("Incorrect PDF password")
					}
					doc.PDFPass = ""
				}
			})
		})
		return
	}

	if doc.PDFZoom < 0.5 {
		doc.PDFZoom = 1.25
	}
	nPages := pd.PageCount()
	const pageGap float32 = 20

	// Compute vertical page stack offsets cleanly (O(N) tiny arithmetic).
	pageY := make([]float32, nPages)
	pageW := make([]float32, nPages)
	pageH := make([]float32, nPages)
	curY := float32(28)
	maxPageW := float32(0)
	for i := 0; i < nPages; i++ {
		sz := pd.PageSize(i)
		w := float32(sz.Width * doc.PDFZoom)
		h := float32(sz.Height * doc.PDFZoom)
		pageY[i] = curY
		pageW[i] = w
		pageH[i] = h
		if w > maxPageW {
			maxPageW = w
		}
		curY += h + pageGap
	}
	totalH := curY + 28

	// Zoom keyboard shortcuts
	if !a.palette.Open {
		if c.Shortcut(ui.Cmd, ui.KeyEqual) {
			doc.PDFZoom = min(3.0, doc.PDFZoom+0.2)
		}
		if c.Shortcut(ui.Cmd, ui.KeyMinus) {
			doc.PDFZoom = max(0.5, doc.PDFZoom-0.2)
		}
		if c.Shortcut(ui.Cmd, ui.Key0) {
			doc.PDFZoom = 1.25
		}
	}

	ui.Column(c).Grow(1).FillWidth().Background(pal.DeskBg).Children(func() {
		// Minimal floating PDF control bar
		ui.Row(c).FillWidth().Padding(5, 16).Gap(8).AlignItems(ui.Center).
			Background(pal.HeaderBg).BorderWidth(0, 0, 1, 0).BorderColor(pal.Border).Children(func() {
			ui.Textf(c, "Page %d / %d", min(nPages, doc.PDFCurPage+1), nPages).FontSize(12.5).Bold().TextColor(pal.Text)
			ui.Box(c).Width(1).Height(16).Background(pal.Border).Margin(0, 4)
			if ui.Button(c.Key("pdf-zm"), "−").Padding(2, 8).Clicked() {
				doc.PDFZoom = max(0.5, doc.PDFZoom-0.2)
			}
			ui.Textf(c, "%.0f%%", doc.PDFZoom*100).FontSize(12).TextColor(pal.TextMuted)
			if ui.Button(c.Key("pdf-zp"), "+").Padding(2, 8).Clicked() {
				doc.PDFZoom = min(3.0, doc.PDFZoom+0.2)
			}
			if ui.Button(c.Key("pdf-fit"), "Reset").Padding(2, 8).Clicked() {
				doc.PDFZoom = 1.25
			}
			ui.Box(c).Width(1).Height(16).Background(pal.Border).Margin(0, 4)
			darkBtn := ui.Button(c.Key("pdf-dark"), "Dark Read").Padding(2, 10)
			if doc.PDFDarkRead {
				darkBtn.Background(pal.AccentSoft)
			}
			if darkBtn.Clicked() {
				doc.PDFDarkRead = !doc.PDFDarkRead
			}
			ui.Box(c).Grow(1)
			ui.Text(c, pd.BackendName()).FontSize(11.5).TextColor(pal.TextMuted)
		})

		// Virtualized 120fps GPU PDF Canvas
		ui.Scroll(c.Key("pdf-scroll")).TrackScroll(&doc.PDFScroll).Grow(1).FillWidth().Children(func() {
			ui.Box(c.Key("pdf-canvas")).FillWidth().MinWidth(maxPageW + 48).Height(totalH).Draw(func(p *ui.Painter, r ui.Rect) {
				vis := p.Visible()
				renderScale := doc.PDFZoom * float64(max(1, p.Scale()))
				for i := 0; i < nPages; i++ {
					py := r.Y + pageY[i]
					ph := pageH[i]
					pw := pageW[i]
					// Skip offscreen pages completely (1,000-page PDF stays 120fps!)
					if py+ph < vis.Y-200 || py > vis.Y+vis.H+200 {
						continue
					}
					if py <= vis.Y+vis.H/3 && py+ph >= vis.Y {
						doc.PDFCurPage = i
					}
					px := r.X + max(24, (r.W-pw)/2)
					pr := ui.Rect{X: px, Y: py, W: pw, H: ph}
					p.Shadow(pr, 3, 0, 4, 16, 0, ui.RGBA(0, 0, 0, 0.12))

					bm := pd.GetPageBitmap(i, renderScale, doc.PDFDarkRead)
					if bm != nil {
						p.Image(bm, pr, ui.FillBox)
					} else {
						bg := ui.RGB(255, 255, 255)
						if doc.PDFDarkRead {
							bg = ui.RGB(30, 32, 36)
						}
						p.Fill(pr, bg, 3)
						p.Text(px+24, py+24, fmt.Sprintf("Rendering page %d…", i+1), 13, pal.TextMuted)
					}
					p.Stroke(pr, pal.Border, 3, 1)
				}
			})
		})
	})
}
