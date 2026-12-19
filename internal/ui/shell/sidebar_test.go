package shell

import (
	"context"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/lgqfhwy/silkpane/internal/engine/textdoc"
	"github.com/lgqfhwy/silkpane/internal/theme"
)

func workspaceFixture(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func awaitSidebar(t *testing.T, tt *ui.Tester, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !ready() {
		if time.Now().After(deadline) {
			t.Fatalf("sidebar did not settle: %v", tt.Texts())
		}
		time.Sleep(time.Millisecond)
		tt.Frame()
	}
}

func sidebarClick(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
}

func openWorkspaceMenu(t *testing.T, tt *ui.Tester) {
	t.Helper()
	footer, ok := tt.Find("Workspace footer")
	if !ok {
		t.Fatal("missing workspace footer")
	}
	tt.ClickAt(footer.X+footer.W/2, footer.Y+footer.H/2)
	tt.Frame()
	if _, ok := tt.Find("New File"); !ok {
		t.Fatal("the folder name did not open the workspace menu")
	}
}

func clickTitleButton(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	bar, ok := tt.Find("Document title bar")
	if !ok {
		t.Fatal("missing title bar")
	}
	tt.Move(bar.X+bar.W/2, bar.Y+bar.H/2)
	sidebarClick(t, tt, label)
}

func chooseTitleAction(t *testing.T, tt *ui.Tester, action string) {
	t.Helper()
	clickTitleButton(t, tt, "More")
	if err := tt.ChooseMenuItem(action); err != nil {
		t.Fatalf("choose %q from %v: %v", action, tt.Menu(), err)
	}
	tt.Frame()
}

func checkTabCount(t *testing.T, a *App, tt *ui.Tester, want int) {
	t.Helper()
	_, bar := tt.Find("Document tabs")
	if len(a.tabs) != want || bar != (want > 1) {
		t.Fatalf("got %d tabs, tab bar visible=%t; want %d tabs", len(a.tabs), bar, want)
	}
}

func checkSelection(t *testing.T, tt *ui.Tester, role ui.Role, label string, want bool) {
	t.Helper()
	node, ok := tt.AccessByRole(role, label)
	if !ok || node.Selected != want {
		t.Fatalf("%q selected=%v, found=%v, want %v", label, node.Selected, ok, want)
	}
}

func checkSearch(t *testing.T, tt *ui.Tester, open bool) {
	t.Helper()
	toggle, ok := tt.AccessByRole(ui.RoleToggleButton, "Toggle file search")
	if ok == open || toggle.Checked {
		t.Fatalf("search toggle = %+v, want open %v", toggle, open)
	}
	field, exists := tt.AccessByRole(ui.RoleTextField, "Search files")
	if exists != open || open && (!field.Focused || field.Placeholder != "Search files…") {
		t.Fatalf("search field = %+v, exists %v, want open %v", field, exists, open)
	}
	if _, exists := tt.Find("OUTLINE"); exists {
		t.Fatal("Files and Outline headers appeared together")
	}
	if _, exists := tt.AccessByRole(ui.RoleTab, "Files"); exists {
		t.Fatal("Files should be a heading, not a tab")
	}
}

func TestFileRowFilenameInk(t *testing.T) {
	pal := theme.Default()
	pal.Text, pal.TextMuted = ui.RGB(180, 0, 0), ui.RGB(0, 135, 0)
	for _, active := range []bool{false, true} {
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Background(pal.SidebarBg).Children(func() {
				fileRow(c, pal, &fsEntry{Name: "Working notes.Md"}, 1, active, false)
			})
		}, 270, 64)
		ink := pal.TextMuted
		if active {
			ink = pal.Text
		}
		img := tt.Image()
		bounds, ok := tt.Find("Working notes.Md")
		if !ok || bounds.W <= 0 {
			t.Fatal("missing filename")
		}
		// Check the document icon, the stem, and the extension independently.
		for _, span := range [][2]int{{32, 44}, {50, 90}, {115, 150}} {
			found := false
			for x := span[0]; x < span[1]; x++ {
				for y := 4; y < 28; y++ {
					v := img.RGBAAt(x, y)
					if ink.R > ink.G && int(v.R)-int(v.G) > 60 || ink.G > ink.R && int(v.G)-int(v.R) > 60 {
						found = true
					}
					if ink.R > ink.G && int(v.G)-int(v.R) > 60 || ink.G > ink.R && int(v.R)-int(v.G) > 60 {
						t.Fatalf("mixed file ink at %d,%d", x, y)
					}
				}
			}
			if !found {
				t.Fatalf("missing filename/icon ink in %v, active=%v", span, active)
			}
		}
	}
}

func TestSidebarWithoutFolder(t *testing.T) {
	a := NewApp()
	a.ToggleSidebar()
	tt := ui.NewTester(a.View, 900, 640)
	checkSearch(t, tt, false)
	if _, ok := tt.AccessByRole(ui.RoleMenuButton, "Open Folder…"); !ok || tt.HasText("Open Documents") {
		t.Fatal("unexpected empty workspace footer or document list")
	}
	openWorkspaceMenu(t, tt)
	for _, label := range []string{"Refresh Folder", revealLabel()} {
		if item, ok := tt.Access(label); !ok || !item.Disabled {
			t.Fatalf("%s should be disabled without a folder", label)
		}
	}
	if _, ok := tt.Find("Recent Locations"); ok {
		t.Fatal("unexpected empty recent locations section")
	}
	sidebarClick(t, tt, "New File")
	checkSelection(t, tt, ui.RoleTreeItem, "Untitled.txt •", true)
	tt.Key(ui.Cmd|ui.Shift, ui.KeyF)
	tt.Type("untitled")
	checkSearch(t, tt, true)
	tt.Move(60, 40)
	tt.Key(ui.Cmd|ui.Shift, ui.KeyF)
	checkSearch(t, tt, false)
	if a.fileFilter != "" || a.activeDoc().Path != "" {
		t.Fatal("unsaved document or filter state changed unexpectedly")
	}
}

func TestSidebarWorkspace(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"Notes/readme.md", "src/main.go", "src/tools/deep.PY", "Z.pptx", "a.docx", "B.xlsx", "run.py", ".env", ".gitignore", ".editorconfig", ".git/secret", ".vscode/task.json", "node_modules/pkg/a.js", "target/out", "dist/out", "__pycache__/mod", ".private", ".DS_Store"} {
		workspaceFixture(t, dir, name, "")
	}
	office := map[string]DocKind{"a.docx": KindWord, "B.xlsx": KindExcel, "Z.pptx": KindPPT}
	for name, kind := range office {
		if err := NewSampleTab(1, kind).Save(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	a := NewApp()
	a.OpenPath(dir)
	if a.workspaceRoot != dir || !a.showSidebar || len(a.tabs) != 0 || a.files.root.Loaded || len(a.files.pending) > 0 {
		t.Fatal("OpenPath(dir) should activate a lazy workspace on Welcome")
	}
	tt := ui.NewTester(a.View, 1080, 720)
	awaitSidebar(t, tt, func() bool { return a.files.root.Loaded })
	var names []string
	for _, e := range a.files.root.Children {
		names = append(names, e.Name)
		if e.Depth != 1 || e.Loaded || e.Expanded {
			t.Errorf("unexpected initial entry %+v", e)
		}
	}
	if want := []string{".vscode", "__pycache__", "dist", "node_modules", "Notes", "src", "target", ".editorconfig", ".env", ".gitignore", ".private", "a.docx", "B.xlsx", "run.py", "Z.pptx"}; !slices.Equal(names, want) {
		t.Fatalf("entries %v, want %v", names, want)
	}
	sidebarClick(t, tt, "src")
	awaitSidebar(t, tt, func() bool { return tt.HasText("main.go") })
	sidebarClick(t, tt, "main.go")
	if a.activeDoc() == nil || a.activeDoc().Path != filepath.Join(dir, "src", "main.go") {
		t.Fatal("file did not open")
	}
	checkSelection(t, tt, ui.RoleTreeItem, "main.go", true)
	sidebarClick(t, tt, "main.go")
	if len(a.tabs) != 1 {
		t.Fatal("opening same file duplicated its tab")
	}
	sidebarClick(t, tt, "src")
	if tt.HasText("tools") {
		t.Fatal("folder did not collapse")
	}
	checkSearch(t, tt, false)
	sidebarClick(t, tt, "Toggle file search")
	checkSearch(t, tt, true)
	tt.Type("DEEP")
	awaitSidebar(t, tt, func() bool { return tt.HasText("deep.PY") })
	if tt.HasText("run.py") || !a.files.root.Expanded {
		t.Fatal("filter changed expansion or included a non-match")
	}
	tt.Key(0, ui.KeyEscape)
	checkSearch(t, tt, false)
	if a.fileFilter != "" || tt.HasText("deep.PY") || !tt.HasText("run.py") {
		t.Fatal("clearing filter did not restore the tree")
	}
	for name, kind := range office {
		sidebarClick(t, tt, name)
		if a.activeDoc().Kind != kind {
			t.Fatalf("tree opened %s as %v", name, a.activeDoc().Kind)
		}
	}
	sidebarClick(t, tt, "src")
	workspaceFixture(t, dir, "src/new.md", "# Fresh")
	openWorkspaceMenu(t, tt)
	sidebarClick(t, tt, "Refresh Folder")
	awaitSidebar(t, tt, func() bool { return tt.HasText("new.md") })
	workspaceFixture(t, dir, "Untitled.md", "keep me")
	openWorkspaceMenu(t, tt)
	sidebarClick(t, tt, "New File")
	nameItem(t, tt, "File name", "Untitled.md")
	if !tt.Focused("File name") {
		t.Fatal("name collision dismissed the input")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	nameItem(t, tt, "File name", "Untitled 2.md")
	awaitSidebar(t, tt, func() bool { return a.activeDoc().Title == "Untitled 2.md" && a.files.root.Loaded })
	checkTabCount(t, a, tt, 1)
	checkSelection(t, tt, ui.RoleTreeItem, "Untitled 2.md", true)
	old, _ := os.ReadFile(filepath.Join(dir, "Untitled.md"))
	fresh, err := os.ReadFile(filepath.Join(dir, "Untitled 2.md"))
	if string(old) != "keep me" || err != nil || len(fresh) != 0 {
		t.Fatal("new markdown creation was not exclusive")
	}
}

func TestSidebarSwitchesInPlace(t *testing.T) {
	dir := t.TempDir()
	names := []string{"note-a.md", "note-b.log", "note-c.md"}
	for _, name := range names {
		workspaceFixture(t, dir, name, "Content of "+name+"\n")
	}
	if err := os.Truncate(filepath.Join(dir, names[1]), textdoc.LargeFileThreshold); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"tree", "search"} {
		t.Run(mode, func(t *testing.T) {
			a := NewApp()
			a.OpenFolder(dir)
			tt := ui.NewTester(a.View, 900, 600)
			if mode == "search" {
				sidebarClick(t, tt, "Toggle file search")
				tt.Type("note-")
			}
			awaitSidebar(t, tt, func() bool { return tt.HasText(names[2]) })
			var mapped *TabDoc
			for _, name := range names {
				sidebarClick(t, tt, name)
				checkTabCount(t, a, tt, 1)
				doc := a.activeDoc()
				if doc.Path != filepath.Join(dir, name) || doc.Title != name {
					t.Fatalf("opened %q (%q), want %q", doc.Path, doc.Title, name)
				}
				checkSelection(t, tt, ui.RoleTreeItem, name, true)
				want := "Content of " + name + "\n"
				if name == names[1] {
					if doc.LargeText == nil || doc.LargeText.Line(0)+"\n" != want {
						t.Fatal("did not open the mapped log")
					}
					mapped = doc
					t.Cleanup(doc.Close)
				} else if got := doc.Editor.Buffer.String(); got != want {
					t.Fatalf("content %q, want %q", got, want)
				}
			}
			if mapped.LargeText != nil {
				t.Fatal("replaced document still holds the mapped log")
			}
			// With the sidebar hidden, only the document title can show the filename.
			tt.Key(ui.Cmd|ui.Shift, ui.KeyL)
			if _, ok := tt.Find(names[2]); !ok {
				t.Fatal("document title did not switch to the last file")
			}
		})
	}
}

func TestSidebarExplicitTabs(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"first.md", "second.md", "third.md"} {
		workspaceFixture(t, dir, name, name)
	}
	a := NewApp()
	a.OpenFolder(dir)
	tt := ui.NewTester(a.View, 900, 600)
	awaitSidebar(t, tt, func() bool { return a.files.root.Loaded })
	sidebarClick(t, tt, "first.md")
	first := a.activeDoc()
	if err := tt.ClickWith(ui.Cmd, "second.md"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	checkTabCount(t, a, tt, 2)
	second := a.activeDoc()
	checkSelection(t, tt, ui.RoleTab, "second.md", true)
	for _, mods := range []ui.Modifiers{0, ui.Cmd} {
		row, _ := tt.AccessByRole(ui.RoleTreeItem, "first.md")
		tt.ClickAtWith(mods, row.Bounds.X+12, row.Bounds.Y+12)
		tt.Frame()
		checkTabCount(t, a, tt, 2)
		if a.activeDoc() != first {
			t.Fatal("click did not focus the existing tab")
		}
	}
	sidebarClick(t, tt, "third.md")
	checkTabCount(t, a, tt, 2)
	if a.activeIdx != 0 || a.tabs[0].Title != "third.md" || a.tabs[1] != second {
		t.Fatal("ordinary click failed to replace only the active tab")
	}
}

func TestSidebarSwitchSavesEdits(t *testing.T) {
	for _, failSave := range []bool{false, true} {
		t.Run(fmt.Sprintf("saveFailure=%t", failSave), func(t *testing.T) {
			dir := t.TempDir()
			path := workspaceFixture(t, dir, "first.md", "")
			workspaceFixture(t, dir, "second.md", "# Second")
			a := NewApp()
			a.OpenFolder(dir)
			tt := ui.NewTester(a.View, 900, 600)
			awaitSidebar(t, tt, func() bool { return a.files.root.Loaded })
			sidebarClick(t, tt, "first.md")
			first := a.activeDoc()
			clickTitleButton(t, tt, "Edit Markdown")
			const edits = "Keep these edits — café\n"
			first.Editor.Insert(edits)
			tt.Frame()
			if !first.Dirty {
				t.Fatal("edit did not mark the file dirty")
			}
			if failSave {
				// A directory at the save destination makes atomic rename fail on every OS.
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(path, 0755); err != nil {
					t.Fatal(err)
				}
			}
			sidebarClick(t, tt, "second.md")
			if a.activeDoc().Title != "second.md" {
				t.Fatalf("did not switch to second.md: %s", a.statusNote)
			}
			if failSave {
				checkTabCount(t, a, tt, 2)
				if a.tabs[0] != first || !first.Dirty || first.Editor.Buffer.String() != edits || !strings.Contains(a.statusNote, "Save failed") {
					t.Fatalf("failed save lost edits or error: %q", a.statusNote)
				}
			} else {
				checkTabCount(t, a, tt, 1)
				data, err := os.ReadFile(path)
				if err != nil || string(data) != edits || first.Dirty {
					t.Fatalf("auto-save left dirty=%t, disk bytes %q, error %v", first.Dirty, data, err)
				}
			}
		})
	}
}

func TestSidebarSwitchFromUntitled(t *testing.T) {
	for _, edited := range []bool{false, true} {
		t.Run(fmt.Sprintf("edited=%t", edited), func(t *testing.T) {
			a := NewApp()
			a.ToggleSidebar()
			tt := ui.NewTester(a.View, 900, 600)
			openWorkspaceMenu(t, tt)
			sidebarClick(t, tt, "New File")
			draft := a.activeDoc()
			if edited {
				draft.Editor.Insert("unsaved draft")
			}
			dir := t.TempDir()
			workspaceFixture(t, dir, "target.md", "# Target")
			a.OpenFolder(dir)
			tt.Frame()
			awaitSidebar(t, tt, func() bool { return a.files.root.Loaded })
			sidebarClick(t, tt, "target.md")
			if a.activeDoc().Title != "target.md" {
				t.Fatal("target did not open")
			}
			if edited {
				checkTabCount(t, a, tt, 2)
				if a.tabs[0] != draft || !draft.Dirty || draft.Path != "" || draft.Editor.Buffer.String() != "unsaved draft" {
					t.Fatal("untitled draft was discarded or changed")
				}
			} else {
				checkTabCount(t, a, tt, 1)
			}
		})
	}
}

func TestSidebarNewFileCommitsPendingCell(t *testing.T) {
	dir := t.TempDir()
	path := workspaceFixture(t, dir, "table.csv", "original\n")
	a := NewApp()
	a.OpenFolder(dir)
	a.OpenPath(path)
	tt := ui.NewTester(a.View, 1400, 720)
	clickTitleButton(t, tt, "Table")
	sidebarClick(t, tt, "Formula bar")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("changed")
	if !a.activeDoc().EditingCell {
		t.Fatal("expected a pending cell edit")
	}
	openWorkspaceMenu(t, tt)
	sidebarClick(t, tt, "New File")
	nameItem(t, tt, "File name", "Untitled.md")
	checkTabCount(t, a, tt, 1)
	if a.activeDoc().Path != filepath.Join(dir, "Untitled.md") {
		t.Fatal("new workspace file did not open")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "changed\n" {
		t.Fatalf("saved CSV contains %q, error %v", data, err)
	}
}

func TestSidebarOpenDocumentsAndDrop(t *testing.T) {
	a := NewApp()
	path := workspaceFixture(t, t.TempDir(), "one.md", "# One")
	a.OpenPath(path)
	if a.workspaceRoot != filepath.Dir(path) || a.files.root.Loaded {
		t.Fatal("implicit sibling workspace")
	}
	a.NewBlank(KindCode)
	tt := ui.NewTester(a.View, 1000, 680)
	dir := t.TempDir()
	if !tt.DropFiles(500, 400, dir) {
		t.Fatal("folder drop rejected")
	}
	checkSearch(t, tt, false)
	checkTabCount(t, a, tt, 0)
	if tt.HasText("Open Documents") || tt.HasText("one.md") || a.workspaceRoot != dir {
		t.Fatal("dropping a folder should clear the previous documents")
	}
	// Explicitly opening external documents still lists them above the tree.
	a.OpenPath(path)
	a.NewBlank(KindCode)
	untitled := a.activeDoc()
	tt.Frame()
	if !tt.HasText("Open Documents") || a.workspaceRoot != dir {
		t.Fatal("missing workspace or external tabs")
	}
	for _, d := range []*TabDoc{a.tabs[0], untitled} {
		node, ok := tt.AccessByRole(ui.RoleTreeItem, d.DisplayTitle())
		if !ok {
			t.Fatalf("missing open document %s", d.Title)
		}
		tt.ClickAt(node.Bounds.X+10, node.Bounds.Y+10)
		if a.activeDoc() != d {
			t.Fatalf("did not focus %s", d.Title)
		}
	}
	for len(a.tabs) > 0 {
		a.closeTab(0)
	}
	tt.Frame()
	tt.Key(ui.Cmd|ui.Shift, ui.KeyL)
	if a.showSidebar {
		t.Fatal("Welcome sidebar did not close")
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyL)
	checkSearch(t, tt, false)
	for _, key := range []ui.Key{ui.Key1, ui.Key2} {
		tt.Key(ui.Cmd, key)
		checkSearch(t, tt, false)
	}
	var folder, search bool
	for _, cmd := range a.commandItems() {
		switch cmd.ID {
		case "file.openfolder":
			folder = true
		case "view.sidebar.search":
			search = true
		case "view.sidebar.files", "view.sidebar.outline":
			t.Fatalf("obsolete palette item %s", cmd.ID)
		}
	}
	if !folder || !search {
		t.Fatal("missing workspace commands")
	}
	a.OpenPalette()
	tt.Frame()
	tt.Type("Search Files")
	tt.Key(0, ui.KeyEnter)
	checkSearch(t, tt, true)
	sidebarClick(t, tt, "Close Search")
	checkSearch(t, tt, false)
}

func TestSwitchFolderFromRecentLocations(t *testing.T) {
	a := NewApp()
	next := filepath.Join(t.TempDir(), "Next")
	target := workspaceFixture(t, next, "new.md", "# New")
	a.OpenFolder(next)
	old := t.TempDir()
	a.OpenFolder(old)
	a.OpenPath(workspaceFixture(t, old, "one.txt", "one"))
	a.OpenPath(workspaceFixture(t, old, "two.txt", "two"))
	tt := ui.NewTester(a.View, 1000, 680)
	openWorkspaceMenu(t, tt)
	sidebarClick(t, tt, "Next")
	awaitSidebar(t, tt, func() bool { return tt.HasText("new.md") })
	checkTabCount(t, a, tt, 0)
	if a.activeDoc() != nil || a.displayed != nil || tt.HasText("Open Documents") || tt.HasText("two.txt") {
		t.Fatal("recent folder left the previous document visible")
	}
	sidebarClick(t, tt, "new.md")
	checkTabCount(t, a, tt, 1)
	if a.activeDoc().Path != target {
		t.Fatal("new folder's file did not become active")
	}
}

func TestMixedFolderAndFileDrop(t *testing.T) {
	a := NewApp()
	old, next := t.TempDir(), t.TempDir()
	a.OpenPath(workspaceFixture(t, old, "old.md", ""))
	selected := workspaceFixture(t, old, "selected.md", "# Selected")
	tt := ui.NewTester(a.View, 1000, 680)
	if !tt.DropFiles(500, 400, selected, next) {
		t.Fatal("mixed drop rejected")
	}
	checkTabCount(t, a, tt, 1)
	if a.workspaceRoot != next || a.activeDoc().Path != selected {
		t.Fatal("switching folders lost a file from the same selection")
	}
}

func TestSwitchFolderKeepsUnsavedEdits(t *testing.T) {
	old, next := t.TempDir(), t.TempDir()
	a := NewApp()
	a.OpenPath(workspaceFixture(t, old, "clean.md", "# Old"))
	a.NewBlank(KindCode)
	draft := a.activeDoc()
	draft.Editor.Insert("untitled edit")
	path := workspaceFixture(t, old, "table.csv", "original\n")
	a.OpenPath(path)
	table := a.activeDoc()
	table.EditingCell, table.CellInput = true, "changed"
	a.OpenFolder(next)
	if !slices.Equal(a.tabs, []*TabDoc{draft, table}) || a.activeDoc() != table ||
		draft.Editor.Buffer.String() != "untitled edit" || !table.Dirty || table.Workbook.GetInputText(0, 0, 0) != "changed" {
		t.Fatal("switching folders should preserve only unsaved edits from the old folder")
	}
	a.openPath(workspaceFixture(t, next, "new.md", "# New"), true)
	if len(a.tabs) != 3 || a.tabs[1] != table || !table.Dirty {
		t.Fatal("opening a new file replaced an unsaved tab from another folder")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "original\n" {
		t.Fatalf("old file was modified: %q, %v", data, err)
	}
}

func TestSwitchFolderKeepsMatchingTabs(t *testing.T) {
	a := NewApp()
	old, next := t.TempDir(), t.TempDir()
	a.OpenPath(workspaceFixture(t, old, "old.md", ""))
	a.OpenPath(workspaceFixture(t, next, "sub/kept.md", ""))
	kept := a.activeDoc()
	a.OpenFolder(old)
	a.refreshFiles()
	a.OpenFolder(filepath.Join(next, "missing"))
	if a.workspaceRoot != old || len(a.tabs) != 2 || a.activeDoc() != kept {
		t.Fatal("reopening, refreshing or failing to switch folders changed tabs")
	}
	a.OpenFolder(next)
	if len(a.tabs) != 1 || a.activeDoc() != kept {
		t.Fatal("switch should keep the tab already in the destination folder")
	}
}

func TestSidebarResize(t *testing.T) {
	a := NewApp()
	a.NewSample(KindMarkdown)
	a.ToggleSidebar()
	tt := ui.NewTester(a.View, 1180, 780)
	r, ok := tt.Find("Resize sidebar")
	if !ok || r.W != 4 || r.X+r.W != 270 {
		t.Fatalf("initial handle %+v", r)
	}
	x, y := r.X+2, float32(1)
	tt.Press(x, y)
	for _, step := range []struct{ dx, w float32 }{{52, 322}, {300, 500}, {240, 500}, {-150, 180}, {-100, 180}, {-30, 240}} {
		tt.Move(x+step.dx, y)
		if a.sidebarWidth != step.w {
			t.Fatalf("drag %.0f: width %.0f, want %.0f", step.dx, a.sidebarWidth, step.w)
		}
	}
	tt.Release(x-30, y)
	r, _ = tt.Find("Resize sidebar")
	x, y = r.X+2, float32(779)
	tt.Move(x, y)
	if tt.Cursor() != ui.CursorResizeEW {
		t.Fatal("bottom of the divider is not resizable")
	}
	tt.Press(x, y)
	tt.Move(x+17, y)
	tt.Release(x+17, y)
	tt.Key(ui.Cmd|ui.Shift, ui.KeyL)
	tt.Key(ui.Cmd|ui.Shift, ui.KeyF)
	checkSearch(t, tt, true)
	if !a.showSidebar || a.sidebarWidth != 257 {
		t.Fatal("sidebar did not reopen at resized width")
	}
}

func TestSidebarFiles(t *testing.T) {
	pal := theme.Default()
	dir := t.TempDir()
	path := workspaceFixture(t, dir, "Drafts/Working notes.Md", "# Draft")
	workspaceFixture(t, dir, "Reference/Working notes.Md", "# Reference")
	a := NewApp()
	a.OpenFolder(dir)
	a.OpenPath(path)
	tt := ui.NewTester(a.View, 1180, 780)
	awaitSidebar(t, tt, func() bool { return tt.HasText("Drafts") })
	sidebarClick(t, tt, "Drafts")
	label := filepath.Base(path)
	awaitSidebar(t, tt, func() bool { _, ok := tt.AccessByRole(ui.RoleTreeItem, label); return ok })
	checkSelection(t, tt, ui.RoleTreeItem, label, true)
	checkSearch(t, tt, false)
	if tt.HasText("Open Documents") {
		t.Fatal("workspace document listed twice")
	}
	active, _ := tt.AccessByRole(ui.RoleTreeItem, label)
	r := active.Bounds
	if r.X != 0 || r.H != fileRowHeight || r.W != a.sidebarWidth-1 {
		t.Fatalf("active row does not span the tree: %+v", r)
	}
	img := tt.Image()
	y := int(r.Y + r.H/2)
	marker := color.RGBA{pal.FileMarker.R, pal.FileMarker.G, pal.FileMarker.B, 255}
	wash := color.RGBA{pal.FileSelection.R, pal.FileSelection.G, pal.FileSelection.B, 255}
	if img.RGBAAt(0, y) != marker || img.RGBAAt(3, y) != marker || img.RGBAAt(4, y) != wash || img.RGBAAt(int(r.W)-1, y) != wash {
		t.Fatal("active row must extend from the four-pixel marker to the divider")
	}
	selectedHeight := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		if img.RGBAAt(0, y) == marker && img.RGBAAt(12, y) == wash {
			selectedHeight++
		}
	}
	if selectedHeight != 29 || img.RGBAAt(0, int(r.Y)) == marker || img.RGBAAt(0, int(r.Y+r.H)-1) == marker {
		t.Fatalf("active selection covers %d pixels of a %v DIP step", selectedHeight, r.H)
	}
	border := color.RGBA{234, 234, 234, 255}
	for y := 0; y < img.Bounds().Dy(); y++ {
		if got := img.RGBAAt(int(r.W), y); got != border {
			t.Fatalf("divider interrupted at y=%d: got %v, want %v", y, got, border)
		}
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyF)
	checkSearch(t, tt, true)
	tt.Type("notes")
	awaitSidebar(t, tt, func() bool { return len(a.files.matches) == 2 })
	if tt.HasText("Drafts") || a.activeDoc().Editor.Buffer.String() != "# Draft" {
		t.Fatal("search leaked into editor or showed unmatched folders")
	}
	sidebarClick(t, tt, "Close Search")
	checkSearch(t, tt, false)
	if a.fileFilter != "" || !tt.HasText("Drafts") {
		t.Fatal("closing search did not restore the expanded tree")
	}
	for _, kind := range []DocKind{KindCode, KindWord, KindExcel, KindPPT} {
		a.NewSample(kind)
		tt.Frame()
		checkSearch(t, tt, false)
		if !tt.HasText("Open Documents") {
			t.Fatal("missing untitled document")
		}
	}
	chooseTitleAction(t, tt, "Slides")
	sidebarClick(t, tt, "Slide 2")
	if a.activeDoc().SlideIdx != 1 || !a.showSidebar || a.activeDoc().ShowSlides {
		t.Fatal("temporary slide strip interfered with Files")
	}
	chooseTitleAction(t, tt, "Slides")
	tt.Key(ui.Cmd|ui.Shift, ui.KeyL)
	if !tt.HasText("Slide 2") || tt.HasText("Resize sidebar") {
		t.Fatal("hiding Files also hid the slide strip")
	}
	chooseTitleAction(t, tt, "Slides")
	if _, ok := tt.Find("Slide 2"); ok || a.showSidebar {
		t.Fatal("closing the slide strip opened Files")
	}
}

// Keep the worker pending to exercise the first-keystroke path deterministically.
func TestSidebarFilterWhileIndexLoads(t *testing.T) {
	first := &fsEntry{Path: "/a.go", Name: "a.go"}
	w := workspaceTree{rows: []*fsEntry{first}, search: make(chan dirResult, 1), cancelIndex: func() {}}
	w.setFilter("GO", searchOptions{})
	if hits := w.filtered(nil); len(hits) != 1 || hits[0] != first {
		t.Fatal("visible file missing before the search index arrived")
	}
	second := &fsEntry{Path: "/src/b.go", Name: "b.go", Depth: 1}
	w.search <- dirResult{entries: []*fsEntry{first, second}}
	if hits := w.filtered(nil); len(hits) != 2 {
		t.Fatal("index completion did not update the current query")
	}
}

func TestSidebarVirtualRowsAndCompleteIndex(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 1200; i++ {
		workspaceFixture(t, dir, fmt.Sprintf("file-%04d.md", i), "")
	}
	a := NewApp()
	a.OpenFolder(dir)
	tt := ui.NewTester(a.View, 850, 540)
	awaitSidebar(t, tt, func() bool { return a.files.root.Loaded })
	if len(a.files.rows) != 1201 {
		t.Fatal("normal tree truncated")
	}
	count := 0
	for _, s := range tt.Texts() {
		if strings.HasPrefix(s, "file-") {
			count++
		}
	}
	if count == 0 || count > 100 {
		t.Fatalf("non-virtualized frame: %d file labels", count)
	}
	workspaceFixture(t, dir, "a/b/c/d/e/deep.py", "")
	workspaceFixture(t, dir, ".git/objects/hidden", "")
	workspaceFixture(t, dir, "a/.DS_Store", "")
	hits := (workspaceOrder{mixed: true}).indexFiles(context.Background(), dir)
	if hits.err != nil || len(hits.entries) != 1201 || hits.entries[0].Name != "deep.py" {
		t.Fatalf("complete index has %d entries, err %v", len(hits.entries), hits.err)
	}

}

func BenchmarkSidebarOpenFolder(b *testing.B) {
	a := NewApp()
	for b.Loop() {
		a.OpenFolder(string(filepath.Separator))
	}
}

func BenchmarkSidebarDrag(b *testing.B) {
	a := NewApp()
	a.NewSample(KindMarkdown)
	a.OpenFolder(".")
	tt := ui.NewTester(a.View, 1180, 780)
	r, _ := tt.Find("Resize sidebar")
	x, y := r.X+2, r.Y+70
	tt.Press(x, y)
	for b.Loop() {
		if x == r.X+2 {
			x++
		} else {
			x--
		}
		tt.Move(x, y)
	}
	tt.Release(x, y)
}

func TestSidebarOutlineAndFileViews(t *testing.T) {
	dir := t.TempDir()
	text := "# First\n\n" + strings.Repeat("A paragraph.\n\n", 80) + "## Destination\n\n```\n# Fenced example\n```\n"
	path := workspaceFixture(t, dir, "README.md", text)
	for _, name := range []string{"src/notes.md", "src/nested/other.go", "dist/notes.md", "go.mod", "go.sum", ".gitignore", ".git/secret", ".DS_Store"} {
		workspaceFixture(t, dir, name, "")
	}
	a := NewApp()
	a.OpenFolder(dir)
	a.OpenPath(path)
	tt := ui.NewTester(a.View, 1000, 640)
	awaitSidebar(t, tt, func() bool { return a.files.root.Loaded })
	root, ok := tt.AccessByRole(ui.RoleTreeItem, filepath.Base(dir))
	if !ok || !root.Expanded || a.files.root.Depth != 0 || !tt.HasText("FILES") || tt.HasText("OUTLINE") {
		t.Fatalf("default tree root or header: %+v", root)
	}
	tt.Move(90, 160)
	sidebarClick(t, tt, "Switch to Outline")
	_, fenced := tt.AccessByRole(ui.RoleTreeItem, "Fenced example")
	if tt.HasText("FILES") || !tt.HasText("OUTLINE") || !tt.HasText("First") || fenced {
		t.Fatal("outline does not reflect document headings")
	}
	sidebarClick(t, tt, "Destination")
	st := a.activeDoc().Editor
	if st.Buffer.Line(st.CursorPos().Line) != "## Destination" {
		t.Fatal("heading click failed to reveal its source line")
	}
	if a.activeDoc().MDMode != mdReading || a.activeDoc().pageScroll.Y <= 0 {
		t.Fatal("reader did not scroll to the heading")
	}
	clickTitleButton(t, tt, "Edit Markdown")
	checkHeadingInViewport(t, tt, a.activeDoc())
	st.GoTo(editor.Pos{})
	st.Insert("# New heading\n")
	tt.Frame()
	if !tt.HasText("New heading") {
		t.Fatal("outline did not update after edit")
	}
	tt.Move(90, 160)
	sidebarClick(t, tt, "Switch to Files")
	sidebarClick(t, tt, "src")
	awaitSidebar(t, tt, func() bool { return tt.HasText("nested") })
	_, gitDir := tt.AccessByRole(ui.RoleTreeItem, ".git")
	if !tt.HasText("go.mod") || !tt.HasText("go.sum") || !tt.HasText(".gitignore") || gitDir || tt.HasText(".DS_Store") {
		t.Fatal("unexpected files in workspace tree")
	}
	if a.files.index != nil || a.files.search != nil {
		t.Fatal("browsing the tree started a recursive search")
	}
	sidebarClick(t, tt, "Toggle file search")
	tt.Type("notes.md")
	awaitSidebar(t, tt, func() bool { return len(a.files.matches) == 2 })
	if a.files.matches[0].Path == a.files.matches[1].Path {
		t.Fatal("duplicate basenames must remain independently addressable")
	}
	sidebarClick(t, tt, "Close Search")
	sidebarClick(t, tt, "Switch to Outline")
	sidebarClick(t, tt, "Switch to Files")
	if !tt.HasText("nested") || tt.HasText("other.go") {
		t.Fatal("search or outline changed folder expansion")
	}
}

func TestMarkdownSidebarHoverAndPopover(t *testing.T) {
	dir := t.TempDir()
	a := NewApp()
	a.OpenFolder(dir)
	a.OpenPath(workspaceFixture(t, dir, "README.md", "# Project"))
	tt := ui.NewTester(a.View, 1000, 640)
	check := func(want bool) {
		t.Helper()
		for _, name := range []string{"Workspace actions", "New Markdown file", "Switch to File List", "Switch to File Tree"} {
			if _, ok := tt.Find(name); ok {
				t.Fatalf("unexpected workspace footer control %q", name)
			}
		}
		for _, name := range []string{"Switch to Outline", "Toggle file search", "Workspace footer"} {
			if _, ok := tt.Find(name); ok != want {
				t.Fatalf("%s visible=%v, want %v", name, ok, want)
			}
		}
		if _, ok := tt.AccessByRole(ui.RoleMenuButton, filepath.Base(dir)); ok != want {
			t.Fatalf("folder menu visibility %v", ok)
		}
		if !tt.HasText("FILES") {
			t.Fatal("header disappeared with controls")
		}
	}
	tt.Move(700, 300)
	check(false)
	tt.Move(120, 300)
	check(true)
	folder, _ := tt.AccessByRole(ui.RoleMenuButton, filepath.Base(dir))
	footer, _ := tt.Find("Workspace footer")
	if folder.Bounds.X != footer.X || folder.Bounds.W != footer.W {
		t.Fatalf("folder trigger %+v does not span footer %+v", folder.Bounds, footer)
	}
	openWorkspaceMenu(t, tt)
	tt.Move(700, 300)
	check(true)
	for _, label := range []string{"New File", "Search", revealLabel(), "Open Folder…", "Refresh Folder", "Group By Folder", "Sort by Name", "Sort by Modification Date", "Recent Locations"} {
		if _, ok := tt.Access(label); !ok {
			t.Fatalf("%s missing from folder menu", label)
		}
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	check(false)
	tt.Move(120, 300)
	tt.Key(ui.Cmd|ui.Shift, ui.KeyF)
	tt.Move(700, 300)
	checkSearch(t, tt, true)
	if _, ok := tt.Find("Workspace footer"); ok {
		t.Fatal("footer visible during search")
	}
	tt.Key(0, ui.KeyEscape)
	check(false)
	tt.Key(ui.Cmd|ui.Shift, ui.KeyL)
	tt.Move(975, 13)
	sidebarClick(t, tt, "Toggle sidebar")
	if !a.showSidebar {
		t.Fatal("mouse could not reopen the sidebar")
	}
}

func checkHeadingInViewport(t *testing.T, tt *ui.Tester, doc *TabDoc) {
	t.Helper()
	st := doc.Editor
	page, ok := tt.Find("Document area")
	line := st.CursorPos().Line
	y := page.Y + 24 + float32(st.LineTop(line)) - doc.pageScroll.Y
	if !ok || !st.FitContent || st.ScrollY() != 0 || doc.pageScroll.Y <= 0 || y < page.Y-1 || y >= page.Y+page.H {
		t.Fatalf("heading %d at y=%v outside outer viewport %+v, offset %v of %v (internal scroll %v)", line, y, page, doc.pageScroll.Y, doc.pageScroll.MaxY, st.ScrollY())
	}
}

func TestMarkdownTitleAccessories(t *testing.T) {
	a := NewApp()
	src := "# Start\n" + strings.Repeat("one two 三\n", 415) + "## Far end"
	a.openTextTab("Plan.md", KindMarkdown, src)
	doc := a.activeDoc()
	tt := ui.NewTester(a.View, 1100, 600)
	controls := []string{"Word Count", "Outline", "Toggle sidebar", "Reading view"}
	checkGroup := func(visible bool) {
		t.Helper()
		for _, label := range controls {
			if _, ok := tt.Find(label); ok != visible {
				t.Fatalf("%s visible=%v, want %v", label, ok, visible)
			}
		}
	}
	tt.Move(1000, 580)
	checkGroup(false)
	tt.Move(550, 13)
	checkGroup(true)
	count, _ := tt.Find(controls[0])
	book, _ := tt.Find("Reading view")
	outline, _ := tt.Find(controls[1])
	toggle, _ := tt.Find(controls[2])
	if !tt.HasText("1,248 Words") || count.X+count.W+6 != book.X || book.X+24+6 != outline.X || outline.X+24+6 != toggle.X || toggle.X+24 != 1100-14 {
		t.Fatalf("titlebar accessories %+v %+v %+v", count, outline, toggle)
	}
	sidebarClick(t, tt, controls[0])
	tt.Move(1020, 400)
	checkGroup(true)
	checkPopover := func(button ui.Rect) ui.Rect {
		t.Helper()
		n, ok := tt.AccessByRole(ui.RolePopup, "")
		if !ok || n.Bounds.Y < button.Y+button.H || n.Bounds.X+n.Bounds.W != button.X+button.W {
			t.Fatalf("popover %+v does not align below button %+v", n.Bounds, button)
		}
		return n.Bounds
	}
	checkPopover(count)
	for _, text := range []string{"Words", "1,248", "Characters", "4,168", "Lines", "417", "Reading Time", "~7 min"} {
		if _, ok := tt.Find(text); !ok {
			t.Fatalf("word count popover missing %q", text)
		}
	}
	sidebarClick(t, tt, controls[0])
	if a.wordCountOpen || tt.HasText("Reading Time") {
		t.Fatal("clicking Word Count again left its popover open")
	}
	body, _ := tt.Find("Document area")
	sidebarClick(t, tt, "Outline")
	if len(tt.Menu()) != 0 || a.moreOpen || !a.outlinePopoverOpen || a.showSidebar {
		t.Fatalf("expected only the outline popover, got menu %v", tt.Menu())
	}
	if after, _ := tt.Find("Document area"); after != body {
		t.Fatalf("opening the outline moved the document from %+v to %+v", body, after)
	}
	tt.Move(1000, 350)
	checkGroup(true)
	if panel := checkPopover(outline); panel.W != 300 || panel.H < 110 || panel.H > 150 {
		t.Fatalf("outline popover dimensions %+v", panel)
	}
	for _, label := range []string{"Start", "Far end", "Pin Outline"} {
		if _, ok := tt.Find(label); !ok {
			t.Fatalf("outline popover missing %q", label)
		}
	}
	sidebarClick(t, tt, "Far end")
	if doc.Editor.CursorPos().Line != 416 || a.outlinePopoverOpen {
		t.Fatal("outline heading did not navigate and dismiss the popover")
	}
	checkHeadingInViewport(t, tt, doc)
	tt.Move(1040, 13)
	sidebarClick(t, tt, "Outline")
	sidebarClick(t, tt, "Pin Outline")
	if !a.showSidebar || !a.outlineOpen || a.outlinePopoverOpen || !tt.HasText("OUTLINE") {
		t.Fatal("Pin Outline did not open the sidebar outline")
	}
	tt.Move(1080, 13)
	sidebarClick(t, tt, controls[2])
	if a.showSidebar {
		t.Fatal("Toggle sidebar did not collapse the pinned outline")
	}
	tt.Key(ui.Cmd, ui.KeySlash)
	tt.Move(1020, 580)
	checkGroup(false)
	tt.Move(1050, 16)
	if _, ok := tt.Find("Toggle sidebar"); !ok {
		t.Fatal("source mode lost the sidebar action")
	}
	exit, ok := tt.AccessByRole(ui.RoleButton, "Exit Source Code Mode")
	if !ok || exit.Description != "Exit Source Code Mode ("+ui.ShortcutText(ui.Cmd, ui.KeySlash)+")" || exit.Bounds.X+exit.Bounds.W != book.X-6 {
		t.Fatalf("source mode exit %+v", exit)
	}
	sidebarClick(t, tt, "Exit Source Code Mode")
	if doc.MDMode != 0 || !doc.Editor.FitContent {
		t.Fatal("source exit did not restore the Live editor")
	}
	doc.MDMode = 2
	tt.Frame()
	if doc.Editor.FitContent {
		t.Fatal("split editor still delegates scrolling to its parent")
	}
	doc.Editor.GoTo(editor.Pos{})
	tt.Frame()
	heading, ok := tt.Find("Start")
	if !ok || heading.X < 550 {
		t.Fatalf("missing heading in split preview: %+v", heading)
	}
	tt.Scroll(900, 250, 0, 18)
	moved, _ := tt.Find("Start")
	if moved.Y >= heading.Y || doc.Editor.ScrollY() != 0 {
		t.Fatal("scrolling the preview did not move it independently")
	}
	tt.Scroll(240, 250, 0, 160)
	if same, _ := tt.Find("Start"); same != moved || doc.Editor.ScrollY() <= 0 {
		t.Fatal("scrolling the source pane did not move it independently")
	}
}

func TestDocumentWordCountCache(t *testing.T) {
	for _, kind := range []DocKind{KindMarkdown, KindWord} {
		t.Run(kind.Badge(), func(t *testing.T) {
			d := NewSampleTab(1, kind)
			setText := func(s string) {
				if kind == KindWord {
					d.WordRT.SetText(richtext.NewText(s))
				} else {
					d.Editor.Buffer.Edit(editor.Edit{End: d.Editor.Buffer.Len(), Text: s})
				}
			}
			for _, tc := range []struct{ text, label string }{{"", "0 Words"}, {"日本語", "3 Words"}, {"one", "1 Word"}} {
				setText(tc.text)
				d.updateWordCount()
				if d.wordCountLabel != tc.label {
					t.Fatalf("count for %q: %q", tc.text, d.wordCountLabel)
				}
				if allocs := testing.AllocsPerRun(100, func() { d.updateWordCount() }); allocs != 0 {
					t.Fatalf("idle word count allocated %v times", allocs)
				}
			}
		})
	}
}

func TestScrollableOutlinePopover(t *testing.T) {
	var content strings.Builder
	for i := range 65 {
		fmt.Fprintf(&content, "## Heading %d\n\n", i)
	}
	a := NewApp()
	a.openTextTab("First.md", KindMarkdown, content.String())
	doc := a.activeDoc()
	tt := ui.NewTester(a.View, 1000, 540)
	tt.Move(860, 13)
	sidebarClick(t, tt, "Outline")
	panel, ok := tt.AccessByRole(ui.RolePopup, "")
	header, pinned := tt.Find("Pin Outline")
	if !ok || !pinned || panel.Bounds.Y+panel.Bounds.H > 540 || panel.Bounds.H < 450 {
		t.Fatalf("long outline popover %+v", panel.Bounds)
	}
	tt.Scroll(panel.Bounds.X+100, panel.Bounds.Y+150, 0, 5000)
	if still, _ := tt.Find("Pin Outline"); still != header {
		t.Fatal("pin action scrolled with the headings")
	}
	sidebarClick(t, tt, "Heading 64")
	if doc.Editor.CursorPos().Line != 128 {
		t.Fatalf("last heading jump landed on %v", doc.Editor.CursorPos())
	}
	checkHeadingInViewport(t, tt, doc)
	tt.Move(850, 13)
	sidebarClick(t, tt, "Word Count")
	a.openTextTab("Next.md", KindMarkdown, "")
	tt.Move(800, 400)
	if tt.HasText("Reading Time") || a.wordCountOpen {
		t.Fatal("previous tab's word count popover stayed open")
	}
	tt.Move(850, 13)
	if !tt.HasText("0 Words") {
		t.Fatal("new tab inherited the previous tab's count")
	}
}

func TestTreeRowGeometry(t *testing.T) {
	pal := theme.Default()
	pal.TextMuted = ui.RGB(0, 0, 0)
	entries := []fsEntry{
		{Name: "Root", IsDir: true, Expanded: true},
		{Name: "Child", IsDir: true, Depth: 1},
		{Name: "Nested", IsDir: true, Expanded: true, Depth: 2},
		{Name: "Makefile", Depth: 1},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Background(ui.RGB(255, 255, 255)).Children(func() {
			for i := range entries {
				e := &entries[i]
				fileRow(c.Key(i), pal, e, e.Depth, false, false)
			}
		})
	}, 270, 160)
	img := tt.Image()
	// Locate the first/last ink column within each band, in screen pixels at 1x.
	extent := func(x0, x1, y0, y1 int) (int, int) {
		first, last := x1, -1
		for x := x0; x < x1; x++ {
			for y := y0; y < y1; y++ {
				if img.RGBAAt(x, y).R < 200 {
					first = min(first, x)
					last = max(last, x)
				}
			}
		}
		return first, last
	}
	for _, tc := range []struct{ row, left, right, start, end int }{
		{0, 0, 34, 16, 28},  // root folder with no caret
		{1, 0, 32, 24, 28},  // five-pixel collapsed caret
		{1, 32, 50, 32, 44}, // folder silhouette
		{2, 0, 46, 38, 45},  // eight-pixel expanded caret, advanced by 14
		{3, 0, 50, 32, 43},  // outlined page, no caret
	} {
		first, last := extent(tc.left, tc.right, 32*tc.row, 32*(tc.row+1))
		if first != tc.start || last != tc.end {
			t.Errorf("row %d columns %d..%d: ink %d..%d, want %d..%d", tc.row, tc.left, tc.right, first, last, tc.start, tc.end)
		}
	}
	first, last := extent(49, 240, 96, 128)
	if first < 49 || first > 52 || last-first+1 < 46 || last-first+1 > 56 {
		t.Errorf("Makefile ink spans %d..%d", first, last)
	}
}

func TestInPlaceFileSearch(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"Read.md", "read me.md", "readme.md", "résumé.md", "résumées.md"} {
		workspaceFixture(t, dir, name, "")
	}
	a := NewApp()
	a.OpenFolder(dir)
	a.openTextTab("Read.go", KindCode, "")
	tt := ui.NewTester(a.View, 900, 600)
	awaitSidebar(t, tt, func() bool { return a.files.root.Loaded })
	header, _ := tt.Find("Sidebar header")
	sidebarClick(t, tt, "Toggle file search")
	checkSearch(t, tt, true)
	query := func(s string) {
		t.Helper()
		if a.fileFilter != "" {
			sidebarClick(t, tt, "Clear Search")
		}
		tt.Type(s)
	}
	matches := func(names ...string) {
		t.Helper()
		awaitSidebar(t, tt, func() bool { return a.files.index != nil })
		var got []string
		for _, e := range a.files.matches {
			got = append(got, e.Name)
		}
		if !slices.Equal(got, names) {
			t.Fatalf("%q %+v matched %v, want %v", a.fileFilter, a.searchOptions, got, names)
		}
	}
	query("Read")
	for _, label := range []string{"Close Search", "Search files", "Case Sensitive", "Whole Word", "RegExp", "Clear Search"} {
		n, ok := tt.Access(label)
		if !ok || n.Bounds.Y < header.Y || n.Bounds.Y+n.Bounds.H > header.Y+34 {
			t.Fatalf("%s is outside the original header: %+v", label, n)
		}
	}
	for _, label := range []string{"Aa", "ab", ".*"} {
		if !tt.HasText(label) {
			t.Errorf("missing %s", label)
		}
	}
	if tt.HasText("FILES") {
		t.Fatal("search left a second header")
	}
	matches("read me.md", "Read.md", "readme.md")
	sidebarClick(t, tt, "Case Sensitive")
	matches("Read.md")
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Read.go •"); !ok {
		t.Fatal("missing matching external tab")
	}
	query("read")
	matches("read me.md", "readme.md")
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Read.go •"); ok {
		t.Fatal("case toggle did not filter external tabs")
	}
	sidebarClick(t, tt, "Whole Word")
	matches("read me.md")
	query("résumé")
	matches("résumé.md")
	sidebarClick(t, tt, "RegExp")
	query("r(ead|ésumé)")
	matches("read me.md", "résumé.md")
	query("[")
	matches()
	if !tt.HasText("No matching files") {
		t.Fatal("invalid expression did not produce empty results")
	}
	sidebarClick(t, tt, "Clear Search")
	if _, ok := tt.Find("Clear Search"); ok || !a.searchOpen || !tt.Focused("Search files") {
		t.Fatal("clear did not leave an empty focused search")
	}
	query("foo")
	sidebarClick(t, tt, "Close Search")
	if a.searchOpen || a.fileFilter != "" || !tt.HasText("FILES") {
		t.Fatal("back failed to restore Files")
	}
}

func TestWorkspaceMenuSortAndRecentLocations(t *testing.T) {
	a := NewApp()
	parent := t.TempDir()
	var dirs []string
	for _, name := range []string{"one", "two", "three", "four", "five", "six", "seven"} {
		dir := filepath.Join(parent, name)
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatal(err)
		}
		dirs = append(dirs, dir)
		a.OpenFolder(dir)
	}
	a.OpenFolder(dirs[1])
	wantRecent := []string{dirs[1], dirs[6], dirs[5], dirs[4], dirs[3], dirs[2]}
	if !slices.Equal(a.recentWorkspaces, wantRecent) {
		t.Fatalf("recent locations %v", a.recentWorkspaces)
	}
	dir := dirs[6]
	base := time.Unix(100000, 0)
	for i, file := range []string{"zebra.md", "middle.md", "alpha.md", "beta/nested.md"} {
		path := workspaceFixture(t, dir, file, "")
		stamp := base.Add(time.Duration(i) * time.Hour)
		if file == "beta/nested.md" {
			stamp = base.Add(-time.Hour)
		}
		if err := os.Chtimes(path, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	tt := ui.NewTester(a.View, 900, 600)
	choose := func(label string) {
		t.Helper()
		openWorkspaceMenu(t, tt)
		sidebarClick(t, tt, label)
	}
	choose(filepath.Base(dir))
	if a.workspaceRoot != dir || a.recentWorkspaces[0] != dir {
		t.Fatal("recent location did not activate")
	}
	tree := func(names ...string) {
		t.Helper()
		awaitSidebar(t, tt, func() bool { return a.files.root.Loaded })
		var got []string
		for _, e := range a.files.root.Children {
			got = append(got, e.Name)
		}
		if !slices.Equal(got, names) {
			t.Fatalf("tree is %v, want %v", got, names)
		}
	}
	tree("beta", "alpha.md", "middle.md", "zebra.md")
	choose("Group By Folder")
	tree("alpha.md", "beta", "middle.md", "zebra.md")
	choose("Sort by Modification Date")
	tree("zebra.md", "middle.md", "alpha.md", "beta")
	choose("Group By Folder")
	tree("beta", "zebra.md", "middle.md", "alpha.md")
	search := func(names ...string) {
		t.Helper()
		choose("Search")
		tt.Type(".md")
		awaitSidebar(t, tt, func() bool { return a.files.index != nil })
		var got []string
		for _, e := range a.files.matches {
			got = append(got, e.Name)
		}
		if !slices.Equal(got, names) {
			t.Fatalf("search results %v, want %v", got, names)
		}
		sidebarClick(t, tt, "Close Search")
	}
	search("zebra.md", "middle.md", "alpha.md", "nested.md")
	choose("Group By Folder")
	search("nested.md", "zebra.md", "middle.md", "alpha.md")
	choose("Sort by Name")
	search("alpha.md", "middle.md", "nested.md", "zebra.md")
	choose("Search")
	checkSearch(t, tt, true)
	tt.Type("ZE")
	awaitSidebar(t, tt, func() bool { return len(a.files.matches) == 1 })
	sidebarClick(t, tt, "Close Search")
	sidebarClick(t, tt, "alpha.md")
	choose("New File")
	nameItem(t, tt, "File name", "Untitled.md")
	checkTabCount(t, a, tt, 1)
	if a.activeDoc() == nil || a.activeDoc().Path != filepath.Join(dir, "Untitled.md") {
		t.Fatal("menu did not create a file in the active workspace")
	}
	if a.activeDoc().MDMode != mdLive || a.activeDoc().Editor.ReadOnly {
		t.Fatal("new workspace Markdown did not open for editing")
	}
}

func TestOutlineSearchAndCaretMarker(t *testing.T) {
	dir := t.TempDir()
	a := NewApp()
	a.OpenFolder(dir)
	a.OpenPath(workspaceFixture(t, dir, "outline.md", "Intro\n\n# First\n\nbody\n\n## Second\n\nbody\n\n## Third\n"))
	tt := ui.NewTester(a.View, 850, 500)
	tt.Move(90, 45)
	sidebarClick(t, tt, "Switch to Outline")
	pal := theme.Default()
	asRGBA := func(c ui.Color) color.RGBA { return color.RGBA{c.R, c.G, c.B, 255} }
	check := func(label string, want bool) {
		t.Helper()
		node, ok := tt.AccessByRole(ui.RoleTreeItem, label)
		if !ok || node.Selected != want {
			t.Fatalf("%s selected=%v exists=%v", label, node.Selected, ok)
		}
		y := int(node.Bounds.Y + node.Bounds.H/2)
		img := tt.Image()
		painted := img.RGBAAt(0, y) == asRGBA(pal.FileMarker) && img.RGBAAt(3, y) == asRGBA(pal.FileMarker) && img.RGBAAt(4, y) == asRGBA(pal.FileSelection)
		if painted != want {
			t.Fatalf("%s painted=%v want=%v", label, painted, want)
		}
		if _, ok := tt.Find("Workspace footer"); ok {
			t.Fatal("footer in outline")
		}
	}
	check("First", false)
	a.activeDoc().Editor.GoTo(editor.Pos{Line: 4})
	tt.Frame()
	check("First", true)
	sidebarClick(t, tt, "Second")
	check("First", false)
	check("Second", true)
	sidebarClick(t, tt, "Toggle outline search")
	tt.Type("THI")
	if !a.outlineOpen || !tt.Focused("Search outline") {
		t.Fatal("outline search switched modes or lost focus")
	}
	for _, label := range []string{"First", "Second"} {
		if _, ok := tt.AccessByRole(ui.RoleTreeItem, label); ok {
			t.Fatalf("%s visible in filtered outline", label)
		}
	}
	for _, label := range []string{"Case Sensitive", "Whole Word", "RegExp", "OUTLINE"} {
		if _, ok := tt.Find(label); ok {
			t.Fatalf("%s visible in filtered outline", label)
		}
	}
	check("Third", false)
	sidebarClick(t, tt, "Third")
	check("Third", true)
	sidebarClick(t, tt, "Close Search")
	if !a.outlineOpen || a.fileFilter != "" || !tt.HasText("OUTLINE") {
		t.Fatal("back lost outline or retained query")
	}
	check("Third", true)
}

func TestWorkspaceMenuAlignment(t *testing.T) {
	dir := t.TempDir()
	a := NewApp()
	const longName = "a-long-workspace-name-that-needs-truncation"
	for _, name := range []string{"first", "one/Studio", "two/Studio", "third", "fourth", longName} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(path, 0755); err != nil {
			t.Fatal(err)
		}
		a.OpenFolder(path)
	}
	tt := ui.NewTester(a.View, 720, 480)
	for _, width := range []float32{180, 270, 500} {
		tt.SetSize(max(720, int(width)+420), 480)
		a.sidebarWidth = width
		tt.Frame()
		openWorkspaceMenu(t, tt)
		footer, _ := tt.Find("Workspace footer")
		panel, ok := tt.Find("Workspace menu")
		if !ok || footer.W != width-1 || panel.X != footer.X+5 || panel.W != footer.W-10 || panel.Y < 0 || panel.Y+panel.H > footer.Y {
			t.Fatalf("menu %+v is not aligned above footer %+v", panel, footer)
		}
		if current, ok := tt.AccessByRole(ui.RoleMenuItemRadio, longName); !ok || !current.Checked {
			t.Fatal("current workspace is not marked")
		}
		for _, label := range []string{
			"New File", "Search", revealLabel(), "Open Folder…", "Refresh Folder",
			"Group By Folder", "Sort by Name", "Sort by Modification Date",
			"first", filepath.Join(dir, "one", "Studio"), filepath.Join(dir, "two", "Studio"),
		} {
			r, ok := tt.Find(label)
			if !ok || r.W == 0 || r.X < panel.X || r.X+r.W > panel.X+panel.W || r.Y < panel.Y || r.Y+r.H > panel.Y+panel.H {
				t.Fatalf("%q at %+v outside menu %+v", label, r, panel)
			}
		}
		tt.ClickAt(footer.X+footer.W/2, footer.Y+10)
		tt.Frame()
		if a.folderMenuOpen {
			t.Fatal("folder button did not dismiss its menu")
		}
	}
	openWorkspaceMenu(t, tt)
	tt.ClickAt(760, 350)
	tt.Frame()
	if a.folderMenuOpen {
		t.Fatal("outside click did not dismiss the menu")
	}
	openWorkspaceMenu(t, tt)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !a.searchOpen || a.folderMenuOpen {
		t.Fatal("keyboard choice did not open search and dismiss the menu")
	}
}

func TestMarkdownFooterOverlayGeometry(t *testing.T) {
	dir := t.TempDir()
	a := NewApp()
	a.OpenFolder(dir)
	a.OpenPath(workspaceFixture(t, dir, "page.md", ""))
	tt := ui.NewTester(a.View, 900, 500)
	awaitSidebar(t, tt, func() bool { return a.files.root.Loaded })
	tt.Move(750, 300)
	tree, ok := tt.Find("Workspace files")
	if !ok || tree.Y+tree.H != 500 {
		t.Fatalf("file tree stops at %+v", tree)
	}
	for _, pos := range [][2]float32{{750, 300}, {75, 350}, {750, 300}} {
		tt.Move(pos[0], pos[1])
		current, _ := tt.Find("Workspace files")
		footer, shown := tt.Find("Workspace footer")
		if current != tree || shown != (pos[0] < 270) {
			t.Fatalf("hover changed tree or footer visibility: %+v %+v %v", current, footer, shown)
		}
		if shown && footer != (ui.Rect{Y: 470, W: 269, H: 30}) {
			t.Fatalf("footer bounds %+v", footer)
		}
		if !shown {
			bg := color.RGBA{250, 250, 250, 255}
			img := tt.Image()
			for y := 465; y < 500; y++ {
				if img.RGBAAt(100, y) != bg {
					t.Fatalf("ghost footer at y=%d", y)
				}
			}
		}
	}
}

func TestFullWidthDocumentScrolling(t *testing.T) {
	const w, h = 1360, 580
	for _, mode := range []string{"Reading", "Live", "Source"} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "notes.md")
			if err := os.WriteFile(path, []byte(strings.Repeat("A paragraph.\n\n", 80)), 0644); err != nil {
				t.Fatal(err)
			}
			app := NewApp()
			app.OpenPath(path)
			tt := ui.NewTester(app.View, w, h)
			column := "Markdown reader"
			if mode != "Reading" {
				clickTitleButton(t, tt, "Edit Markdown")
				column = "Code editor"
			}
			if mode == "Source" {
				tt.Key(ui.Cmd, ui.KeySlash)
			}
			doc := app.activeDoc()
			body, _ := tt.Find("Document area")
			start, _ := tt.Find(column)
			if start.X != (w-readingWidth)/2 || start.W != readingWidth || start.Y != body.Y+24 {
				t.Fatalf("writing column %+v in viewport %+v", start, body)
			}
			// Drag the actual scrollbar thumb at the window edge.
			tt.Move(w-5, body.Y+12)
			tt.Press(w-5, body.Y+12)
			tt.Move(w-5, body.Y+100)
			tt.Release(w-5, body.Y+100)
			afterDrag := doc.pageScroll.Y
			if afterDrag <= 0 {
				t.Fatalf("right-edge drag left the page at offset %v of %v", afterDrag, doc.pageScroll.MaxY)
			}
			// The wheel is well outside the centered column and scrollbar track.
			tt.Wheel(w-100, body.Y+200, 0, 100)
			tt.Advance(250 * time.Millisecond)
			if got := doc.pageScroll.Y; got <= afterDrag {
				t.Fatalf("right-margin wheel left the editor at %v (before %v)", got, afterDrag)
			}
			tt.Scroll(w-100, body.Y+200, 0, 20000)
			end, _ := tt.Find(column)
			if gap := body.Y + body.H - end.Y - end.H; gap != 100 {
				t.Fatalf("bottom scroll cushion = %v, want 100", gap)
			}
		})
	}
}
