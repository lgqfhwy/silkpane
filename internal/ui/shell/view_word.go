package shell

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/lgqfhwy/silkpane/internal/theme"
)

func (a *App) renderWordView(c *ui.Context, doc *TabDoc, pal theme.Palette) {
	if doc.WordDoc == nil {
		return
	}
	if doc.WordRT == nil {
		doc.WordRT = richtext.NewDocument(doc.WordDoc.Text)
	}
	ui.Column(c).Height(0).Grow(1).FillWidth().Background(pal.PaperBg).Children(func() {
		if doc.tools {
			a.wordToolbar(c, doc, pal)
		}
		a.wordPaper(c, doc, pal)
	})
}

func (a *App) wordSelection(c *ui.Context, d *TabDoc, p theme.Palette, ed ui.Element, scale float32, viewport ui.Rect) {
	rt := d.WordRT
	start, end := rt.Selection()
	if start == end || a.palette.Open || a.closeDoc != nil || a.titleMenuOpen || a.moreOpen || a.filterFocused {
		return
	}
	caret, ok := rt.CaretRect()
	if !ok {
		return
	}
	r := ed.Bounds()
	x := min(max(viewport.X+4, r.X+caret.X*scale-126), viewport.X+viewport.W-260)
	top := r.Y + caret.Y*scale
	if top < viewport.Y || top > viewport.Y+viewport.H {
		return
	}
	y := top + caret.H*scale + 6
	if end < start || y+40 > viewport.Y+viewport.H {
		y = max(viewport.Y, top-42)
	}
	ui.Overlay(c, func() {
		ui.Row(c.Key("word-selection")).Absolute().Left(x).Top(y).AlignItems(ui.Center).Gap(3).Padding(5, 6).Radius(8).Background(p.PaperBg).Border(1, p.Border).Shadow(0, 3, 14, 0, ui.RGBA(0, 0, 0, .1)).Children(func() {
			f := rt.Formatting()
			action := func(id, caption string, on bool, fn func()) {
				if quiet(c, p, id, caption, on).Clicked() {
					v := rt.Version()
					fn()
					if rt.Version() != v {
						d.wordChanged()
					}
				}
			}
			action("Heading 2", "H2", f.Paragraph.Heading == 2, func() {
				if f.Paragraph.Heading == 2 {
					rt.SetHeading(0)
				} else {
					rt.SetHeading(2)
				}
			})
			action("Bold", "B", f.Bold == richtext.FormatOn, rt.ToggleBold)
			action("Italic", "I", f.Italic == richtext.FormatOn, rt.ToggleItalic)
			action("Underline", "U", f.Underline == richtext.FormatOn, rt.ToggleUnderline)
			wordLink(c, d)
			if quiet(c, p, "More formatting", "…", false).Clicked() {
				d.tools = true
				d.picker = ""
			}
		})
	})
}
