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

func (d *TabDoc) hasMoreActions() bool {
	switch d.Kind {
	case KindImage:
		return pictureExt(d.Path) == "svg" || d.picture != nil && d.picture.src != nil
	case KindVideo:
		return isVideoPath(d.Path)
	case KindPDF:
		_, total := d.pdfPages()
		return total > 0 || d.hasOutline()
	}
	return d.Kind != KindMarkdown
}

func (a *App) viewMenu(m *ui.Menu, d *TabDoc, hasItems bool) {
	section := func() {
		if hasItems {
			m.Separator()
		}
		hasItems = true
	}
	if d.Kind == KindVideo && isVideoPath(d.Path) {
		section()
		if m.Item("Open in default player").Chosen() {
			a.externalVideo(d)
		}
	}
	if (d.Kind == KindImage || d.Kind == KindCode && d.Editor != nil) && pictureExt(d.Path) == "svg" {
		section()
		a.svgMenu(m, d)
	}
	if d.Kind == KindCode {
		section()
		if m.Item(changeLanguage).Trailing(d.CodeLang).Chosen() {
			a.chooseLanguage(d)
		}
		if d.Editor != nil && m.Item("Soft Wrap").Checked(d.Editor.SoftWrap).Chosen() {
			d.Editor.SoftWrap = !d.Editor.SoftWrap
		}
	}
	if d.Kind == KindPPT {
		section()
		if m.Item("New Slide").Chosen() {
			d.addSlide()
		}
	}
	if d.hasOutline() {
		section()
		if m.Item("Document Navigation").Chosen() {
			a.showOutlineSidebar()
		}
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

// Non-Markdown documents also expose their title bar shortcuts in More.
func (a *App) moreMenu(m *ui.Menu, d *TabDoc) {
	hasItems := false
	tools := func(label string) {
		if m.Item(label).Checked(d.tools).Chosen() {
			d.toggleTools()
		}
	}
	switch d.Kind {
	case KindWord, KindExcel:
		hasItems = true
		if d.Kind == KindWord && m.Item("Word Count").Chosen() {
			a.wordCountOpen = true
		}
		tools(d.toolLabel())
		if d.delimited() && m.Item("Save as XLSX…").Chosen() {
			a.SaveActive(true)
		}
	case KindPPT:
		hasItems = true
		if m.Item("Present").Chosen() {
			d.present()
		}
		a.slideMenuItem(m, d)
		tools("Insert")
	case KindPDF:
		if _, n := d.pdfPages(); n > 0 {
			hasItems = true
			if m.Item("Pages").Checked(a.showSidebar && a.outlineOpen).Chosen() {
				a.togglePages()
			}
			a.zoomMenu(m, "Actual Size", "Fit to Width")
			if d.PDFNative != nil && m.Item("Find…").Shortcut(ui.Cmd, ui.KeyF).Chosen() {
				a.PDFFind()
			}
		}
	case KindImage:
		if v := d.picture; v != nil && v.src != nil {
			hasItems = true
			a.zoomMenu(m, "Actual Pixels", "Fit to Window")
			if m.Item("Transparency Grid").Checked(v.grid).Chosen() {
				v.grid = !v.grid
			}
		}
	}
	a.viewMenu(m, d, hasItems)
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
