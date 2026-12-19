package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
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
	folderMenuOpen                  bool
	titleMenuOpen, moreOpen         bool
	accessoryDocID                  int
	more                            moreActions
	shortcut                        bool
	wordCountOpen                   bool
	outlinePopoverOpen              bool
	recentWorkspaces                []string
	searchOptions                   searchOptions
	workspaceRoot                   string
	files                           workspaceTree
	explorer                        explorerState
	fileFilter                      string
	filterFocused                   bool
	dragWidth                       float32
	resizing                        bool
	palette                         command.State
	languageDoc                     *TabDoc
	languageItems                   []command.Item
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
	videoOwnsScreen bool
}

// NewApp constructs the Silkpane application state.
func NewApp() *App {
	return &App{
		sidebarWidth: 270,
		nextID:       1,
	}
}

// OpenPath opens a local file (from CLI args, Finder double-click, Drag & Drop, or Cmd+O).
func (a *App) OpenPath(path string) {
	a.openPath(path, false)
}

// OpenPaths switches folders first so a mixed selection keeps every file
// the user explicitly chose, regardless of the order supplied by the OS.
func (a *App) OpenPaths(paths []string) {
	if len(paths) == 1 {
		a.OpenPath(paths[0])
		return
	}
	var files []string
	for _, path := range paths {
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			a.OpenFolder(path)
		} else {
			files = append(files, path)
		}
	}
	for _, path := range files {
		a.OpenPath(path)
	}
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
	doc, err := openDocument(a.allocID(), path, a.refreshWindow, a.Win != nil)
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
	// A draft retained across a folder switch needs an explicit save.
	if active.Kind == KindPDF || !a.inWorkspace(active.Path) {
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
		Dirty:    true,
	}
	doc.initText(content)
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
	parent := 0
	if v := a.tabs[idx].video; idx == a.activeIdx && v != nil && v.clip != nil {
		parent = v.clip.parent
	}
	a.tabs[idx].Close()
	a.tabs = slices.Delete(a.tabs, idx, idx+1)
	if idx < a.activeIdx {
		a.activeIdx--
	} else if a.activeIdx >= len(a.tabs) {
		a.activeIdx = len(a.tabs) - 1
	}
	if parent != 0 {
		for i, d := range a.tabs {
			if d.ID == parent {
				a.activeIdx = i
				break
			}
		}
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
			a.displayed.finishInline(true)
			if a.displayed.Kind == KindVideo && a.displayed.Presenting {
				a.toggleVideoScreen(a.displayed)
			}
			if v := a.displayed.video; v != nil && v.player != nil {
				v.player.Pause()
			}
			a.displayed.releaseImages()
		}
		a.displayed = doc
	}
	find := a.Win != nil && doc.canFindPDF()
	if !find {
		a.pdfHost.detach()
	}
	for _, it := range a.pdfMenuItems {
		setMenuEnabled(it, find)
	}
	zoom := doc.canZoom()
	for i, it := range a.zoomMenuItems {
		setMenuEnabled(it, zoom)
		if it != nil && i >= 2 && i < 4 {
			label := [2]string{actualSize, fitWidth}[i-2]
			if zoom && doc.Kind == KindImage {
				label = [2]string{actualPixels, fitWindow}[i-2]
			}
			if it.Label != label {
				it.SetLabel(label)
			}
		}
	}
	for _, it := range a.saveMenuItems {
		setMenuEnabled(it, doc.canSave())
	}
	setMenuEnabled(a.exportMenuItem, doc.canExport())
}

// Zoom handles the native View menu for both images and PDFs.
func (a *App) Zoom(key ui.Key) {
	d := a.activeDoc()
	if !d.canZoom() {
		return
	}
	if d.Kind == KindImage {
		d.picture.zoomKey(key)
	} else if d.PDFNative != nil && a.Win != nil {
		a.pdfHost.zoomOp(key)
	} else if !nativePDFOnly {
		d.pdfManual = key != ui.Key9
		switch key {
		case ui.KeyEqual:
			d.PDFZoom = min(max(4, d.PDFZoom), d.PDFZoom*1.25)
		case ui.KeyMinus:
			d.PDFZoom = max(min(0.25, d.PDFZoom), d.PDFZoom/1.25)
		case ui.Key0:
			d.PDFZoom = 1
		}
	}
	a.refreshWindow()
}

// PDFFind focuses the PDF search bar and restores keyboard focus to the MyGo surface.
func (a *App) PDFFind() {
	doc := a.activeDoc()
	if a.Win == nil || !doc.canFindPDF() {
		return
	}
	doc.findOpen = true
	doc.PDFFindFocus = true
	a.pdfHost.restoreSurfaceFocus(a.Win)
	a.refreshWindow()
}

// StepPDFFind jumps to the next or previous native PDF search match.
func (a *App) StepPDFFind(delta int) {
	doc := a.activeDoc()
	if a.Win == nil || !doc.canFindPDF() {
		return
	}
	a.pdfHost.stepMatch(doc.PDFNative, delta)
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
				win.Update(func() { a.OpenPaths(paths) })
			})
		})
		return
	}
	go func() {
		codeExts := []string{"txt", "log", "jsonl", "ndjson"}
		for _, lang := range editor.Languages() {
			for _, ext := range lang.Extensions {
				if DetectKind(ext) == KindCode {
					codeExts = append(codeExts, strings.TrimPrefix(ext, "."))
				}
			}
		}
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:   win,
			Title:    "Open Document",
			Multiple: true,
			Filters: []mygo.FileFilter{
				{Name: "All Files", Extensions: []string{"*"}},
				{Name: "Images", Extensions: pictureExtensions},
				{Name: "Videos", Extensions: videoExtensions},
				{Name: "Code", Extensions: codeExts},
				{Name: "Markdown", Extensions: []string{"md", "markdown", "mdown"}},
				{Name: "Word", Extensions: []string{"docx"}},
				{Name: "Excel", Extensions: []string{"xlsx", "xlsm", "csv", "tsv"}},
				{Name: "PowerPoint", Extensions: []string{"pptx"}},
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
	doc.finishInline(true)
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
				a.OpenPath(out) // Open the exported PDF in a new tab.
			})
		}
	}()
}

// ToggleSidebar shows or hides the workspace file tree.
func (a *App) ToggleSidebar() {
	a.showSidebar = !a.showSidebar
	if !a.showSidebar {
		a.explorer.edit = nil
		a.files.setScope("")
		a.folderMenuOpen = false
		a.searchOpen = false
		a.fileFilter = ""
	}
	a.refreshWindow()
}

// ToggleFileSearch opens the Files sidebar and focuses its filter, or dismisses it.
func (a *App) ToggleFileSearch() {
	if a.outlineOpen {
		a.outlineOpen, a.searchOpen = false, false
		a.fileFilter = ""
	}
	a.toggleSidebarSearch()
}

func (a *App) toggleSidebarSearch() {
	a.explorer.edit = nil
	a.files.setScope("")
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
		if doc := a.activeDoc(); doc.editingMarkdown() {
			doc.toggleSourceMode()
		}
	}

	root := ui.Row(c).Fill().Background(pal.PaperBg)
	// Native drag & drop any file onto the window to open instantaneously!
	a.fileDragOver = root.FileDragOver()
	if dropped := root.DroppedFiles(); len(dropped) > 0 {
		a.OpenPaths(dropped)
	}

	root.Children(func() {
		doc := a.activeDoc()
		if doc != nil {
			doc.refreshEditor()
		}

		presenting := doc != nil && doc.Presenting
		if presenting {
			a.moreOpen, a.titleMenuOpen = false, false
		}
		sidebarVisible := a.showSidebar && !presenting
		tb := c.TitleBar()
		barH := max(float32(32), tb.Height)
		leadPad := max(float32(14), tb.Left+8)
		a.filterFocused = false
		a.paneWidth, _ = c.Size()
		if sidebarVisible {
			a.sidebarWidth = min(a.sidebarWidth, max(180, a.paneWidth-420))
			a.renderSidebar(c, doc, pal, barH)
			a.paneWidth -= a.sidebarWidth
			if next := a.activeDoc(); next != doc {
				doc = next
				if doc != nil {
					doc.refreshEditor()
				}
				presenting = doc != nil && doc.Presenting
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
					case KindVideo:
						a.renderVideo(c, doc)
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
					case KindCode:
						a.renderCodeView(c, doc, pal)
					}
				}
			})

		})
	})

	a.syncDocumentState()
	a.closeDialog(c, pal)
	a.deleteDialog(c, pal)
	a.renderPalette(c)
}

func (a *App) renderPalette(c *ui.Context) {
	var items []command.Item
	if d := a.languageDoc; d != nil {
		if a.activeDoc() != d || d.Kind != KindCode {
			a.palette.Open = false
		}
		a.palette.Label, a.palette.Placeholder = "Language Mode", "Search languages or extensions…"
		if id, chosen := command.Palette(c, &a.palette, a.languageItems); chosen {
			if id == autoDetect {
				d.detectLanguage()
			} else {
				d.setLanguage(editor.LanguageNamed(id))
			}
		}
		if !a.palette.Open {
			a.languageDoc, a.languageItems = nil, nil
		}
		return
	}
	if a.tabsOnly {
		a.palette.Label, a.palette.Placeholder = "All tabs", "Search open tabs…"
	} else {
		a.palette.Label, a.palette.Placeholder = "Command Palette", "Type a command or format…"
	}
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
	if doc.MDMode == mdSource {
		doc.MDMode = mdLive
	} else {
		doc.MDMode = mdSource
	}
}

func revealLabel() string {
	switch runtime.GOOS {
	case "darwin":
		return "Reveal in Finder"
	case "windows":
		return "Show in File Explorer"
	default:
		return "Show in Folder"
	}
}

func (a *App) documentMenu(m *ui.Menu) {
	doc := a.activeDoc()
	if doc == nil {
		return
	}
	if m.Item(revealLabel()).Disabled(doc.Path == "").Chosen() {
		mygo.Shell.ShowItemInFolder(doc.Path)
	}
	m.Separator()
	readOnly := !doc.canSave()
	save := m.Item("Save").Shortcut(ui.Cmd, ui.KeyS).Disabled(readOnly)
	if doc.isEdited() {
		save.Trailing("Edited")
	}
	if save.Chosen() {
		a.SaveActive(false)
	}
	saveAs := m.Item("Save As…").Shortcut(ui.Cmd|ui.Shift, ui.KeyS).Disabled(readOnly)
	if doc.Kind == KindExcel && doc.delimited() {
		saveAs.Trailing("XLSX")
	}
	if saveAs.Chosen() {
		a.SaveActive(true)
	}
	if m.Item("Export PDF…").Shortcut(ui.Cmd|ui.Shift, ui.KeyE).Disabled(!doc.canExport()).Chosen() {
		a.ExportActivePDF()
	}
	if doc.editingMarkdown() && (doc.MDMode != mdSource || !a.shortcut) {
		m.Separator()
		label := "Source Code Mode"
		if doc.MDMode == mdSource {
			label = "Exit Source Code Mode"
		}
		if m.Item(label).Shortcut(ui.Cmd, ui.KeySlash).Chosen() {
			doc.toggleSourceMode()
		}
	}
	a.fileViewMenu(m, doc)
	m.Separator()
	if m.Item("New Tab").Shortcut(ui.Cmd, ui.KeyT).Chosen() {
		a.newTab()
	}
	if m.Item("Close Tab").Shortcut(ui.Cmd, ui.KeyW).Chosen() {
		a.CloseActiveTab()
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
				} else if doc.isEdited() {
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
		b := sidebarButton(c.Key("new"), pal, "New Tab ("+ui.ShortcutText(ui.Cmd, ui.KeyT)+")").Label("New Tab").Size(28, 26).Radius(0).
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

func (a *App) hasMore(d *TabDoc) bool {
	return !d.Presenting && a.accessoryDocID == d.ID && a.more != 0
}

func (a *App) commandItems() []command.Item {
	openTitle := "Open File…"
	if osutil.SupportsUnifiedOpen {
		openTitle = "Open…"
	}
	items := make([]command.Item, 0, 24+len(a.tabs))
	add := func(id, title string) *command.Item {
		items = append(items, command.Item{ID: id, Title: title})
		return &items[len(items)-1]
	}
	open := add("file.open", openTitle)
	open.Detail = "Word, Excel, PowerPoint, Markdown, PDF, images, code and folders"
	open.Keywords = "open load file folder image photo png jpg jpeg svg webp gif bmp"
	open.Shortcut = command.Shortcut{Mods: ui.Cmd, Key: ui.KeyO}
	add("file.openfolder", "Open Folder… (Workspace Sidebar)").Keywords = "open folder directory workspace"
	for _, opt := range NewFileOptions() {
		newFile := add(opt.id, "New "+opt.Name)
		newFile.Detail, newFile.Keywords = opt.detail, "new file "+opt.keywords
	}
	sidebar := add("view.sidebar", "Toggle Sidebar")
	sidebar.Keywords = "workspace files"
	sidebar.Shortcut = command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyL}
	search := add("view.sidebar.search", "Search Files")
	search.Keywords = "filter workspace sidebar"
	search.Shortcut = command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyF}
	if d := a.activeDoc(); d != nil {
		if d.canSave() {
			save := add("file.save", "Save")
			save.Detail, save.Keywords = "Save current document", "save write"
			save.Shortcut = command.Shortcut{Mods: ui.Cmd, Key: ui.KeyS}
			saveAs := add("file.saveas", "Save As…")
			saveAs.Detail, saveAs.Keywords = "Save to a new file path", "save as"
			saveAs.Shortcut = command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyS}
		}
		if d.canExport() {
			export := add("file.pdf", "Export Vector PDF & Preview")
			export.Detail, export.Keywords = "Open the PDF after exporting", "export pdf print"
			export.Shortcut = command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyE}
		}
		if a.hasMore(d) {
			add("view.more", "More document actions…")
		}
		switch d.Kind {
		case KindMarkdown:
			add("view.outline", "Show Outline Popover")
			add("view.count", "Word Count")
			if d.MDMode != mdReading {
				add("view.focus", "Toggle paragraph focus")
				add("view.mdmode", "Cycle Markdown View (Live / Source / Split)")
			}
			add("conv.md2docx", "Convert Markdown → Word (.docx)")
			add("conv.md2pptx", "Convert Markdown → PowerPoint (.pptx)")
		case KindWord, KindPPT, KindExcel:
			if !d.Presenting {
				add("tools", "Toggle formatting and insert tools")
			}
		case KindCode:
			language := add("language", changeLanguage)
			language.Detail, language.Keywords = d.CodeLang, "syntax highlighting"
			if d.Editor != nil {
				add("wrap", "Toggle word wrap")
				add("copy", "Copy selection or line")
			}
			if d.Editor != nil || d.LargeText != nil {
				add("goto", "Go to line")
			}
		}
		if !d.Presenting && d.hasOutline() {
			if d.Kind == KindPDF {
				add("pages", "Toggle Pages")
			} else {
				add("outline", "Show document navigation")
			}
		}
	}
	if a.tabsOnly {
		items = items[:0]
	}
	for _, d := range a.tabs {
		if len(a.tabs) > 1 {
			add(fmt.Sprintf("tab.%d", d.ID), "Switch to "+d.filename()).Detail = d.Path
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
		case "pages":
			a.togglePages()
			return
		case "outline":
			a.showOutlineSidebar()
			return
		case "view.more":
			a.moreOpen = a.hasMore(d)
			return
		case "view.outline", "view.count":
			a.outlinePopoverOpen, a.wordCountOpen = id == "view.outline", id == "view.count"
			return
		case "tools":
			d.toggleTools()
			return
		case "language":
			a.chooseLanguage(d)
			return
		case "wrap":
			if d.Editor != nil {
				d.Editor.SoftWrap = !d.Editor.SoftWrap
			}
			return
		case "goto":
			if d.Editor != nil {
				d.Editor.Run(editor.GoToLine)
			} else if d.LargeText != nil {
				d.openLineJump()
			}
			return
		case "copy":
			if d.Editor != nil {
				d.Editor.Run(editor.Copy)
			}
			return

		}
	}
	for _, opt := range NewFileOptions() {
		if id == opt.id {
			a.NewBlank(opt.Kind)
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
	case "view.sidebar":
		a.ToggleSidebar()
	case "view.sidebar.search":
		a.ToggleFileSearch()
	case "view.focus":
		if doc := a.activeDoc(); doc.editingMarkdown() {
			doc.FocusMode = !doc.FocusMode
		}
	case "view.mdmode":
		if doc := a.activeDoc(); doc.editingMarkdown() {
			doc.MDMode = (doc.MDMode + 1) % (mdSplit + 1)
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
