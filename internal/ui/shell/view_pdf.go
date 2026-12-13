package shell

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/lgqfhwy/silkpane/internal/theme"
)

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

	var nPages, curPage int
	var scale float64
	var autoScales bool
	if nativeReady {
		if doc.PDFFindQuery != doc.PDFNative.searchApplied {
			a.pdfHost.startSearch(doc.PDFNative, doc.PDFFindQuery)
		}
		nPages = doc.PDFNative.pageCount
		curPage = doc.PDFNative.savedPage
		scale = max(0.01, doc.PDFNative.savedScale)
		autoScales = doc.PDFNative.savedAutoScales
	} else {
		if !fallbackPDFHasDoc(doc) {
			return
		}
		if doc.PDFZoom < 0.25 {
			doc.PDFZoom = 1.0
		}
		nPages = fallbackPDFPageCount(doc)
		curPage = doc.PDFCurPage
		scale = doc.PDFZoom
	}

	ui.Column(c).Grow(1).FillWidth().Background(pal.DeskBg).Children(func() {
		findFocused := false
		// Minimal PDF control bar: page indicator, zoom controls, search.
		ui.Row(c).FillWidth().Padding(5, 14).Gap(6).AlignItems(ui.Center).
			Background(pal.HeaderBg).BorderWidth(0, 0, 1, 0).BorderColor(pal.Border).Children(func() {
			pageNum := 0
			if nPages > 0 {
				pageNum = min(nPages, curPage+1)
			}
			ui.Textf(c, "Page %d / %d", pageNum, nPages).FontSize(12.5).Bold().TextColor(pal.Text)
			ui.Box(c).Width(1).Height(16).Background(pal.Border).Margin(0, 4)

			if ui.Button(c.Key("pdf-zm"), "−").Padding(2, 8).Clicked() {
				a.PDFZoomOut()
			}
			ui.Textf(c, "%.0f%%", scale*100).FontSize(12).TextColor(pal.TextMuted)
			if ui.Button(c.Key("pdf-zp"), "+").Padding(2, 8).Clicked() {
				a.PDFZoomIn()
			}
			fitBtn := ui.Button(c.Key("pdf-fit"), "Fit Width").Padding(2, 8)
			if autoScales {
				fitBtn.Background(pal.AccentSoft)
			}
			if fitBtn.Clicked() {
				a.PDFFitWidth()
			}

			ui.Box(c).Grow(1)

			if nativeReady {
				inp := ui.TextInput(c.Key("pdf-find"), &doc.PDFFindQuery).
					Label("Find in PDF").Search().Placeholder("Search… (⌘F)").Width(200)
				if doc.PDFFindFocus {
					inp.Focus()
					doc.PDFFindFocus = false
				}
				findFocused = inp.Focused()
				if findFocused && c.Shortcut(0, ui.KeyEscape) {
					doc.PDFFindQuery = ""
					a.pdfHost.clearSearch(doc.PDFNative)
					a.pdfHost.focusPDF(a.Win)
				}
				if inp.Submitted() {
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
					if ui.Button(c.Key("pdf-fprev"), "↑").Padding(2, 6).Disabled(cnt == 0).Clicked() {
						a.pdfHost.stepMatch(doc.PDFNative, -1)
					}
					if ui.Button(c.Key("pdf-fnext"), "↓").Padding(2, 6).Disabled(cnt == 0).Clicked() {
						a.pdfHost.stepMatch(doc.PDFNative, 1)
					}
					if ui.Button(c.Key("pdf-fclr"), "×").Padding(2, 6).Clicked() {
						doc.PDFFindQuery = ""
						a.pdfHost.clearSearch(doc.PDFNative)
					}
				}
			}
		})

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

		if nativeReady {
			a.renderNativePDFView(c)
			return
		}

		a.renderPDFBitmapCanvas(c, doc, pal)
	})
}
