package shell

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/lgqfhwy/silkpane/internal/core/highlight"
	"github.com/lgqfhwy/silkpane/internal/engine/textdoc"
)

func TestUnifiedCodeEditor(t *testing.T) {
	for _, tc := range []struct{ file, lang, text string }{
		{"notes.txt", plainText, "ordinary text"},
		{"build.LOG", plainText, "WARN slow\nERROR retry"},
		{"data.json", "JSON", strings.Repeat("[1,", 60)},
		{"settings.jsonc", "JSON", "{\n// comment\n\"enabled\":true,\n}"},
		{"events.jsonl", "JSON", "{\"a\":1}\n{\"a\":2}\n"},
		{"events.NDJSON", "JSON", "{\"a\":1}\n{\"b\":}"},
		{"index.HTML", "HTML", "<h1>Page</h1>"},
		{"script.py", "Python", "print(42)"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			app := NewApp()
			app.OpenPath(workspaceFixture(t, t.TempDir(), tc.file, tc.text))
			d := app.activeDoc()
			tt := ui.NewTester(app.View, 720, 480)
			defer d.Close()
			if d.Kind != KindCode || d.CodeLang != tc.lang || d.Editor == nil || d.Editor.Buffer.String() != tc.text {
				t.Fatalf("wrong editor for %s", tc.file)
			}
			st := d.Editor
			if st.Label != "Source code" || st.LineNumbers != editor.LineNumbersOn || st.FitContent || len(st.LineBackgrounds) != 0 || !tt.HasText("Ln 1, Col 1") {
				t.Fatalf("expected standard code layout, got %v", tt.Texts())
			}
			if got := st.Buffer.Language(); got != editor.LanguageNamed(tc.lang) {
				t.Fatalf("wrong tokenizer for %s", tc.lang)
			}
			sidebarClick(t, tt, "Document actions")
			menu := tt.Menu()
			if !slices.Contains(menu, changeLanguage) || !slices.Contains(menu, "Soft Wrap") {
				t.Fatalf("missing Code commands %v", menu)
			}
			for _, item := range []string{"Query Path…", "Tree", "JSON Tools", "Word Count", "Monospaced Font"} {
				if slices.Contains(menu, item) {
					t.Fatalf("unexpected %s in %v", item, menu)
				}
			}
			tt.Key(0, ui.KeyEscape)
			tt.Key(ui.Cmd, ui.KeyF)
			tt.Type("a")
			tt.Frame()
			if field, ok := tt.AccessByRole(ui.RoleTextField, "Find"); !ok || field.Value != "a" || st.Buffer.String() != tc.text {
				t.Fatal("standard find did not receive focus", tt.Texts())
			}
		})
	}
}

func TestCodeLanguagePickerAndSaveAs(t *testing.T) {
	app := NewApp()
	app.NewBlank(KindCode)
	d := app.activeDoc()
	tt := ui.NewTester(app.View, 720, 480)
	st := d.Editor
	st.Insert("abc")
	st.Select(1, 3)
	tt.Frame()
	pick := func(query, want string) {
		t.Helper()
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleComboBox, "Language Mode"); !ok {
			t.Fatal("missing language picker", tt.Texts())
		}
		tt.Type(query)
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if app.palette.Open || d.CodeLang != want || st.Buffer.Language() != editor.LanguageNamed(want) {
			t.Fatalf("selecting %q gave %q, want %q", query, d.CodeLang, want)
		}
	}
	sidebarClick(t, tt, "Document actions")
	if err := tt.ChooseMenuItem(changeLanguage); err != nil {
		t.Fatal(err)
	}
	pick("python", "Python")
	if d.Editor != st || st.Selection().Start() != 1 || st.Selection().End() != 3 || st.Buffer.String() != "abc" || !d.Dirty {
		t.Fatal("language switch changed selection, content or edit state")
	}
	dir := t.TempDir()
	save := func(name, want string) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := d.Save(path); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if data, err := os.ReadFile(path); err != nil || string(data) != "abc" || d.Dirty || d.CodeLang != want || st.Buffer.Language() != editor.LanguageNamed(want) {
			t.Fatalf("save to %q gave %q, content %q, err %v", name, d.CodeLang, data, err)
		}
	}
	save("draft.jsonl", "JSON")
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Type("Change Language")
	tt.Key(0, ui.KeyEnter)
	pick("plain text", plainText)
	save("draft.jsonl", plainText)
	app.chooseLanguage(d)
	pick("auto detect", "JSON")
	save("page.html", "HTML")
	save("app.log", plainText)
	save("main.go", "Go")
	if !st.Buffer.Undo() || st.Buffer.String() != "" {
		t.Fatal("switching language lost undo history")
	}
}

func TestLargeJSONUsesIndexedCodeReader(t *testing.T) {
	path := workspaceFixture(t, t.TempDir(), "large.json", "[1, 2, 3]")
	if err := os.Truncate(path, textdoc.LargeFileThreshold); err != nil {
		t.Fatal(err)
	}
	d, err := OpenDocument(1, path, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if d.Kind != KindCode || d.Editor != nil || d.LargeText == nil || d.canSave() || d.largeSyntax != highlight.LangJSON {
		t.Fatal("large JSON should be mapped, read-only and syntax highlighted")
	}
	d.setLanguage(nil)
	if d.largeSyntax != highlight.LangPlain || d.LargeText == nil {
		t.Fatal("language change must keep the mapped reader")
	}
}

func TestCodePositionAndSavedState(t *testing.T) {
	d := NewBlankTab(1, KindCode)
	st := d.Editor
	st.Insert("é")
	d.refreshEditor()
	if !d.Dirty || d.codePosition() != "Ln 1, Col 2" {
		t.Fatal("expected one Unicode character")
	}
	st.Select(0, 2)
	st.Insert("ab")
	d.refreshEditor()
	if d.codePosition() != "Ln 1, Col 3" {
		t.Fatal("same byte offset retained a stale column")
	}
	if n := testing.AllocsPerRun(100, func() { d.codePosition() }); n != 0 {
		t.Fatalf("idle position allocated %v times", n)
	}
	st.Select(0, 2)
	st.Run(editor.Backspace)
	d.refreshEditor()
	if d.Dirty || d.codePosition() != "Ln 1, Col 1" {
		t.Fatal("returning to the original content should clear the edit marker")
	}
}
