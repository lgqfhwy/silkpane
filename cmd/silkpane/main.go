package main

import (
	_ "embed"
	"log"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/lgqfhwy/silkpane/internal/platform/osutil"
	"github.com/lgqfhwy/silkpane/internal/ui/shell"
)

const appName = "Silkpane"

//go:embed icon.png
var appIcon []byte

func main() {
	mygo.App.SetName(appName)
	app := shell.NewApp()

	// Double-clicking associated files in Finder / OS opens them directly.
	mygo.App.OnOpenFile(func(path string) {
		app.OpenPath(path)
	})

	mygo.App.WhenReady(func() {
		app.Win = mygo.NewWindow(mygo.WindowOptions{
			Title:         appName,
			Width:         1180,
			Height:        780,
			MinWidth:      720,
			MinHeight:     480,
			TitleBarStyle: mygo.TitleBarHidden,
			Content:       ui.View(app.View),
		})
		_ = app.Win.SetIcon(appIcon)

		app.Win.OnClosed(app.CloseVideos)
		app.Win.OnLeaveFullScreen(app.ExitVideoFullScreen)
		app.Win.OnClose(func(e *mygo.CloseEvent) {
			if !app.CanClose(false) {
				e.PreventDefault()
			}
		})
		mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
			if !e.SessionEnding && !app.CanClose(true) {
				e.PreventDefault()
			}
		})
		on := func(fn func()) func(*mygo.MenuItem, *mygo.Window) {
			return func(*mygo.MenuItem, *mygo.Window) { fn() }
		}
		sep := func() *mygo.MenuItem { return &mygo.MenuItem{Type: mygo.MenuItemSeparator} }

		var fileSubmenu []*mygo.MenuItem
		for _, opt := range shell.NewFileOptions() {
			fileSubmenu = append(fileSubmenu, &mygo.MenuItem{Label: "New " + opt.Name, Click: on(func() { app.NewBlank(opt.Kind) })})
		}
		fileSubmenu = append(fileSubmenu, sep())
		if osutil.SupportsUnifiedOpen {
			fileSubmenu = append(fileSubmenu, &mygo.MenuItem{Label: "Open…", Accelerator: "CmdOrCtrl+O", Click: on(app.OpenDialog)})
		} else {
			fileSubmenu = append(fileSubmenu,
				&mygo.MenuItem{Label: "Open File…", Accelerator: "CmdOrCtrl+O", Click: on(app.OpenDialog)},
				&mygo.MenuItem{Label: "Open Folder…", Click: on(app.OpenFolderDialog)},
			)
		}
		save := &mygo.MenuItem{Label: "Save", Accelerator: "CmdOrCtrl+S", Click: on(func() { app.SaveActive(false) })}
		saveAs := &mygo.MenuItem{Label: "Save As…", Accelerator: "CmdOrCtrl+Shift+S", Click: on(func() { app.SaveActive(true) })}
		export := &mygo.MenuItem{Label: "Export Vector PDF…", Accelerator: "CmdOrCtrl+Shift+E", Click: on(app.ExportActivePDF)}
		fileSubmenu = append(fileSubmenu, save, saveAs, sep(), export, sep(),
			&mygo.MenuItem{Label: "Close Tab", Accelerator: "CmdOrCtrl+W", Click: on(app.CloseActiveTab)},
		)

		find := []*mygo.MenuItem{
			{Label: "Find…", Accelerator: "CmdOrCtrl+F", Click: on(app.PDFFind)},
			{Label: "Find Next", Accelerator: "CmdOrCtrl+G", Click: on(func() { app.StepPDFFind(1) })},
			{Label: "Find Previous", Accelerator: "CmdOrCtrl+Shift+G", Click: on(func() { app.StepPDFFind(-1) })},
		}
		zoom := []*mygo.MenuItem{
			{Role: mygo.RoleZoomIn},
			{Role: mygo.RoleZoomOut},
			{Accelerator: "CmdOrCtrl+0"},
			{Accelerator: "CmdOrCtrl+9"},
		}
		for i, key := range [...]ui.Key{ui.KeyEqual, ui.KeyMinus, ui.Key0, ui.Key9} {
			zoom[i].Click = on(func() { app.Zoom(key) })
		}
		app.BindDocumentMenu(save, saveAs, export, find, zoom)

		// Clean native OS Menu Bar
		mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
			{
				Label: appName,
				Submenu: []*mygo.MenuItem{
					{Role: mygo.RoleAbout},
					sep(),
					{Role: mygo.RoleHide},
					{Role: mygo.RoleHideOthers},
					sep(),
					{Role: mygo.RoleQuit},
				},
			},
			{
				Label:   "File",
				Submenu: fileSubmenu,
			},
			{
				Label: "Edit",
				Submenu: append([]*mygo.MenuItem{
					{Role: mygo.RoleUndo},
					{Role: mygo.RoleRedo},
					sep(),
					{Role: mygo.RoleCut},
					{Role: mygo.RoleCopy},
					{Role: mygo.RolePaste},
					{Role: mygo.RoleSelectAll},
					sep(),
				}, find...),
			},
			{
				Label: "View",
				Submenu: append([]*mygo.MenuItem{
					{Label: "Toggle Sidebar", Accelerator: "CmdOrCtrl+Shift+L", Click: on(app.ToggleSidebar)},
					{Label: "Search Files", Accelerator: "CmdOrCtrl+Shift+F", Click: on(app.ToggleFileSearch)},
					sep(),
				}, zoom...),
			},
		}))

		// Open any files passed via command line arguments.
		var paths []string
		for _, arg := range os.Args[1:] {
			if _, err := os.Stat(arg); err == nil {
				paths = append(paths, arg)
			}
		}
		app.OpenPaths(paths)
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
