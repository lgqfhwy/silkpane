package shell

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func checkDocumentMenus(t *testing.T, tt *ui.Tester) {
	t.Helper()
	tt.Move(390, 15)
	for _, label := range []string{"Document actions", "More"} {
		if _, visible := tt.Find(label); label == "More" && !visible {
			continue
		}
		sidebarClick(t, tt, label)
		items := tt.Menu()
		if len(items) == 0 || items[0] == "-" || items[len(items)-1] == "-" ||
			strings.Contains(strings.Join(items, " "), "Command Palette") {
			t.Fatalf("unexpected %s menu: %v", label, items)
		}
		tt.Key(0, ui.KeyEscape)
	}
	tt.Key(ui.Cmd, ui.KeyK)
	if !tt.HasText("Command Palette") {
		t.Fatal("missing keyboard access to commands")
	}
	tt.Key(0, ui.KeyEscape)
}

func TestDocumentMenusWithoutPalette(t *testing.T) {
	for _, kind := range []DocKind{KindMarkdown, KindWord, KindExcel, KindPPT, KindCode} {
		t.Run(kind.Badge(), func(t *testing.T) {
			a := NewApp()
			a.NewSample(kind)
			checkDocumentMenus(t, ui.NewTester(a.View, 900, 560))
		})
	}
}

func TestTitleFilenameStaysCentered(t *testing.T) {
	for _, kind := range []DocKind{KindMarkdown, KindWord, KindExcel, KindPPT, KindCode} {
		t.Run(kind.Badge(), func(t *testing.T) {
			a := NewApp()
			a.NewBlank(kind)
			d := a.activeDoc()
			d.Title = strings.Repeat("季度计划 — Review ", 10) + kind.DefaultExt()
			tt := ui.NewTester(a.View, 720, 480)
			tt.SetTitleBar(ui.TitleBar{Left: 76, Height: 32})
			tt.Move(400, 300)
			name, ok := tt.Find(d.Title)
			minWidth := float32(470)
			if kind == KindMarkdown {
				minWidth = 454 // reserve the view switch on the right
			}
			if !ok || name.X+name.W/2 != 360 || name.W < minWidth {
				t.Fatalf("unexpected filename bounds %+v", name)
			}
			check := func() {
				t.Helper()
				if got, _ := tt.Find(d.Title); got != name {
					t.Fatalf("filename moved from %+v to %+v", name, got)
				}
			}
			tt.Move(360, 15)
			check()
			sidebarClick(t, tt, "Document actions")
			check()
			tt.Key(0, ui.KeyEscape)
			if d.Editor != nil {
				tt.Type("1")
			} else {
				d.Dirty = true
			}
			tt.Frame()
			check()
			title, ok := tt.AccessByRole(ui.RoleMenuButton, "Document actions")
			if !ok || !strings.Contains(title.Description, "Edited") || tt.HasText("— Edited") {
				t.Fatalf("expected compact edited marker with accessible description, got %q", title.Description)
			}
			label := "More"
			if kind == KindMarkdown {
				label = "Reading view"
			} else if kind == KindCode {
				label = "Toggle sidebar"
			}
			dots, ok := tt.Find(label)
			if !ok || dots.X < title.Bounds.X+title.Bounds.W+12 {
				t.Fatalf("controls overlap title %+v, %s %+v", title.Bounds, label, dots)
			}
		})
	}
}

func TestTitleBesideWindowButtons(t *testing.T) {
	a := NewApp()
	a.NewSample(KindPPT)
	a.activeDoc().Title = strings.Repeat("Presentation", 6) + ".pptx"
	a.showSidebar, a.outlineOpen = true, true
	tt := ui.NewTester(a.View, 720, 480)
	tt.SetScale(2)
	tt.SetPreferences(ui.Preferences{NoHover: true, ReduceMotion: true})
	tt.SetTitleBar(ui.TitleBar{Right: 138, Height: 40})
	tt.Move(500, 300)
	title, ok := tt.Find("Document actions")
	more, hasMore := tt.Find("More")
	if !ok || !hasMore || title.X < a.sidebarWidth || title.W < 96 || title.X+title.W+12 > more.X || more.X+more.W > 720-138 {
		t.Fatalf("crowded title %+v or More %+v", title, more)
	}
	sidebarClick(t, tt, "More")
	if items := tt.Menu(); !slices.Contains(items, "Present") || !slices.Contains(items, "Toggle Sidebar") {
		t.Fatalf("collapsed controls missing from %v", items)
	}
	if err := tt.ChooseMenuItem("Toggle Sidebar"); err != nil || a.showSidebar {
		t.Fatalf("could not close the sidebar: %v", err)
	}
}

func TestTitleActionsFromKeyboard(t *testing.T) {
	a := NewApp()
	a.NewSample(KindWord)
	tt := ui.NewTester(a.View, 900, 560)
	tt.Move(500, 300)
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Type("More document actions")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if items := tt.Menu(); slices.Contains(items, "Format") || !slices.Contains(items, "Word Count") {
		t.Fatalf("expected document actions, got %v", items)
	}
	tt.Key(0, ui.KeyEscape)
	if a.moreOpen || len(tt.Menu()) != 0 {
		t.Fatal("Escape left the menu open")
	}
}

func TestMarkdownOutlineToggleAndDismiss(t *testing.T) {
	a := NewApp()
	a.NewBlank(KindMarkdown)
	tt := ui.NewTester(a.View, 900, 560)
	tt.Move(840, 16)
	check := func(open bool) {
		t.Helper()
		popup, shown := tt.AccessByRole(ui.RolePopup, "")
		if shown != open || a.outlinePopoverOpen != open || a.moreOpen || len(tt.Menu()) != 0 {
			t.Fatalf("outline shown=%v, want %v, menu %v", shown, open, tt.Menu())
		}
		if open && (popup.Bounds.H > 80 || tt.HasText("Outline is empty")) {
			t.Fatalf("empty outline should only show its header, got %+v", popup.Bounds)
		}
	}
	for mode := range 3 {
		a.activeDoc().MDMode = mode
		tt.Frame()
		sidebarClick(t, tt, "Outline")
		check(true)
		sidebarClick(t, tt, "Outline")
		check(false)
	}
	sidebarClick(t, tt, "Outline")
	tt.Key(0, ui.KeyEscape)
	check(false)
	sidebarClick(t, tt, "Outline")
	tt.ClickAt(200, 300)
	check(false)
	tt.Move(840, 16)
	sidebarClick(t, tt, "Word Count")
	sidebarClick(t, tt, "Outline")
	check(true)
	if a.wordCountOpen || tt.HasText("Reading Time") {
		t.Fatal("outline left word count open")
	}
	a.NewSample(KindWord)
	tt.Frame()
	check(false)
}

func TestMarkdownOutlineInNarrowWindow(t *testing.T) {
	a := NewApp()
	long := strings.Repeat("A long heading ", 5) + "章节"
	a.openTextTab(strings.Repeat("Review", 12)+".md", KindMarkdown, "# First\n\n###### "+long+"\n\n## Last")
	a.showSidebar = true
	tt := ui.NewTester(a.View, 720, 480)
	tt.SetTitleBar(ui.TitleBar{Right: 138, Height: 40})
	tt.SetPreferences(ui.Preferences{NoHover: true})
	tt.Frame()
	title, _ := tt.Find("Document actions")
	book, hasBook := tt.Find("Reading view")
	dots, ok := tt.Find("Outline")
	toggle, shown := tt.Find("Toggle sidebar")
	if !hasBook || !ok || !shown || title.X < a.sidebarWidth || title.X+title.W > book.X || book.X+book.W > dots.X || dots.X+dots.W > toggle.X || toggle.X+toggle.W > 720-138 {
		t.Fatalf("crowded controls: title %+v, outline %+v, sidebar %+v", title, dots, toggle)
	}
	for _, item := range a.commandItems() {
		if item.ID == "view.more" {
			t.Fatal("Markdown still offers the old More menu")
		}
	}
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Type("Show Outline Popover")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	panel, open := tt.AccessByRole(ui.RolePopup, "")
	first, _ := tt.AccessByRole(ui.RoleTreeItem, "First")
	middle, found := tt.AccessByRole(ui.RoleTreeItem, long)
	last, end := tt.AccessByRole(ui.RoleTreeItem, "Last")
	if !open || !found || !end || middle.Bounds.H <= first.Bounds.H || middle.Bounds.Y+middle.Bounds.H > last.Bounds.Y ||
		last.Bounds.Y+last.Bounds.H > panel.Bounds.Y+panel.Bounds.H || panel.Bounds.Y+panel.Bounds.H > 480 {
		t.Fatalf("wrapped heading layout: panel %+v, rows %+v %+v %+v", panel.Bounds, first.Bounds, middle.Bounds, last.Bounds)
	}
	sidebarClick(t, tt, long)
	if a.activeDoc().Editor.CursorPos().Line != 2 || a.outlinePopoverOpen || !a.showSidebar || a.outlineOpen {
		t.Fatal("wrapped heading did not navigate independently of the file sidebar")
	}
	sidebarClick(t, tt, "Toggle sidebar")
	if a.showSidebar {
		t.Fatal("narrow window lost its independent sidebar toggle")
	}
}

func hasCommand(a *App, id string) bool {
	for _, item := range a.commandItems() {
		if item.ID == id {
			return true
		}
	}
	return false
}

func TestAdaptiveDocumentActions(t *testing.T) {
	for _, tc := range []struct {
		file, action string
	}{
		{"word/format.docx", "Format"},
		{"excel/formula.xlsx", "Format"},
		{"excel/no-macros.xlsm", "Format"},
		{"excel/quoted.csv", "Table"},
		{"excel/tabs.tsv", "Table"},
		{"powerpoint/two-slides.pptx", "Present"},
		{"code/total.ts", ""},
		{"code/config.json", ""},
		{"markdown/outline.md", "Exit Source Code Mode"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			a := NewApp()
			a.OpenPath("../../../testdata/" + tc.file)
			d := a.activeDoc()
			if d == nil {
				t.Fatal(a.failure)
			}
			defer d.Close()
			if d.Kind == KindMarkdown {
				d.MDMode = mdSource
			}
			tt := ui.NewTester(a.View, 1180, 580)
			tt.SetPreferences(ui.Preferences{NoHover: true, ReduceMotion: true})
			tt.Move(380, 320)
			for _, narrow := range []bool{false, true} {
				if narrow {
					d.Title = strings.Repeat("Quarterly update ", 8) + filepath.Ext(tc.file)
					a.showSidebar = true
					tt.SetTitleBar(ui.TitleBar{Right: 138, Height: 40})
					tt.SetSize(720, 520)
				}
				tt.Frame()
				_, direct := tt.Find(tc.action)
				if tc.action != "" && direct == narrow {
					t.Fatalf("%s shortcut visible=%t, narrow=%t", tc.action, direct, narrow)
				}
				_, more := tt.Find("More")
				if hasCommand(a, "view.more") != more {
					t.Fatal("palette and title bar disagree")
				}
				if !narrow && (tc.action == "Table" || d.Kind == KindCode) && more {
					t.Fatal("empty More")
				}
				if !narrow && (tc.action == "Format" || tc.action == "Table") {
					sidebarClick(t, tt, tc.action)
					if node, ok := tt.AccessByRole(ui.RoleToggleButton, tc.action); !ok || !node.Checked {
						t.Fatal("tools not checked")
					}
				}
				seen := map[string]bool{}
				if direct && tc.action != "" {
					seen[tc.action] = true
				}
				for _, label := range []string{"Document actions", "More"} {
					if label == "More" && !more {
						continue
					}
					sidebarClick(t, tt, label)
					items := tt.Menu()
					if len(items) == 0 || items[0] == "-" || items[len(items)-1] == "-" {
						t.Fatalf("invalid %s: %q", label, items)
					}
					for _, item := range items {
						if item == "-" {
							continue
						}
						if seen[item] {
							t.Fatalf("duplicate %q in %s %q", item, label, items)
						}
						seen[item] = true
					}
					if narrow && label == "More" && d.tools {
						if node, ok := tt.Access(tc.action); !ok || !node.Checked {
							t.Fatalf("missing checked %s in %q", tc.action, items)
						}
					}
					if label == "Document actions" && tc.action == "Table" && !tt.HasText("XLSX") {
						t.Fatal("Save As lacks XLSX hint")
					}
					tt.Key(0, ui.KeyEscape)
					tt.Frame()
					if a.moreOpen || a.titleMenuOpen {
						t.Fatal("Escape left a menu open")
					}
				}
				if tc.action != "" && !seen[tc.action] {
					t.Fatal("lost", tc.action)
				}
				if d.Kind == KindPPT && (!seen["New Slide"] || !seen["Pin Slides to Sidebar"] || !seen["Slides"]) {
					t.Fatal(seen)
				}
				if d.Kind == KindCode && (!seen[changeLanguage] || !seen["Soft Wrap"]) {
					t.Fatal(seen)
				}
				if seen["Save as XLSX…"] {
					t.Fatal("duplicate Save As")
				}
				if narrow && d.Kind != KindMarkdown && !seen["Toggle Sidebar"] {
					t.Fatal("lost sidebar access")
				}
			}
		})
	}
}

func TestMoreDismissedWhenAnchorDisappears(t *testing.T) {
	a := NewApp()
	a.OpenPath("../../../testdata/excel/quoted.csv")
	d := a.activeDoc()
	defer d.Close()
	tt := ui.NewTester(a.View, 720, 480)
	d.Title = strings.Repeat("data", 24) + ".csv"
	tt.Frame()
	clickTitleButton(t, tt, "More")
	if !slices.Contains(tt.Menu(), "Table") {
		t.Fatal(tt.Menu())
	}
	d.Title = "data.csv"
	tt.Frame()
	if a.moreOpen || len(tt.Menu()) != 0 || hasCommand(a, "view.more") {
		t.Fatal("stale menu after reflow")
	}
	a.NewSample(KindPPT)
	tt.Frame()
	clickTitleButton(t, tt, "Present")
	tt.Frame()
	if !a.activeDoc().Presenting {
		t.Fatal("did not enter presentation")
	}
	tt.Key(ui.Cmd, ui.KeyK)
	for _, id := range []string{"view.more", "tools", "outline"} {
		if hasCommand(a, id) {
			t.Fatal("hidden presentation action", id)
		}
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.moreOpen || len(tt.Menu()) != 0 || a.activeDoc().Presenting {
		t.Fatal("presentation left a deferred menu")
	}
}

func TestNoHoverSidebarSearchTargets(t *testing.T) {
	a := NewApp()
	a.NewSample(KindMarkdown)
	a.showOutlineSidebar()
	tt := ui.NewTester(a.View, 900, 560)
	tt.SetPreferences(ui.Preferences{NoHover: true})
	tt.Move(660, 300)
	sidebarClick(t, tt, "Toggle outline search")
	tt.Type("term")
	if !tt.Focused("Search outline") {
		t.Fatal("outline search missing")
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyF)
	tt.Frame()
	if a.outlineOpen || a.fileFilter != "" || !tt.Focused("Search files") {
		t.Fatal("Search Files did not target files")
	}
	tt.Key(0, ui.KeyEscape)
	if a.searchOpen {
		t.Fatal("Escape did not close file search")
	}
}

func TestFormatMovesAtMeasuredThreshold(t *testing.T) {
	a := NewApp()
	a.NewBlank(KindWord)
	d := a.activeDoc()
	d.Title, d.Dirty = "Quarterly planning notes and action items.docx", true
	a.showSidebar = true
	tt := ui.NewTester(a.View, 1280, 520)
	tt.SetPreferences(ui.Preferences{NoHover: true, ReduceMotion: true})
	// Locate the transition using the platform font's measured width.
	direct := func(width int) bool {
		tt.SetSize(width, 520)
		tt.Frame()
		_, ok := tt.AccessByRole(ui.RoleToggleButton, "Format")
		return ok
	}
	lo, hi := 720, 1280
	if direct(lo) || !direct(hi) {
		t.Fatal("expected both overflow and direct format layouts")
	}
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if direct(mid) {
			hi = mid
		} else {
			lo = mid
		}
	}
	for _, w := range []int{hi, lo, hi} {
		visible := direct(w)
		clickTitleButton(t, tt, "More")
		if visible == slices.Contains(tt.Menu(), "Format") {
			t.Fatalf("width %d, direct=%v, menu=%q", w, visible, tt.Menu())
		}
		tt.Key(0, ui.KeyEscape)
	}
}

func TestLockedPDFHasNoPageOrZoomActions(t *testing.T) {
	a := NewApp()
	d := &TabDoc{ID: 1, Kind: KindPDF, Title: "locked.pdf", PDFNative: &nativePDFDoc{locked: true, pageCount: 3}}
	a.tabs = []*TabDoc{d}
	tt := ui.NewTester(a.View, 960, 540)
	tt.Move(460, 15)
	_, pages := tt.Find("Pages")
	_, dots := tt.Find("More")
	if pages || dots || hasCommand(a, "pages") || d.canZoom() || d.canFindPDF() {
		t.Fatal("locked PDF exposed unavailable actions")
	}
}
