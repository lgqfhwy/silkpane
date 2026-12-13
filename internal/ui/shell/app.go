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

	"github.com/lgqfhwy/silkpane/internal/engine/excel"
	"github.com/lgqfhwy/silkpane/internal/engine/ppt"
	"github.com/lgqfhwy/silkpane/internal/engine/word"
	"github.com/lgqfhwy/silkpane/internal/platform/osutil"
	"github.com/lgqfhwy/silkpane/internal/theme"
)

var paperTheme = theme.Default().ToUITheme()

// App owns the Silkpane desktop workspace.
type App struct {
	pptClipboard                    *ppt.Shape
	Win                             *mygo.Window
	tabs                            []*TabDoc
	activeIdx                       int
	nextID                          int
	showSidebar                     bool
	sidebarWidth                    float32
	searchOpen                      bool
	outlineOpen                     bool
	flatFiles                       bool
	folderMenuOpen                  bool
	titleMenuOpen                   bool
	accessoryDocID                  int
	wordCountOpen                   bool
	outlinePopoverOpen              bool
	recentWorkspaces                []string
	searchOptions                   searchOptions
	workspaceRoot                   string
	files                           workspaceTree
	fileFilter                      string
	filterFocused                   bool
	dragWidth                       float32
	resizing                        bool
	palette                         command.State
	statusNote                      string
	failure                         string
	retryPath                       string
	failedDoc                       *TabDoc
	tabsOnly                        bool
	closeDoc                        *TabDoc
	closeAll, quitting, savingClose bool

	paneWidth       float32
	compact         bool
	fileDragOver    bool
	welcomeNewOpen  bool
	welcomeOpenMenu bool
	pdfHost         pdfHost
	pdfMenuItems    []*mygo.MenuItem
	zoomMenuItems   []*mygo.MenuItem
	saveMenuItems   []*mygo.MenuItem
	exportMenuItem  *mygo.MenuItem
	displayed       *TabDoc
}

// NewApp constructs the Silkpane application state.
func NewApp() *App {
	return &App{
		sidebarWidth: 270,
		nextID:       1,
		palette: command.State{
			Label:       "Command Palette",
			Placeholder: "Type a command or format… (⌘K)",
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
			a.openError(path, "Cannot open "+path)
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
	doc, err := openDocument(a.allocID(), path, onPDFReady, a.Win != nil)
	if err != nil {
		a.openError(path, fmt.Sprintf("Open failed: %v", err))
		a.refreshWindow()
		return
	}
	if a.retryPath == path {
		a.failure, a.retryPath, a.failedDoc = "", "", nil
	}
	if a.workspaceRoot == "" {
		a.setWorkspace(filepath.Dir(path))
	}
	a.statusNote = ""
	if active := a.activeDoc(); replace && active != nil && a.canReplace(active) {
		if active.Kind == KindPDF {
			a.pdfHost.detach()
		}
		if active == a.failedDoc {
			a.failedDoc = nil
			a.failure = ""
		}
		active.Close()
		a.tabs[a.activeIdx] = doc
	} else {
		a.tabs = append(a.tabs, doc)
		a.activeIdx = len(a.tabs) - 1
	}
	a.syncDocumentState()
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
		a.saveError(active, err)
		return false
	}
	return true
}

// NewBlank opens an empty, unmodified tab of the given format.
func (a *App) NewBlank(kind DocKind) {
	doc := NewBlankTab(a.allocID(), kind)
	a.tabs = append(a.tabs, doc)
	a.activeIdx = len(a.tabs) - 1
	a.statusNote = ""
	a.refreshWindow()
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
	if a.closeDoc != nil {
		return
	}
	if dirty(a.tabs[idx]) {
		a.promptClose(a.tabs[idx])
		return
	}
	a.dropTab(idx)
}

func (a *App) dropTab(idx int) {
	if a.tabs[idx].Kind == KindPDF && idx == a.activeIdx {
		a.pdfHost.detach()
	}
	if a.failedDoc == a.tabs[idx] {
		a.failedDoc = nil
		a.failure = ""
	}
	a.tabs[idx].Close()
	a.tabs = append(a.tabs[:idx], a.tabs[idx+1:]...)
	if idx < a.activeIdx {
		a.activeIdx--
	} else if a.activeIdx >= len(a.tabs) {
		a.activeIdx = len(a.tabs) - 1
	}
	a.syncDocumentState()
	a.refreshWindow()
}

// CloseActiveTab closes the currently active document tab, if any.
func (a *App) CloseActiveTab() {
	if len(a.tabs) > 0 {
		a.closeTab(a.activeIdx)
	}
}

// BindDocumentMenu keeps native accelerators in sync with the active tab.
func (a *App) BindDocumentMenu(save, saveAs, export *mygo.MenuItem, find, zoom []*mygo.MenuItem) {
	a.saveMenuItems = []*mygo.MenuItem{save, saveAs}
	a.exportMenuItem = export
	a.pdfMenuItems, a.zoomMenuItems = find, zoom
	a.syncDocumentState()
}

func setMenuEnabled(it *mygo.MenuItem, enabled bool) {
	if it != nil && it.IsEnabled() != enabled {
		it.SetEnabled(enabled)
	}
}

func (a *App) syncDocumentState() {
	doc := a.activeDoc()
	if doc != a.displayed {
		if a.displayed != nil {
			a.displayed.releaseImages()
		}
		a.displayed = doc
	}
	pdf := doc != nil && doc.Kind == KindPDF &&
		((doc.PDFNative != nil && !doc.PDFNative.locked) || fallbackPDFUnlocked(doc))
	if !pdf || doc.PDFNative == nil {
		a.pdfHost.detach()
	}
	for _, it := range a.pdfMenuItems {
		setMenuEnabled(it, pdf)
	}
	for _, it := range a.zoomMenuItems {
		setMenuEnabled(it, pdf || doc != nil && doc.picture != nil && doc.picture.src != nil)
	}
	for _, it := range a.saveMenuItems {
		setMenuEnabled(it, doc.canSave())
	}
	setMenuEnabled(a.exportMenuItem, doc.canExport())
}

// Zoom handles the native View menu for both images and PDFs.
func (a *App) Zoom(key ui.Key) {
	if d := a.activeDoc(); d != nil && d.picture != nil {
		d.picture.zoomKey(key)
		a.refreshWindow()
		return
	}
	switch key {
	case ui.KeyEqual:
		a.PDFZoomIn()
	case ui.KeyMinus:
		a.PDFZoomOut()
	case ui.Key0:
		a.PDFActualSize()
	case ui.Key9:
		a.PDFFitWidth()
	}
}

// PDFFind focuses the PDF search bar and restores keyboard focus to the MyGo surface.
func (a *App) PDFFind() {
	doc := a.activeDoc()
	if doc == nil || doc.Kind != KindPDF {
		return
	}
	doc.findOpen = true
	doc.PDFFindFocus = true
	a.pdfHost.restoreSurfaceFocus(a.Win)
	a.refreshWindow()
}

// PDFFindNext jumps to the next PDF search match.
func (a *App) PDFFindNext() {
	doc := a.activeDoc()
	if doc == nil || doc.Kind != KindPDF || doc.PDFNative == nil {
		return
	}
	a.pdfHost.stepMatch(doc.PDFNative, 1)
	a.refreshWindow()
}

// PDFFindPrev jumps to the previous PDF search match.
func (a *App) PDFFindPrev() {
	doc := a.activeDoc()
	if doc == nil || doc.Kind != KindPDF || doc.PDFNative == nil {
		return
	}
	a.pdfHost.stepMatch(doc.PDFNative, -1)
	a.refreshWindow()
}

// PDFZoomIn zooms the active PDF in.
func (a *App) PDFZoomIn() {
	doc := a.activeDoc()
	if doc == nil || doc.Kind != KindPDF {
		return
	}
	if doc.PDFNative != nil && a.Win != nil {
		a.pdfHost.zoomOp(1)
	} else {
		doc.PDFZoom = min(4.0, max(0.25, doc.PDFZoom*1.25))
	}
	a.refreshWindow()
}

// PDFZoomOut zooms the active PDF out.
func (a *App) PDFZoomOut() {
	doc := a.activeDoc()
	if doc == nil || doc.Kind != KindPDF {
		return
	}
	if doc.PDFNative != nil && a.Win != nil {
		a.pdfHost.zoomOp(-1)
	} else {
		doc.PDFZoom = max(0.25, doc.PDFZoom/1.25)
	}
	a.refreshWindow()
}

// PDFActualSize resets the active PDF zoom to 100%.
func (a *App) PDFActualSize() {
	doc := a.activeDoc()
	if doc == nil || doc.Kind != KindPDF {
		return
	}
	if doc.PDFNative != nil && a.Win != nil {
		a.pdfHost.zoomOp(0)
	} else {
		doc.PDFZoom = 1.0
	}
	a.refreshWindow()
}

// PDFFitWidth fits the active PDF width to the viewport.
func (a *App) PDFFitWidth() {
	doc := a.activeDoc()
	if doc == nil || doc.Kind != KindPDF {
		return
	}
	if doc.PDFNative != nil && a.Win != nil {
		a.pdfHost.zoomOp(2)
	} else {
		doc.PDFZoom = 1.25
	}
	a.refreshWindow()
}

func (a *App) refreshWindow() {
	if a.Win != nil {
		a.Win.Update(func() {})
	}
}

// OpenDialog opens the native OS picker. On macOS it allows selecting both
// files and folders in a single panel; on Windows and Linux it opens files.
func (a *App) OpenDialog() {
	win := a.Win
	if win == nil {
		return
	}
	if osutil.SupportsUnifiedOpen {
		win.Update(func() {
			osutil.ShowUnifiedOpenPanel("Open", func(paths []string) {
				win.Update(func() {
					for _, p := range paths {
						a.OpenPath(p)
					}
				})
			})
		})
		return
	}
	go func() {
		var codeExts []string
		for _, lang := range editor.Languages() {
			for _, ext := range lang.Extensions {
				codeExts = append(codeExts, strings.TrimPrefix(ext, "."))
			}
		}
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:   win,
			Title:    "Open Document",
			Multiple: true,
			Filters: []mygo.FileFilter{
				{Name: "All Files", Extensions: []string{"*"}},
				{Name: "Images", Extensions: pictureExtensions},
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
		win.Update(func() {
			for _, p := range paths {
				a.OpenPath(p)
			}
		})
	}()
}

// SaveActive saves the active document or prompts Save As if untitled.
func (a *App) SaveActive(saveAs bool) {
	doc := a.activeDoc()
	if !doc.canSave() {
		return
	}
	a.saveDocument(doc, saveAs, false)
}

// ExportActivePDF exports the current document to a vector PDF and opens it in a new tab!
func (a *App) ExportActivePDF() {
	doc := a.activeDoc()
	if !doc.canExport() {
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
				a.Win.Update(func() { a.fail(fmt.Sprintf("PDF export error: %v", err)) })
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
	} else {
		a.pdfHost.restoreSurfaceFocus(a.Win)
	}
	a.refreshWindow()
}

// OpenPalette opens the Cmd+K command palette.
func (a *App) OpenPalette() {
	a.palette.Open = true
	a.pdfHost.restoreSurfaceFocus(a.Win)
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
	c.SetTheme(paperTheme)
	pal := theme.Default()

	// Global keyboard shortcuts
	switch {
	case c.Shortcut(ui.Cmd, ui.KeyK):
		a.palette.Open = !a.palette.Open
		if a.palette.Open {
			a.pdfHost.restoreSurfaceFocus(a.Win)
		}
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
	a.fileDragOver = root.FileDragOver()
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
		a.paneWidth, _ = c.Size()
		if sidebarVisible {
			a.sidebarWidth = min(a.sidebarWidth, max(180, a.paneWidth-420))
			a.paneWidth -= a.sidebarWidth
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

			if a.failure != "" {
				a.errorNotice(c, pal)
			}
			ui.Column(c.Key("document-pane")).Label("Document area").Grow(1).Height(0).FillWidth().Children(func() {
				if doc == nil {
					a.renderWelcomeLauncher(c, pal)
				} else {
					switch doc.Kind {
					case KindMarkdown:
						a.renderMarkdownView(c, doc, pal)
					case KindImage:
						a.renderPicture(c, doc, pal)
					case KindWord:
						a.renderWordView(c, doc, pal)
						a.officeFind(c, doc, pal)
					case KindExcel:
						a.renderExcelView(c, doc, pal)
					case KindPPT:
						a.renderPPTView(c, doc, pal)
						a.officeFind(c, doc, pal)
					case KindPDF:
						a.renderPDFView(c, doc, pal)
					case KindCode, KindHTML:
						a.renderCodeView(c, doc, pal)
					case KindTXT:
						a.renderTXTView(c, doc, pal)
					case KindJSON:
						a.renderJSONView(c, doc, pal)

					}
				}
			})

		})
	})

	a.syncDocumentState()
	a.closeDialog(c, pal)
	// Global Cmd+K Command Palette overlay
	var items []command.Item
	if a.palette.Open {
		items = a.commandItems()
	} else {
		a.tabsOnly = false
	}
	if id, chosen := command.Palette(c, &a.palette, items); chosen {
		a.runCommand(c, id)
	}
}

func (a *App) newTab() {
	a.NewBlank(KindMarkdown)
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
	readOnly := !doc.canSave()
	if m.Item("Save").Shortcut(ui.Cmd, ui.KeyS).Disabled(readOnly).Chosen() {
		a.SaveActive(false)
	}
	if m.Item("Save As…").Shortcut(ui.Cmd|ui.Shift, ui.KeyS).Disabled(readOnly).Chosen() {
		a.SaveActive(true)
	}
	if m.Item("Export PDF…").Shortcut(ui.Cmd|ui.Shift, ui.KeyE).Disabled(!doc.canExport() || doc.LargeText != nil).Chosen() {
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
	a.viewMenu(m, doc)
	m.Separator()
	if m.Item("New Tab").Shortcut(ui.Cmd, ui.KeyT).Chosen() {
		a.newTab()
	}
	if m.Item("Close Tab").Shortcut(ui.Cmd, ui.KeyW).Chosen() {
		a.CloseActiveTab()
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
		a.compact = a.paneWidth-2*inset < 560
		extra := a.titleTools(c, doc, pal, leadPad, barH)
		if extra > 0 {
			pad := leadPad + extra + 6
			if 2*pad+140 > a.paneWidth {
				bar.Padding(0, right, 0, pad)
			} else {
				bar.Padding(0, pad)
			}
		}
		if source || bar.Hovered() || a.wordCountOpen || a.outlinePopoverOpen {
			group := ui.Row(c.Key("title-accessories")).Absolute().Right(right).Top(0).Bottom(0).AlignItems(ui.Center).Gap(6)
			group.Children(func() { a.titleAccessories(c, doc, pal, source) })
			pad := max(inset, leadPad+extra+6, right+group.Bounds().W)
			if 2*pad+140 > a.paneWidth && extra > 0 {
				bar.Padding(0, right+group.Bounds().W, 0, leadPad+extra+6)
			} else {
				bar.Padding(0, pad)
			}
		}
		if doc == nil {
			return
		}
		ink := ui.RGB(51, 51, 51)
		b := ui.ButtonBase(c.Key("document-menu")).Label("Document actions").KeepFocus().Height(barH).MaxWidthPercent(100).
			Row().AlignItems(ui.Center).Gap(5).Clip().Cursor(ui.CursorPointer)
		b.PopoverMenuButton(a.documentMenu, ui.PopoverMenuButtonOptions{Open: &a.titleMenuOpen})
		b.Children(func() {
			sidebarIcon(c, iconPage, pal.TextMuted)
			ui.Text(c, doc.filename()).SingleLine().TruncateMiddle().FontSize(12.5).FontWeight(500).TextColor(ink)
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
	if doc != nil && doc.LargeText == nil && !doc.logView && (doc.Kind == KindMarkdown || doc.Kind == KindWord || doc.Kind == KindTXT) && (doc.Kind == KindMarkdown || a.paneWidth > 600) {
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
	inactive, line := ui.RGB(240, 240, 240), ui.RGB(226, 226, 226)
	ui.Row(c.Key("tabs")).Role(ui.RoleTabList).Label("Document tabs").FillWidth().Height(26).Shrink(0).Children(func() {
		closeIdx := -1
		count := min(len(a.tabs), max(1, int((a.paneWidth-60)/125)))
		start := max(0, min(a.activeIdx-count/2, len(a.tabs)-count))
		for i := start; i < start+count; i++ {
			doc := a.tabs[i]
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
					ui.Text(c, doc.filename()).SingleLine().TruncateMiddle().FontSize(12).FontWeight(weight).TextColor(ink).Tooltip(doc.filename())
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
		if count < len(a.tabs) {
			if quiet(c, pal, "All tabs", "…", false).Clicked() {
				a.tabsOnly = true
				a.OpenPalette()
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

func (a *App) commandItems() []command.Item {
	openTitle := "Open File…"
	if osutil.SupportsUnifiedOpen {
		openTitle = "Open…"
	}
	items := []command.Item{
		{ID: "file.open", Title: openTitle, Detail: "Word, Excel, PPT, Markdown, PDF, images, text, source code, and folders", Keywords: "open load file folder image photo png jpg jpeg svg webp gif bmp", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyO}},
		{ID: "file.openfolder", Title: "Open Folder… (Workspace Sidebar)", Keywords: "open folder directory workspace"},
		{ID: "new.md", Title: "New Markdown Document", Detail: "Live preview", Keywords: "new markdown md"},
		{ID: "new.docx", Title: "New Word Document (.docx)", Detail: "Editable page layout", Keywords: "new word docx"},
		{ID: "new.xlsx", Title: "New Excel Spreadsheet (.xlsx)", Detail: "Sheets and formulas", Keywords: "new excel sheet xlsx csv"},
		{ID: "new.pptx", Title: "New PowerPoint Deck (.pptx)", Detail: "Slides and presentation mode", Keywords: "new ppt slide presentation"},
		{ID: "new.json", Title: "New JSON Document", Detail: "Source, tree and path search", Keywords: "new json"},
		{ID: "new.html", Title: "New HTML Document", Detail: "HTML source code", Keywords: "new html"},
		{ID: "new.code", Title: "New Code File", Detail: "Blank Go source file", Keywords: "new code source go"},
		{ID: "new.txt", Title: "New Plain Text Document", Detail: "Distraction-free plain text", Keywords: "new txt text"},
		{ID: "view.sidebar", Title: "Toggle Sidebar", Keywords: "workspace files", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyL}},
		{ID: "view.sidebar.search", Title: "Search Files", Keywords: "filter workspace sidebar", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyF}},
	}
	if d := a.activeDoc(); d != nil {
		if d.canSave() {
			items = append(items,
				command.Item{ID: "file.save", Title: "Save", Detail: "Save current document", Keywords: "save write", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyS}},
				command.Item{ID: "file.saveas", Title: "Save As…", Detail: "Save to a new file path", Keywords: "save as", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyS}},
			)
		}
		if d.canExport() {
			items = append(items, command.Item{ID: "file.pdf", Title: "Export Vector PDF & Preview", Detail: "Open the PDF after exporting", Keywords: "export pdf print", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyE}})
		}
		add := func(id, title string) { items = append(items, command.Item{ID: id, Title: title}) }
		switch d.Kind {
		case KindMarkdown:
			add("view.focus", "Toggle paragraph focus")
			add("view.mdmode", "Cycle Markdown View (Live / Source / Split)")
			add("conv.md2docx", "Convert Markdown → Word (.docx)")
			add("conv.md2pptx", "Convert Markdown → PowerPoint (.pptx)")
		case KindWord, KindPPT, KindExcel:
			add("tools", "Toggle formatting and insert tools")
		case KindTXT:
			if d.Editor != nil {
				add("wrap", "Toggle word wrap")
				add("lines", "Toggle line numbers")
				add("mono", "Toggle monospaced text")
			}
		case KindCode, KindHTML:
			if d.Editor != nil {
				add("wrap", "Toggle word wrap")
				add("goto", "Go to line")
				add("copy", "Copy selection or line")
			}

		case KindJSON:
			add("query", "Query JSON path")
		}
		if d.hasOutline() {
			add("outline", "Show document navigation")
		}
	}
	if a.tabsOnly {
		items = nil
	}
	for _, d := range a.tabs {
		if len(a.tabs) > 1 {
			items = append(items, command.Item{ID: fmt.Sprintf("tab.%d", d.ID), Title: "Switch to " + d.filename(), Detail: d.Path})
		}
	}
	return items
}

func (a *App) runCommand(c *ui.Context, id string) {
	d := a.activeDoc()
	if d != nil {
		for i, tab := range a.tabs {
			if id == fmt.Sprintf("tab.%d", tab.ID) {
				a.activeIdx = i
				return
			}
		}
		switch id {
		case "outline":
			a.showSidebar, a.outlineOpen, a.searchOpen = true, true, false
			a.fileFilter = ""
			return
		case "tools":
			d.tools = !d.tools
			return
		case "lines":
			d.lines = !d.lines
			return
		case "mono":
			d.mono = !d.mono
			return
		case "wrap":
			d.SoftWrap = !d.SoftWrap
			if d.Editor != nil {
				d.Editor.SoftWrap = d.SoftWrap
			}
			return
		case "query":
			d.findOpen = true
			d.findFocus = true
			return
		case "goto":
			if d.Editor != nil {
				d.Editor.Run(editor.GoToLine)
			}
			return
		case "copy":
			if d.Editor != nil {
				d.Editor.Run(editor.Copy)
			}
			return

		}
	}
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
		a.NewBlank(KindMarkdown)
	case "new.docx":
		a.NewBlank(KindWord)
	case "new.xlsx":
		a.NewBlank(KindExcel)
	case "new.pptx":
		a.NewBlank(KindPPT)
	case "new.json":
		a.NewBlank(KindJSON)
	case "new.html":
		a.NewBlank(KindHTML)
	case "new.code":
		a.NewBlank(KindCode)
	case "new.txt":
		a.NewBlank(KindTXT)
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
