package shell

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/silkpane/internal/theme"
)

const (
	titleFont          = 12.5
	titleButton        = 24
	titleGap           = 6
	titleShortcutWidth = 72
	titleWing          = 23 // room for the page icon, or a compact edit mark and chevron
)

// Reserve both sides before revealing any controls. Only the filename is
// centered. A format change, hover or an edit never changes the width budget.
func (a *App) renderTitleBar(c *ui.Context, d *TabDoc, p theme.Palette, height, left float32) {
	right := c.TitleBar().Right + 14
	a.compact = a.paneWidth-2*max(left, right) < 560
	bar := ui.Row(c).Label("Document title bar").FillWidth().Height(height).Shrink(0).
		Background(p.PaperBg).DragWindow()
	id := 0
	if d != nil {
		id = d.ID
	}
	if a.accessoryDocID != id {
		a.accessoryDocID = id
		a.titleMenuOpen, a.moreOpen, a.wordCountOpen, a.outlinePopoverOpen = false, false, false, false
	}
	bar.Children(func() {
		reveal := c.Preferences().NoHover || bar.Hovered() || bar.FocusWithin() ||
			a.titleMenuOpen || a.moreOpen || a.wordCountOpen || a.outlinePopoverOpen
		if d == nil {
			if reveal {
				a.sidebarToggle(c, p).Absolute().Right(right).Top((height - titleButton) / 2)
			}
			return
		}

		const padding = titleWing + 12
		const minName = 96
		edge := right + 2*titleButton + titleGap
		if d.Kind == KindMarkdown {
			edge += titleButton + titleGap
		}
		// Markdown has no More menu to hold a collapsed sidebar toggle.
		sidebar := d.Kind == KindMarkdown || a.paneWidth/2-edge >= padding+minName/2
		if !sidebar {
			edge -= titleButton + titleGap
		}
		center := min(a.paneWidth/2, a.paneWidth-edge-padding-minName/2)
		limit := 2 * (min(center-left, a.paneWidth-center-edge) - padding)
		name := d.filename()
		natural, _ := c.MeasureText(0, ui.Span{Text: name, Size: titleFont, Weight: 500})
		width := min(560, max(1, limit), float32(math.Ceil(float64(natural)))+1)
		room := a.paneWidth - edge - padding - center - width/2
		shortcut := room >= titleShortcutWidth+titleGap
		if shortcut {
			room -= titleShortcutWidth + titleGap
		}
		bounds := ui.Rect{X: center - width/2, W: width, H: height}
		a.titleName(c, d, p, name, bounds, room)
		if reveal || d.Kind == KindMarkdown {
			if !reveal {
				// The view switch stays in the same spot when the other controls fade out.
				right += 2 * (titleButton + titleGap)
			}
			actions := ui.Row(c.Key("title-accessories")).Absolute().Right(right).Top(0).Bottom(0).AlignItems(ui.Center).Gap(titleGap)
			actions.Transition(ui.ElementTransition{Duration: 90 * time.Millisecond, Colors: true, Enter: &ui.Motion{}})
			actions.Children(func() {
				a.titleActions(c, d, p, shortcut && reveal, sidebar, reveal)
			})
		}
	})
}

func (a *App) titleName(c *ui.Context, d *TabDoc, p theme.Palette, name string, bounds ui.Rect, room float32) {
	detail := d.Path
	if detail == "" {
		detail = name
	}
	const edited = "— Edited"
	wing := float32(titleWing)
	if d.isEdited() {
		detail += " " + edited
		w, _ := c.MeasureText(0, ui.Span{Text: edited, Size: titleFont})
		if extra := w + 10; room >= extra {
			wing += extra
		}
	}
	b := ui.ButtonBase(c.Key("document-menu")).Label("Document actions").Tooltip(detail).KeepFocus().
		Absolute().Left(bounds.X-titleWing).Top(0).Size(bounds.W+titleWing+wing, bounds.H).
		Padding(0, wing, 0, titleWing).Center().Cursor(ui.CursorPointer)
	b.PopoverMenuButton(a.documentMenu, ui.PopoverMenuButtonOptions{Open: &a.titleMenuOpen})
	b.Children(func() {
		ui.Row(c).Absolute().Left(titleWing - 17).Top(0).Bottom(0).AlignItems(ui.Center).Children(func() {
			sidebarIcon(c, iconPage, p.TextMuted)
		})
		ui.Text(c, name).Width(bounds.W).SingleLine().TruncateMiddle().TextAlign(ui.Center).
			FontSize(titleFont).FontWeight(500).TextColor(ui.RGB(51, 51, 51))
		ui.Row(c).Absolute().Left(titleWing + bounds.W + 5).Top(0).Bottom(0).AlignItems(ui.Center).Gap(4).Children(func() {
			if d.isEdited() {
				if wing > titleWing {
					ui.Text(c, edited).SingleLine().FontSize(titleFont).TextColor(p.TextMuted)
				} else {
					ui.Box(c).Size(6, 6).Radius(3).Background(p.TextMuted)
				}
			}
			if b.Hovered() || b.FocusVisible() || a.titleMenuOpen {
				sidebarIcon(c, iconChevron, p.TextMuted)
			}
		})
	})
}

func (a *App) sidebarToggle(c *ui.Context, p theme.Palette) ui.Element {
	b := chromeButton(c.Key("toggle-sidebar"), p, "Toggle Sidebar (⌘⇧L)").Label("Toggle sidebar").Width(titleButton).KeepFocus().
		Role(ui.RoleToggleButton).Checked(a.showSidebar).KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyL)
	b.Children(func() { sidebarIcon(c, iconSidebar, p.TextMuted) })
	if b.Clicked() {
		a.ToggleSidebar()
	}
	return b
}

func (a *App) titleActions(c *ui.Context, d *TabDoc, p theme.Palette, shortcut, sidebar, reveal bool) {
	countVisible := shortcut && d.Kind == KindMarkdown && d.MDMode != mdSource
	var count ui.Element
	if countVisible {
		d.updateWordCount()
		caption := d.wordCountLabel
		if w, _ := c.MeasureText(0, ui.Span{Text: caption, Size: 11.5}); w > titleShortcutWidth-2 {
			caption = d.statValues[0]
		}
		count = accessoryText(c, p, "Word Count", caption).PaddingX(1)
		if count.Clicked() {
			a.wordCountOpen, a.outlinePopoverOpen = !a.wordCountOpen, false
		}
	} else if shortcut {
		a.titleShortcut(c, d, p)
	}

	var dots ui.Element
	if d.Kind == KindMarkdown {
		label, icon := "Reading view", iconBook
		if d.MDMode == mdReading {
			label, icon = "Edit Markdown", iconPencil
		}
		mode := chromeButton(c.Key("markdown-view"), p, label).Width(titleButton).KeepFocus()
		mode.Children(func() { sidebarIcon(c, icon, p.TextMuted) })
		if mode.Clicked() {
			a.outlinePopoverOpen, a.wordCountOpen = false, false
			d.toggleMarkdownReading()
			c.Invalidate()
		}
		if !reveal {
			return
		}
		dots = chromeButton(c.Key("title-outline"), p, "Outline").Width(titleButton).KeepFocus().HasPopup(ui.PopupTree)
		if dots.Clicked() {
			a.outlinePopoverOpen, a.wordCountOpen = !a.outlinePopoverOpen, false
		}
		dots.Expanded(a.outlinePopoverOpen)
	} else if sidebar && !d.hasMoreActions() {
		a.sidebarToggle(c, p)
		return
	} else {
		dots = chromeButton(c.Key("title-more"), p, "More").Width(titleButton).KeepFocus()
		dots.PopoverMenuButton(func(m *ui.Menu) {
			a.moreMenu(m, d)
			if !sidebar && m.Item("Toggle Sidebar").Shortcut(ui.Cmd|ui.Shift, ui.KeyL).Chosen() {
				a.ToggleSidebar()
			}
		}, ui.PopoverMenuButtonOptions{Open: &a.moreOpen, At: ui.AnchorBottomEnd, Self: ui.AnchorTopEnd})
	}
	dots.Children(func() { sidebarIcon(c, iconEllipsis, p.TextMuted) })
	if sidebar {
		a.sidebarToggle(c, p)
	}
	if !countVisible {
		count = dots
	}
	a.titlePopovers(c, d, p, count, dots)
}

func (a *App) titleShortcut(c *ui.Context, d *TabDoc, p theme.Palette) {
	switch d.Kind {
	case KindMarkdown:
		if accessoryText(c, p, "Exit Source Code Mode (⌘/)", "Live").Label("Exit Source Code Mode").Clicked() {
			d.MDMode = mdLive
		}
	case KindWord, KindExcel:
		label := d.toolLabel()
		if accessoryText(c, p, label, label).Role(ui.RoleToggleButton).Checked(d.tools).Clicked() {
			d.toggleTools()
		}
	case KindPPT:
		if accessoryText(c, p, "Present", "Present").Clicked() {
			d.present()
		}
	case KindPDF:
		page, total := d.pdfPages()
		if total > 0 && accessoryText(c, p, "Pages", fmt.Sprintf("%d / %d", page, total)).Clicked() {
			a.togglePages()
		}
	case KindImage:
		if v := d.picture; v != nil && v.src != nil {
			if accessoryText(c, p, "Toggle actual pixels", fmt.Sprintf("%.0f%%", v.zoom*v.screenScale*100)).Clicked() {
				if v.fit {
					v.zoomKey(ui.Key0)
				} else {
					v.fitWindow()
				}
			}
		}
	}
}

func accessoryText(c *ui.Context, pal theme.Palette, label, caption string) ui.Element {
	b := chromeButton(c.Key(label), pal, label).PaddingX(5).MaxWidth(titleShortcutWidth).KeepFocus()
	b.Children(func() { ui.Text(c, caption).SingleLine().TruncateMiddle().FontSize(11.5).TextColor(pal.TextMuted) })
	return b
}

func (a *App) titlePopovers(c *ui.Context, doc *TabDoc, pal theme.Palette, count, dots ui.Element) {
	if a.wordCountOpen {
		doc.updateWordCount()
		ui.Popover(c, count, &a.wordCountOpen, func() {
			ui.Column(c).Width(184).Padding(8).Gap(5).Children(func() {
				for i, label := range [...]string{"Words", "Characters", "Lines", "Reading Time"} {
					ui.Row(c.Key(label)).FillWidth().AlignItems(ui.Center).Children(func() {
						ui.Text(c, label).Grow(1).FontSize(12).TextColor(pal.TextMuted)
						ui.Text(c, doc.statValues[i]).FontSize(12).TextColor(pal.Text)
					})
				}
			})
		}).AttachTo(count, ui.AnchorBottomEnd, ui.AnchorTopEnd)
	}
	if doc.Kind == KindMarkdown && a.outlinePopoverOpen {
		ui.PopoverBase(c, dots, &a.outlinePopoverOpen, func(panel ui.Element) {
			panel.AttachTo(dots, ui.AnchorBottomEnd, ui.AnchorTopEnd).MarginTop(3).Width(300).
				Background(pal.PaperBg).Radius(4).Border(1, pal.GridLine).Shadow(0, 5, 18, 0, ui.RGBA(0, 0, 0, 0.10))
			header := ui.Row(c).FillWidth().Height(49).Shrink(0).PaddingX(19).AlignItems(ui.Center).
				BorderWidth(0, 0, 1, 0).BorderColor(pal.Surface)
			header.Children(func() {
				ui.Text(c, "Outline").FontSize(21).TextColor(pal.Text)
				pin := chromeButton(c.Key("pin-outline"), pal, "Pin Outline").KeepFocus().Width(24).Absolute().Top(1).Right(11)
				if panel.Hovered() || pin.FocusVisible() || c.Preferences().NoHover {
					pin.Children(func() { sidebarIcon(c, iconPinOutline, pal.FileMarker) })
				}
				if pin.Clicked() {
					a.showOutlineSidebar()
				}
			})
			a.renderOutline(c, doc, pal, "", true)
		})
	}
}
