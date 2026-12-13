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

func (a *App) titleTools(c *ui.Context, d *TabDoc, p theme.Palette, left, height float32) float32 {
	if d == nil || d.Kind == KindMarkdown || d.Kind == KindImage {
		return 0
	}
	compact := a.compact
	group := ui.Row(c.Key("view-tools")).Absolute().Left(left).Top(0).Height(height).Gap(2).AlignItems(ui.Center)
	group.Children(func() {
		tool := func(label string) {
			if quiet(c, p, label, label, d.tools).Role(ui.RoleToggleButton).Checked(d.tools).Clicked() {
				d.tools = !d.tools
				d.picker = ""
			}
		}
		switch d.Kind {
		case KindPDF:
			a.pdfTools(c, d, p)
		case KindWord:
			tool("Format")
		case KindExcel:
			if d.delimited() {
				tool("Table")
			} else {
				tool("Format")
			}
		case KindPPT:
			pinned := a.showSidebar && a.outlineOpen
			wide := a.paneWidth >= 940 && !a.showSidebar
			slides := pinned || d.ShowSlides || wide && !d.hideSlides
			if quiet(c, p, "Slides", "Slides", slides).Role(ui.RoleToggleButton).Checked(slides).Clicked() {
				d.finishInline(true)
				if pinned {
					a.outlineOpen = false
					a.searchOpen = false
					a.fileFilter = ""
				} else if wide {
					d.hideSlides = slides
					d.ShowSlides = false
				} else {
					d.ShowSlides = !d.ShowSlides
				}
			}
			if !compact && quiet(c, p, "+ Slide", "+ Slide", false).Clicked() {
				d.addSlide()
			}
			tool("Insert")
			if quiet(c, p, "▶ Present", "Present", false).Clicked() {
				d.finishInline(true)
				d.picker = ""
				d.Presenting = true
			}
		case KindJSON:
			for i, mode := range []string{"Source", "Tree"} {
				if quiet(c, p, mode, mode, d.JSONViewMode == i).Clicked() {
					d.JSONViewMode = i
					d.focusEditor = i == 0
				}
			}
			if !compact && d.tableReady() && quiet(c, p, "Open as Sheet", "Table", false).Clicked() {
				a.jsonSheet(d)
			}
			tool("More")

		}
	})
	return group.Bounds().W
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
