package main

import (
	"log"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/lgqfhwy/silkpane/internal/theme"
	"github.com/lgqfhwy/silkpane/internal/ui/shell"
)

const appName = "Silkpane"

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

		on := func(fn func()) func(*mygo.MenuItem, *mygo.Window) {
			return func(*mygo.MenuItem, *mygo.Window) { fn() }
		}
		sep := func() *mygo.MenuItem { return &mygo.MenuItem{Type: mygo.MenuItemSeparator} }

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
				Label: "File",
				Submenu: []*mygo.MenuItem{
					{Label: "New Markdown", Click: on(func() { app.NewSample(shell.KindMarkdown) })},
					{Label: "New Word (.docx)", Click: on(func() { app.NewSample(shell.KindWord) })},
					{Label: "New Excel (.xlsx)", Click: on(func() { app.NewSample(shell.KindExcel) })},
					{Label: "New PowerPoint (.pptx)", Click: on(func() { app.NewSample(shell.KindPPT) })},
					sep(),
					{Label: "Open…", Accelerator: "CmdOrCtrl+O", Click: on(app.OpenDialog)},
					{Label: "Open Folder…", Click: on(app.OpenFolderDialog)},
					{Label: "Save", Accelerator: "CmdOrCtrl+S", Click: on(func() { app.SaveActive(false) })},
					{Label: "Save As…", Accelerator: "CmdOrCtrl+Shift+S", Click: on(func() { app.SaveActive(true) })},
					sep(),
					{Label: "Export Vector PDF…", Accelerator: "CmdOrCtrl+Shift+E", Click: on(app.ExportActivePDF)},
				},
			},
			{
				Label: "Edit",
				Submenu: []*mygo.MenuItem{
					{Role: mygo.RoleUndo},
					{Role: mygo.RoleRedo},
					sep(),
					{Role: mygo.RoleCut},
					{Role: mygo.RoleCopy},
					{Role: mygo.RolePaste},
					{Role: mygo.RoleSelectAll},
				},
			},
			{
				Label: "View",
				Submenu: []*mygo.MenuItem{
					{Label: "Command Palette", Accelerator: "CmdOrCtrl+K", Click: on(app.OpenPalette)},
					{Label: "Toggle Sidebar", Accelerator: "CmdOrCtrl+Shift+L", Click: on(app.ToggleSidebar)},
					{Label: "Search Files", Accelerator: "CmdOrCtrl+Shift+F", Click: on(app.ToggleFileSearch)},
					sep(),
					{Label: "Theme: Paper", Click: on(func() { app.SetThemePreset(theme.Paper) })},
					{Label: "Theme: Newsprint", Click: on(func() { app.SetThemePreset(theme.Newsprint) })},
					{Label: "Theme: Minimal", Click: on(func() { app.SetThemePreset(theme.Minimal) })},
					{Label: "Theme: Night", Click: on(func() { app.SetThemePreset(theme.Night) })},
				},
			},
		}))

		// Open any files passed via command line arguments.
		for _, arg := range os.Args[1:] {
			if _, err := os.Stat(arg); err == nil {
				app.OpenPath(arg)
			}
		}
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
