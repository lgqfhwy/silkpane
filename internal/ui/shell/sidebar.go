package shell

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	mdeng "github.com/lgqfhwy/silkpane/internal/engine/markdown"
	"github.com/lgqfhwy/silkpane/internal/theme"
)

const (
	fileRowHeight     = 32
	sidebarButtonSize = 26
)

func (a *App) renderSidebar(c *ui.Context, doc *TabDoc, pal theme.Palette, barH float32) {
	if !doc.hasOutline() {
		a.outlineOpen = false
	}
	if a.searchOpen && !a.palette.Open && c.Shortcut(0, ui.KeyEscape) {
		a.toggleSidebarSearch()
	}
	pal.Text, pal.TextMuted = ui.RGB(51, 51, 51), ui.RGB(119, 119, 119)
	pal.Border = ui.RGB(233, 233, 233)
	divider := ui.RGB(234, 234, 234)
	panel := ui.Column(c.Key("sidebar")).Label("Files sidebar").FillHeight().Shrink(0).Clip().PaddingRight(1).Background(pal.SidebarBg)
	controls := doc == nil || doc.Kind != KindMarkdown || panel.Hovered() || panel.FocusWithin() || c.Preferences().NoHover || a.searchOpen || a.folderMenuOpen
	panel.Children(func() {
		ui.Row(c).Label("Sidebar title bar").FillWidth().Height(barH).Shrink(0).DragWindow()
		ui.Row(c.Key("files-header")).Label("Sidebar header").FillWidth().Height(34).Shrink(0).Center().DragWindow().Children(func() {
			if a.searchOpen {
				a.renderSearch(c, pal)
				return
			}
			title, action, icon := "FILES", "Switch to Outline", iconOutline
			if a.outlineOpen {
				title, action, icon = "OUTLINE", "Switch to Files", iconTree
				if a.flatFiles {
					icon = iconList
				}
			}
			ui.Text(c, title).SingleLine().FontSize(12).FontWeight(500).TextColor(pal.Text)
			if !controls {
				return
			}
			if doc.hasOutline() {
				toggle := sidebarButton(c.Key("mode"), pal, action).Absolute().Left(10).Top(4)
				toggle.Children(func() { sidebarIcon(c, icon, pal.Text) })
				if toggle.Clicked() {
					a.outlineOpen = !a.outlineOpen
					a.searchOpen = false
					a.fileFilter = ""
				}
			}
			label := "Toggle file search"
			if a.outlineOpen {
				label = "Toggle outline search"
			}
			search := sidebarButton(c.Key("search-toggle"), pal, label).Absolute().Right(10).Top(4).
				Role(ui.RoleToggleButton).Checked(a.searchOpen)
			if !a.outlineOpen {
				search.KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyF)
			}
			search.Children(func() { sidebarIcon(c, iconSearch, pal.Text) })
			if search.Clicked() {
				a.toggleSidebarSearch()
			}
		})
		if a.outlineOpen && doc != nil && doc.Kind == KindPPT && !a.searchOpen {
			if doc.SlideImages == nil {
				doc.SlideImages = map[string]*ui.Bitmap{}
			}
			doc.ShowSlides = false
			a.renderSlideStrip(c, doc, pal, false)
		} else if a.outlineOpen {
			a.renderOutline(c, doc, pal, a.fileFilter, false)
		} else {
			a.renderFiles(c, doc, pal)
		}
		if controls && !a.outlineOpen && !a.searchOpen {
			a.renderWorkspaceFooter(c, pal)
		}

		// Overlay the hit target so tree rows and the footer meet the one-DIP hairline.
		handle := ui.Box(c.Key("sidebar-divider")).Absolute().Right(0).Top(0).Bottom(0).Width(4).
			Label("Resize sidebar").Cursor(ui.CursorResizeEW).BorderWidth(0, 1, 0, 0).BorderColor(divider)
		dx, _, held := handle.Dragged()
		if held {
			if !a.resizing {
				a.dragWidth = a.sidebarWidth
			}
			a.dragWidth += dx
			a.sidebarWidth = min(500, max(180, a.dragWidth))
		}
		a.resizing = held
	})
	panel.Width(a.sidebarWidth)
}

func (a *App) renderSearch(c *ui.Context, pal theme.Palette) {
	ui.Row(c.Key("file-search")).Fill().Padding(0, 10).AlignItems(ui.Center).Children(func() {
		back := sidebarButton(c.Key("back"), pal, "Close Search")
		back.Children(func() { sidebarIcon(c, iconBack, pal.Text) })
		if back.Clicked() {
			a.toggleSidebarSearch()
		}
		label := "Search files"
		if a.outlineOpen {
			label = "Search outline"
		}
		input := ui.TextInputBase(c.Key("query"), &a.fileFilter).Label(label).Search().Placeholder(label+"…").
			Grow(1).Width(0).Height(26).FontSize(12.5).TextColor(pal.Text).PlaceholderColor(pal.TextMuted).
			BorderWidth(0, 0, 1, 0).BorderColor(pal.Border).FocusRing(false).AutoFocus()
		a.filterFocused = input.Focused()
		if a.filterFocused {
			input.BorderColor(pal.Accent)
		}
		if !a.outlineOpen {
			option := func(label, glyph string, on *bool) {
				b := sidebarButton(c.Key(label), pal, label).KeepFocus().Role(ui.RoleToggleButton).Checked(*on).Size(20, 22)
				if *on {
					b.Background(pal.FileSelection)
				}
				b.Children(func() { ui.Text(c, glyph).SingleLine().FontSize(11).TextColor(pal.Text) })
				if b.Clicked() {
					*on = !*on
					input.Focus()
				}
			}
			option("Case Sensitive", "Aa", &a.searchOptions.caseSensitive)
			option("Whole Word", "ab", &a.searchOptions.wholeWord)
			option("RegExp", ".*", &a.searchOptions.regex)
		}
		if a.fileFilter != "" && sidebarAction(c.Key("clear"), pal, "Clear Search", "×").KeepFocus().Width(20).Clicked() {
			a.fileFilter = ""
			input.Focus()
		}
	})
}

func fileRow(c *ui.Context, pal theme.Palette, e *fsEntry, depth int, active, dirty bool) ui.Element {
	label := e.Name
	if dirty {
		label += " •"
	}
	ink := pal.TextMuted
	indent := float32(16)
	if depth > 0 {
		indent = float32(24 + 14*(depth-1))
	}
	row := ui.ButtonBase(c).KeepFocus().Role(ui.RoleTreeItem).Label(label).AccessSelected(active).
		FillWidth().Height(fileRowHeight).Shrink(0).Justify(ui.Start).AlignItems(ui.Center).
		Padding(0, 26, 0, indent).Clip().Cursor(ui.CursorPointer)
	if active {
		ink = pal.Text
	}
	styleSidebarRow(row, pal, active)
	row.Children(func() {
		if depth > 0 {
			caret := ui.Box(c).Size(8, 8).Shrink(0)
			if e.IsDir {
				caret.Draw(func(p *ui.Painter, r ui.Rect) {
					var path ui.Path
					if e.Expanded {
						path.MoveTo(r.X, r.Y+1.5).LineTo(r.X+8, r.Y+1.5).LineTo(r.X+4, r.Y+6.5)
					} else {
						path.MoveTo(r.X, r.Y).LineTo(r.X+5, r.Y+4).LineTo(r.X, r.Y+8)
					}
					p.FillPath(path.Close(), ink)
				})
			}
		}
		icon := iconPage
		if e.IsDir {
			icon = iconFolder
		}
		ui.Box(c).Size(13, 14).Shrink(0).MarginRight(5).AlignItems(ui.Start).Justify(ui.Center).Children(func() { sidebarIcon(c, icon, ink) })
		ui.Text(c, label).SingleLine().FontSize(13.5).FontWeight(400).TextColor(ink)
	})
	return row
}

func styleSidebarRow(row ui.Element, pal theme.Palette, active bool) {
	if active {
		row.Draw(func(p *ui.Painter, r ui.Rect) {
			r.Y += 1
			r.H = 29
			p.Fill(r, pal.FileSelection, 0)
			r.W = 4
			p.Fill(r, pal.FileMarker, 0)
		})
	} else if row.Hovered() {
		row.Background(pal.Surface)
	}
}

func sidebarButton(c *ui.Context, pal theme.Palette, label string) ui.Element {
	return chromeButton(c, pal, label).Size(sidebarButtonSize, sidebarButtonSize)
}

func chromeButton(c *ui.Context, pal theme.Palette, label string) ui.Element {
	b := ui.ButtonBase(c).Label(label).Tooltip(label).Height(24).Shrink(0).Center().Radius(3).Cursor(ui.CursorPointer)
	if b.Hovered() {
		b.Background(pal.Surface)
	}
	return b
}

func sidebarAction(c *ui.Context, pal theme.Palette, label, glyph string) ui.Element {
	b := sidebarButton(c, pal, label)
	b.Children(func() { ui.Text(c, glyph).SingleLine().FontSize(15).TextColor(pal.TextMuted) })
	return b
}

func sidebarHint(c *ui.Context, pal theme.Palette, s string) {
	ui.Text(c, s).Padding(6, 14).FontSize(12).TextColor(pal.TextMuted)
}

func (a *App) renderFiles(c *ui.Context, doc *TabDoc, pal theme.Palette) {
	query := a.fileFilter
	w := &a.files
	w.setFilter(query, a.searchOptions)
	var docs []*TabDoc
	for _, d := range a.tabs {
		if !a.inWorkspace(d.Path) && w.matchesName(d.filename()) {
			docs = append(docs, d)
		}
	}
	if len(docs) > 0 {
		sidebarHint(c, pal, "Open Documents")
		list := ui.List(c.Key("open-documents"), nil, len(docs)).FillWidth().ItemKey(func(i int) any { return docs[i].ID })
		if a.files.root == nil {
			list.Grow(1).PaddingBottom(footerHeight)
		} else {
			list.Height(float32(min(3, len(docs)) * fileRowHeight)).Shrink(0)
		}
		list.Rows(func(row ui.ListRow) {
			d := docs[row.Index]
			if fileRow(row.Context, pal, &fsEntry{Name: d.filename()}, 0, doc == d, d.Dirty).Clicked() {
				a.activeIdx = slices.Index(a.tabs, d)
			}
		})
		if a.files.root != nil {
			ui.Box(c).Height(1).AlignSelf(ui.Stretch).Margin(6, 14).Background(pal.Border)
		}
	}
	if w.root != nil {
		wake := c.Services().Invalidate
		rows := w.visible(wake)
		listKey := "workspace-tree"
		if a.flatFiles || query != "" {
			listKey = "workspace-list"
			rows = w.filtered(wake)
		}
		if w.err != nil {
			sidebarHint(c, pal, "Could not read folder")
		}
		if len(rows) == 0 && w.err == nil {
			switch {
			case query != "" && w.search == nil && len(docs) == 0:
				sidebarHint(c, pal, "No matching files")
			case query == "" && w.index != nil:
				sidebarHint(c, pal, "Empty folder")
			}
		}
		ui.List(c.Key(listKey), nil, len(rows)).Label("Workspace files").FillWidth().Grow(1).PaddingBottom(footerHeight).
			ItemKey(func(i int) any { return rows[i].Path }).Rows(func(row ui.ListRow) {
			e := rows[row.Index]
			if a.flatFiles && !w.order.mixed && query == "" {
				dir := filepath.Dir(e.Path)
				if row.Index == 0 || dir != filepath.Dir(rows[row.Index-1].Path) {
					group, _ := filepath.Rel(a.workspaceRoot, dir)
					if group == "." {
						group = filepath.Base(dir)
					}
					sidebarHint(row.Context, pal, group)
				}
			}
			depth := e.Depth
			if query != "" || a.flatFiles {
				depth = 0
			}
			active := doc != nil && e.Path == doc.Path
			item := fileRow(row.Context, pal, e, depth, active, active && doc.Dirty).Tooltip(e.Path)
			if e.IsDir {
				item.Expanded(e.Expanded)
			}
			if item.Clicked() {
				if e.IsDir {
					w.toggle(e)
				} else {
					a.openPath(e.Path, item.ClickModifiers()&ui.Cmd == 0)
				}
			}
		})
	} else if len(docs) == 0 {
		if query != "" {
			sidebarHint(c, pal, "No matching files")
		}
		ui.Box(c).Grow(1)
	}
}

func (d *TabDoc) hasOutline() bool {
	if d == nil {
		return false
	}
	switch d.Kind {
	case KindMarkdown:
		return d.Editor != nil
	case KindCode:
		return d.Editor != nil && d.CodeLang != plainText && d.CodeLang != "JSON" && d.CodeLang != "HTML"
	case KindWord:
		return d.WordRT != nil
	case KindExcel:
		return d.Workbook != nil && !d.delimited()
	case KindPPT:
		return d.Deck != nil
	case KindPDF:
		return d.canZoom()
	}
	return false
}

func (d *TabDoc) outlineHeadings() []mdeng.Heading {
	if !d.hasOutline() {
		return nil
	}
	var version uint64
	if d.Editor != nil {
		version = d.Editor.Buffer.Version()
	} else if d.WordRT != nil {
		version = d.WordRT.Version()
	}
	if d.headings != nil && d.navVersion == version {
		return d.headings
	}
	d.navVersion = version
	d.headings = []mdeng.Heading{}
	add := func(i, level int, name string) {
		if name = strings.TrimSpace(name); name != "" {
			d.headings = append(d.headings, mdeng.Heading{Line: i, Level: level, Text: name})
		}
	}
	switch d.Kind {
	case KindMarkdown:
		d.headings = append(d.headings, mdeng.ExtractOutline(d.Editor.Buffer.String())...)
	case KindWord:
		for pos, p := range d.WordRT.Text().Paragraphs() {
			if p.Style.Heading == 0 {
				continue
			}
			var name strings.Builder
			for _, r := range p.Runs {
				name.WriteString(r.Text)
			}
			add(pos, p.Style.Heading, name.String())
		}
	case KindExcel:
		for i, s := range d.Workbook.Sheets {
			if !s.Hidden {
				add(i, 1, s.Name)
			}
		}
	case KindPPT:
		for i := range d.Deck.Slides {
			add(i, 1, fmt.Sprintf("Slide %d", i+1))
		}
	case KindPDF:
		n := fallbackPDFPageCount(d)
		if d.PDFNative != nil {
			n = d.PDFNative.pageCount
		}
		for i := range n {
			add(i, 1, fmt.Sprintf("Page %d", i+1))
		}
	case KindCode:
		for i := range d.Editor.Buffer.LineCount() {
			line := strings.TrimSpace(d.Editor.Buffer.Line(i))
			for _, prefix := range []string{"func ", "type ", "class ", "function ", "def ", "fn ", "struct ", "interface ", "export function ", "async def "} {
				if strings.HasPrefix(line, prefix) {
					add(i, 1, strings.TrimSuffix(line, "{"))
					break
				}
			}
		}
	}
	return d.headings
}

func (d *TabDoc) navigationPosition() int {
	switch d.Kind {
	case KindWord:
		_, at := d.WordRT.Selection()
		return at
	case KindPPT:
		return d.SlideIdx
	case KindExcel:
		return d.SheetIdx
	case KindPDF:
		if d.PDFNative != nil {
			return d.PDFNative.savedPage
		}
		return d.PDFCurPage
	}
	return d.Editor.CursorPos().Line
}

func (a *App) navigate(d *TabDoc, i int) {
	switch d.Kind {
	case KindWord:
		d.WordRT.SetSelection(i, i)
		d.focusEditor = true
	case KindExcel:
		d.switchSheet(i)
	case KindPPT:
		d.selectSlide(i)
	case KindPDF:
		if d.PDFNative != nil {
			a.pdfHost.goPage(i)
		} else if i < len(d.pageOffsets) {
			d.PDFScroll.Y = max(0, d.pageOffsets[i]-12)
		}
	default:
		if d.Kind == KindMarkdown && d.MDMode == mdReading {
			d.revealMarkdownLine(i)
			break
		}
		d.Editor.GoTo(editor.Pos{Line: i})
		first, last := d.Editor.VisibleLines()
		if d.Editor.FitContent && (i <= first || i >= last) {
			d.pageScroll.Y = float32(d.Editor.LineTop(i))
		}
	}
	a.outlinePopoverOpen = false
}

func (a *App) showOutlineSidebar() {
	a.outlinePopoverOpen = false
	a.showSidebar, a.outlineOpen = true, true
	a.searchOpen, a.folderMenuOpen, a.fileFilter = false, false, ""
}

func (a *App) renderOutline(c *ui.Context, doc *TabDoc, pal theme.Palette, filter string, popover bool) {
	headings := doc.outlineHeadings()
	activeLine := -1
	if len(headings) > 0 {
		caret := doc.navigationPosition()
		for _, h := range headings {
			if h.Line > caret {
				break
			}
			activeLine = h.Line
		}
		if needle := strings.ToLower(filter); needle != "" {
			headings = nil
			for _, h := range doc.headings {
				if strings.Contains(strings.ToLower(h.Text), needle) {
					headings = append(headings, h)
				}
			}
		}
	}
	if len(headings) == 0 && !popover {
		hint := "Outline is empty"
		if filter != "" {
			hint = "No matching headings"
		}
		sidebarHint(c, pal, hint)
	}
	list := ui.List(c.Key("markdown-outline"), nil, len(headings)).FillWidth()
	if popover {
		_, height := c.Size()
		// Leave room for the title bar, fixed header, list margins and window edge.
		list.Role(ui.RoleTree).MarginY(8).MaxHeight(min(440, height-max(32, c.TitleBar().Height)-80)).Shrink(0)
	} else {
		list.Grow(1)
	}
	list.Rows(func(r ui.ListRow) {
		h := headings[r.Index]
		active := h.Line == activeLine
		b := ui.ButtonBase(r.Context).Role(ui.RoleTreeItem).Label(h.Text).AccessSelected(active).KeepFocus().
			FillWidth().Justify(ui.Start).Clip().Cursor(ui.CursorPointer)
		indent := float32(14 * (h.Level - 1))
		if popover {
			b.Padding(4, 17, 4, 17+indent)
			if b.Hovered() {
				b.Background(pal.Surface)
			}
			b.Children(func() { ui.Text(r.Context, h.Text).FillWidth().FontSize(14).FixedLineHeight(22).TextColor(pal.Text) })
		} else {
			b.Height(32).Padding(0, 12, 0, 16+indent)
			styleSidebarRow(b, pal, active)
			b.Children(func() { ui.Text(r.Context, h.Text).SingleLine().FontSize(13.5).TextColor(pal.Text) })
		}
		if b.Clicked() {
			a.navigate(doc, h.Line)
		}
	})
}

func (a *App) renderWorkspaceFooter(c *ui.Context, pal theme.Palette) {
	ui.Row(c.Key("workspace-footer")).Label("Workspace footer").Absolute().Left(0).Right(1).Bottom(0).
		Height(footerHeight).AlignItems(ui.Center).Background(pal.SidebarBg).
		BorderWidth(1, 0, 0, 0).BorderColor(pal.Border).Children(func() {
		name := "Open Folder…"
		if a.workspaceRoot != "" {
			name = filepath.Base(a.workspaceRoot)
		}
		// Balance the two trailing buttons and their outer margin to center the folder name.
		folder := ui.ButtonBase(c.Key("folder")).Label(name).Grow(1).Width(0).Height(sidebarButtonSize).
			MarginLeft(2*sidebarButtonSize + 1).Center().Clip().Cursor(ui.CursorPointer)
		folder.Children(func() { ui.Text(c, name).SingleLine().FontSize(12).TextColor(pal.TextMuted) })
		more := sidebarButton(c.Key("more"), pal, "Workspace actions")
		more.Children(func() { sidebarIcon(c, iconMore, pal.TextMuted) })
		if more.Clicked() {
			a.folderMenuOpen = !a.folderMenuOpen
		}
		folder.PopoverMenuButton(a.workspaceMenu, ui.PopoverMenuButtonOptions{Open: &a.folderMenuOpen, At: ui.AnchorTopStart, Self: ui.AnchorBottomStart})
		label, icon := "Switch to File List", iconList
		if a.flatFiles {
			label, icon = "Switch to File Tree", iconTree
		}
		view := sidebarButton(c.Key("file-view"), pal, label).MarginRight(1)
		view.Children(func() { sidebarIcon(c, icon, pal.TextMuted) })
		if view.Clicked() {
			a.flatFiles = !a.flatFiles
			a.outlineOpen = false
		}
	})
}

func (a *App) workspaceMenu(m *ui.Menu) {
	if m.Item("New File").Chosen() {
		a.newWorkspaceFile()
	}
	if m.Item("Search").Shortcut(ui.Cmd|ui.Shift, ui.KeyF).Chosen() {
		a.ToggleFileSearch()
	}
	if m.Item(revealLabel()).Disabled(a.workspaceRoot == "").Chosen() {
		mygo.Shell.ShowItemInFolder(a.workspaceRoot)
	}
	if m.Item("Open Folder…").Chosen() {
		a.OpenFolderDialog()
	}
	if m.Item("Refresh Folder").Disabled(a.files.root == nil).Chosen() {
		a.refreshFiles()
	}
	m.Separator()
	if m.Item("Group By Folder").Checked(!a.files.order.mixed).Chosen() {
		a.files.order.mixed = !a.files.order.mixed
		a.refreshFiles()
	}
	for _, label := range []string{"Sort by Name", "Sort by Modification Date"} {
		date := label == "Sort by Modification Date"
		if m.Item(label).Radio(a.files.order.byDate == date).Chosen() {
			a.files.order.byDate = date
			a.refreshFiles()
		}
	}
	if len(a.recentWorkspaces) > 0 {
		m.Separator()
		m.Submenu("Recent Locations", func(m *ui.Menu) {
			for _, dir := range a.recentWorkspaces {
				if m.Item(dir).Radio(dir == a.workspaceRoot).Chosen() {
					a.OpenFolder(dir)
					return
				}
			}
		})
	}
}
