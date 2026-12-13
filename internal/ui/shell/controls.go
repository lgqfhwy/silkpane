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

func (a *App) viewMenu(m *ui.Menu, d *TabDoc) {
	if (d.Kind == KindImage || d.Kind == KindCode && d.Editor != nil) && pictureExt(d.Path) == "svg" {
		m.Separator()
		a.svgMenu(m, d)
	}
	if d.Kind == KindTXT && d.Editor != nil {
		m.Separator()
		if m.Item("Line Numbers").Checked(d.lines).Chosen() {
			d.lines = !d.lines
		}
		if m.Item("Monospaced Font").Checked(d.mono).Chosen() {
			d.mono = !d.mono
		}
	}
	if (d.Kind == KindTXT || d.Kind == KindCode || d.Kind == KindHTML) && d.Editor != nil {
		if m.Item("Soft Wrap").Checked(d.SoftWrap).Chosen() {
			d.SoftWrap = !d.SoftWrap
			d.Editor.SoftWrap = d.SoftWrap
		}
	}
	if d.Kind == KindJSON {
		m.Separator()
		if m.Item("Query Path…").Chosen() {
			d.findOpen = true
			d.findFocus = true
		}
	}
	if d.Kind == KindPPT {
		m.Separator()
		if m.Item("New Slide").Chosen() {
			d.addSlide()
		}
	}
	if d.hasOutline() {
		m.Separator()
		if m.Item("Document Navigation").Chosen() {
			a.showSidebar, a.outlineOpen, a.searchOpen = true, true, false
			a.fileFilter = ""
		}
	}
	if m.Item("Command Palette…").Shortcut(ui.Cmd, ui.KeyK).Chosen() {
		a.OpenPalette()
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

func (d *TabDoc) setJSONMode(mode int) {
	d.JSONViewMode = mode
	d.focusEditor = mode == 0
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

// Every shortcut on the title bar is also reachable here in narrow windows.
func (a *App) moreMenu(m *ui.Menu, d *TabDoc) {
	tools := func(label string) {
		if m.Item(label).Checked(d.tools).Chosen() {
			d.toggleTools()
		}
	}
	if d.hasWordCount() && m.Item("Word Count").Chosen() {
		a.wordCountOpen, a.outlinePopoverOpen = true, false
	}
	switch d.Kind {
	case KindMarkdown:
		if m.Item("Outline").Chosen() {
			a.outlinePopoverOpen, a.wordCountOpen = true, false
		}
		m.Separator()
		for i, label := range []string{"Live", "Source", "Split"} {
			if m.Item(label).Checked(d.MDMode == i).Chosen() {
				d.MDMode = i
			}
		}
		if m.Item("Focus Mode").Checked(d.FocusMode).Chosen() {
			d.FocusMode = !d.FocusMode
		}
	case KindWord, KindExcel:
		tools(d.toolLabel())
		if d.delimited() && m.Item("Save as XLSX…").Chosen() {
			a.SaveActive(true)
		}
	case KindPPT:
		if m.Item("Present").Chosen() {
			d.present()
		}
		a.slideMenuItem(m, d)
		tools("Insert")
	case KindJSON:
		for i, label := range []string{"Source", "Tree"} {
			if m.Item(label).Checked(d.JSONViewMode == i).Disabled(i == 1 && !d.JSONValid).Chosen() {
				d.setJSONMode(i)
			}
		}
		if d.tableReady() && m.Item("Open as Sheet").Chosen() {
			a.jsonSheet(d)
		}
		tools("JSON Tools")
	case KindPDF:
		if _, n := d.pdfPages(); n > 0 {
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
			a.zoomMenu(m, "Actual Pixels", "Fit to Window")
			if m.Item("Transparency Grid").Checked(v.grid).Chosen() {
				v.grid = !v.grid
			}
		}
	}
	a.viewMenu(m, d)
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
