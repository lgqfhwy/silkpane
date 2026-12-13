package shell

import (
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/silkpane/internal/platform/osutil"
)

func TestWelcomeLauncherInteractions(t *testing.T) {
	outDir := os.Getenv("WELCOME_SHOT_DIR")
	if outDir != "" {
		_ = os.MkdirAll(outDir, 0o755)
	}
	saveShot := func(tt *ui.Tester, name string) {
		if outDir == "" {
			return
		}
		tt.Frame()
		f, err := os.Create(filepath.Join(outDir, name))
		if err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
		defer f.Close()
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatalf("encode %s: %v", name, err)
		}
	}

	app := NewApp()
	tt := ui.NewTester(app.View, 1180, 780)
	if tt.HasText("Commands") || tt.HasText("Command Palette") || tt.HasText("⌘K") {
		t.Fatalf("welcome screen must not display Commands button: %v", tt.Texts())
	}
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleRadio {
			t.Fatalf("unexpected welcome screen choice %q", node.Name)
		}
	}
	saveShot(tt, "welcome.png")

	if err := tt.Click("New File…"); err != nil {
		t.Fatalf("click New File…: %v", err)
	}
	tt.Frame()
	if got := tt.Menu(); !slices.Equal(got, []string{"Markdown", "Word", "Excel", "PowerPoint", "Code"}) {
		t.Fatalf("unexpected New File menu %v", got)
	}
	saveShot(tt, "welcome_NewMenu.png")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	recentDir := filepath.Join(t.TempDir(), "Project Notes")
	if err := os.MkdirAll(recentDir, 0o755); err != nil {
		t.Fatal(err)
	}
	app.recentWorkspaces = []string{recentDir}
	tt.Frame()
	if err := tt.Click("Open…"); err != nil {
		t.Fatalf("click Open…: %v", err)
	}
	tt.Frame()
	if osutil.SupportsUnifiedOpen {
		if tt.HasText("Open File…") || tt.HasText("Open Folder…") || app.welcomeOpenMenu {
			t.Fatal("macOS unified Open… should launch picker directly without a submenu")
		}
	} else {
		saveShot(tt, "welcome_OpenMenu.png")
		if err := tt.ChooseMenuItem("Project Notes"); err != nil {
			t.Fatalf("choose recent folder: %v", err)
		}
		tt.Frame()
		if app.workspaceRoot != recentDir || !app.showSidebar {
			t.Fatalf("choosing recent folder did not open workspace: root=%q sidebar=%v", app.workspaceRoot, app.showSidebar)
		}
	}

	// Compact minimum window size (720x480) check.
	smallApp := NewApp()
	small := ui.NewTester(smallApp.View, 720, 480)
	for _, label := range []string{"Silkpane", "New File…", "Open…", "Drop a file or folder here to open"} {
		r, ok := small.Find(label)
		if !ok {
			t.Fatalf("missing %q at 720x480", label)
		}
		if r.X < 0 || r.Y < 0 || r.X+r.W > 720 || r.Y+r.H > 480 {
			t.Fatalf("%q overflows 720x480 viewport: %+v", label, r)
		}
	}
	saveShot(small, "welcome_720x480.png")

	// Verify creating each format via New File… menu opens a blank, unmodified document.
	for _, tc := range []struct {
		item string
		kind DocKind
	}{
		{"Markdown", KindMarkdown},
		{"Word", KindWord},
		{"Excel", KindExcel},
		{"PowerPoint", KindPPT},
		{"Code", KindCode},
	} {
		a := NewApp()
		v := ui.NewTester(a.View, 1180, 780)
		if err := v.Click("New File…"); err != nil {
			t.Fatalf("click New File…: %v", err)
		}
		v.Frame()
		if err := v.ChooseMenuItem(tc.item); err != nil {
			t.Fatalf("choose %q: %v", tc.item, err)
		}
		v.Frame()
		doc := a.activeDoc()
		if doc == nil || doc.Kind != tc.kind || doc.Dirty || doc.Title != "Untitled"+tc.kind.DefaultExt() {
			t.Fatalf("choosing %q opened unexpected doc: %+v", tc.item, doc)
		}
		switch tc.kind {
		case KindMarkdown, KindCode:
			if doc.Editor == nil || doc.Editor.Buffer.Len() != 0 {
				t.Fatalf("%q was not blank: len=%d", tc.item, doc.Editor.Buffer.Len())
			}
			if tc.kind == KindCode && (doc.CodeLang != plainText || doc.Title != "Untitled.txt" || doc.Editor.Buffer.Language() != nil) {
				t.Fatalf("unexpected new Code file %q, language %q", doc.Title, doc.CodeLang)
			}
		case KindWord:
			if doc.WordDoc == nil || doc.WordDoc.Text.PlainText() != "" {
				t.Fatalf("blank Word doc was not empty: %q", doc.WordDoc.Text.PlainText())
			}
		case KindExcel:
			if doc.Workbook == nil || doc.Workbook.GetValue(0, 0, 0).Display() != "" {
				t.Fatalf("blank Excel workbook was not empty")
			}
		case KindPPT:
			if doc.Deck == nil || len(doc.Deck.Slides) != 1 || len(doc.Deck.Slides[0].Shapes) != 0 {
				t.Fatalf("blank PPT deck was not empty: %+v", doc.Deck)
			}
		}
	}
}
