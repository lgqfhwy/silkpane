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

func (a *App) pdfTools(c *ui.Context, d *TabDoc, p theme.Palette) {
	native := d.PDFNative != nil
	n, i, z := fallbackPDFPageCount(d), d.PDFCurPage, d.PDFZoom
	if native {
		n, i, z = d.PDFNative.pageCount, d.PDFNative.savedPage, d.PDFNative.savedScale
	}
	if n < 1 {
		return
	}
	if quiet(c, p, "Pages", fmt.Sprintf("%d / %d", i+1, n), a.showSidebar && a.outlineOpen).Clicked() {
		a.showSidebar = !(a.showSidebar && a.outlineOpen)
		a.outlineOpen = a.showSidebar
		a.searchOpen = false
		a.fileFilter = ""
	}
	if quiet(c, p, "Zoom out", "−", false).Clicked() {
		a.PDFZoomOut()
	}
	if quiet(c, p, "Actual size", fmt.Sprintf("%.0f%%", z*100), false).Clicked() {
		a.PDFActualSize()
	}
	if quiet(c, p, "Zoom in", "+", false).Clicked() {
		a.PDFZoomIn()
	}
}
