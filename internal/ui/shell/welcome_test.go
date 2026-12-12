package shell

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/silkpane/internal/theme"
)

func TestWelcomeLauncherInteractionsAndThemes(t *testing.T) {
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

	// Render all 4 themes at default window size and verify theme switching via swatches.
	app := NewApp()
	tt := ui.NewTester(app.View, 1180, 780)
	if tt.HasText("Commands") || tt.HasText("Command Palette") || tt.HasText("⌘K") {
		t.Fatalf("welcome screen must not display Commands button: %v", tt.Texts())
	}
	for _, p := range []theme.Preset{theme.Paper, theme.Newsprint, theme.Minimal, theme.Night} {
		name := theme.Get(p).Name
		if err := tt.Click("Theme: " + name); err != nil {
			t.Fatalf("click theme swatch %s: %v", name, err)
		}
		tt.Frame()
		if app.preset != p {
			t.Fatalf("preset = %v, want %v", app.preset, p)
		}
		saveShot(tt, "welcome_"+name+".png")
	}

	// Capture New File… and Open… menus on Paper theme.
	app.SetThemePreset(theme.Paper)
	tt.Frame()
	if err := tt.Click("New File…"); err != nil {
		t.Fatalf("click New File…: %v", err)
	}
	tt.Frame()
	if tt.HasText("Blank Note") {
		t.Fatal("duplicate Blank Note item should not appear in New File… menu")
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
	saveShot(tt, "welcome_OpenMenu.png")
	if err := tt.ChooseMenuItem("Project Notes"); err != nil {
		t.Fatalf("choose recent folder: %v", err)
	}
	tt.Frame()
	if app.workspaceRoot != recentDir || !app.showSidebar {
		t.Fatalf("choosing recent folder did not open workspace: root=%q sidebar=%v", app.workspaceRoot, app.showSidebar)
	}

	// Compact minimum window size (720x480) check.
	smallApp := NewApp()
	small := ui.NewTester(smallApp.View, 720, 480)
	for _, label := range []string{"Silkpane", "New File…", "Open…", "Theme: Paper", "Theme: Night"} {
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
		{"Markdown (.md)", KindMarkdown},
		{"Word Document (.docx)", KindWord},
		{"Spreadsheet (.xlsx)", KindExcel},
		{"Presentation (.pptx)", KindPPT},
		{"Plain Text (.txt)", KindTXT},
		{"Source Code (.go)", KindCode},
		{"JSON (.json)", KindJSON},
		{"HTML (.html)", KindHTML},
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
		case KindMarkdown, KindTXT, KindCode, KindJSON, KindHTML:
			if doc.Editor == nil || doc.Editor.Buffer.Len() != 0 {
				t.Fatalf("%q was not blank: len=%d", tc.item, doc.Editor.Buffer.Len())
			}
			if tc.kind == KindJSON && (!doc.JSONValid || doc.JSONErrMsg != "") {
				t.Fatalf("blank JSON showed error: valid=%v msg=%q", doc.JSONValid, doc.JSONErrMsg)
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
