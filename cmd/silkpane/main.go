package main

import (
	"log"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/lgqfhwy/silkpane/internal/platform/osutil"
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

		fileSubmenu := []*mygo.MenuItem{
			{Label: "New Markdown", Click: on(func() { app.NewBlank(shell.KindMarkdown) })},
			{Label: "New Word (.docx)", Click: on(func() { app.NewBlank(shell.KindWord) })},
			{Label: "New Excel (.xlsx)", Click: on(func() { app.NewBlank(shell.KindExcel) })},
			{Label: "New PowerPoint (.pptx)", Click: on(func() { app.NewBlank(shell.KindPPT) })},
			sep(),
		}
		if osutil.SupportsUnifiedOpen {
			fileSubmenu = append(fileSubmenu, &mygo.MenuItem{Label: "Open…", Accelerator: "CmdOrCtrl+O", Click: on(app.OpenDialog)})
		} else {
			fileSubmenu = append(fileSubmenu,
				&mygo.MenuItem{Label: "Open File…", Accelerator: "CmdOrCtrl+O", Click: on(app.OpenDialog)},
				&mygo.MenuItem{Label: "Open Folder…", Click: on(app.OpenFolderDialog)},
			)
		}
		fileSubmenu = append(fileSubmenu,
			&mygo.MenuItem{Label: "Save", Accelerator: "CmdOrCtrl+S", Click: on(func() { app.SaveActive(false) })},
			&mygo.MenuItem{Label: "Save As…", Accelerator: "CmdOrCtrl+Shift+S", Click: on(func() { app.SaveActive(true) })},
			sep(),
			&mygo.MenuItem{Label: "Export Vector PDF…", Accelerator: "CmdOrCtrl+Shift+E", Click: on(app.ExportActivePDF)},
			sep(),
			&mygo.MenuItem{Label: "Close Tab", Accelerator: "CmdOrCtrl+W", Click: on(app.CloseActiveTab)},
		)

		pdfFindItem := &mygo.MenuItem{Label: "Find…", Accelerator: "CmdOrCtrl+F", Disabled: true, Click: on(app.PDFFind)}
		pdfFindNextItem := &mygo.MenuItem{Label: "Find Next", Accelerator: "CmdOrCtrl+G", Disabled: true, Click: on(app.PDFFindNext)}
		pdfFindPrevItem := &mygo.MenuItem{Label: "Find Previous", Accelerator: "CmdOrCtrl+Shift+G", Disabled: true, Click: on(app.PDFFindPrev)}
		pdfZoomInItem := &mygo.MenuItem{Role: mygo.RoleZoomIn, Disabled: true, Click: on(app.PDFZoomIn)}
		pdfZoomOutItem := &mygo.MenuItem{Role: mygo.RoleZoomOut, Disabled: true, Click: on(app.PDFZoomOut)}
		pdfActualSizeItem := &mygo.MenuItem{Role: mygo.RoleResetZoom, Disabled: true, Click: on(app.PDFActualSize)}
		pdfFitWidthItem := &mygo.MenuItem{Label: "Fit Width", Accelerator: "CmdOrCtrl+9", Disabled: true, Click: on(app.PDFFitWidth)}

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
				Submenu: []*mygo.MenuItem{
					{Role: mygo.RoleUndo},
					{Role: mygo.RoleRedo},
					sep(),
					{Role: mygo.RoleCut},
					{Role: mygo.RoleCopy},
					{Role: mygo.RolePaste},
					{Role: mygo.RoleSelectAll},
					sep(),
					pdfFindItem,
					pdfFindNextItem,
					pdfFindPrevItem,
				},
			},
			{
				Label: "View",
				Submenu: []*mygo.MenuItem{
					{Label: "Command Palette", Accelerator: "CmdOrCtrl+K", Click: on(app.OpenPalette)},
					{Label: "Toggle Sidebar", Accelerator: "CmdOrCtrl+Shift+L", Click: on(app.ToggleSidebar)},
					{Label: "Search Files", Accelerator: "CmdOrCtrl+Shift+F", Click: on(app.ToggleFileSearch)},
					sep(),
					pdfZoomInItem,
					pdfZoomOutItem,
					pdfActualSizeItem,
					pdfFitWidthItem,
				},
			},
		}))
		app.BindPDFMenu(
			pdfFindItem,
			pdfFindNextItem,
			pdfFindPrevItem,
			pdfZoomInItem,
			pdfZoomOutItem,
			pdfActualSizeItem,
			pdfFitWidthItem,
		)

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
