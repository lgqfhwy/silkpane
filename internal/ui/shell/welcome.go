package shell

import (
	"path/filepath"

	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/silkpane/internal/theme"
)

type welcomeGlyph uint8

const (
	glyphNewFile welcomeGlyph = iota
	glyphOpen
)

func (a *App) renderWelcomeLauncher(c *ui.Context, pal theme.Palette) {
	dragOver := a.fileDragOver

	canvas := ui.Column(c.Key("welcome-root")).Grow(1).FillWidth().Background(pal.PaperBg).
		Draw(func(p *ui.Painter, r ui.Rect) {
			if dragOver {
				inset := ui.Rect{X: r.X + 16, Y: r.Y + 8, W: max(0, r.W-32), H: max(0, r.H-24)}
				p.Fill(inset, pal.AccentSoft, 12)
				p.StrokeDashed(inset, pal.Accent.Alpha(0.55), 12, 1.5)
			}
		})

	canvas.Children(func() {
		// Poised, distraction-free optical center
		ui.Column(c.Key("welcome-stage")).Grow(1).FillWidth().Center().Padding(0, 32, 32, 32).Children(func() {
			renderWelcomeMark(c, pal)

			ui.Text(c, "Silkpane").
				MarginTop(14).
				FontSize(26).FontWeight(500).LetterSpacing(-0.5).
				TextColor(pal.Text)

			// Only two calm, unmistakable actions: New File… and Open…
			ui.Row(c.Key("welcome-actions")).MarginTop(26).Gap(10).AlignItems(ui.Center).Children(func() {
				newBtn := ui.ButtonBase(c.Key("w-new")).Label("New File…").KeepFocus().
					Row().Height(36).Padding(0, 18).Gap(8).Radius(8).AlignItems(ui.Center).Cursor(ui.CursorPointer)
				newBg := pal.Text
				if newBtn.Hovered() || a.welcomeNewOpen {
					newBg = pal.Text.Mix(pal.PaperBg, 0.14)
				}
				newBtn.Background(newBg)
				if !pal.Dark {
					newBtn.Shadow(0, 1, 4, 0, ui.RGBA(0, 0, 0, 0.08))
				}
				newBtn.PopoverMenuButton(a.welcomeNewMenu, ui.PopoverMenuButtonOptions{Open: &a.welcomeNewOpen})
				newBtn.Children(func() {
					welcomeIcon(c, glyphNewFile, 14, pal.PaperBg)
					ui.Text(c, "New File…").SingleLine().FontSize(13).FontWeight(500).TextColor(pal.PaperBg)
				})

				openBtn := ui.ButtonBase(c.Key("w-open")).Label("Open…").KeepFocus().
					Row().Height(36).Padding(0, 18).Gap(8).Radius(8).AlignItems(ui.Center).Cursor(ui.CursorPointer)
				openBg, openBorder := pal.PaperBg, pal.Border
				if openBtn.Hovered() || a.welcomeOpenMenu {
					openBg = pal.SidebarBg
					if pal.Dark {
						openBg = pal.Surface
					}
					openBorder = pal.TextMuted.Alpha(0.45)
				}
				openBtn.Background(openBg).Border(1, openBorder)
				openBtn.PopoverMenuButton(a.welcomeOpenFileMenu, ui.PopoverMenuButtonOptions{Open: &a.welcomeOpenMenu})
				openBtn.Children(func() {
					welcomeIcon(c, glyphOpen, 14, pal.TextMuted)
					ui.Text(c, "Open…").SingleLine().FontSize(13).FontWeight(500).TextColor(pal.Text)
				})
			})

			hint := "Drop a file or folder here to open"
			hintInk := pal.TextMuted.Alpha(0.65)
			if dragOver {
				hint = "Release to open in Silkpane"
				hintInk = pal.Accent
			}
			ui.Text(c, hint).MarginTop(20).SingleLine().FontSize(12).TextColor(hintInk)
		})

		// Quiet theme swatches at the bottom edge
		ui.Row(c.Key("welcome-footer")).FillWidth().Padding(0, 24, 18, 24).AlignItems(ui.Center).Justify(ui.Center).Gap(8).Children(func() {
			for _, p := range []theme.Preset{theme.Paper, theme.Newsprint, theme.Minimal, theme.Night} {
				tpal := theme.Get(p)
				swatchFill := tpal.PaperBg
				switch p {
				case theme.Newsprint:
					swatchFill = ui.RGB(238, 229, 212)
				case theme.Minimal:
					swatchFill = ui.RGB(214, 216, 222)
				}
				active := a.preset == p
				sw := ui.ButtonBase(c.Key(tpal.Name)).Label("Theme: "+tpal.Name).Tooltip("Theme: "+tpal.Name).
					Role(ui.RoleRadio).Checked(active).KeepFocus().
					Size(18, 18).Center().Radius(9).Cursor(ui.CursorPointer)
				hovered := sw.Hovered()
				sw.Draw(func(painter *ui.Painter, r ui.Rect) {
					inner := ui.Rect{X: r.X + 3, Y: r.Y + 3, W: 12, H: 12}
					if active {
						painter.Stroke(ui.Rect{X: r.X + 1, Y: r.Y + 1, W: 16, H: 16}, pal.Text.Alpha(0.55), 8, 1.2)
					} else if hovered {
						painter.Stroke(ui.Rect{X: r.X + 1, Y: r.Y + 1, W: 16, H: 16}, pal.TextMuted.Alpha(0.35), 8, 1)
					}
					painter.Fill(inner, swatchFill, 6)
					ring := tpal.TextMuted.Alpha(0.30)
					if tpal.Dark && pal.Dark {
						ring = pal.TextMuted.Alpha(0.50)
					}
					painter.Stroke(inner, ring, 6, 1)
				})
				if sw.Clicked() {
					a.SetThemePreset(p)
				}
			}
		})
	})
}

func (a *App) welcomeNewMenu(m *ui.Menu) {
	if m.Item("Markdown (.md)").Shortcut(ui.Cmd, ui.KeyT).Chosen() {
		a.NewBlank(KindMarkdown)
	}
	if m.Item("Word Document (.docx)").Chosen() {
		a.NewBlank(KindWord)
	}
	if m.Item("Spreadsheet (.xlsx)").Chosen() {
		a.NewBlank(KindExcel)
	}
	if m.Item("Presentation (.pptx)").Chosen() {
		a.NewBlank(KindPPT)
	}
	m.Separator()
	if m.Item("Plain Text (.txt)").Chosen() {
		a.NewBlank(KindTXT)
	}
	if m.Item("Source Code (.go)").Chosen() {
		a.NewBlank(KindCode)
	}
	if m.Item("JSON (.json)").Chosen() {
		a.NewBlank(KindJSON)
	}
	if m.Item("HTML (.html)").Chosen() {
		a.NewBlank(KindHTML)
	}
}

func (a *App) welcomeOpenFileMenu(m *ui.Menu) {
	if m.Item("Open File…").Shortcut(ui.Cmd, ui.KeyO).Chosen() {
		a.OpenDialog()
	}
	if m.Item("Open Folder…").Chosen() {
		a.OpenFolderDialog()
	}
	if len(a.recentWorkspaces) > 0 {
		m.Separator()
		for i, dir := range a.recentWorkspaces {
			if i >= 5 {
				break
			}
			if m.Item(filepath.Base(dir)).Chosen() {
				a.OpenFolder(dir)
			}
		}
	}
}

func renderWelcomeMark(c *ui.Context, pal theme.Palette) {
	ui.Box(c.Key("welcome-emblem")).Size(36, 36).Shrink(0).
		Draw(func(p *ui.Painter, r ui.Rect) {
			x, y := r.X, r.Y
			// Back silk pane
			back := ui.Rect{X: x + 13, Y: y + 3.5, W: 19, H: 24}
			p.Fill(back, pal.Accent.Alpha(0.13), 4)
			p.Stroke(back, pal.Accent.Alpha(0.46), 4, 1.2)

			// Front silk pane
			front := ui.Rect{X: x + 5.5, Y: y + 8.5, W: 19, H: 24}
			p.Fill(front, pal.PaperBg, 4)
			p.Stroke(front, pal.Text.Alpha(0.84), 4, 1.25)

			p.Line(front.X+4.5, front.Y+7.2, front.X+12.5, front.Y+7.2, 1.4, pal.Accent)
			p.Line(front.X+4.5, front.Y+12.2, front.X+14.5, front.Y+12.2, 1.15, pal.Text.Alpha(0.55))
			p.Line(front.X+4.5, front.Y+16.8, front.X+11.2, front.Y+16.8, 1.15, pal.Text.Alpha(0.36))
		})
}

func welcomeIcon(c *ui.Context, g welcomeGlyph, size float32, ink ui.Color) {
	ui.Box(c).Size(size, size).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
		x, y, s := r.X, r.Y, r.W
		u := s / 16.0
		px := func(v float32) float32 { return x + v*u }
		py := func(v float32) float32 { return y + v*u }

		switch g {
		case glyphNewFile:
			var page ui.Path
			page.MoveTo(px(3.5), py(2)).LineTo(px(9.5), py(2)).LineTo(px(13), py(5.5)).
				LineTo(px(13), py(14)).LineTo(px(3.5), py(14)).Close()
			p.StrokePath(page.Join(ui.RoundJoin), 1.3, ink)
			var fold ui.Path
			fold.MoveTo(px(9.5), py(2)).LineTo(px(9.5), py(5.5)).LineTo(px(13), py(5.5))
			p.StrokePath(fold.Join(ui.RoundJoin), 1.15, ink)
			p.Line(px(6), py(9.7), px(10.4), py(9.7), 1.15, ink)
			p.Line(px(8.2), py(7.5), px(8.2), py(11.9), 1.15, ink)

		case glyphOpen:
			var f ui.Path
			f.MoveTo(px(2), py(4.5)).LineTo(px(6.2), py(4.5)).LineTo(px(7.6), py(6)).
				LineTo(px(14), py(6)).LineTo(px(14), py(13)).LineTo(px(2), py(13)).Close()
			p.StrokePath(f.Join(ui.RoundJoin), 1.3, ink)
		}
	})
}
