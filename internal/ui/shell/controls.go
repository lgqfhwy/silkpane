package shell

import (
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/silkpane/internal/theme"
)

const readingWidth float32 = 760
const bodySize float32 = 16
const leading float32 = 1.7

var headingSizes = [6]float32{28, 22, 18, 17, 16, 16}

func quiet(c *ui.Context, p theme.Palette, label, caption string, active bool) ui.Element {
	b := chromeButton(c.Key(label), p, label).PaddingX(7).KeepFocus()
	ink := p.TextMuted
	if active {
		b.Background(p.Surface)
		ink = p.Text
	}
	b.Children(func() { ui.Text(c, caption).FontSize(12).FontWeight(500).SingleLine().TextColor(ink) })
	return b
}

func (d *TabDoc) delimited() bool {
	switch strings.ToLower(filepath.Ext(d.filename())) {
	case ".csv", ".tsv":
		return true
	}
	return false
}

func (a *App) svgMenu(m *ui.Menu, d *TabDoc) {
	label := "Edit SVG Source"
	if d.picture == nil {
		label = "Preview SVG"
	}
	if m.Item(label).Chosen() {
		if err := d.toggleSVG(); err != nil {
			a.fail(err.Error())
		}
		a.refreshWindow()
	}
}

const (
	actualSize   = "Actual Size"
	fitWidth     = "Fit to Width"
	actualPixels = "Actual Pixels"
	fitWindow    = "Fit to Window"
	gridLabel    = "Transparency Grid"
)

func (d *TabDoc) canFindPDF() bool {
	return d != nil && d.Kind == KindPDF && d.PDFNative != nil && !d.PDFNative.locked && d.PDFNative.pageCount > 0
}

func (d *TabDoc) canZoom() bool {
	if d == nil {
		return false
	}
	switch d.Kind {
	case KindPDF:
		return d.canFindPDF() || fallbackPDFUnlocked(d) && fallbackPDFPageCount(d) > 0
	case KindImage:
		return d.picture != nil && d.picture.src != nil
	}
	return false
}

// Compute overflow from the measured title layout, including the filename
// and window buttons. Both the title bar and the command palette use it.
type moreActions uint16

const (
	moreTools moreActions = 1 << iota
	moreCount
	moreNavigation
	morePresent
	moreSlides
	morePages
	moreZoom
	moreSidebar
)

func (d *TabDoc) overflow(shortcut, sidebar bool) moreActions {
	var actions moreActions
	if !sidebar {
		actions |= moreSidebar
	}
	switch d.Kind {
	case KindWord, KindExcel:
		if d.Kind == KindWord {
			actions |= moreCount
		}
		if !shortcut {
			actions |= moreTools
		}
		if d.hasOutline() {
			actions |= moreNavigation
		}
	case KindPPT:
		actions |= moreSlides
		if !shortcut {
			actions |= morePresent
		}
	case KindPDF, KindImage:
		if d.canZoom() {
			actions |= moreZoom
			if d.Kind == KindPDF && !shortcut {
				actions |= morePages
			}
		}
	}
	return actions
}

func (a *App) fileViewMenu(m *ui.Menu, d *TabDoc) {
	if d.localVideo() && d.video.err == nil {
		m.Separator()
		if m.Item("Open in default player").Chosen() {
			a.externalVideo(d)
		}
	}
	if (d.Kind == KindImage || d.Kind == KindCode && d.Editor != nil) && pictureExt(d.Path) == "svg" {
		m.Separator()
		a.svgMenu(m, d)
	}
	if d.Kind == KindCode {
		m.Separator()
		if m.Item(changeLanguage).Trailing(d.CodeLang).Chosen() {
			a.chooseLanguage(d)
		}
		if d.Editor != nil && m.Item("Soft Wrap").Checked(d.Editor.SoftWrap).Chosen() {
			d.Editor.SoftWrap = !d.Editor.SoftWrap
		}
	}
	if (d.Kind == KindMarkdown || d.Kind == KindCode) && d.hasOutline() {
		m.Separator()
		a.navigationItem(m)
	}
}

func (a *App) navigationItem(m *ui.Menu) {
	if m.Item("Document Navigation").Chosen() {
		a.showOutlineSidebar()
	}
}

func (d *TabDoc) toolLabel() string {
	if d.delimited() {
		return "Table"
	}
	return "Format"
}

func (d *TabDoc) toggleTools() {
	d.tools = !d.tools
	d.picker = ""
}

func (d *TabDoc) present() {
	d.finishInline(true)
	d.picker = ""
	d.Presenting = true
}

func (a *App) slideMenuItem(m *ui.Menu, d *TabDoc) {
	pinned := a.showSidebar && a.outlineOpen
	wide := a.paneWidth >= 940 && !a.showSidebar
	slides := pinned || d.ShowSlides || wide && !d.hideSlides
	if m.Item("Slides").Checked(slides).Chosen() {
		d.finishInline(true)
		if pinned {
			a.outlineOpen, a.searchOpen = false, false
			a.fileFilter = ""
		} else if wide {
			d.hideSlides = slides
			d.ShowSlides = false
		} else {
			d.ShowSlides = !d.ShowSlides
		}
	}
}

func (a *App) moreMenu(m *ui.Menu, d *TabDoc) {
	items := a.more
	if items&moreCount != 0 && m.Item("Word Count").Chosen() {
		a.wordCountOpen = true
	}
	if items&moreTools != 0 && m.Item(d.toolLabel()).Checked(d.tools).Chosen() {
		d.toggleTools()
	}
	if items&moreNavigation != 0 {
		if items&(moreCount|moreTools) != 0 {
			m.Separator()
		}
		a.navigationItem(m)
	}
	if items&morePresent != 0 && m.Item("Present").Chosen() {
		d.present()
	}
	if items&moreSlides != 0 {
		a.slideMenuItem(m, d)
		if !(a.showSidebar && a.outlineOpen) && m.Item("Pin Slides to Sidebar").Chosen() {
			a.showOutlineSidebar()
		}
		m.Separator()
		if m.Item("Insert").Checked(d.tools).Chosen() {
			d.toggleTools()
		}
		if m.Item("New Slide").Chosen() {
			d.addSlide()
		}
	}
	if items&morePages != 0 && m.Item("Pages").Checked(a.showSidebar && a.outlineOpen).Chosen() {
		a.togglePages()
	}
	if items&moreZoom != 0 {
		if d.Kind == KindPDF {
			a.zoomMenu(m, actualSize, fitWidth)
			if a.Win != nil && d.canFindPDF() && m.Item("Find…").Shortcut(ui.Cmd, ui.KeyF).Chosen() {
				a.PDFFind()
			}
		} else {
			a.zoomMenu(m, actualPixels, fitWindow)
			if m.Item(gridLabel).Checked(d.picture.grid).Chosen() {
				d.picture.grid = !d.picture.grid
			}
		}
	}
	if items&moreSidebar != 0 && m.Item("Toggle Sidebar").Checked(a.showSidebar).Shortcut(ui.Cmd|ui.Shift, ui.KeyL).Chosen() {
		a.ToggleSidebar()
	}
}

func (a *App) zoomMenu(m *ui.Menu, actual, fit string) {
	if m.Item("Zoom In").Shortcut(ui.Cmd, ui.KeyEqual).Chosen() {
		a.Zoom(ui.KeyEqual)
	}
	if m.Item("Zoom Out").Shortcut(ui.Cmd, ui.KeyMinus).Chosen() {
		a.Zoom(ui.KeyMinus)
	}
	if m.Item(actual).Shortcut(ui.Cmd, ui.Key0).Chosen() {
		a.Zoom(ui.Key0)
	}
	if m.Item(fit).Shortcut(ui.Cmd, ui.Key9).Chosen() {
		a.Zoom(ui.Key9)
	}
}
