package shell

import (
	"fmt"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/silkpane/internal/theme"
)

func (a *App) fail(message string) {
	a.statusNote, a.failure, a.retryPath = message, message, ""
	a.failedDoc = nil
}

func (a *App) saveError(d *TabDoc, err error) {
	a.fail(fmt.Sprintf("Save failed for %s: %v", d.filename(), err))
	a.failedDoc = d
}

func (a *App) openError(path, message string) { a.fail(message); a.retryPath = path }

func (a *App) errorNotice(c *ui.Context, p theme.Palette) {
	ui.Row(c.Key("problem")).FillWidth().Padding(8, 14).Gap(10).AlignItems(ui.Center).Background(p.Danger.Alpha(.06)).Children(func() {
		ui.Text(c, a.failure).Role(ui.RoleAlert).Grow(1).Width(0).FontSize(12).TextColor(p.Danger)
		if path := a.retryPath; path != "" {
			if ui.Button(c, "Retry").Clicked() {
				a.failure = ""
				a.OpenPath(path)
			}
		} else if d := a.failedDoc; d != nil {
			if ui.Button(c, "Save As…").Clicked() {
				a.saveDocument(d, true, false)
			}
		}
		if ui.Button(c, "Dismiss").Clicked() {
			a.failure = ""
			a.failedDoc = nil
		}
	})
}

func dirty(d *TabDoc) bool {
	d.finishCell(true)
	d.finishInline(true)
	return d.Dirty || (d.Editor != nil && d.Editor.Buffer.Modified())
}

func (a *App) promptClose(d *TabDoc) {
	a.closeDoc = d
	a.palette.Open = false
	for i, t := range a.tabs {
		if d == t {
			a.activeIdx = i
			break
		}
	}
	a.pdfHost.restoreSurfaceFocus(a.Win)
	a.refreshWindow()
}

// CanClose intercepts native close and quit, including a pending inline edit.
func (a *App) CanClose(quit bool) bool {
	if a.closeDoc != nil {
		return false
	}
	for path := range a.writes {
		a.finishWrite(path)
	}
	for _, d := range a.tabs {
		if dirty(d) {
			a.closeAll, a.quitting = true, quit
			a.promptClose(d)
			return false
		}
	}
	return true
}

func (a *App) completeClose(d *TabDoc) {
	if d != a.closeDoc {
		return
	}
	a.closeDoc = nil
	for i, t := range a.tabs {
		if t == d {
			a.dropTab(i)
			break
		}
	}
	if a.closeAll && a.CanClose(a.quitting) {
		a.closeAll = false
		if a.Win != nil {
			if a.quitting {
				mygo.App.Quit()
			} else {
				a.Win.Close()
			}
		}
	}
	a.refreshWindow()
}

func (a *App) cancelClose() {
	a.closeDoc = nil
	a.closeAll = false
	a.quitting = false
}

func (a *App) closeDialog(c *ui.Context, p theme.Palette) {
	d := a.closeDoc
	if d == nil {
		return
	}
	open := true
	ui.Modal(c.Key("close-document"), &open, func() {
		ui.Column(c).Width(370).Gap(14).Padding(6).Children(func() {
			ui.Text(c, "Save changes to “"+d.filename()+"”?").FontSize(17).Bold()
			ui.Text(c, "Your changes will be lost if you discard them.").FontSize(13).TextColor(p.TextMuted)
			ui.Row(c).FillWidth().Gap(8).Children(func() {
				if ui.Button(c, "Discard").Disabled(a.savingClose).Clicked() {
					a.completeClose(d)
				}
				ui.Box(c).Grow(1)
				if ui.Button(c, "Cancel").Disabled(a.savingClose).Clicked() {
					a.cancelClose()
				}
				if ui.PrimaryButton(c, "Save").Disabled(a.savingClose).Clicked() {
					a.saveDocument(d, false, true)
				}
			})
		})
	})
	if !open && !a.savingClose {
		a.cancelClose()
	}
}

func (a *App) saveDocument(d *TabDoc, saveAs, closing bool) {
	if d.LargeText != nil {
		a.fail("This large file is read-only.")
		a.refreshWindow()
		return
	}
	if a.savingClose {
		return
	}
	if !saveAs && !closing && a.Win != nil && d.Kind == KindExcel && d.Path != "" {
		a.saveWorkbook(d, a.Win.Update)
		return
	}
	save := func(path string, err error) {
		if closing {
			a.savingClose = false
		}
		if err == nil && path != "" {
			a.finishWrite(d.Path)
			a.finishWrite(path)
			err = d.Save(path)
		}
		if err != nil {
			a.saveError(d, err)
		}
		if path == "" || err != nil {
			if closing {
				a.cancelClose()
			}
			a.refreshWindow()
			return
		}
		if a.failedDoc == d {
			a.failedDoc = nil
			a.failure = ""
		}
		a.statusNote = "Saved " + filepath.Base(path)
		if closing {
			a.completeClose(d)
		}
		a.refreshWindow()
	}
	if !saveAs && d.Path != "" {
		save(d.Path, nil)
		return
	}
	if a.Win == nil {
		return
	}
	name := d.filename()
	if saveAs && d.Kind == KindExcel && d.delimited() {
		name = name[:len(name)-len(filepath.Ext(name))] + ".xlsx"
	}
	if closing {
		a.savingClose = true
	}
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Parent: a.Win, Title: "Save Document", DefaultPath: name})
		a.Win.Update(func() {
			for _, tab := range a.tabs {
				if tab == d {
					save(path, err)
					return
				}
			}
		})
	}()
}
