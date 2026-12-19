package shell

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/silkpane/internal/theme"
)

type explorerState struct {
	list               ui.ListState
	edit               *nameEdit
	reveal             string
	remove             *fileTarget
	cut                *fileTarget
	undo               *fileMove
	focusTree, copying bool
}

type nameEdit struct {
	parent, original, name string
	folder, focused        bool
}

func (a *App) startName(parent string, rename *fsEntry, folder bool) {
	edit := &nameEdit{parent: parent, folder: folder}
	if rename != nil {
		edit.name, edit.original = rename.Name, rename.Path
	}
	a.searchOpen, a.fileFilter = false, ""
	a.files.setScope("")
	a.explorer.edit = edit
	a.explorer.reveal = ""
	a.files.root.Expanded = true
	a.files.expanded[parent] = true
	for _, e := range a.files.rows {
		if e.Path == parent {
			e.Expanded = true
			break
		}
	}
	a.files.rows = nil
}

// Keep drafts out of the directory cache and the search index. An empty path
// is reserved for the transient row immediately below the target directory.
func (a *App) editingRows(rows []*fsEntry) []*fsEntry {
	edit := a.explorer.edit
	if edit == nil && a.explorer.reveal == "" {
		return rows
	}
	for i, e := range rows {
		if edit != nil {
			if edit.original == "" && edit.parent == e.Path {
				rows = slices.Insert(slices.Clone(rows), i+1, &fsEntry{Depth: e.Depth + 1, IsDir: edit.folder})
				i++
			} else if e.Path != edit.original {
				continue
			}
			if !edit.focused {
				a.explorer.list.ScrollIntoView(i)
			}
			break
		}
		if e.Path == a.explorer.reveal {
			a.explorer.list.ScrollIntoView(i)
			a.explorer.reveal = ""
			break
		}
	}
	return rows
}

func (a *App) nameRow(c *ui.Context, e *fsEntry, p theme.Palette) {
	edit := a.explorer.edit
	label, icon := "File name", iconPage
	if edit.folder {
		label, icon = "Folder name", iconFolder
	}
	left := min(float32(18+14*e.Depth), a.sidebarWidth-110)
	ui.Row(c.Key("naming")).FillWidth().Height(fileRowHeight).Padding(0, 10, 0, left).Gap(5).AlignItems(ui.Center).Children(func() {
		sidebarIcon(c, icon, p.TextMuted)
		input := ui.TextInputBase(c.Key(edit), &edit.name).Label(label).Placeholder(label).Grow(1).Width(0).Height(24).
			FontSize(13).TextColor(p.Text).PaddingX(4).Background(p.PaperBg).Border(1, p.Accent).Radius(3).FocusRing(false)
		if !edit.focused {
			stem, _ := splitName(edit.name, edit.folder)
			input.Focus().SetTextSelection(0, utf8.RuneCountInString(stem))
			edit.focused = true
		}
		a.filterFocused = input.Focused()
		switch {
		case c.Shortcut(0, ui.KeyEscape):
			a.explorer.edit = nil
		case input.Submitted():
			if err := a.commitName(edit); err != nil {
				if errors.Is(err, os.ErrExist) {
					err = fmt.Errorf("“%s” already exists", edit.name)
				}
				c.Toast(err.Error())
				input.Focus()
				return
			}
			a.explorer.edit = nil
		case input.FocusLeft():
			a.explorer.edit = nil
		}
	})
}

func (a *App) commitName(edit *nameEdit) error {
	path, err := childPath(edit.parent, edit.name)
	if err != nil {
		return err
	}
	if edit.original != "" {
		return a.moveAndRemember(edit.original, path)
	}
	if edit.folder {
		err = os.Mkdir(path, 0777)
	} else {
		err = createFile(path)
	}
	if err != nil {
		return err
	}
	a.explorer.undo = nil
	a.showChange(path)
	if !edit.folder {
		a.openPath(path, true)
		if d := a.activeDoc(); d != nil && d.Path == path && d.Kind == KindMarkdown {
			d.setMarkdownReading(false)
		}
	}
	return nil
}

func (a *App) findInFolder(dir string) {
	a.explorer.edit = nil
	a.searchOpen, a.fileFilter = true, ""
	a.files.setScope(dir)
	a.pdfHost.restoreSurfaceFocus(a.Win)
}

func (w *workspaceTree) setScope(dir string) {
	if w.root != nil && dir == w.root.Path {
		dir = ""
	}
	if w.scope == dir {
		return
	}
	if w.cancelIndex != nil {
		w.cancelIndex()
	}
	w.scope, w.index, w.matches, w.search, w.cancelIndex = dir, nil, nil, nil, nil
}

func (a *App) collapseAll() {
	w := &a.files
	clear(w.expanded)
	var collapse func(*fsEntry)
	collapse = func(e *fsEntry) {
		for _, child := range e.Children {
			if child.IsDir {
				child.Expanded = false
				collapse(child)
			}
		}
	}
	collapse(w.root)
	w.root.Expanded = true
	w.rows = nil
	a.explorer.reveal = w.root.Path
}

func (a *App) copyFiles(paths []string, dir string, duplicate bool) {
	if a.explorer.copying {
		return
	}
	a.explorer.copying = true
	work := func() (string, error) {
		var last string
		for _, src := range paths {
			dst, err := copyItem(src, dir, duplicate)
			if err != nil {
				return last, fmt.Errorf("Copy %s: %w", src, err)
			}
			last = dst
		}
		return last, nil
	}
	done := func(last string, err error) {
		a.explorer.copying = false
		if err != nil {
			a.fail(err.Error())
		}
		if last != "" && a.inWorkspace(last) {
			a.explorer.undo = nil
			a.showChange(last)
		}
	}
	if win := a.Win; win != nil {
		go func() {
			last, err := work()
			win.Update(func() { done(last, err) })
		}()
	} else {
		done(work())
	}
}

type fileTarget struct {
	path string
	info os.FileInfo
}

func targetFor(path string) (*fileTarget, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	return &fileTarget{path, info}, nil
}

func (t *fileTarget) check() error {
	current, err := os.Lstat(t.path)
	if err != nil {
		return err
	}
	if !os.SameFile(t.info, current) {
		return fmt.Errorf("“%s” was replaced. Refresh the folder and try again", filepath.Base(t.path))
	}
	return nil
}

type fileMove struct {
	item     *fileTarget
	original string
}

func (a *App) rememberMove(from, to string) {
	a.explorer.undo = nil
	if to == "" {
		return
	}
	if item, err := targetFor(to); err == nil {
		a.explorer.undo = &fileMove{item, from}
		a.explorer.focusTree = true
	}
}

func (a *App) moveAndRemember(from, to string) error {
	if from == to {
		return nil
	}
	if !a.inWorkspace(from) || !a.inWorkspace(to) || from == a.workspaceRoot || to == a.workspaceRoot {
		return errors.New("Cannot move the workspace root or a file outside this workspace")
	}
	if err := a.moveItem(from, to); err != nil {
		return err
	}
	a.rememberMove(from, to)
	return nil
}

func (a *App) undoMove() error {
	u := a.explorer.undo
	if u == nil {
		return nil
	}
	if err := u.item.check(); err != nil {
		return err
	}
	if err := a.moveItem(u.item.path, u.original); err != nil {
		return err
	}
	a.explorer.undo = nil
	return nil
}

func (a *App) deleteItem(item *fileTarget, trash func(string) (string, error)) error {
	if !a.inWorkspace(item.path) || item.path == a.workspaceRoot {
		return errors.New("Cannot delete the workspace root")
	}
	if err := item.check(); err != nil {
		return err
	}
	for _, d := range a.tabs {
		if containsPath(item.path, d.Path) && (d == a.closeDoc || dirty(d)) {
			return fmt.Errorf("Save or close “%s” before deleting", d.filename())
		}
	}
	to, err := trash(item.path)
	if err != nil {
		return err
	}
	for i := len(a.tabs) - 1; i >= 0; i-- {
		if containsPath(item.path, a.tabs[i].Path) {
			a.dropTab(i)
		}
	}
	for path := range a.files.expanded {
		if containsPath(item.path, path) {
			delete(a.files.expanded, path)
		}
	}
	a.rememberMove(item.path, to)
	a.refreshFiles()
	return nil
}
