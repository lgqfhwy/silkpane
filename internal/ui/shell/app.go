package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
	"github.com/egoist/mygo/ui/editor"

	"github.com/lgqfhwy/my_office/internal/engine/excel"
	"github.com/lgqfhwy/my_office/internal/engine/ppt"
	"github.com/lgqfhwy/my_office/internal/engine/word"
	"github.com/lgqfhwy/my_office/internal/theme"
)

// App owns the entire MyOffice Typora-minimal desktop workspace.
type App struct {
	uiTheme            *ui.Theme
	themePreset        theme.Preset
	pptClipboard       *ppt.Shape
	Win                *mygo.Window
	tabs               []*TabDoc
	activeIdx          int
	nextID             int
	preset             theme.Preset
	showSidebar        bool
	sidebarWidth       float32
	searchOpen         bool
	outlineOpen        bool
	flatFiles          bool
	folderMenuOpen     bool
	titleMenuOpen      bool
	accessoryDocID     int
	wordCountOpen      bool
	outlinePopoverOpen bool
	recentWorkspaces   []string
	searchOptions      searchOptions
	workspaceRoot      string
	files              workspaceTree
	fileFilter         string
	filterFocused      bool
	dragWidth          float32
	resizing           bool
	palette            command.State
	statusNote         string
}

// NewApp constructs the MyOffice application state.
func NewApp() *App {
	return &App{
		preset:       theme.Paper,
		sidebarWidth: 270,
		nextID:       1,
		palette: command.State{
			Label:       "Command Palette",
			Placeholder: "Type a command, format, or theme… (⌘K)",
		},
	}
}

// OpenPath opens a local file (from CLI args, Finder double-click, Drag & Drop, or Cmd+O).
func (a *App) OpenPath(path string) {
	a.openPath(path, false)
}

func (a *App) openPath(path string, replace bool) {
	if path == "" {
		return
	}
	abs, err := filepath.Abs(path)
	if err == nil {
		path = abs
	}
	if info, statErr := os.Stat(path); statErr == nil {
		if info.IsDir() {
			a.OpenFolder(path)
			return
		}
		if !info.Mode().IsRegular() {
			a.statusNote = "Cannot open " + path
			a.refreshWindow()
			return
		}
	}
	// Focus existing tab if already open.
	for i, t := range a.tabs {
		if t.Path == path {
			a.activeIdx = i
			a.refreshWindow()
			return
		}
	}
	onPDFReady := func() {
		if a.Win != nil {
			a.Win.Update(func() {})
		}
	}
	doc, err := OpenDocument(a.allocID(), path, onPDFReady)
	if err != nil {
		a.statusNote = fmt.Sprintf("Open failed: %v", err)
		a.refreshWindow()
		return
	}
	if a.workspaceRoot == "" {
		a.setWorkspace(filepath.Dir(path))
	}
	a.statusNote = "Opened " + doc.Title
	if active := a.activeDoc(); replace && active != nil && a.canReplace(active) {
		active.Close()
		a.tabs[a.activeIdx] = doc
	} else {
		a.tabs = append(a.tabs, doc)
		a.activeIdx = len(a.tabs) - 1
	}
	a.refreshWindow()
}

func (a *App) canReplace(active *TabDoc) bool {
	// Inline editors can still hold the last edit when the sidebar gets the click.
	active.finishCell(true)
	active.finishInline(true)
	if active.Editor != nil && active.Editor.Buffer.Modified() {
		active.Dirty = true
	}
	if !active.Dirty {
		return true
	}
	if active.Path == "" {
		return active.Editor != nil && active.Editor.Buffer.Version() == 0 && active.Editor.Buffer.Len() == 0
	}
	if active.Kind == KindPDF {
		return false
	}
	if err := active.Save(active.Path); err != nil {
		a.statusNote = fmt.Sprintf("Save failed for %s: %v", active.filename(), err)
		return false
	}
	return true
}

// NewSample opens a sample tab of the given format.
func (a *App) NewSample(kind DocKind) {
	doc := NewSampleTab(a.allocID(), kind)
	a.tabs = append(a.tabs, doc)
	a.activeIdx = len(a.tabs) - 1
	a.statusNote = ""
	a.refreshWindow()
}

func (a *App) openWorkbookTab(title string, wb *excel.Workbook) {
	doc := &TabDoc{
		ID:       a.allocID(),
		Kind:     KindExcel,
		Title:    title,
		Workbook: wb,
		Dirty:    true,
	}
	a.tabs = append(a.tabs, doc)
	a.activeIdx = len(a.tabs) - 1
	a.refreshWindow()
}

func (a *App) openTextTab(title string, kind DocKind, content string) {
	doc := &TabDoc{
		ID:       a.allocID(),
		Kind:     kind,
		Title:    title,
		Encoding: "UTF-8",
		SoftWrap: true,
		Editor:   newTextEditor(title, content),
		Dirty:    true,
	}
	a.tabs = append(a.tabs, doc)
	a.activeIdx = len(a.tabs) - 1
	a.refreshWindow()
}

func (a *App) openWordTab(title string, wd *word.Document) {
	doc := &TabDoc{
		ID:      a.allocID(),
		Kind:    KindWord,
		Title:   title,
		WordDoc: wd,
		Dirty:   true,
	}
	a.tabs = append(a.tabs, doc)
	a.activeIdx = len(a.tabs) - 1
	a.refreshWindow()
}

func (a *App) openPPTTab(title string, dk *ppt.Deck) {
	doc := &TabDoc{
		ID:    a.allocID(),
		Kind:  KindPPT,
		Title: title,
		Deck:  dk,
		Dirty: true,
	}
	a.tabs = append(a.tabs, doc)
	a.activeIdx = len(a.tabs) - 1
	a.refreshWindow()
}

func (a *App) allocID() int {
	id := a.nextID
	a.nextID++
	return id
}

func (a *App) activeDoc() *TabDoc {
	if a.activeIdx >= 0 && a.activeIdx < len(a.tabs) {
		return a.tabs[a.activeIdx]
	}
	return nil
}

func (a *App) closeTab(idx int) {
	if idx < 0 || idx >= len(a.tabs) {
		return
	}
	a.tabs[idx].Close()
	a.tabs = append(a.tabs[:idx], a.tabs[idx+1:]...)
	if idx < a.activeIdx {
		a.activeIdx--
	} else if a.activeIdx >= len(a.tabs) {
		a.activeIdx = len(a.tabs) - 1
	}
	a.refreshWindow()
}

func (a *App) refreshWindow() {
	if a.Win != nil {
		a.Win.Update(func() {})
	}
}

// OpenDialog opens the native OS file picker, including extensionless source files.
func (a *App) OpenDialog() {
	go func() {
		var codeExts []string
		for _, lang := range editor.Languages() {
			for _, ext := range lang.Extensions {
				codeExts = append(codeExts, strings.TrimPrefix(ext, "."))
			}
		}
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:   a.Win,
			Title:    "Open Document",
			Multiple: true,
			Filters: []mygo.FileFilter{
				{Name: "All Files", Extensions: []string{"*"}},
				{Name: "Code & Config Files", Extensions: codeExts},
				{Name: "Office & Text", Extensions: []string{"md", "markdown", "docx", "xlsx", "csv", "tsv", "pptx", "pdf", "txt", "log", "json", "jsonl", "html", "htm"}},
				{Name: "Word / Excel / PPT", Extensions: []string{"docx", "xlsx", "csv", "pptx"}},
				{Name: "Markdown / Text / JSON / HTML", Extensions: []string{"md", "txt", "json", "html"}},
				{Name: "PDF Documents", Extensions: []string{"pdf"}},
			},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		if a.Win != nil {
			a.Win.Update(func() {
				for _, p := range paths {
					a.OpenPath(p)
				}
			})
		}
	}()
}

// SaveActive saves the active document or prompts Save As if untitled.
func (a *App) SaveActive(saveAs bool) {
	doc := a.activeDoc()
	if doc == nil || doc.Kind == KindPDF {
		return
	}
	if !saveAs && doc.Path != "" {
		if err := doc.Save(doc.Path); err != nil {
			a.statusNote = fmt.Sprintf("Save failed: %v", err)
		} else {
			a.statusNote = "Saved " + filepath.Base(doc.Path)
		}
		a.refreshWindow()
		return
	}
	defaultName := doc.Title
	if defaultName == "" {
		defaultName = "Untitled" + doc.Kind.DefaultExt()
	}
	go func() {
		out, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      a.Win,
			Title:       "Save Document",
			DefaultPath: defaultName,
		})
		if err != nil || out == "" {
			return
		}
		if a.Win != nil {
			a.Win.Update(func() {
				if err := doc.Save(out); err != nil {
					a.statusNote = fmt.Sprintf("Save failed: %v", err)
				} else {
					a.statusNote = "Saved " + filepath.Base(out)
				}
			})
		}
	}()
}

// ExportActivePDF exports the current document to a vector PDF and opens it in a new tab!
func (a *App) ExportActivePDF() {
	doc := a.activeDoc()
	if doc == nil || doc.Kind == KindPDF {
		return
	}
	base := strings.TrimSuffix(doc.Title, filepath.Ext(doc.Title))
	if base == "" {
		base = "document"
	}
	go func() {
		out, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      a.Win,
			Title:       "Export Vector PDF",
			DefaultPath: base + ".pdf",
			Filters:     []mygo.FileFilter{{Name: "PDF Document", Extensions: []string{"pdf"}}},
		})
		if err != nil || out == "" {
			return
		}
		if err := doc.ExportPDF(out); err != nil {
			if a.Win != nil {
				a.Win.Update(func() { a.statusNote = fmt.Sprintf("PDF export error: %v", err) })
			}
			return
		}
		if a.Win != nil {
			a.Win.Update(func() {
				a.statusNote = "Exported " + filepath.Base(out)
				a.OpenPath(out) // Immediately preview the exported PDF in native 0-MB PDF viewer!
			})
		}
	}()
}

// SetThemePreset switches the Typora-inspired visual theme live.
func (a *App) SetThemePreset(p theme.Preset) {
	a.preset = p
	a.refreshWindow()
}

// ToggleSidebar shows or hides the workspace file tree.
func (a *App) ToggleSidebar() {
	a.showSidebar = !a.showSidebar
	if !a.showSidebar {
		a.folderMenuOpen = false
		a.searchOpen = false
		a.fileFilter = ""
	}
	a.refreshWindow()
}

// ToggleFileSearch opens the Files sidebar and focuses its filter, or dismisses it.
func (a *App) ToggleFileSearch() {
	a.folderMenuOpen = false
	a.searchOpen = !a.showSidebar || !a.searchOpen
	a.showSidebar = true
	if !a.searchOpen {
		a.fileFilter = ""
	}
	a.refreshWindow()
}

// OpenPalette opens the Cmd+K command palette.
func (a *App) OpenPalette() {
	a.palette.Open = true
	a.refreshWindow()
}

// SaveActiveTo writes the active document directly to path (used for testing & scripting).
func (a *App) SaveActiveTo(path string) error {
	doc := a.activeDoc()
	if doc == nil {
		return fmt.Errorf("no active document")
	}
	return doc.Save(path)
}

// View is the root MyGo native GPU frame renderer.
func (a *App) View(c *ui.Context) {
	pal := theme.Get(a.preset)
	if a.uiTheme == nil || a.themePreset != a.preset {
		a.themePreset = a.preset
		a.uiTheme = pal.ToUITheme()
	}
	c.SetTheme(a.uiTheme)

	// Global keyboard shortcuts
	switch {
	case c.Shortcut(ui.Cmd, ui.KeyK):
		a.palette.Open = !a.palette.Open
	case c.Shortcut(ui.Cmd|ui.Shift, ui.KeyL):
		a.ToggleSidebar()
	case c.Shortcut(ui.Cmd|ui.Shift, ui.KeyF):
		a.ToggleFileSearch()
	case c.Shortcut(ui.Cmd, ui.KeyT):
		a.newTab()
	case c.Shortcut(ui.Cmd, ui.KeyO):
		a.OpenDialog()
	case c.Shortcut(ui.Cmd, ui.KeyS):
		a.SaveActive(false)
	case c.Shortcut(ui.Cmd|ui.Shift, ui.KeyS):
		a.SaveActive(true)
	case c.Shortcut(ui.Cmd|ui.Shift, ui.KeyE):
		a.ExportActivePDF()
	case c.Shortcut(ui.Cmd, ui.KeyW):
		if len(a.tabs) > 0 {
			a.closeTab(a.activeIdx)
		}
	case c.Shortcut(ui.Cmd, ui.KeySlash):
		if doc := a.activeDoc(); doc != nil && doc.Kind == KindMarkdown {
			doc.toggleSourceMode()
		}
	}

	root := ui.Row(c).Fill().Background(pal.PaperBg)
	// Native drag & drop any file onto the window to open instantaneously!
	if dropped := root.DroppedFiles(); len(dropped) > 0 {
		for _, p := range dropped {
			a.OpenPath(p)
		}
	}

	root.Children(func() {
		doc := a.activeDoc()
		if doc != nil {
			doc.refreshStructure()
		}

		presenting := doc != nil && doc.Presenting
		sidebarVisible := a.showSidebar && !presenting
		tb := c.TitleBar()
		barH := max(float32(26), tb.Height)
		leadPad := max(float32(14), tb.Left+8)
		a.filterFocused = false
		if sidebarVisible {
			a.renderSidebar(c, doc, pal, barH)
			if next := a.activeDoc(); next != doc {
				doc = next
				doc.refreshStructure()
				presenting = doc.Presenting
			}
			leadPad = 14
		}
		ui.Column(c.Key("main-pane")).Grow(1).Width(0).FillHeight().Children(func() {
			if !presenting {
				a.renderTitleBar(c, doc, pal, barH, leadPad)
				if len(a.tabs) > 1 {
					a.renderTabBar(c, pal)
					doc = a.activeDoc()
				}
			}

			ui.Column(c.Key("document-pane")).Label("Document area").Grow(1).Height(0).FillWidth().Children(func() {
				if doc == nil {
					a.renderWelcomeLauncher(c, pal)
				} else {
					switch doc.Kind {
					case KindMarkdown:
						a.renderMarkdownView(c, doc, pal)
					case KindWord:
						a.renderWordView(c, doc, pal)
					case KindExcel:
						a.renderExcelView(c, doc, pal)
					case KindPPT:
						a.renderPPTView(c, doc, pal)
					case KindPDF:
						a.renderPDFView(c, doc, pal)
					case KindCode:
						a.renderCodeView(c, doc, pal)
					case KindTXT:
						a.renderTXTView(c, doc, pal)
					case KindJSON:
						a.renderJSONView(c, doc, pal)
					case KindHTML:
						a.renderHTMLView(c, doc, pal)
					}
				}
			})
			if doc != nil && doc.Kind != KindMarkdown && !presenting {
				a.renderStatusBar(c, doc, pal)
			}
		})
	})

	// Global Cmd+K Command Palette overlay
	var items []command.Item
	if a.palette.Open {
		items = a.commandItems()
	}
	if id, chosen := command.Palette(c, &a.palette, items); chosen {
		a.runCommand(c, id)
	}
}

func (a *App) newTab() {
	a.openTextTab("Untitled.md", KindMarkdown, "")
	a.activeDoc().Dirty = false
}

func (doc *TabDoc) toggleSourceMode() {
	if doc.MDMode == 1 {
		doc.MDMode = 0
	} else {
		doc.MDMode = 1
	}
}

func (a *App) documentMenu(m *ui.Menu) {
	doc := a.activeDoc()
	if doc == nil {
		return
	}
	if m.Item("Reveal in Finder").Disabled(doc.Path == "").Chosen() {
		mygo.Shell.ShowItemInFolder(doc.Path)
	}
	m.Separator()
	readOnly := doc.Kind == KindPDF
	if m.Item("Save").Shortcut(ui.Cmd, ui.KeyS).Disabled(readOnly).Chosen() {
		a.SaveActive(false)
	}
	if m.Item("Save As…").Shortcut(ui.Cmd|ui.Shift, ui.KeyS).Disabled(readOnly).Chosen() {
		a.SaveActive(true)
	}
	if m.Item("Export PDF…").Shortcut(ui.Cmd|ui.Shift, ui.KeyE).Disabled(readOnly).Chosen() {
		a.ExportActivePDF()
	}
	if doc.Kind == KindMarkdown {
		m.Separator()
		label := "Source Code Mode"
		if doc.MDMode == 1 {
			label = "Exit Source Code Mode"
		}
		if m.Item(label).Shortcut(ui.Cmd, ui.KeySlash).Chosen() {
			doc.toggleSourceMode()
		}
	}
}

func (a *App) renderTitleBar(c *ui.Context, doc *TabDoc, pal theme.Palette, barH, leadPad float32) {
	right := c.TitleBar().Right + 14
	inset := max(leadPad, right)
	bar := ui.Row(c).Label("Document title bar").FillWidth().Height(barH).Shrink(0).Center().
		Padding(0, inset).Background(pal.PaperBg).DragWindow()
	id := 0
	if doc != nil {
		id = doc.ID
	}
	source := doc != nil && doc.Kind == KindMarkdown && doc.MDMode == 1
	if id != a.accessoryDocID || source {
		a.accessoryDocID = id
		a.wordCountOpen, a.outlinePopoverOpen = false, false
	}
	bar.Children(func() {
		if source || bar.Hovered() || a.wordCountOpen || a.outlinePopoverOpen {
			group := ui.Row(c.Key("title-accessories")).Absolute().Right(right).Top(0).Bottom(0).AlignItems(ui.Center).Gap(6)
			group.Children(func() { a.titleAccessories(c, doc, pal, source) })
			bar.Padding(0, max(inset, right+group.Bounds().W))
		}
		if doc == nil {
			ui.Text(c, "MyOffice").FontSize(12.5).FontWeight(500).TextColor(pal.Text)
			return
		}
		ink := pal.Text
		if a.preset == theme.Paper {
			ink = ui.RGB(51, 51, 51)
		}
		b := ui.ButtonBase(c.Key("document-menu")).Label("Document actions").KeepFocus().Height(barH).MaxWidthPercent(100).
			Row().AlignItems(ui.Center).Gap(5).Clip().Cursor(ui.CursorPointer)
		b.PopoverMenuButton(a.documentMenu, ui.PopoverMenuButtonOptions{Open: &a.titleMenuOpen})
		b.Children(func() {
			sidebarIcon(c, iconPage, pal.TextMuted)
			ui.Text(c, doc.filename()).SingleLine().FontSize(12.5).FontWeight(500).TextColor(ink)
			if doc.Dirty {
				ui.Text(c, "— Edited").SingleLine().Shrink(0).FontSize(12.5).TextColor(pal.TextMuted)
			}
			// Reserve the chevron's space so the proxy and filename stay still on hover.
			if b.Hovered() || a.titleMenuOpen {
				sidebarIcon(c, iconChevron, pal.TextMuted)
			} else {
				ui.Box(c).Width(8).Shrink(0)
			}
		})
	})
}

func accessoryText(c *ui.Context, pal theme.Palette, label, caption string) ui.Element {
	b := chromeButton(c.Key(label), pal, label).PaddingX(5).KeepFocus()
	b.Children(func() { ui.Text(c, caption).SingleLine().FontSize(11.5).TextColor(pal.TextMuted) })
	return b
}

func (a *App) titleAccessories(c *ui.Context, doc *TabDoc, pal theme.Palette, source bool) {
	if source {
		const label = "Exit Source Code Mode"
		if accessoryText(c, pal, label+" (⌘/)", label).Label(label).Clicked() {
			doc.MDMode = 0
		}
		return
	}
	if doc != nil && (doc.Editor != nil || doc.WordDoc != nil || doc.LargeText != nil) {
		if !doc.updateWordCount() {
			c.Invalidate()
		}
		b := accessoryText(c, pal, "Word Count", doc.wordCountLabel)
		if b.Clicked() {
			a.wordCountOpen, a.outlinePopoverOpen = !a.wordCountOpen, false
		}
		if a.wordCountOpen {
			ui.Popover(c, b, &a.wordCountOpen, func() {
				ui.Column(c).Width(184).Padding(8).Gap(5).Children(func() {
					for i, label := range [...]string{"Words", "Characters", "Lines", "Reading Time"} {
						ui.Row(c.Key(label)).FillWidth().AlignItems(ui.Center).Children(func() {
							ui.Text(c, label).Grow(1).FontSize(12).TextColor(pal.TextMuted)
							ui.Text(c, doc.statValues[i]).FontSize(12).TextColor(pal.Text)
						})
					}
				})
			}).AttachTo(b, ui.AnchorBottomEnd, ui.AnchorTopEnd)
		}
	}
	if doc != nil && doc.Kind == KindMarkdown {
		const label = "Show Outline Popover"
		b := chromeButton(c.Key(label), pal, label).Width(24).KeepFocus()
		b.Children(func() { sidebarIcon(c, iconOutline, pal.TextMuted) })
		if b.Clicked() {
			a.outlinePopoverOpen, a.wordCountOpen = !a.outlinePopoverOpen, false
		}
		if a.outlinePopoverOpen {
			ui.Popover(c, b, &a.outlinePopoverOpen, func() {
				ui.Column(c).Width(230).Height(float32(min(350, 32+32*max(1, len(doc.outlineHeadings()))))).Children(func() {
					ui.Row(c).FillWidth().Height(32).Shrink(0).PaddingX(6).AlignItems(ui.Center).Children(func() {
						ui.Text(c, "Outline").Grow(1).FontSize(13).Bold().TextColor(pal.Text)
						if accessoryText(c, pal, "Pin Outline", "Pin Outline").Clicked() {
							a.outlinePopoverOpen = false
							a.showSidebar, a.outlineOpen = true, true
							a.searchOpen, a.folderMenuOpen, a.fileFilter = false, false, ""
						}
					})
					a.renderOutline(c, doc, pal, "")
				})
			}).AttachTo(b, ui.AnchorBottomEnd, ui.AnchorTopEnd)
		}
	}
	b := chromeButton(c.Key("toggle-sidebar"), pal, "Toggle Sidebar (⌘⇧L)").Label("Toggle sidebar").Width(24).KeepFocus().
		Role(ui.RoleToggleButton).Checked(a.showSidebar).KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyL)
	b.Children(func() { sidebarIcon(c, iconSidebar, pal.TextMuted) })
	if b.Clicked() {
		a.ToggleSidebar()
	}
}

func (a *App) renderTabBar(c *ui.Context, pal theme.Palette) {
	inactive, line := pal.Surface, pal.Border
	if a.preset == theme.Paper {
		inactive, line = ui.RGB(240, 240, 240), ui.RGB(226, 226, 226)
	}
	ui.Row(c.Key("tabs")).Role(ui.RoleTabList).Label("Document tabs").FillWidth().Height(26).Shrink(0).Children(func() {
		closeIdx := -1
		for i, doc := range a.tabs {
			active := i == a.activeIdx
			tab := ui.ButtonBase(c.Key(doc.ID)).Role(ui.RoleTab).AccessSelected(active).Label(doc.filename()).KeepFocus().
				Grow(1).Width(0).Height(26).Center().Clip().Cursor(ui.CursorPointer)
			bottom := float32(1)
			bg, ink, weight := inactive, pal.TextMuted, 400
			if active {
				bg, ink, weight, bottom = pal.PaperBg, pal.Text, 500, 0
			}
			tab.Background(bg).BorderWidth(0, 0, bottom, 0).BorderColor(line)
			tab.Children(func() {
				if i > 0 {
					ui.Box(c).Absolute().Left(0).Top(0).Bottom(0).Width(1).Background(line)
				}
				ui.Row(c).Absolute().Left(22).Right(22).Top(0).Bottom(0).Center().Clip().Children(func() {
					ui.Text(c, doc.filename()).SingleLine().FontSize(12).FontWeight(weight).TextColor(ink)
				})
				if tab.Hovered() {
					b := sidebarAction(c.Key("close"), pal, "Close "+doc.filename(), "×").KeepFocus().Absolute().Left(3).Top(4).Size(18, 18)
					if b.Clicked() {
						closeIdx = i
					}
				} else if doc.Dirty {
					ui.Box(c).Absolute().Left(9.5).Top(10.5).Size(5, 5).Radius(3).Background(pal.TextMuted)
				}
			})
			if tab.Clicked() {
				a.activeIdx = i
				a.statusNote = ""
			}
		}
		if closeIdx >= 0 {
			a.closeTab(closeIdx)
		}
		b := sidebarButton(c.Key("new"), pal, "New Tab (⌘T)").Label("New Tab").Size(28, 26).Radius(0).
			KeyShortcuts(ui.Cmd, ui.KeyT).BorderWidth(0, 0, 1, 1).BorderColor(line)
		if b.Hovered() {
			b.Background(pal.FileSelection)
		} else {
			b.Background(inactive)
		}
		b.Children(func() { sidebarIcon(c, iconPlus, pal.TextMuted) })
		if b.Clicked() {
			a.newTab()
		}
	})
}

const footerHeight = 30

func (a *App) renderStatusBar(c *ui.Context, doc *TabDoc, pal theme.Palette) {
	ui.Row(c).Label("Document status bar").FillWidth().Height(footerHeight).Shrink(0).Padding(0, 14).Gap(14).AlignItems(ui.Center).
		Background(pal.PaperBg).BorderWidth(1, 0, 0, 0).BorderColor(pal.Border).Children(func() {
		ui.Text(c, doc.DisplayBadge()).FontSize(10.5).Bold().TextColor(pal.Accent)

		detail := ""
		switch doc.Kind {
		case KindWord:
			detail = wordStatusText(doc)
		case KindExcel:
			if doc.Workbook != nil && doc.SheetIdx < len(doc.Workbook.Sheets) {
				cellRef := excel.CellName(doc.SelRow, doc.SelCol)
				val := excel.FormatDisplay(doc.Workbook.GetValue(doc.SheetIdx, doc.SelRow, doc.SelCol), doc.Workbook.GetCellStyle(doc.SheetIdx, doc.SelRow, doc.SelCol))
				detail = fmt.Sprintf("%s · %s = %s", doc.Workbook.Sheets[doc.SheetIdx].Name, cellRef, val)
			}
		case KindPPT:
			if doc.Deck != nil {
				detail = fmt.Sprintf("Slide %d / %d · 16:9 Vector Stage", doc.SlideIdx+1, len(doc.Deck.Slides))
			}
		case KindPDF:
			if doc.PDFDoc != nil {
				n := doc.PDFDoc.PageCount()
				unit := "pages"
				if n == 1 {
					unit = "page"
				}
				detail = fmt.Sprintf("%d %s · %s", n, unit, doc.PDFDoc.BackendName())
			}
		case KindJSON:
			if doc.JSONValid {
				detail = "Valid JSON · gjson + pretty"
			} else {
				detail = "Invalid JSON"
			}
		case KindHTML:
			detail = fmt.Sprintf("%d blocks · Zero-Browser HTML5", len(doc.HTMLBlocks))
		case KindTXT, KindCode:
			if doc.LargeText != nil {
				detail = fmt.Sprintf("%d lines · mmap SWAR · %s", doc.LargeText.LineCount(), doc.Encoding)
			} else if doc.Editor != nil {
				detail = fmt.Sprintf("%d lines · %s", doc.Editor.Buffer.LineCount(), doc.Encoding)
			}
		}
		ui.Text(c, detail).FontSize(11).TextColor(pal.TextMuted)
		ui.Box(c).Grow(1)
		if a.statusNote != "" {
			ui.Text(c, a.statusNote).FontSize(11).TextColor(pal.TextMuted)
		}
		ui.Text(c, pal.Name).FontSize(11).TextColor(pal.TextMuted)
	})
}

func (a *App) renderWelcomeLauncher(c *ui.Context, pal theme.Palette) {
	ui.Column(c).Grow(1).FillWidth().Center().Padding(32).Gap(22).Background(pal.PaperBg).Children(func() {
		ui.Column(c).Center().Gap(6).Children(func() {
			ui.Text(c, "MyOffice").FontSize(34).Bold().TextColor(pal.Text)
			ui.Text(c, "Documents, spreadsheets, slides, and source code").
				FontSize(14).TextColor(pal.TextMuted)
		})

		card := func(key, badge, title, sub string, onClick func()) {
			b := ui.Column(c.Key(key)).Width(175).Padding(14, 16).Gap(4).Radius(10).
				Background(pal.SidebarBg).Border(1, pal.Border).Cursor(ui.CursorPointer)
			if b.Hovered() {
				b.Background(pal.Surface).Border(1, pal.Accent)
			}
			b.Children(func() {
				ui.Text(c, badge).FontSize(10.5).Bold().TextColor(pal.Accent)
				ui.Text(c, title).FontSize(14).Bold().TextColor(pal.Text)
				ui.Text(c, sub).FontSize(11.5).TextColor(pal.TextMuted)
			})
			if b.Clicked() {
				onClick()
			}
		}

		ui.Row(c).Gap(12).Wrap().Justify(ui.Center).MaxWidth(760).Children(func() {
			card("c-md", "MARKDOWN", "Markdown", "Typora Live Preview", func() { a.NewSample(KindMarkdown) })
			card("c-docx", "WORD", "Document", "Lossless .docx", func() { a.NewSample(KindWord) })
			card("c-xlsx", "EXCEL", "Spreadsheet", "120fps Grid + DAG", func() { a.NewSample(KindExcel) })
			card("c-pptx", "POWERPOINT", "Presentation", "16:9 Vector Canvas", func() { a.NewSample(KindPPT) })
			card("c-pdf", "PDF VIEWER", "Open PDF…", "0 MB OS Native", func() { a.OpenDialog() })
			card("c-txt", "PLAIN TEXT", "Text / Log", "GB-scale mmap SWAR", func() { a.NewSample(KindTXT) })
			card("c-json", "JSON", "JSON Studio", "Tree + gjson Query", func() { a.NewSample(KindJSON) })
			card("c-html", "HTML5", "HTML Reader", "Zero-Browser Native", func() { a.NewSample(KindHTML) })
		})

		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			if ui.PrimaryButton(c.Key("w-open"), "Open Local File… (⌘O)").Padding(8, 18).Clicked() {
				a.OpenDialog()
			}
			if ui.Button(c.Key("w-cmd"), "Command Palette (⌘K)").Padding(8, 16).Clicked() {
				a.palette.Open = true
			}
		})
		ui.Text(c, "Drop a file or folder here to open it.").
			FontSize(12).TextColor(pal.TextMuted)
	})
}

func (a *App) commandItems() []command.Item {
	items := []command.Item{
		{ID: "file.open", Title: "Open File…", Detail: "Word, Excel, PPT, Markdown, PDF, text, and source code", Keywords: "open load file", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyO}},
		{ID: "file.openfolder", Title: "Open Folder… (Workspace Sidebar)", Keywords: "open folder directory workspace"},
		{ID: "file.save", Title: "Save", Detail: "Atomic lossless save", Keywords: "save write", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyS}},
		{ID: "file.saveas", Title: "Save As…", Detail: "Save to a new file path", Keywords: "save as", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyS}},
		{ID: "file.pdf", Title: "Export Vector PDF & Preview", Detail: "Pure Go PDF export + instant native preview", Keywords: "export pdf print", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyE}},
		{ID: "new.md", Title: "New Markdown Document", Detail: "Typora Live Preview", Keywords: "new markdown md"},
		{ID: "new.docx", Title: "New Word Document (.docx)", Detail: "Flow & A4 Print modes", Keywords: "new word docx"},
		{ID: "new.xlsx", Title: "New Excel Spreadsheet (.xlsx)", Detail: "120fps virtual grid + DAG formulas", Keywords: "new excel sheet xlsx csv"},
		{ID: "new.pptx", Title: "New PowerPoint Deck (.pptx)", Detail: "16:9 vector canvas + presenter mode", Keywords: "new ppt slide presentation"},
		{ID: "new.json", Title: "New JSON Document", Detail: "Source + Tree + gjson query", Keywords: "new json"},
		{ID: "new.html", Title: "New HTML Document", Detail: "Zero-browser HTML5 preview", Keywords: "new html"},
		{ID: "new.code", Title: "New Code File", Detail: "Start with a Go sample", Keywords: "new code source go"},
		{ID: "new.txt", Title: "New Plain Text Document", Detail: "Distraction-free plain text", Keywords: "new txt text"},
		{ID: "view.sidebar", Title: "Toggle Sidebar", Keywords: "workspace files", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyL}},
		{ID: "view.sidebar.search", Title: "Search Files", Keywords: "filter workspace sidebar", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyF}},
		{ID: "view.focus", Title: "Toggle Typora Focus Mode", Detail: "Highlight current paragraph", Keywords: "focus zen typewriter"},
		{ID: "view.mdmode", Title: "Cycle Markdown View (Live / Source / Split)", Keywords: "markdown live source split preview"},
		{ID: "conv.md2docx", Title: "Convert Markdown → Word (.docx)", Detail: "Opens in a new Word tab", Keywords: "convert markdown word docx"},
		{ID: "conv.md2pptx", Title: "Convert Markdown → PowerPoint (.pptx)", Detail: "Splits slides by headings / ---", Keywords: "convert markdown ppt slides"},
		{ID: "theme.paper", Title: "Theme: Paper (Typora Light)", Keywords: "theme light paper"},
		{ID: "theme.newsprint", Title: "Theme: Newsprint (Warm Serif Paper)", Keywords: "theme warm newsprint"},
		{ID: "theme.minimal", Title: "Theme: Minimal (Crisp Monochrome)", Keywords: "theme minimal gray"},
		{ID: "theme.night", Title: "Theme: Night (Low-Glare Dark)", Keywords: "theme dark night"},
	}
	return items
}

func (a *App) runCommand(c *ui.Context, id string) {
	switch id {
	case "file.open":
		a.OpenDialog()
	case "file.openfolder":
		a.OpenFolderDialog()
	case "file.save":
		a.SaveActive(false)
	case "file.saveas":
		a.SaveActive(true)
	case "file.pdf":
		a.ExportActivePDF()
	case "new.md":
		a.NewSample(KindMarkdown)
	case "new.docx":
		a.NewSample(KindWord)
	case "new.xlsx":
		a.NewSample(KindExcel)
	case "new.pptx":
		a.NewSample(KindPPT)
	case "new.json":
		a.NewSample(KindJSON)
	case "new.html":
		a.NewSample(KindHTML)
	case "new.code":
		a.NewSample(KindCode)
	case "new.txt":
		a.NewSample(KindTXT)
	case "view.sidebar":
		a.ToggleSidebar()
	case "view.sidebar.search":
		a.ToggleFileSearch()
	case "view.focus":
		if doc := a.activeDoc(); doc != nil {
			doc.FocusMode = !doc.FocusMode
		}
	case "view.mdmode":
		if doc := a.activeDoc(); doc != nil && doc.Kind == KindMarkdown {
			doc.MDMode = (doc.MDMode + 1) % 3
		}
	case "conv.md2docx":
		if doc := a.activeDoc(); doc != nil && doc.Kind == KindMarkdown && doc.Editor != nil {
			wd := word.FromMarkdown(doc.Editor.Buffer.String())
			a.openWordTab(strings.TrimSuffix(doc.Title, ".md")+".docx", wd)
		} else {
			c.Toast("Switch to a Markdown tab first")
		}
	case "conv.md2pptx":
		if doc := a.activeDoc(); doc != nil && doc.Kind == KindMarkdown && doc.Editor != nil {
			dk := ppt.FromMarkdown(doc.Editor.Buffer.String())
			a.openPPTTab(strings.TrimSuffix(doc.Title, ".md")+".pptx", dk)
		} else {
			c.Toast("Switch to a Markdown tab first")
		}
	case "theme.paper":
		a.preset = theme.Paper
	case "theme.newsprint":
		a.preset = theme.Newsprint
	case "theme.minimal":
		a.preset = theme.Minimal
	case "theme.night":
		a.preset = theme.Night
	}
}

// ActiveSlideCount returns the number of slides in the active PPTX tab (0 if none).
func (a *App) ActiveSlideCount() int {
	if doc := a.activeDoc(); doc != nil && doc.Deck != nil {
		return len(doc.Deck.Slides)
	}
	return 0
}

// SetActiveSlide switches the active PPTX slide index and presenter mode (used by shortcuts and tests).
func (a *App) SetActiveSlide(idx int, presenting bool) {
	if doc := a.activeDoc(); doc != nil && doc.Deck != nil && idx >= 0 && idx < len(doc.Deck.Slides) {
		doc.selectSlide(idx)
		doc.Presenting = presenting
	}
}
