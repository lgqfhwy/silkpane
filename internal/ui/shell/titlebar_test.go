package shell

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTitleFilenameStaysCentered(t *testing.T) {
	for _, kind := range []DocKind{KindMarkdown, KindWord, KindExcel, KindPPT, KindJSON, KindCode, KindTXT, KindHTML} {
		t.Run(kind.Badge(), func(t *testing.T) {
			a := NewApp()
			a.NewBlank(kind)
			d := a.activeDoc()
			d.Title = strings.Repeat("季度计划 — Review ", 10) + kind.DefaultExt()
			tt := ui.NewTester(a.View, 720, 480)
			tt.SetTitleBar(ui.TitleBar{Left: 76, Height: 32})
			tt.Move(400, 300)
			name, ok := tt.Find(d.Title)
			if !ok || name.X+name.W/2 != 360 || name.W < 470 {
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
			more, ok := tt.Find("More")
			if !ok || more.X < title.Bounds.X+title.Bounds.W+12 {
				t.Fatalf("controls overlap title %+v, More %+v", title.Bounds, more)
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
	if items := tt.Menu(); !slices.Contains(items, "Format") || !slices.Contains(items, "Word Count") {
		t.Fatalf("expected document actions, got %v", items)
	}
	tt.Key(0, ui.KeyEscape)
	if a.moreOpen || len(tt.Menu()) != 0 {
		t.Fatal("Escape left the menu open")
	}
}
