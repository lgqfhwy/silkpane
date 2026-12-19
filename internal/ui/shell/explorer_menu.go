package shell

import (
	"errors"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/silkpane/internal/theme"
)

func (a *App) fileMenu(c *ui.Context, m *ui.Menu, e *fsEntry, search bool) {
	path := e.Path
	root := path == a.workspaceRoot
	dir := path
	if !e.IsDir {
		dir = filepath.Dir(path)
		if m.Item("Open").Chosen() {
			a.openPath(path, true)
		}
		if m.Item("Open in New Tab").Chosen() {
			a.OpenPath(path)
		}
		m.Submenu("Open With", func(sub *ui.Menu) {
			if sub.Item("Silkpane").Chosen() {
				a.openPath(path, true)
			}
			if sub.Item("System Default").Chosen() {
				a.fileError(mygo.Shell.OpenPath(path))
			}
			if sub.Item("Choose Application…").Chosen() {
				a.chooseApplication(path)
			}
		})
		m.Separator()
	} else {
		if m.Item("New File…").Chosen() {
			a.startName(dir, nil, false)
		}
		if m.Item("New Folder…").Chosen() {
			a.startName(dir, nil, true)
		}
		m.Separator()
	}
	if m.Item(revealLabel()).Chosen() {
		mygo.Shell.ShowItemInFolder(path)
	}
	if e.IsDir && m.Item("Find in Folder…").Chosen() {
		a.findInFolder(dir)
	}
	m.Separator()
	if !search {
		svc := c.Services()
		if !root {
			if m.Item("Cut").Disabled(a.explorer.copying).Chosen() {
				a.fileError(a.copyToClipboard(svc, path, true))
			}
			if m.Item("Copy").Chosen() {
				a.fileError(a.copyToClipboard(svc, path, false))
			}
		}
		if m.Item("Paste").Disabled(a.explorer.copying || !slices.Contains(svc.ClipboardFormats(), transfer.FileList)).Chosen() {
			a.fileError(a.pasteFiles(svc, dir))
		}
		if !e.IsDir && m.Item("Duplicate").Disabled(a.explorer.copying).Chosen() {
			a.copyFiles([]string{path}, dir, true)
		}
		m.Separator()
	}
	if m.Item("Copy Path").Chosen() {
		c.WriteClipboard(path)
	}
	if root {
		if m.Item("Refresh").Chosen() {
			a.refreshFiles()
		}
		if m.Item("Collapse All").Chosen() {
			a.collapseAll()
		}
		return
	}
	if m.Item("Copy Relative Path").Chosen() {
		rel, err := filepath.Rel(a.workspaceRoot, path)
		if err != nil {
			a.fileError(err)
		} else {
			c.WriteClipboard(rel)
		}
	}
	if search {
		return
	}
	m.Separator()
	if m.Item("Rename…").Disabled(a.explorer.copying).Chosen() {
		a.startName(filepath.Dir(path), e, e.IsDir)
	}
	if m.Item("Delete…").Disabled(a.explorer.copying).Chosen() {
		target, err := targetFor(path)
		a.fileError(err)
		a.explorer.remove = target
	}
}

func (a *App) fileError(err error) {
	if err != nil {
		a.fail(err.Error())
	}
}

func (a *App) chooseApplication(path string) {
	win := a.Win
	if win == nil {
		return
	}
	go func() {
		var err error
		if runtime.GOOS == "windows" {
			err = exec.Command("OpenWith.exe", path).Run()
		} else {
			opts := mygo.OpenDialogOptions{Parent: win, Title: "Choose Application", ButtonLabel: "Open", DefaultPath: "/usr/bin/"}
			if runtime.GOOS == "darwin" {
				opts.DefaultPath = "/Applications/"
				opts.Filters = []mygo.FileFilter{{Name: "Applications", Extensions: []string{"app"}}}
			}
			var apps []string
			apps, err = mygo.Dialog.Open(opts)
			if err == nil && len(apps) > 0 {
				if runtime.GOOS == "darwin" {
					err = exec.Command("/usr/bin/open", "-a", apps[0], path).Run()
				} else {
					err = exec.Command(apps[0], path).Run()
				}
			}
		}
		if err != nil {
			win.Update(func() { a.fileError(err) })
		}
	}()
}

// Only move an item cut by this window while its original identity and
// clipboard marker both match. File lists from other programs are copies.
const cutFormat transfer.Format = "application/x-silkpane-cut"

func (a *App) copyToClipboard(svc ui.Services, path string, cut bool) error {
	data, err := transfer.FileData(path)
	if err != nil {
		return err
	}
	a.explorer.cut = nil
	if cut {
		item, err := targetFor(path)
		if err != nil {
			return err
		}
		a.explorer.cut = item
		url, _ := data.Read(transfer.FileList)
		data = transfer.New(transfer.NewItem(transfer.Bytes(transfer.FileList, url), transfer.Bytes(transfer.URIList, url), transfer.Bytes(cutFormat, []byte("cut"))))
	}
	svc.WriteClipboardData(data)
	return nil
}

func (a *App) pasteFiles(svc ui.Services, dir string) error {
	data := svc.ReadClipboardData(transfer.FileList, cutFormat)
	paths, err := data.Files()
	if err != nil || len(paths) == 0 {
		return errors.New("No local files to paste")
	}
	cut := a.explorer.cut
	if marker, err := data.Read(cutFormat); err == nil && string(marker) == "cut" && cut != nil && len(paths) == 1 && paths[0] == cut.path {
		if err := cut.check(); err != nil {
			return err
		}
		if !a.inWorkspace(cut.path) || cut.path == a.workspaceRoot {
			return errors.New("Invalid move source")
		}
		dst := filepath.Join(dir, filepath.Base(cut.path))
		if err := a.moveAndRemember(cut.path, dst); err != nil {
			return err
		}
		a.explorer.cut = nil
		svc.WriteClipboardData(transfer.Data{})
		return nil
	}
	a.copyFiles(paths, dir, false)
	return nil
}

func (a *App) deleteDialog(c *ui.Context, p theme.Palette) {
	target := a.explorer.remove
	if target == nil {
		return
	}
	open := true
	label := "Move to Trash"
	if runtime.GOOS == "windows" {
		label = "Move to Recycle Bin"
	}
	ui.Modal(c.Key("delete-item"), &open, func() {
		ui.Column(c).Width(380).Gap(14).Padding(6).Children(func() {
			ui.Text(c, "Delete “"+filepath.Base(target.path)+"”?").FontSize(17).Bold()
			ui.Text(c, target.path).FontSize(12).TextColor(p.TextMuted)
			if target.info.IsDir() {
				ui.Text(c, "This includes all files and subfolders.").FontSize(13)
			}
			ui.Row(c).FillWidth().Gap(8).Children(func() {
				ui.Box(c).Grow(1)
				if ui.Button(c, "Cancel").AutoFocus().Clicked() {
					open = false
				}
				if ui.Button(c, label).Clicked() {
					a.fileError(a.deleteItem(target, mygo.Shell.TrashItemResult))
					open = false
				}
			})
		})
	})
	if !open {
		a.explorer.remove = nil
	}
}
