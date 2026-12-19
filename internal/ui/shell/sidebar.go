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
	if a.outlineOpen {
		a.files.setScope("")
		a.explorer.edit = nil
	}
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
			}
			ui.Text(c, title).SingleLine().FontSize(12).FontWeight(500).TextColor(pal.Text)
			if !controls {
				return
			}
			if doc.hasOutline() {
				toggle := sidebarButton(c.Key("mode"), pal, action).Absolute().Left(10).Top(4)
				toggle.Children(func() { sidebarIcon(c, icon, pal.Text) })
				if toggle.Clicked() {
					a.explorer.edit = nil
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
		if w.scope == "" && !a.inWorkspace(d.Path) && w.matchesName(d.filename()) {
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
		if a.explorer.copying {
			sidebarHint(c, pal, "Copying…")
		}
		wake := c.Services().Invalidate
		rows := w.visible(wake)
		listKey := "workspace-tree"
		search := query != "" || w.scope != ""
		if w.scope != "" {
			rel, _ := filepath.Rel(a.workspaceRoot, w.scope)
			sidebarHint(c, pal, "In "+rel)
		}
		var listState *ui.ListState
		if search {
			listKey = "workspace-search"
			rows = w.filtered(wake)
		} else {
			rows = a.editingRows(rows)
			listState = &a.explorer.list
		}
		if w.err != nil {
			sidebarHint(c, pal, "Could not read folder")
		} else if query != "" && w.search == nil && len(rows) == 0 && len(docs) == 0 {
			sidebarHint(c, pal, "No matching files")
		}
		list := ui.List(c.Key(listKey), listState, len(rows)).Label("Workspace files").FillWidth().Grow(1).PaddingBottom(footerHeight)
		if !search {
			list.Focusable().ContextMenu(func(m *ui.Menu) { a.fileMenu(c, m, w.root, false) })
			if a.explorer.focusTree {
				list.Focus()
				a.explorer.focusTree = false
			}
			if a.explorer.edit == nil && !a.explorer.copying && list.Shortcut(ui.Cmd, ui.KeyZ) {
				a.fileError(a.undoMove())
			}
		}
		list.ItemKey(func(i int) any { return rows[i].Path }).Rows(func(row ui.ListRow) {
			e := rows[row.Index]
			depth := e.Depth
			if edit := a.explorer.edit; edit != nil && e.Path == edit.original {
				a.nameRow(row.Context, e, pal)
				return
			}
			if search {
				depth = 0
			}
			active := doc != nil && e.Path == doc.Path
			item := fileRow(row.Context, pal, e, depth, active, active && doc.Dirty).Tooltip(e.Path)
			item.ContextMenu(func(m *ui.Menu) { a.fileMenu(row.Context, m, e, search) })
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
	name := "Open Folder…"
	if a.workspaceRoot != "" {
		name = filepath.Base(a.workspaceRoot)
	}
	ui.Row(c.Key("workspace-footer")).Label("Workspace footer").Absolute().Left(0).Right(1).Bottom(0).
		Height(footerHeight).Background(pal.SidebarBg).BorderWidth(1, 0, 0, 0).BorderColor(pal.Border).Children(func() {
		menu := ui.MenuBase(c.Key("folder"), &a.folderMenuOpen)
		folder := menu.Trigger.Label(name).Fill().Center().PaddingX(10).Cursor(ui.CursorPointer)
		ink := pal.TextMuted
		if folder.Hovered() || menu.Open() {
			folder.Background(pal.FileSelection)
			ink = pal.Text
		}
		folder.Children(func() {
			ui.Text(c, name).SingleLine().TruncateMiddle().FontSize(12).TextColor(ink)
		})
		menu.Popup(func(panel ui.Element) {
			// Match the sidebar's inner width, leaving a small inset on both sides.
			const inset = 5
			panel.Label("Workspace menu").AttachTo(folder, ui.AnchorTop, ui.AnchorBottom).
				Width(a.sidebarWidth-1-2*inset).MarginBottom(3).Padding(5).Radius(7).
				Background(pal.SidebarBg).Border(1, pal.Border).Shadow(0, 2, 10, 0, ui.RGBA(0, 0, 0, .11))
			a.workspaceMenu(c, menu, pal)
		})
	})
}

func (a *App) workspaceMenu(c *ui.Context, menu ui.MenuParts, pal theme.Palette) {
	heading := func(text string) {
		ui.Text(c, text).SingleLine().FontSize(12).FontWeight(500).TextColor(pal.TextMuted).Margin(3, 5, 4, 5)
	}
	divider := func() {
		ui.Box(c).FillWidth().Height(1).Shrink(0).MarginY(4).Background(pal.Border)
	}
	row := func(item ui.Element, label string) ui.Element {
		item.Label(label).Height(24).Shrink(0).FillWidth().Padding(0, 9, 0, 14).Gap(6).AlignItems(ui.Center).Radius(4)
		if item.Highlighted() && !item.IsDisabled() {
			item.Background(pal.FileSelection)
		}
		return item
	}
	action := func(label string, enabled bool) bool {
		item := row(menu.Item().Disabled(!enabled), label)
		item.Children(func() {
			ui.Text(c, label).SingleLine().FontSize(12.5).TextColor(pal.Text)
			if label == "Search" {
				item.KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyF)
				ui.Box(c).Grow(1)
				ui.Text(c, ui.ShortcutText(ui.Cmd|ui.Shift, ui.KeyF)).SingleLine().FontSize(11.5).TextColor(pal.TextMuted)
			}
		})
		return item.Clicked()
	}
	heading("Actions")
	if action("New File", true) {
		a.newWorkspaceFile()
	}
	if action("Search", true) {
		a.ToggleFileSearch()
	}
	if action(revealLabel(), a.workspaceRoot != "") {
		mygo.Shell.ShowItemInFolder(a.workspaceRoot)
	}
	if action("Open Folder…", true) {
		a.OpenFolderDialog()
	}
	if action("Refresh Folder", a.files.root != nil) {
		a.refreshFiles()
	}
	divider()
	menu.Group(func(group ui.Element) {
		group.Label("Sort").FillWidth().AlignItems(ui.Center).Gap(3).Shrink(0)
		heading("Sort")
		ui.Box(c).Grow(1)
		sortButton := func(label string, icon sidebarGlyph, selected bool) bool {
			var item ui.Element
			if icon == iconFolder {
				item = menu.CheckItem(selected)
			} else {
				item = menu.RadioItem(selected)
			}
			item.Label(label).Tooltip(label).Size(27, 24).Center().Radius(4)
			ink := pal.TextMuted
			if selected {
				item.Background(pal.AccentSoft)
				ink = pal.Accent
			}
			if item.Highlighted() {
				item.Background(pal.FileSelection)
			}
			item.Children(func() {
				sidebarIcon(c, icon, ink)
			})
			return item.Clicked()
		}
		order := &a.files.order
		if sortButton("Group By Folder", iconFolder, !order.mixed) {
			order.mixed = !order.mixed
			a.refreshFiles()
		}
		if sortButton("Sort by Name", iconSortName, !order.byDate) {
			order.byDate = false
			a.refreshFiles()
		}
		if sortButton("Sort by Modification Date", iconClock, order.byDate) {
			order.byDate = true
			a.refreshFiles()
		}
	})
	if len(a.recentWorkspaces) == 0 {
		return
	}
	divider()
	heading("Recent Locations")
	for _, dir := range a.recentWorkspaces {
		name := filepath.Base(dir)
		for _, other := range a.recentWorkspaces {
			if dir != other && filepath.Base(other) == name {
				name = dir
				break
			}
		}
		current := dir == a.workspaceRoot
		item := row(menu.RadioItem(current), name).Tooltip(dir)
		item.Children(func() {
			sidebarIcon(c, iconFolder, pal.TextMuted)
			ui.Text(c, name).SingleLine().TruncateStart().Grow(1).Width(0).FontSize(12.5).TextColor(pal.Text)
			if current {
				ui.Box(c).Size(6, 6).Radius(3).Background(pal.Accent)
			}
		})
		if item.Clicked() {
			a.OpenFolder(dir)
			return
		}
	}
}
