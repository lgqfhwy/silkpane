package shell

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

func nameItem(t *testing.T, tt *ui.Tester, label, name string) {
	t.Helper()
	tt.Frame()
	if !tt.Focused(label) {
		t.Fatalf("expected focus on %s, got %v", label, tt.Texts())
	}
	tt.Type(name)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
}

func explorerAction(t *testing.T, tt *ui.Tester, target, command string) {
	t.Helper()
	// The document title can match before the directory read completes.
	awaitSidebar(t, tt, func() bool {
		_, ok := tt.AccessByRole(ui.RoleTreeItem, target)
		return ok
	})
	item, _ := tt.AccessByRole(ui.RoleTreeItem, target)
	r := item.Bounds
	tt.RightClickAt(r.X+r.W/2, r.Y+r.H/2)
	if err := tt.ChooseMenuItem(command); err != nil {
		t.Fatalf("%s on %s: %v (menu %v)", command, target, err, tt.Menu())
	}
	tt.Frame()
}

func explorerFixture(t *testing.T) (*App, *ui.Tester, string) {
	t.Helper()
	dir := t.TempDir()
	workspaceFixture(t, dir, "src/模块.go", "package demo")
	workspaceFixture(t, dir, "src/inner/hidden.txt", "hello")
	workspaceFixture(t, dir, "dst/other.go", "package other")
	workspaceFixture(t, dir, "draft.txt", "disk")
	a := NewApp()
	a.OpenFolder(dir)
	a.OpenPath(workspaceFixture(t, dir, "index.md", "# Index"))
	tt := ui.NewTester(a.View, 1000, 720)
	awaitSidebar(t, tt, func() bool { return tt.HasText("src") })
	return a, tt, dir
}

func TestExplorerMenuTargets(t *testing.T) {
	a, tt, dir := explorerFixture(t)
	active := a.activeDoc()
	for _, tc := range []struct {
		target string
		want   []string
	}{
		{"draft.txt", []string{"Open", "Open in New Tab", "Open With", "-", revealLabel(), "-", "Cut", "Copy", "Paste", "Duplicate", "-", "Copy Path", "Copy Relative Path", "-", "Rename…", "Delete…"}},
		{"src", []string{"New File…", "New Folder…", "-", revealLabel(), "Find in Folder…", "-", "Cut", "Copy", "Paste", "-", "Copy Path", "Copy Relative Path", "-", "Rename…", "Delete…"}},
		{filepath.Base(dir), []string{"New File…", "New Folder…", "-", revealLabel(), "Find in Folder…", "-", "Paste", "-", "Copy Path", "Refresh", "Collapse All"}},
	} {
		if err := tt.RightClick(tc.target); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(tt.Menu(), tc.want) {
			t.Fatalf("%s: %v", tc.target, tt.Menu())
		}
		tt.CloseMenu()
	}
	tt.RightClickAt(90, 480)
	if !slices.Contains(tt.Menu(), "Collapse All") || slices.Contains(tt.Menu(), "Delete…") {
		t.Fatalf("blank: %v", tt.Menu())
	}
	if err := tt.ChooseMenuItem("Copy Path"); err != nil || tt.Clipboard() != dir {
		t.Fatalf("root: %s %v", tt.Clipboard(), err)
	}
	if a.activeDoc() != active || tt.HasText("模块.go") {
		t.Fatal("right click navigated")
	}
	sidebarClick(t, tt, "src")
	awaitSidebar(t, tt, func() bool { return tt.HasText("模块.go") })
	explorerAction(t, tt, "模块.go", "Copy Relative Path")
	if tt.Clipboard() != filepath.Join("src", "模块.go") {
		t.Fatal(tt.Clipboard())
	}
	explorerAction(t, tt, "模块.go", "Open in New Tab")
	if len(a.tabs) != 2 || a.activeDoc().Title != "模块.go" {
		t.Fatal("new tab")
	}
	explorerAction(t, tt, "draft.txt", "Open")
	if len(a.tabs) != 2 || a.activeDoc().Title != "draft.txt" {
		t.Fatal("open")
	}
	explorerAction(t, tt, filepath.Base(dir), "Collapse All")
	if tt.HasText("模块.go") || !tt.HasText("src") {
		t.Fatal("collapse")
	}
}

func TestExplorerCreateRenameAndUndo(t *testing.T) {
	a, tt, dir := explorerFixture(t)
	explorerAction(t, tt, "src", "New Folder…")
	nameItem(t, tt, "Folder name", "test")
	awaitSidebar(t, tt, func() bool { return tt.HasText("test") })
	explorerAction(t, tt, "test", "New File…")
	nameItem(t, tt, "File name", "run.py")
	awaitSidebar(t, tt, func() bool { return tt.HasText("run.py") })
	d := a.activeDoc()
	if d.Path != filepath.Join(dir, "src", "test", "run.py") || d.CodeLang != "Python" {
		t.Fatalf("%s %s", d.Path, d.CodeLang)
	}
	d.Editor.Insert("edits")
	explorerAction(t, tt, "src", "Rename…")
	nameItem(t, tt, "Folder name", "lib")
	awaitSidebar(t, tt, func() bool { return tt.HasText("模块.go") })
	if d.Path != filepath.Join(dir, "lib", "test", "run.py") || d.Editor.Buffer.String() != "edits" {
		t.Fatal(d.Path)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	awaitSidebar(t, tt, func() bool { return tt.HasText("src") && tt.HasText("模块.go") })
	if d.Editor.Buffer.String() != "edits" {
		t.Fatal("file undo reached document")
	}
	explorerAction(t, tt, "模块.go", "Rename…")
	nameItem(t, tt, "File name", "代码")
	awaitSidebar(t, tt, func() bool { return tt.HasText("代码.go") })
	explorerAction(t, tt, "src", "New File…")
	tt.Key(0, ui.KeyEscape)
	if a.explorer.edit != nil {
		t.Fatal("Escape didn't cancel")
	}
}

func TestExplorerPaste(t *testing.T) {
	a, tt, dir := explorerFixture(t)
	explorerAction(t, tt, "draft.txt", "Copy")
	explorerAction(t, tt, "dst", "Paste")
	awaitSidebar(t, tt, func() bool { return tt.HasText("other.go") })
	check := func(path, content string) {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(dir, path))
		if err != nil || string(b) != content {
			t.Fatalf("%s: %q %v", path, b, err)
		}
	}
	check("dst/draft.txt", "disk")
	explorerAction(t, tt, "index.md", "Cut")
	explorerAction(t, tt, "dst", "Paste")
	if a.activeDoc().Path != filepath.Join(dir, "dst", "index.md") {
		t.Fatal(a.activeDoc().Path)
	}
	check("dst/index.md", "# Index")
	awaitSidebar(t, tt, func() bool { return tt.HasText("other.go") && len(a.files.pending) == 0 })
	explorerAction(t, tt, "src", "Copy")
	explorerAction(t, tt, "dst", "Paste")
	check("dst/src/inner/hidden.txt", "hello")
	explorerAction(t, tt, "index.md", "Duplicate")
	check("dst/index (copy).md", "# Index")
}

func TestExplorerFind(t *testing.T) {
	a, tt, _ := explorerFixture(t)
	explorerAction(t, tt, "src", "Find in Folder…")
	tt.Type(".go")
	awaitSidebar(t, tt, func() bool { return a.files.index != nil })
	if tt.HasText("other.go") || !tt.HasText("模块.go") || !tt.HasText("In src") {
		t.Fatal(tt.Texts())
	}
	if err := tt.RightClick("模块.go"); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(tt.Menu(), "Delete…") || !slices.Contains(tt.Menu(), "Copy Relative Path") {
		t.Fatal(tt.Menu())
	}
	tt.CloseMenu()
	sidebarClick(t, tt, "Close Search")
	tt.Key(ui.Cmd|ui.Shift, ui.KeyF)
	tt.Type(".go")
	awaitSidebar(t, tt, func() bool { return tt.HasText("other.go") })
}

func TestExplorerCreateTypes(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"LICENSE", ".env", "demo.md", "script.py", "data.json", "table.csv", "table.tsv", "book.xlsx", "report.docx", "slides.pptx"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(dir, name)
			if err := createFile(path); err != nil {
				t.Fatal(err)
			}
			d, err := openDocument(1, path, nil, false)
			if err != nil {
				t.Fatal(err)
			}
			defer d.Close()
			if d.Kind != DetectKind(path) {
				t.Fatal(d.Kind)
			}
			if err := createFile(path); !errors.Is(err, os.ErrExist) {
				t.Fatalf("overwrite %v", err)
			}
		})
	}
	for _, name := range []string{"", "  ", ".", "..", "../bad", "a/b", "/etc", "a\\b", "a\x00b"} {
		if _, err := childPath(dir, name); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
}

func TestExplorerDeleteSafety(t *testing.T) {
	a, tt, dir := explorerFixture(t)
	explorerAction(t, tt, "src", "Delete…")
	sidebarClick(t, tt, "Cancel")
	if a.explorer.remove != nil {
		t.Fatal("did not cancel")
	}
	a.OpenPath(filepath.Join(dir, "src", "模块.go"))
	d := a.activeDoc()
	d.Editor.Insert("draft")
	src, _ := targetFor(filepath.Join(dir, "src"))
	root, _ := targetFor(dir)
	trash := func(path string) (string, error) {
		newPath := filepath.Join(dir, "trashed")
		return newPath, os.Rename(path, newPath)
	}
	if a.deleteItem(root, trash) == nil || a.deleteItem(src, trash) == nil {
		t.Fatal("unsafe deletion")
	}
	if err := d.Save(d.Path); err != nil {
		t.Fatal(err)
	}
	if err := a.deleteItem(src, trash); err != nil {
		t.Fatal(err)
	}
	if len(a.tabs) != 1 || a.activeDoc().Title != "index.md" {
		t.Fatal("wrong tab closed")
	}
	if err := a.undoMove(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(d.Path)
	if err != nil || !strings.Contains(string(b), "draft") {
		t.Fatal("restore", err)
	}
}

func TestExplorerCollisionsAndSymlinks(t *testing.T) {
	a, tt, dir := explorerFixture(t)
	explorerAction(t, tt, "draft.txt", "Rename…")
	tt.Key(ui.Cmd, ui.KeyA)
	nameItem(t, tt, "File name", "index.md")
	if !tt.Focused("File name") {
		t.Fatal("collision ended rename")
	}
	tt.Key(0, ui.KeyEscape)
	if b, err := os.ReadFile(filepath.Join(dir, "index.md")); err != nil || string(b) != "# Index" {
		t.Fatal("overwrote another file")
	}
	src := filepath.Join(dir, "src")
	if _, err := copyItem(src, filepath.Join(src, "inner"), false); err == nil {
		t.Fatal("recursive copy allowed")
	}
	hidden := workspaceFixture(t, dir, ".env", "key=value")
	for _, want := range []string{".env (copy)", ".env (copy 2)"} {
		dst, err := copyItem(hidden, dir, true)
		if err != nil || filepath.Base(dst) != want {
			t.Fatal(dst, err)
		}
		if b, err := os.ReadFile(dst); err != nil || string(b) != "key=value" {
			t.Fatal("bad copy")
		}
	}
	old := filepath.Join(dir, "draft.txt")
	stale, err := targetFor(old)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(old, old+".original"); err != nil {
		t.Fatal(err)
	}
	workspaceFixture(t, dir, "draft.txt", "new")
	if err := a.deleteItem(stale, func(string) (string, error) { t.Fatal("deleted a replacement"); return "", nil }); err == nil {
		t.Fatal("accepted stale target")
	}
	link := filepath.Join(dir, "alias")
	if err := os.Symlink(src, link); err != nil {
		t.Skip(err)
	}
	if _, err := copyItem(src, link, false); err == nil {
		t.Fatal("recursive copy via symlink")
	}
	dest, err := copyItem(link, dir, true)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := os.Readlink(dest); err != nil || got != src {
		t.Fatal("followed or changed the link")
	}
}

func TestExplorerVirtualList(t *testing.T) {
	dir := t.TempDir()
	for i := range 140 {
		workspaceFixture(t, dir, fmt.Sprintf("file-%03d.txt", i), "data")
	}
	a := NewApp()
	a.OpenFolder(dir)
	tt := ui.NewTester(a.View, 1000, 600)
	awaitSidebar(t, tt, func() bool { return tt.HasText("file-000.txt") })
	tt.Scroll(100, 200, 0, 9000)
	awaitSidebar(t, tt, func() bool { return tt.HasText("file-139.txt") })
	openWorkspaceMenu(t, tt)
	sidebarClick(t, tt, "New File")
	nameItem(t, tt, "File name", "z-last.txt")
	awaitSidebar(t, tt, func() bool { return tt.HasText("z-last.txt") })
	if a.activeDoc().Kind != KindCode {
		t.Fatal("new text file opened in wrong editor")
	}
}

func TestExplorerFileClipboardAndMenu(t *testing.T) {
	a, tt, dir := explorerFixture(t)
	if err := tt.RightClick("draft.txt"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Open With", "Silkpane"); err != nil {
		t.Fatal(err)
	}
	if a.activeDoc().Title != "draft.txt" {
		t.Fatal("open with")
	}
	files := []string{workspaceFixture(t, t.TempDir(), "one", "first"), workspaceFixture(t, t.TempDir(), "two", "second")}
	data, err := transfer.FileData(files...)
	if err != nil {
		t.Fatal(err)
	}
	tt.SetClipboardData(data)
	explorerAction(t, tt, "src", "Paste")
	for _, src := range files {
		name := filepath.Base(src)
		before, err := os.ReadFile(src)
		if err != nil {
			t.Fatal("moved external file")
		}
		b, err := os.ReadFile(filepath.Join(dir, "src", name))
		if err != nil || string(b) != string(before) {
			t.Fatal("partial paste", name, err)
		}
	}
	awaitSidebar(t, tt, func() bool { return tt.HasText("one") })
	explorerAction(t, tt, "draft.txt", "Cut")
	tt.SetClipboard("plain text")
	if err := tt.RightClick("dst"); err != nil {
		t.Fatal(err)
	}
	if tt.ChooseMenuItem("Paste") == nil {
		t.Fatal("pasted stale cut after clipboard changed")
	}
	tt.CloseMenu()
}
