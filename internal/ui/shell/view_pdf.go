package shell

import (
	"fmt"
	"sort"

	"github.com/egoist/mygo/ui"

	"github.com/lgqfhwy/silkpane/internal/theme"
)

// The bitmap viewer needs page geometry for scrolling and outline jumps.
// A document has fixed page sizes, so only zoom or unlocking changes it.
type pdfPageLayout struct {
	zoom                  float64
	tops, widths, heights []float32
	width, height         float32
}

func (p *pdfPageLayout) update(n int, zoom float64, size func(int) (float64, float64)) {
	if p.zoom == zoom && len(p.tops) == n {
		return
	}
	if len(p.tops) != n {
		p.tops, p.widths, p.heights = make([]float32, n), make([]float32, n), make([]float32, n)
	}
	p.zoom, p.width, p.height = zoom, 0, 28
	for i := range n {
		w, h := size(i)
		p.tops[i], p.widths[i], p.heights[i] = p.height, float32(w*zoom), float32(h*zoom)
		p.width = max(p.width, p.widths[i])
		p.height += p.heights[i] + 20
	}
	p.height += 28
}

func (p *pdfPageLayout) first(y float32) int {
	return sort.Search(len(p.tops), func(i int) bool { return p.tops[i]+p.heights[i] >= y })
}

// renderPDFView renders PDFs using the macOS native PDFView host (zoom, pinch,
// async search, native text selection & copy) on desktop macOS, and falls back
// to the portable OS-native bitmap canvas in headless tests and other OSes.
func (a *App) renderPDFView(c *ui.Context, doc *TabDoc, pal theme.Palette) {
	useNative := doc.PDFNative != nil && a.Win != nil
	if !useNative && !fallbackPDFHasDoc(doc) {
		return
	}

	isLocked := false
	if useNative {
		isLocked = doc.PDFNative.locked
	} else {
		isLocked = fallbackPDFLocked(doc)
	}

	if isLocked {
		a.pdfHost.detach()
		ui.Column(c).Grow(1).FillWidth().Center().Gap(12).Background(pal.DeskBg).Children(func() {
			ui.Text(c, "This PDF is password protected").FontSize(16).Bold().TextColor(pal.Text)
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				inp := ui.TextInput(c.Key("pdf-pass"), &doc.PDFPass).Password().Placeholder("Enter password").Width(240).AutoFocus()
				if inp.Submitted() || ui.PrimaryButton(c, "Unlock").Clicked() {
					var ok bool
					if useNative {
						ok = doc.PDFNative.Unlock(doc.PDFPass)
					} else {
						ok = fallbackPDFUnlock(doc, doc.PDFPass)
					}
					if !ok {
						c.Toast("Incorrect PDF password")
					}
					doc.PDFPass = ""
				}
			})
		})
		return
	}

	nativeReady := false
	if useNative {
		nativeReady = a.pdfHost.attach(doc.ID, doc.PDFNative, a.refreshWindow)
	}

	if nativeReady {
		if doc.PDFFindQuery != doc.PDFNative.searchApplied {
			a.pdfHost.startSearch(doc.PDFNative, doc.PDFFindQuery)
		}
	} else if !fallbackPDFHasDoc(doc) {
		return
	} else if doc.PDFZoom < .25 {
		doc.PDFZoom = 1
	}

	ui.Column(c).Grow(1).FillWidth().Background(pal.DeskBg).Children(func() {
		if nativeReady {
			a.renderNativePDFView(c)
		} else {
			a.renderPDFBitmapCanvas(c, doc, pal)
		}
		findFocused := false
		if nativeReady && doc.findOpen {
			floatingFind(c, pal).Children(func() {
				inp := ui.TextInput(c.Key("pdf-find"), &doc.PDFFindQuery).
					Label("Find in PDF").Search().Placeholder("Search…").Grow(1).Width(0)
				if doc.PDFFindFocus {
					inp.Focus()
					doc.PDFFindFocus = false
				}
				findFocused = inp.Focused()
				if inp.Submitted() && c.Modifiers()&ui.Shift != 0 {
					a.pdfHost.stepMatch(doc.PDFNative, -1)
				} else if inp.Submitted() {
					a.pdfHost.stepMatch(doc.PDFNative, 1)
				}

				if doc.PDFFindQuery != "" {
					cnt := doc.PDFNative.matchCount()
					status := "0 / 0"
					if cnt > 0 {
						status = fmt.Sprintf("%d / %d", doc.PDFNative.matchIdx+1, cnt)
					} else if doc.PDFNative.searching {
						status = "…"
					}
					ui.Text(c, status).FontSize(11.5).TextColor(pal.TextMuted)
					if quiet(c, pal, "Previous match", "↑", false).Disabled(cnt == 0).Clicked() {
						a.pdfHost.stepMatch(doc.PDFNative, -1)
					}
					if quiet(c, pal, "Next match", "↓", false).Disabled(cnt == 0).Clicked() {
						a.pdfHost.stepMatch(doc.PDFNative, 1)
					}
				}
				if quiet(c, pal, "Close search", "×", false).Clicked() || c.Shortcut(0, ui.KeyEscape) {
					doc.findOpen = false
					doc.PDFFindQuery = ""
					a.pdfHost.clearSearch(doc.PDFNative)
					a.pdfHost.focusPDF(a.Win)
				}

			})
		}

		// Keyboard shortcuts when the MyGo surface has focus (headless tests, search bar, non-macOS).
		if !a.palette.Open {
			if c.Shortcut(ui.Cmd, ui.KeyF) {
				a.PDFFind()
			} else if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyG) {
				a.PDFFindPrev()
			} else if c.Shortcut(ui.Cmd, ui.KeyG) {
				a.PDFFindNext()
			} else if !findFocused {
				switch {
				case c.Shortcut(ui.Cmd, ui.KeyEqual):
					a.PDFZoomIn()
				case c.Shortcut(ui.Cmd, ui.KeyMinus):
					a.PDFZoomOut()
				case c.Shortcut(ui.Cmd, ui.Key0):
					a.PDFActualSize()
				case c.Shortcut(ui.Cmd, ui.Key9):
					a.PDFFitWidth()
				}
			}
		}

	})
}

func (d *TabDoc) pdfPages() (page, total int) {
	if d.PDFNative != nil {
		return d.PDFNative.savedPage + 1, d.PDFNative.pageCount
	}
	return d.PDFCurPage + 1, fallbackPDFPageCount(d)
}

func (a *App) togglePages() {
	a.showSidebar = !(a.showSidebar && a.outlineOpen)
	a.outlineOpen = a.showSidebar
	a.searchOpen = false
	a.fileFilter = ""
}
