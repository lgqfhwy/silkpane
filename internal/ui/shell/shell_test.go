package shell_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/richtext"

	"github.com/lgqfhwy/silkpane/internal/core/export"
	"github.com/lgqfhwy/silkpane/internal/engine/excel"
	"github.com/lgqfhwy/silkpane/internal/engine/textdoc"
	"github.com/lgqfhwy/silkpane/internal/engine/word"
	"github.com/lgqfhwy/silkpane/internal/theme"
	"github.com/lgqfhwy/silkpane/internal/ui/shell"
)

func TestFullUIAllViewsAndThemes(t *testing.T) {
	var pdfPath string
	if runtime.GOOS == "darwin" {
		pdfPath = filepath.Join(t.TempDir(), "ui_test.pdf")
		if err := export.ExportDocumentPDF(pdfPath, "UI Test", []export.Block{
			{Heading: 1, Text: "UI Test"},
			{Text: "Zero-MB native CoreGraphics rendering inside MyGo GPU canvas."},
		}); err != nil {
			t.Fatal(err)
		}
	}

	for _, preset := range []theme.Preset{theme.Paper, theme.Newsprint, theme.Minimal, theme.Night} {
		t.Run(theme.Get(preset).Name, func(t *testing.T) {
			app := shell.NewApp()
			app.SetThemePreset(preset)
			tt := ui.NewTester(app.View, 1180, 780)
			if _, ok := tt.Find("Silkpane"); !ok {
				t.Fatal("welcome screen did not render Silkpane title")
			}
			checkSidebar := func() {
				tt.Frame()
				app.ToggleSidebar()
				tt.Frame()
				app.ToggleSidebar()
				tt.Frame()
			}
			checkSidebar()
			for _, kind := range []shell.DocKind{
				shell.KindMarkdown, shell.KindWord, shell.KindExcel, shell.KindPPT,
				shell.KindTXT, shell.KindJSON, shell.KindHTML, shell.KindCode,
			} {
				app.NewSample(kind)
				checkSidebar()
			}
			if pdfPath != "" {
				app.OpenPath(pdfPath)
				checkSidebar()
			}
			app.OpenPalette()
			tt.Frame()
			for _, next := range []theme.Preset{theme.Paper, theme.Newsprint, theme.Minimal, theme.Night} {
				app.SetThemePreset(next)
				tt.Frame()
			}
			img := tt.Image()
			if img == nil || img.Bounds().Dx() != 1180 || img.Bounds().Dy() != 780 {
				t.Fatalf("unexpected rendered frame image: %v", img)
			}
		})
	}
}

func TestWindowChromeAcrossThemes(t *testing.T) {
	for _, preset := range []theme.Preset{theme.Paper, theme.Newsprint, theme.Minimal, theme.Night} {
		t.Run(theme.Get(preset).Name, func(t *testing.T) {
			const w, h = 1000, 640
			app := shell.NewApp()
			app.SetThemePreset(preset)
			app.NewSample(shell.KindMarkdown)
			app.NewSample(shell.KindPPT)
			tt := ui.NewTester(app.View, w, h)
			bounds := func(label string) ui.Rect {
				t.Helper()
				r, ok := tt.Find(label)
				if !ok {
					t.Fatalf("missing %q", label)
				}
				return r
			}
			for _, tb := range []ui.TitleBar{{}, {Left: 76, Height: 44, Right: 18}} {
				tt.SetTitleBar(tb)
				barH := max(float32(26), tb.Height)
				closed := bounds("Document title bar")
				tt.Move(w-50, 100)
				if _, ok := tt.Find("Toggle sidebar"); ok {
					t.Fatal("collapsed toggle visible at rest")
				}
				tt.Move(w/2, barH/2)
				if closed != (ui.Rect{W: w, H: barH}) || bounds("Toggle sidebar") != (ui.Rect{X: w - tb.Right - 14 - 24, Y: (barH - 24) / 2, W: 24, H: 24}) {
					t.Fatalf("closed title bar %+v, toggle %+v, insets %+v", closed, bounds("Toggle sidebar"), tb)
				}
				toggle, ok := tt.AccessByRole(ui.RoleToggleButton, "Toggle sidebar")
				if !ok || toggle.Checked || toggle.Description != "Toggle Sidebar (⌘⇧L)" || tt.HasText("☰") {
					t.Fatal("collapsed sidebar control lacks its vector glyph or tooltip")
				}
				clickCodeControl(t, tt, "Toggle sidebar")
				panel, handle := bounds("Files sidebar"), bounds("Resize sidebar")
				if panel != (ui.Rect{W: 270, H: h}) || handle != (ui.Rect{X: 266, W: 4, H: h}) {
					t.Fatalf("split must cover both window edges: panel %+v, handle %+v", panel, handle)
				}
				side, main := bounds("Sidebar title bar"), bounds("Document title bar")
				if side != (ui.Rect{W: panel.W - 1, H: barH}) || main != (ui.Rect{X: panel.W, W: w - panel.W, H: barH}) {
					t.Fatalf("open title bars %+v %+v, insets %+v", side, main, tb)
				}
				if toggle, ok := tt.AccessByRole(ui.RoleToggleButton, "Toggle sidebar"); !ok || !toggle.Checked {
					t.Fatal("open sidebar toggle missing its checked state")
				}
				if tabs := bounds("Document tabs"); tabs != (ui.Rect{X: main.X, Y: barH, W: main.W, H: 26}) {
					t.Fatalf("tab bar outside main pane: %+v", tabs)
				}
				if tt.HasText("MD") {
					t.Fatal("format badge in tab bar")
				}
				if title := bounds("Document actions"); title.X+title.W/2 != main.X+main.W/2 {
					t.Fatalf("uncentered title: %+v", title)
				}
				header, heading, mode, search := bounds("Sidebar header"), bounds("FILES"), bounds("Switch to Outline"), bounds("Toggle file search")
				if header.Y != barH || header.H != 34 || mode.X != 10 || search.X+search.W != side.W-10 || mode.Y+mode.H/2 != header.Y+17 || mode.Y != search.Y || heading.Y+heading.H/2 != header.Y+17 || heading.X+heading.W/2 != side.W/2 {
					t.Fatalf("FILES heading %+v is off center in %+v", heading, side)
				}
				footer, status := bounds("Workspace footer"), bounds("Document status bar")
				if footer != (ui.Rect{Y: h - 30, W: panel.W - 1, H: 30}) || status != (ui.Rect{X: panel.W, Y: h - 30, W: w - panel.W, H: 30}) {
					t.Fatalf("bottom bars do not align: footer %+v, status %+v", footer, status)
				}
				content := bounds("Document area")
				if content != (ui.Rect{X: main.X, Y: barH + 26, W: main.W, H: status.Y - barH - 26}) {
					t.Fatalf("unexpected document area %+v", content)
				}
				clickCodeControl(t, tt, "▶ Present")
				if content := bounds("Document area"); content != (ui.Rect{W: w, H: h}) {
					t.Fatalf("presenter area %+v", content)
				}
				for _, label := range []string{"Files sidebar", "Resize sidebar", "Toggle sidebar", "Document title bar", "Workspace footer", "Document status bar"} {
					if _, ok := tt.Find(label); ok {
						t.Fatalf("%q visible during presentation", label)
					}
				}
				tt.Key(0, ui.KeyEscape)
				tt.Frame()
				if bounds("Files sidebar") != panel {
					t.Fatal("presentation did not restore the sidebar")
				}
				tt.Key(ui.Cmd|ui.Shift, ui.KeyL)
			}
		})
	}
}

func BenchmarkExcelUIFrame(b *testing.B) {
	app := shell.NewApp()
	app.NewSample(shell.KindExcel)
	tt := ui.NewTester(app.View, 1180, 780)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

func BenchmarkMarkdownUIFrame(b *testing.B) {
	app := shell.NewApp()
	app.NewSample(shell.KindMarkdown)
	tt := ui.NewTester(app.View, 1180, 780)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// TestGenerateVisualAudit dumps pixel-exact screenshots of every Silkpane view
// plus saved .docx/.xlsx/.pptx/.pdf/.md/.json/.html/.txt files when AUDIT_DIR is set.
func TestGenerateVisualAudit(t *testing.T) {
	outDir := os.Getenv("AUDIT_DIR")
	if outDir == "" {
		t.Skip("set AUDIT_DIR to generate visual audit artifacts")
	}
	shotDir := filepath.Join(outDir, "shots")
	fileDir := filepath.Join(outDir, "files")
	_ = os.MkdirAll(shotDir, 0o755)
	_ = os.MkdirAll(fileDir, 0o755)

	saveShot := func(tt *ui.Tester, name string) {
		tt.Frame()
		f, err := os.Create(filepath.Join(shotDir, name))
		if err != nil {
			t.Fatalf("create shot %s: %v", name, err)
		}
		defer f.Close()
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatalf("encode shot %s: %v", name, err)
		}
	}

	app := shell.NewApp()
	tt := ui.NewTester(app.View, 1180, 780)
	saveShot(tt, "00_welcome.png")

	// 1. Markdown
	app.NewSample(shell.KindMarkdown)
	if err := app.SaveActiveTo(filepath.Join(fileDir, "sample.md")); err != nil {
		t.Fatalf("save md: %v", err)
	}
	saveShot(tt, "01_markdown_live.png")

	// 2. Word
	app.NewSample(shell.KindWord)
	if err := app.SaveActiveTo(filepath.Join(fileDir, "sample.docx")); err != nil {
		t.Fatalf("save docx: %v", err)
	}
	saveShot(tt, "02_word_flow.png")

	// 3. Excel
	app.NewSample(shell.KindExcel)
	if err := app.SaveActiveTo(filepath.Join(fileDir, "sample.xlsx")); err != nil {
		t.Fatalf("save xlsx: %v", err)
	}
	saveShot(tt, "03_excel.png")

	// 4. PPT
	app.NewSample(shell.KindPPT)
	if err := app.SaveActiveTo(filepath.Join(fileDir, "sample.pptx")); err != nil {
		t.Fatalf("save pptx: %v", err)
	}
	saveShot(tt, "04_ppt.png")

	// 5. PDF (export Word to PDF and open in native CoreGraphics PDF viewer!)
	pdfPath := filepath.Join(fileDir, "sample.pdf")
	if err := export.ExportDocumentPDF(pdfPath, "Silkpane Audit PDF", []export.Block{
		{Heading: 1, Text: "Silkpane Cross-Platform Office Suite", Bold: true},
		{Text: "This vector PDF was exported in pure Go and rendered via macOS CoreGraphics with zero bundled fonts."},
		{Table: [][]string{{"Format", "Engine", "Status"}, {"Word", "Pure Go OOXML", "Ready"}, {"Excel", "Sparse Tile + DAG", "Ready"}, {"PPT", "16:9 Vector Stage", "Ready"}}},
	}); err != nil {
		t.Fatalf("export pdf: %v", err)
	}
	if runtime.GOOS == "darwin" {
		app.OpenPath(pdfPath)
		// Wait briefly for async bitmap cache to finish
		tt.Frame()
		saveShot(tt, "05_pdf.png")
	}

	// 6. JSON
	app.NewSample(shell.KindJSON)
	if err := app.SaveActiveTo(filepath.Join(fileDir, "sample.json")); err != nil {
		t.Fatalf("save json: %v", err)
	}
	saveShot(tt, "06_json.png")

	// 7. HTML
	app.NewSample(shell.KindHTML)
	if err := app.SaveActiveTo(filepath.Join(fileDir, "sample.html")); err != nil {
		t.Fatalf("save html: %v", err)
	}
	saveShot(tt, "07_html.png")

	// 8. TXT
	app.NewSample(shell.KindTXT)
	if err := app.SaveActiveTo(filepath.Join(fileDir, "sample.txt")); err != nil {
		t.Fatalf("save txt: %v", err)
	}
	saveShot(tt, "08_txt.png")

	// 9. Native code editor and Files sidebar
	app.NewSample(shell.KindCode)
	app.ToggleSidebar()
	saveShot(tt, "09_code_files.png")
	app.ToggleSidebar()

	// 10. Command Palette
	app.OpenPalette()
	saveShot(tt, "09_palette.png")

	workspaceDir := filepath.Join(t.TempDir(), "Project notebook")
	for _, entry := range [][2]string{{"sample.md", "Drafts/Working notes.md"}, {"sample.docx", "Drafts/Project brief.docx"}, {"sample.pdf", "References/Reading copy.pdf"}, {"sample.xlsx", "Budget.xlsx"}, {"sample.pptx", "Presentation.pptx"}} {
		dst := filepath.Join(workspaceDir, filepath.FromSlash(entry[1]))
		if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(fileDir, entry[0]))
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(dst, data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	workspace := shell.NewApp()
	workspace.OpenFolder(workspaceDir)
	sidebar := ui.NewTester(workspace.View, 1180, 780)
	for _, label := range []string{"Drafts", "Working notes.md"} {
		deadline := time.Now().Add(3 * time.Second)
		for !sidebar.HasText(label) {
			if time.Now().After(deadline) {
				t.Fatalf("workspace did not show %s", label)
			}
			time.Sleep(time.Millisecond)
			sidebar.Frame()
		}
		if err := sidebar.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	saveShot(sidebar, "10_sidebar_files.png")
	sidebar.Key(ui.Cmd|ui.Shift, ui.KeyF)
	sidebar.Type("notes")
	if field, ok := sidebar.AccessByRole(ui.RoleTextField, "Search files"); !ok || field.Value != "notes" {
		t.Fatal("expanded file search did not accept the query")
	}
	if row, ok := sidebar.AccessByRole(ui.RoleTreeItem, "Working notes.md"); !ok || !row.Selected {
		t.Fatal("filtered audit is missing the active file")
	}
	saveShot(sidebar, "10_sidebar_files_search.png")
}

// TestRenderPPTXComparison renders every slide of COMPARE_PPTX into COMPARE_OUT_DIR.
func TestRenderPPTXComparison(t *testing.T) {
	pptxPath := os.Getenv("COMPARE_PPTX")
	outDir := os.Getenv("COMPARE_OUT_DIR")
	if pptxPath == "" || outDir == "" {
		t.Skip("set COMPARE_PPTX and COMPARE_OUT_DIR to render slide comparison PNGs")
	}
	_ = os.MkdirAll(outDir, 0o755)
	app := shell.NewApp()
	app.OpenPath(pptxPath)
	n := app.ActiveSlideCount()
	if n == 0 {
		t.Fatalf("failed to load slides from %s", pptxPath)
	}
	tt := ui.NewTester(app.SlideStageView, 1280, 720)
	for i := 0; i < n; i++ {
		app.SetActiveSlide(i, true)
		tt.Frame()
		outPath := filepath.Join(outDir, fmt.Sprintf("slide_%02d.png", i+1))
		f, err := os.Create(outPath)
		if err != nil {
			t.Fatalf("create %s: %v", outPath, err)
		}
		if err := png.Encode(f, tt.Image()); err != nil {
			f.Close()
			t.Fatalf("encode %s: %v", outPath, err)
		}
		f.Close()
	}
}

func TestCodeFilesAndThemes(t *testing.T) {
	app := shell.NewApp()
	app.ToggleSidebar()
	tt := ui.NewTester(app.View, 1180, 780)
	dir := t.TempDir()
	for _, tc := range []struct{ name, lang, badge, prefix, declaration string }{
		{"source.go", "Go", "GO", "package main", "func run() {}"},
		{"source.py", "Python", "PY", "# Python", "def run(): pass"},
		{"source.ts", "TypeScript", "TS", "// TypeScript", "export function run() {}"},
		{"source.rs", "Rust", "RS", "// Rust", "pub fn run() {}"},
		{"source.yaml", "YAML", "YAML", "# YAML", "jobs: []"},
		{"source.sql", "SQL", "SQL", "-- SQL", "CREATE TABLE jobs (id int);"},
		{"Makefile", "Makefile", "MAKE", ".PHONY: build", "build check: shared"},
		{"runner", "Python", "PY", "#!/usr/bin/env python", "def run(): pass"},
		{"launch", "Shell", "SH", "#!/bin/bash", "run() { :; }"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(dir, tc.name)
			src := tc.prefix + "\n" + tc.declaration + "\n"
			if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
			doc, err := shell.OpenDocument(100, path, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer doc.Close()
			st := doc.Editor
			if doc.Kind != shell.KindCode || doc.CodeLang != tc.lang || doc.DisplayBadge() != tc.badge || !doc.CodeReadOnly ||
				st == nil || !st.ReadOnly || st.Buffer.Language().Name != tc.lang || st.NoFolding || st.Indent != editor.IndentDetect || st.LineNumbers != editor.LineNumbersOn {
				t.Fatalf("incorrect code setup for %s (kind %v, language %q)", tc.name, doc.Kind, doc.CodeLang)
			}
			app.OpenPath(path)
			for _, preset := range []theme.Preset{theme.Paper, theme.Newsprint, theme.Minimal, theme.Night} {
				app.SetThemePreset(preset)
				tt.Frame()
				for _, want := range []string{tc.lang, tc.badge, "Read-Only", "FILES"} {
					if _, ok := tt.Find(want); !ok {
						t.Fatalf("theme %v: missing %q in %v", preset, want, tt.Texts())
					}
				}
			}
			clickCodeControl(t, tt, "Go to Line ("+ui.ShortcutText(ui.Cmd, ui.KeyG)+")")
			tt.Type("2")
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			clickCodeControl(t, tt, "Copy")
			if tt.Clipboard() != tc.declaration+"\n" {
				t.Fatalf("clipboard = %q", tt.Clipboard())
			}
		})
	}
}

func clickCodeControl(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatalf("click %q: %v; controls %v", label, err, tt.Texts())
	}
	tt.Frame()
}

func TestCodeEditingAndCommands(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "run.py")
	src := "\xef\xbb\xbf#!/usr/bin/env python3\r\n\r\ndef run(): pass\r\n"
	if err := os.WriteFile(path, []byte(src), 0o755); err != nil {
		t.Fatal(err)
	}
	app := shell.NewApp()
	app.OpenPath(path)
	app.ToggleSidebar()
	tt := ui.NewTester(app.View, 1180, 780)
	clickCodeControl(t, tt, "Source code")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("blocked")
	tt.Key(ui.Cmd, ui.KeyS)
	assertFile := func(want string) {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil || string(data) != want {
			t.Fatalf("saved bytes = %q, error %v, want %q", data, err, want)
		}
	}
	assertFile(src)
	clickCodeControl(t, tt, "Soft Wrap")
	if wrap, ok := tt.AccessByRole(ui.RoleToggleButton, "Soft Wrap"); !ok || !wrap.Checked {
		t.Fatal("soft wrap toggle did not turn on")
	}
	clickCodeControl(t, tt, "Find ("+ui.ShortcutText(ui.Cmd, ui.KeyF)+")")
	tt.Type("run")
	if field, ok := tt.AccessByRole(ui.RoleTextField, "Find"); !ok || field.Value != "run" {
		t.Fatalf("find field = %+v, present %v", field, ok)
	}
	tt.Key(0, ui.KeyEscape)
	clickCodeControl(t, tt, "Go to Line ("+ui.ShortcutText(ui.Cmd, ui.KeyG)+")")
	tt.Type("3")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tt.HasText("Ln 3, Col 1") {
		t.Fatalf("go to line did not jump: %v", tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyG)
	tt.Type("1")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tt.HasText("Ln 1, Col 1") {
		t.Fatalf("go to line shortcut did not jump: %v", tt.Texts())
	}
	clickCodeControl(t, tt, "Read-Only")
	if !tt.HasText("Editing") {
		t.Fatal("edit toggle did not change mode")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("def café(): pass")
	tt.Frame()
	if !tt.HasText("Ln 1, Col 17") || !tt.HasText("run.py •") {
		t.Fatalf("edit did not update cursor and dirty state: %v", tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyS)
	tt.Frame()
	assertFile("\xef\xbb\xbfdef café(): pass")
	if tt.HasText("run.py •") {
		t.Fatal("save did not clear dirty state")
	}
	info, err := os.Stat(path)
	if err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0o755) {
		t.Fatalf("script permissions after save: %v, %v", info, err)
	}
	clickCodeControl(t, tt, "Editing")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("blocked again")
	app.SaveActive(false)
	assertFile("\xef\xbb\xbfdef café(): pass")

	doc, err := shell.OpenDocument(1, path, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer doc.Close()
	out := filepath.Join(dir, "source.pdf")
	if err = doc.ExportPDF(out); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out)
	if err != nil || !bytes.HasPrefix(data, []byte("%PDF-")) {
		t.Fatalf("invalid exported PDF, %v", err)
	}
}

func TestCodePaletteAndFilePrecedence(t *testing.T) {
	for _, tc := range []struct {
		name string
		want shell.DocKind
	}{
		{"a.md", shell.KindMarkdown}, {"a.mdown", shell.KindMarkdown}, {"a.markdown", shell.KindMarkdown},
		{"a.DOCX", shell.KindWord}, {"a.xlsx", shell.KindExcel}, {"a.xlsm", shell.KindExcel}, {"a.csv", shell.KindExcel},
		{"a.tsv", shell.KindExcel}, {"a.pptx", shell.KindPPT}, {"a.pdf", shell.KindPDF},
		{"a.json", shell.KindJSON}, {"a.jsonc", shell.KindJSON}, {"a.jsonl", shell.KindJSON}, {"a.ndjson", shell.KindJSON},
		{"a.HTML", shell.KindHTML}, {"a.htm", shell.KindHTML}, {"a.txt", shell.KindTXT}, {"unknown", shell.KindTXT},
		{"Dockerfile", shell.KindCode}, {"source.HPP", shell.KindCode},
	} {
		if got := shell.DetectKind(tc.name); got != tc.want {
			t.Errorf("DetectKind(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
	app := shell.NewApp()
	tt := ui.NewTester(app.View, 1180, 780)
	app.OpenPalette()
	tt.Frame()
	tt.Type("New Code File")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tt.HasText("Untitled.go") || !tt.HasText("Editing") || !tt.HasText("GO") {
		t.Fatalf("blank code file missing: %v", tt.Texts())
	}
}

func TestLargeCodeBoundary(t *testing.T) {
	if textdoc.LargeFileThreshold != 10<<20 {
		t.Fatalf("unexpected threshold %d", textdoc.LargeFileThreshold)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "large.rs")
	// One long line makes it particularly important to decode only the visible prefix.
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString("pub fn large() {}\n//" + strings.Repeat("a", 297) + "界"); err != nil {
		t.Fatal(err)
	}
	if err = file.Truncate(textdoc.LargeFileThreshold); err != nil {
		t.Fatal(err)
	}
	if err = file.Close(); err != nil {
		t.Fatal(err)
	}
	doc, err := shell.OpenDocument(1, path, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer doc.Close()
	if doc.Kind != shell.KindCode || doc.CodeLang != "Rust" || !doc.CodeReadOnly || doc.Editor != nil || doc.LargeText == nil {
		t.Fatal("expected read-only indexed Rust document")
	}
	if s := doc.LargeText.PreviewLine(1, 300); s != "//"+strings.Repeat("a", 297)+"…" {
		t.Fatalf("invalid clipped UTF-8 preview: %q", s)
	}
	if err := doc.Save(path); err == nil {
		t.Fatal("large file was writable")
	}
	app := shell.NewApp()
	app.OpenPath(path)
	app.ToggleSidebar()
	tt := ui.NewTester(app.View, 1180, 780)
	for _, preset := range []theme.Preset{theme.Paper, theme.Newsprint, theme.Minimal, theme.Night} {
		app.SetThemePreset(preset)
		tt.Frame()
		if !tt.HasText("Rust · Read-Only") || !tt.HasText("Search lines") {
			t.Fatalf("large file canvas missing: %v", tt.Texts())
		}
	}
	tt.Key(ui.Cmd, ui.KeyW)
	doc.Close()

	if err := os.Truncate(path, textdoc.LargeFileThreshold-1); err != nil {
		t.Fatal(err)
	}
	small, err := shell.OpenDocument(2, path, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer small.Close()
	if small.Editor == nil || small.LargeText != nil || !small.CodeReadOnly {
		t.Fatal("expected native editor immediately below the threshold")
	}
}

func TestCodeSaveSourceEncoding(t *testing.T) {
	// Keep the mixed line endings and leading signature while changing a single identifier.
	for _, encoding := range []string{"UTF-8", "UTF-8 BOM", "UTF-16 LE", "UTF-16 BE", "GB18030"} {
		t.Run(encoding, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "source.py")
			source := "# 测试\r\ndef foo():\n  pass\r\n"
			raw, err := textdoc.Encode([]byte(source), encoding)
			if err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(path, raw, 0o644); err != nil {
				t.Fatal(err)
			}
			doc, err := shell.OpenDocument(1, path, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer doc.Close()
			if doc.Encoding != encoding {
				t.Fatalf("detected %q", doc.Encoding)
			}
			doc.CodeReadOnly, doc.Editor.ReadOnly = false, false
			start := doc.Editor.Buffer.Offset(editor.Pos{Line: 1, Col: 4})
			doc.Editor.Select(start, start+3)
			doc.Editor.Insert("bar")
			out := filepath.Join(dir, "copy.py")
			if err = doc.Save(out); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(out)
			if err != nil {
				t.Fatal(err)
			}
			want := strings.Replace(source, "foo", "bar", 1)
			if decoded, enc := textdoc.DetectAndDecode(got); decoded != want || enc != encoding {
				t.Fatalf("saved %q in %s, want %q in %s", decoded, enc, want, encoding)
			}
			if doc.Dirty || doc.Editor.Buffer.Modified() || doc.Path != out {
				t.Fatal("Save As did not mark the edited copy saved")
			}
		})
	}
}

// The presenter and the editable document share the same DrawingML painter.
// Saving an edit to slide one must leave the actual pixels of slide two intact.
func TestUneditedPowerPointSlidePixels(t *testing.T) {
	file := filepath.Join("..", "..", "engine", "ppt", "testdata", "quarterly.pptx")
	app := shell.NewApp()
	app.OpenPath(file)
	app.SetActiveSlide(1, true)
	stage := ui.NewTester(app.SlideStageView, 1000, 625)
	before := append([]byte(nil), stage.Image().Pix...)
	app.SetActiveSlide(0, false)
	tt := ui.NewTester(app.View, 1180, 780)
	clickCodeControl(t, tt, "+ Shape ▾")
	clickCodeControl(t, tt, "Triangle")
	edited := filepath.Join(t.TempDir(), "edited.pptx")
	if err := app.SaveActiveTo(edited); err != nil {
		t.Fatal(err)
	}
	out := shell.NewApp()
	out.OpenPath(edited)
	out.SetActiveSlide(1, true)
	after := ui.NewTester(out.SlideStageView, 1000, 625).Image()
	if !bytes.Equal(before, after.Pix) {
		t.Fatal("editing slide one changed the rendered pixels of slide two")
	}
}

func TestWordEditingAcrossThemes(t *testing.T) {
	for _, preset := range []theme.Preset{theme.Paper, theme.Newsprint, theme.Minimal, theme.Night} {
		t.Run(theme.Get(preset).Name, func(t *testing.T) {
			dir := t.TempDir()
			src := filepath.Join(dir, "source.docx")
			out := filepath.Join(dir, "edited.docx")
			d := word.FromMarkdown("Selected text")
			if err := d.SaveDOCX(src); err != nil {
				t.Fatal(err)
			}
			a := shell.NewApp()
			a.SetThemePreset(preset)
			a.OpenPath(src)
			tt := ui.NewTester(a.View, 1960, 820)
			click := func(label string) { t.Helper(); clickCodeControl(t, tt, label) }
			snapshot := func() []richtext.Paragraph {
				t.Helper()
				if err := a.SaveActiveTo(out); err != nil {
					t.Fatal(err)
				}
				d, err := word.OpenDOCX(out)
				if err != nil {
					t.Fatal(err)
				}
				var ps []richtext.Paragraph
				for _, p := range d.Text.Paragraphs() {
					ps = append(ps, p)
				}
				return ps
			}
			click("Word Document")
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Frame()
			for _, h := range []int{1, 2, 3, 0} {
				label := "Body"
				if h > 0 {
					label = fmt.Sprintf("H%d", h)
				}
				click(label)
				if got := snapshot()[0].Style.Heading; got != h {
					t.Fatalf("heading %d want %d", got, h)
				}
			}
			click("B")
			click("↶")
			if snapshot()[0].Runs[0].Attributes.Bold() {
				t.Fatal("undo bold")
			}
			click("↷")
			for _, s := range []string{"I", "U", "S", "</>", "A+", "A+", "A−", "Color ▾", "Blue", "Highlight ▾", "Mint", "C", "⇥", "☑"} {
				click(s)
			}
			p := snapshot()[0]
			at := p.Runs[0].Attributes
			if !at.Bold() || !at.Italic || !at.Underline || !at.Strikethrough || !at.Code || at.Size != 18 || at.Color != ui.RGB(44, 91, 161) || at.Background != ui.RGB(207, 239, 218) || p.Style.Align != ui.Center || p.Style.Indent != 1 || p.Style.List != richtext.Tasks {
				t.Fatalf("formatting: %+v %+v", at, p.Style)
			}
			for _, s := range []string{"R", "1."} {
				click(s)
			}
			p = snapshot()[0]
			if p.Style.Align != ui.End || p.Style.List != richtext.Numbers {
				t.Fatal(p.Style)
			}
			for _, s := range []string{"⇤", "L", "•", "Color ▾", "Default", "Highlight ▾", "None"} {
				click(s)
			}
			p = snapshot()[0]
			if p.Style.Align != ui.Start || p.Style.Indent != 0 || p.Style.List != richtext.Bullets || p.Runs[0].Attributes.Background.A != 0 || p.Runs[0].Attributes.Color.A != 0 {
				t.Fatal(p)
			}
			click("Body")
			click("❝")
			if !snapshot()[0].Style.Quote {
				t.Fatal("quote")
			}
			click("❝")
			click("{ }")
			if !snapshot()[0].Style.CodeBlock {
				t.Fatal("code block")
			}
			click("Body")
			link := func(url string) {
				click("+ Link")
				click("Link URL")
				tt.Key(ui.Cmd, ui.KeyA)
				tt.Type(url)
				tt.Frame()
				click("Apply")
			}
			link("https://example.org")
			if snapshot()[0].Runs[0].Attributes.Link != "https://example.org" {
				t.Fatal("link not applied to selection")
			}
			click("+ Link")
			click("Remove Link")
			if snapshot()[0].Runs[0].Attributes.Link != "" {
				t.Fatal("remove link")
			}
			link("https://example.org/final")
			click("H2")
			// Collapse the editor selection to the start before inserting the image.
			tt.Key(0, ui.KeyLeft)
			tt.Frame()
			var img bytes.Buffer
			pixels := image.NewRGBA(image.Rect(0, 0, 50, 30))
			for i := 0; i < len(pixels.Pix); i += 4 {
				copy(pixels.Pix[i:i+4], []byte{19, 212, 146, 255})
			}
			if err := png.Encode(&img, pixels); err != nil {
				t.Fatal(err)
			}
			if err := a.InsertWordImage("test.png", img.Bytes()); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			p = snapshot()[0]
			if p.Runs[0].Attributes.Attachment == nil || p.Runs[len(p.Runs)-1].Text != "Selected text" {
				t.Fatalf("image placement: %+v", p)
			}
			dims := func(rows, cols int) {
				t.Helper()
				n := 0
				for _, p := range snapshot() {
					if p.Style.Row == richtext.NoRow {
						continue
					}
					if (n == 0) != (p.Style.Row == richtext.HeaderRow) || len(word.SplitCells(p.Runs)) != cols {
						t.Fatalf("row %d: %+v", n, p)
					}
					n++
				}
				if n != rows {
					t.Fatalf("%d rows, want %d", n, rows)
				}
			}
			table := func(action string) { click("+ Table ▾"); click(action) }
			table("2×2")
			tt.Type("Column heading")
			tt.Frame()
			dims(2, 2)
			table("+ Row")
			dims(3, 2)
			table("+ Col")
			dims(3, 3)
			table("− Row")
			dims(2, 3)
			table("− Col")
			dims(2, 2)
			click("Copy MD")
			if !strings.Contains(tt.Clipboard(), "|") || !strings.Contains(tt.Clipboard(), "example.org/final") {
				t.Fatal(tt.Clipboard())
			}
			click("A4 Page")
			if _, ok := tt.Find("Column heading"); !ok {
				t.Fatalf("edited table heading missing from A4: %v", tt.Texts())
			}
			im := tt.Image()
			green := false
			for i := 0; i+3 < len(im.Pix); i += 4 {
				if bytes.Equal(im.Pix[i:i+4], []byte{19, 212, 146, 255}) {
					green = true
					break
				}
			}
			if !green {
				t.Fatal("image missing on A4 page")
			}
			click("Flow")
			if err := a.InsertWordImage("bad.png", nil); err == nil {
				t.Fatal("invalid image accepted")
			}
			dims(2, 2)
		})
	}
}

func TestWordCompactStripAndFiles(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "long.docx")
	doc := word.FromMarkdown("# First\n\n" + strings.Repeat("Body paragraph.\n\n", 75) + "#### Destination\n\n##### Outside outline")
	if err := doc.SaveDOCX(source); err != nil {
		t.Fatal(err)
	}
	a := shell.NewApp()
	a.OpenPath(source)
	tt := ui.NewTester(a.View, 790, 640)
	r, ok := tt.Find("H1")
	if !ok || r.H < 12 {
		t.Fatalf("clipped heading control: %v", r)
	}
	tt.Scroll(400, r.Y+r.H/2, 1800, 0)
	tt.Frame()
	end, ok := tt.Find("Copy MD")
	if !ok || end.X+end.W > 791 || end.Y != r.Y {
		t.Fatalf("strip did not scroll on one line: start %v, end %v", r, end)
	}
	clickCodeControl(t, tt, "Copy MD")
	if !strings.Contains(tt.Clipboard(), "#### Destination") {
		t.Fatal("trailing control not reachable")
	}
	tt.Scroll(400, end.Y+end.H/2, -1800, 0)
	tt.Frame()
	clickCodeControl(t, tt, "A4 Page")
	a.ToggleSidebar()
	tt.Frame()
	if _, ok := tt.Find("FILES"); !ok {
		t.Fatal("Files sidebar missing in A4 view")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Destination"); ok {
		t.Fatal("document headings appeared in the Files tree")
	}
}

func TestWordTablePresetsAndUndo(t *testing.T) {
	for _, preset := range []struct {
		label string
		cols  int
	}{{"3×3", 3}, {"4×3", 4}} {
		t.Run(preset.label, func(t *testing.T) {
			a := shell.NewApp()
			a.NewSample(shell.KindWord)
			tt := ui.NewTester(a.View, 1960, 720)
			clickCodeControl(t, tt, "+ Table ▾")
			clickCodeControl(t, tt, preset.label)
			file := filepath.Join(t.TempDir(), "preset.docx")
			verify := func(want int) {
				t.Helper()
				if err := a.SaveActiveTo(file); err != nil {
					t.Fatal(err)
				}
				d, err := word.OpenDOCX(file)
				if err != nil {
					t.Fatal(err)
				}
				rows := 0
				for _, p := range d.Text.Paragraphs() {
					if p.Style.Row != richtext.NoRow {
						rows++
						if len(word.SplitCells(p.Runs)) != preset.cols {
							t.Fatal(p)
						}
					}
				}
				if rows != want {
					t.Fatalf("rows = %d, want %d", rows, want)
				}
			}
			verify(3)
			clickCodeControl(t, tt, "↶")
			verify(0)
			clickCodeControl(t, tt, "↷")
			verify(3)
		})
	}
}

func TestExcelEditingAcrossThemes(t *testing.T) {
	for _, preset := range []theme.Preset{theme.Paper, theme.Newsprint, theme.Minimal, theme.Night} {
		t.Run(theme.Get(preset).Name, func(t *testing.T) {
			app := shell.NewApp()
			app.SetThemePreset(preset)
			path := filepath.Join(t.TempDir(), "table.xlsx")
			book := excel.NewWorkbook()
			if err := book.SaveXLSX(path); err != nil {
				t.Fatal(err)
			}
			app.OpenPath(path)
			tt := ui.NewTester(app.View, 1500, 780)
			click := func(label string) {
				t.Helper()
				if err := tt.Click(label); err != nil {
					t.Fatalf("%s: %v; %v", label, err, tt.Texts())
				}
				tt.Frame()
			}
			key := func(mod ui.Modifiers, k ui.Key) { tt.Key(mod, k); tt.Frame() }
			check := func() *excel.Workbook {
				t.Helper()
				if err := app.SaveActiveTo(path); err != nil {
					t.Fatal(err)
				}
				w, err := excel.OpenXLSX(path)
				if err != nil {
					t.Fatal(err)
				}
				return w
			}
			bounds, ok := tt.Find("Spreadsheet grid")
			if !ok {
				t.Fatal("grid missing")
			}
			x, y := bounds.X+52, bounds.Y+28
			cell := func(r, c int, shift bool) {
				tt.Advance(time.Second)
				mod := ui.Modifiers(0)
				if shift {
					mod = ui.Shift
				}
				tt.ClickAtWith(mod, x+float32(c)*108+45, y+float32(r)*28+12)
				tt.Frame()
			}
			// Native clipboard and both inputs go through the normal application entry points.
			cell(0, 0, false)
			tt.SetClipboard("2\t20\r\n1\t10")
			key(ui.Cmd, ui.KeyV)
			if !tt.HasText("SUM 33 · AVG 8.25 · COUNT 4") {
				t.Fatalf("paste selection: %v", tt.Texts())
			}
			key(ui.Cmd, ui.KeyC)
			if tt.Clipboard() != "2\t20\n1\t10" {
				t.Fatal(tt.Clipboard())
			}
			cell(0, 0, false)
			key(0, ui.KeyEnter)
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("3")
			key(0, ui.KeyEnter)
			if w := check(); w.GetValue(0, 0, 0).Num != 3 {
				t.Fatalf("inline edit %v", w.GetValue(0, 0, 0))
			}
			cell(0, 1, false)
			click("Formula bar")
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("=A1*10")
			key(0, ui.KeyEnter)
			if w := check(); w.GetFormula(0, 0, 1) != "=A1*10" {
				t.Fatal("formula bar", w.GetFormula(0, 0, 1))
			}
			cell(0, 0, false)
			cell(1, 1, true)
			click("B")
			click("I")
			click("C")
			click("Text ▾")
			click("Blue")
			click("Fill ▾")
			click("Sage")
			click("Fmt ▾")
			click("1,234.00")
			w := check()
			for r := range 2 {
				for c := range 2 {
					st := w.GetCellStyle(0, r, c)
					if !st.Bold || !st.Italic || st.Align != excel.AlignCenter || st.TextRGB != [3]byte{59, 106, 204} || st.FillRGB != [3]byte{107, 153, 130} || st.NumFmt != excel.FmtDecimal {
						t.Fatalf("%d,%d: %+v", r, c, st)
					}
				}
			}
			click("Merge")
			if _, ok := check().FindMerge(0, 1, 1); !ok {
				t.Fatal("merge")
			}
			img := tt.Image()
			for _, point := range [][2]int{{int(x + 108), int(y + 4)}, {int(x + 5), int(y + 28)}} {
				pixel := img.RGBAAt(point[0], point[1])
				if pixel.R != 107 || pixel.G != 153 || pixel.B != 130 {
					t.Fatalf("interior merge gridline or lost fill at %v: %v", point, pixel)
				}
			}
			click("Merge")
			click("A→Z")
			if check().GetValue(0, 0, 0).Num != 1 {
				t.Fatal("ascending sort")
			}
			click("Z→A")
			if check().GetValue(0, 0, 0).Num != 3 {
				t.Fatal("descending sort")
			}
			cell(0, 0, false)
			click("+Row")
			if check().GetFormula(0, 1, 1) != "=A2*10" {
				t.Fatal("insert row")
			}
			click("−Row")
			click("+Col")
			if check().GetFormula(0, 0, 2) != "=B1*10" {
				t.Fatal("insert column")
			}
			click("−Col")
			cell(0, 0, false)
			key(ui.Shift, ui.KeyDown)
			click("∑ Sum")
			if check().GetValue(0, 2, 0).Num != 4 {
				t.Fatal("AutoSum")
			}
			cell(0, 0, false)
			key(ui.Shift, ui.KeyDown)
			key(ui.Cmd, ui.KeyX)
			if check().GetValue(0, 0, 0).Kind != excel.KindEmpty || tt.Clipboard() != "3\n1" {
				t.Fatal("cut")
			}
			key(ui.Cmd, ui.KeyZ)
			if check().GetValue(0, 0, 0).Num != 3 {
				t.Fatal("undo cut")
			}
			key(ui.Cmd|ui.Shift, ui.KeyZ)
			if check().GetValue(0, 0, 0).Kind != excel.KindEmpty {
				t.Fatal("redo cut")
			}
			click("↶")
			key(ui.Cmd, ui.KeyB)
			key(ui.Cmd, ui.KeyI)
			if st := check().GetCellStyle(0, 0, 0); st.Bold || st.Italic {
				t.Fatal("style shortcuts", st)
			}
			key(0, ui.KeyDelete)
			click("↶")
			click("↷")
			if check().GetValue(0, 1, 0).Kind != excel.KindEmpty {
				t.Fatal("toolbar history")
			}
			click("↶")
			cell(1, 1, false)
			click("Freeze")
			s := check().Sheets[0]
			if s.FreezeCol != 1 || s.FreezeRow != 1 {
				t.Fatal("freeze")
			}
			tt.Scroll(x+250, y+180, 230, 170)
			tt.Frame()
			tt.ClickAt(x+150, y+40)
			tt.Frame()
			if !tt.HasText("D8") {
				t.Fatalf("scrolled body should hit D8: %v", tt.Texts())
			}
			tt.ClickAt(x+45, y+12)
			key(ui.Cmd, ui.KeyC)
			if tt.Clipboard() != "3" {
				t.Fatalf("frozen A1 hit: %q", tt.Clipboard())
			}
			key(ui.Cmd, ui.KeyF)
			tt.Type("30")
			tt.Frame()
			if !tt.HasText("1 matches") {
				t.Fatal("find", tt.Texts())
			}
			click("Next")
			click("Close find")
			key(ui.Cmd, ui.KeyC)
			if tt.Clipboard() != "30" {
				t.Fatal("find jump", tt.Clipboard())
			}
			click("+")
			click("Rename")
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("Notes")
			key(0, ui.KeyEnter)
			if !tt.HasText("Notes") {
				t.Fatal("rename", tt.Texts())
			}
			click("Sheet1")
			click("Notes")
			click("Delete sheet")
			if w := check(); len(w.Sheets) != 1 || w.Sheets[0].Name != "Sheet1" {
				t.Fatal("sheet delete")
			}
			key(ui.Cmd, ui.KeyZ)
			if w := check(); len(w.Sheets) != 2 || w.Sheets[1].Name != "Notes" {
				t.Fatal("undo sheet delete")
			}
			click("Copy MD")
			if !strings.Contains(tt.Clipboard(), "| 3 | 30 |") {
				t.Fatal("Markdown clipboard", tt.Clipboard())
			}
		})
	}
}

func TestExcelCanvasGestures(t *testing.T) {
	app := shell.NewApp()
	path := filepath.Join(t.TempDir(), "gestures.xlsx")
	wb := excel.NewWorkbook()
	wb.PasteRangeTSV(0, 0, 0, "1\n2")
	if err := wb.SaveXLSX(path); err != nil {
		t.Fatal(err)
	}
	app.OpenPath(path)
	tt := ui.NewTester(app.View, 950, 620)
	b, _ := tt.Find("Spreadsheet grid")
	x, y := b.X+52, b.Y+28
	drag := func(x1, y1, x2, y2 float32) {
		tt.Move(x1, y1)
		tt.Press(x1, y1)
		tt.Move(x2, y2)
		tt.Release(x2, y2)
		tt.Frame()
	}
	drag(x+50, y+14, x+50, y+42)
	if !tt.HasText("SUM 3 · AVG 1.5 · COUNT 2") {
		t.Fatal("drag selection", tt.Texts())
	}
	drag(x+107, y+55, x+50, y+98)
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != "1\n2\n3\n4" {
		t.Fatal("fill handle", tt.Clipboard())
	}
	tt.Move(x+108, y-12)
	if tt.Cursor() != ui.CursorResizeEW {
		t.Fatal("resize cursor", tt.Cursor())
	}
	drag(x+108, y-12, x+148, y-12)
	if err := app.SaveActiveTo(path); err != nil {
		t.Fatal(err)
	}
	re, err := excel.OpenXLSX(path)
	if err != nil || re.Sheets[0].ColWidth(0) != 148 {
		t.Fatal("resize", err, re.Sheets[0].ColWidth(0))
	}
	tt.ClickAt(x+60, y+14)
	tt.ClickAt(x+60, y+14)
	tt.Frame()
	if _, ok := tt.Find("Edit cell"); !ok {
		t.Fatal("double-click edit")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("cancelled")
	tt.Key(0, ui.KeyEscape)
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != "1" {
		t.Fatal("cancel edit")
	}
}

func TestDocumentChromeByFormat(t *testing.T) {
	for _, kind := range []shell.DocKind{shell.KindMarkdown, shell.KindWord, shell.KindExcel, shell.KindPPT, shell.KindCode, shell.KindPDF, shell.KindJSON, shell.KindHTML, shell.KindTXT} {
		t.Run(kind.Badge(), func(t *testing.T) {
			app := shell.NewApp()
			app.NewSample(kind)
			app.ToggleSidebar()
			tt := ui.NewTester(app.View, 1000, 640)
			tt.Move(750, 350)
			calm := kind == shell.KindMarkdown
			if tt.HasText("Commands  ⌘K") {
				t.Fatal("title bar contains Commands")
			}
			if _, ok := tt.Find("Document tabs"); ok {
				t.Fatal("tab bar for single document")
			}
			for _, name := range []string{"Document status bar", "Switch to Outline", "Workspace actions"} {
				if _, ok := tt.Find(name); ok == calm {
					t.Fatalf("%s visible=%v", name, ok)
				}
			}
			if calm {
				body, _ := tt.Find("Document area")
				if body.Y+body.H != 640 {
					t.Fatalf("document stops above bottom edge: %+v", body)
				}
			}
			tt.Move(860, 13)
			wantCount := kind != shell.KindExcel && kind != shell.KindPPT && kind != shell.KindPDF
			if _, ok := tt.Find("Word Count"); ok != wantCount {
				t.Fatalf("Word Count visible=%v for %s", ok, kind.Badge())
			}
			if _, ok := tt.Find("Show Outline Popover"); ok != calm {
				t.Fatalf("outline button visible=%v for %s", ok, kind.Badge())
			}
			if tt.HasText("Commands") {
				t.Fatal("Commands appeared on titlebar hover")
			}
			clickCodeControl(t, tt, "Document actions")
			items := tt.Menu()
			if slices.Contains(items, "Source Code Mode") != calm {
				t.Fatalf("unexpected document menu for %s: %v", kind.Badge(), items)
			}
			tt.Key(0, ui.KeyEscape)
			app.NewSample(shell.KindCode)
			tt.Frame()
			if tabs := chromeBounds(t, tt, "Document tabs"); tabs.Y != 26 || tabs.H != 26 {
				t.Fatalf("unexpected multi-file tab row: %+v", tabs)
			}
			if tt.HasText("Commands  ⌘K") {
				t.Fatal("Commands on multi-file titlebar")
			}
			tt.Key(ui.Cmd, ui.KeyK)
			if !tt.HasText("Command Palette") {
				t.Fatal("shortcut did not open palette")
			}
		})
	}
}

func chromeBounds(t *testing.T, tt *ui.Tester, label string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("missing %q", label)
	}
	return r
}

func TestExplicitMultiFileOpens(t *testing.T) {
	dir := t.TempDir()
	names := []string{"one.md", "two.md", "three.md", "four.md"}
	var paths []string
	for _, name := range names {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(name), 0644); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, path)
	}
	app := shell.NewApp()
	// CLI arguments and the multi-file picker both call OpenPath for each file.
	for _, path := range paths[:2] {
		app.OpenPath(path)
	}
	tt := ui.NewTester(app.View, 900, 600)
	if !tt.DropFiles(500, 400, paths[2], paths[3], paths[0]) {
		t.Fatal("multi-file drop rejected")
	}
	var tabs []string
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleTab {
			tabs = append(tabs, node.Name)
			if node.Selected != (node.Name == names[0]) {
				t.Fatalf("tab %q selected=%t after dropping one.md last", node.Name, node.Selected)
			}
		}
	}
	if !slices.Equal(tabs, names) {
		t.Fatalf("open tabs %v, want %v", tabs, names)
	}
}

func TestFlatTabChrome(t *testing.T) {
	for _, preset := range []theme.Preset{theme.Paper, theme.Newsprint, theme.Minimal, theme.Night} {
		pal := theme.Get(preset)
		t.Run(pal.Name, func(t *testing.T) {
			app := shell.NewApp()
			app.SetThemePreset(preset)
			app.NewSample(shell.KindTXT)
			app.ToggleSidebar()
			tt := ui.NewTester(app.View, 1000, 640)
			tt.Key(ui.Cmd, ui.KeyT)
			if tt.HasText("— Edited") {
				t.Fatal("unmodified blank tab marked edited")
			}
			tt.Type("draft")
			tt.Frame()
			if !tt.HasText("— Edited") {
				t.Fatal("title did not track the editor dirty state")
			}
			app.NewSample(shell.KindCode)
			tt.Frame()
			tt.Move(800, 450)
			tabs := chromeBounds(t, tt, "Document tabs")
			if tabs != (ui.Rect{X: 270, Y: 26, W: 730, H: 26}) {
				t.Fatalf("tab bar %+v", tabs)
			}
			plus, ok := tt.AccessByRole(ui.RoleButton, "New Tab")
			if !ok || plus.Bounds != (ui.Rect{X: 972, Y: 26, W: 28, H: 26}) || plus.Description != "New Tab (⌘T)" {
				t.Fatalf("new tab %+v", plus)
			}
			img := tt.Image()
			pixel := func(x, y int, want ui.Color) {
				t.Helper()
				if got := img.RGBAAt(x, y); got != (color.RGBA{want.R, want.G, want.B, 255}) {
					t.Fatalf("pixel (%d,%d) %v, want %v", x, y, got, want)
				}
			}
			line, inactive := pal.Border, pal.Surface
			if preset == theme.Paper {
				line, inactive = ui.RGB(226, 226, 226), ui.RGB(240, 240, 240)
			}
			var dirty ui.Rect
			for i, name := range []string{"Notes.txt", "Untitled.md", "hello.go"} {
				n, ok := tt.AccessByRole(ui.RoleTab, name)
				if !ok || n.Selected != (i == 2) {
					t.Fatalf("tab %q %+v", name, n)
				}
				r := n.Bounds
				if r != (ui.Rect{X: 270 + 234*float32(i), Y: 26, W: 234, H: 26}) {
					t.Fatalf("unequal tab %s: %+v", name, r)
				}
				x, y := int(r.X), int(r.Y)
				if i > 0 {
					pixel(x, y+2, line)
				}
				fill, bottom := inactive, line
				if i == 2 {
					fill, bottom = pal.PaperBg, pal.PaperBg
				}
				pixel(x+25, y+1, fill)
				pixel(x+25, y+25, bottom)
				weight, ink := 400, pal.TextMuted
				if n.Selected {
					weight, ink = 500, pal.Text
				}
				ref := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(pal.ToUITheme())
					ui.Row(c).Fill().Center().Background(fill).Children(func() {
						ui.Text(c, name).SingleLine().FontSize(12).FontWeight(weight).TextColor(ink)
					})
				}, int(r.W), int(r.H)).Image()
				for dy := 2; dy < 24; dy++ {
					for dx := 24; dx < int(r.W)-24; dx++ {
						if img.RGBAAt(x+dx, y+dy) != ref.RGBAAt(dx, dy) {
							t.Fatalf("%s caption differs from centered 12 DIP weight %d at %d,%d", name, weight, dx, dy)
						}
					}
				}
				if i == 1 {
					dirty = r
					pixel(x+12, y+13, pal.TextMuted)
				} else {
					pixel(x+12, y+13, fill)
				}
				if _, ok := tt.Find("Close " + name); ok {
					t.Fatalf("visible close on resting %s", name)
				}
			}
			pixel(972, 28, line)
			tt.Move(dirty.X+60, dirty.Y+13)
			close := chromeBounds(t, tt, "Close Untitled.md")
			if close.W != 18 || close.H != 18 || close.X+close.W > dirty.X+25 || close.Y+9 != dirty.Y+13 {
				t.Fatalf("close slot %+v", close)
			}
			if _, ok := tt.Find("Close hello.go"); ok {
				t.Fatal("hover revealed a neighbor's close button")
			}
			tt.ClickAt(dirty.X+100, dirty.Y+12)
			if n, _ := tt.AccessByRole(ui.RoleTab, "Untitled.md"); !n.Selected || !tt.HasText("— Edited") {
				t.Fatal("tab selection failed")
			}
			path := filepath.Join(t.TempDir(), "draft.md")
			if err := app.SaveActiveTo(path); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(path)
			if err != nil || string(data) != "draft" {
				t.Fatalf("blank tab contained %q, err %v", data, err)
			}
			tt.Move(300, 39)
			clickCodeControl(t, tt, "Close Notes.txt")
			if n, _ := tt.AccessByRole(ui.RoleTab, "draft.md"); !n.Selected {
				t.Fatal("closing a tab to the left changed the active document")
			}
			clickCodeControl(t, tt, "New Tab")
			if n, _ := tt.AccessByRole(ui.RoleTab, "Untitled.md"); !n.Selected || tt.HasText("— Edited") {
				t.Fatal("plus did not create a clean blank tab")
			}
			tt.Key(ui.Cmd, ui.KeyW)
			tt.Key(ui.Cmd, ui.KeyW)
			if _, ok := tt.Find("Document tabs"); ok {
				t.Fatal("tab row remained for one document")
			}
		})
	}
}

func TestDocumentTitleProxyAndMenu(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Plan.md")
	if err := os.WriteFile(path, []byte("# Plan"), 0644); err != nil {
		t.Fatal(err)
	}
	app := shell.NewApp()
	app.OpenPath(path)
	tt := ui.NewTester(app.View, 900, 520)
	tt.Move(600, 160)
	title := chromeBounds(t, tt, "Document actions")
	name := chromeBounds(t, tt, "Plan.md")
	if title.X+title.W/2 != 450 || name.X-title.X != 17 {
		t.Fatalf("title geometry %+v filename %+v", title, name)
	}
	white := color.RGBA{255, 255, 255, 255}
	inkCount := func(r ui.Rect, img *image.RGBA) int {
		n := 0
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				if img.RGBAAt(x, y) != white {
					n++
				}
			}
		}
		return n
	}
	proxy := ui.Rect{X: title.X, Y: title.Y + 6, W: 12, H: 14}
	chevron := ui.Rect{X: title.X + title.W - 8, Y: title.Y + 8, W: 8, H: 10}
	rest := tt.Image()
	if inkCount(proxy, rest) == 0 || inkCount(chevron, rest) != 0 {
		t.Fatal("expected proxy alone on resting title")
	}
	titleInk := false
	for y := int(name.Y); y < int(name.Y+name.H); y++ {
		for x := int(name.X); x < int(name.X+name.W); x++ {
			if rest.RGBAAt(x, y) == (color.RGBA{51, 51, 51, 255}) {
				titleInk = true
			}
		}
	}
	if !titleInk {
		t.Fatal("Paper filename missing its #333 ink")
	}
	tt.Move(title.X+10, 13)
	if inkCount(chevron, tt.Image()) == 0 || chromeBounds(t, tt, "Document actions") != title {
		t.Fatal("title hover failed to reveal chevron in place")
	}
	clickCodeControl(t, tt, "Document actions")
	tt.Move(880, 480)
	if inkCount(chevron, tt.Image()) == 0 {
		t.Fatal("chevron disappeared from open menu")
	}
	want := []string{"Reveal in Finder", "-", "Save", "Save As…", "Export PDF…", "-", "Source Code Mode"}
	if got := tt.Menu(); !slices.Equal(got, want) {
		t.Fatalf("title menu %v", got)
	}
	if n, ok := tt.Access("Reveal in Finder"); !ok || n.Disabled {
		t.Fatal("saved document cannot be revealed")
	}
	if err := tt.ChooseMenuItem("Source Code Mode"); err != nil {
		t.Fatal(err)
	}
	clickCodeControl(t, tt, "Document actions")
	if err := tt.ChooseMenuItem("Exit Source Code Mode"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeySlash)
	clickCodeControl(t, tt, "Document actions")
	if err := tt.ChooseMenuItem("Exit Source Code Mode"); err != nil {
		t.Fatal(err)
	}
	tt.ClickAt(450, 95)
	tt.Type("edited")
	tt.Frame()
	if !tt.HasText("— Edited") || tt.HasText("Plan.md •") {
		t.Fatal("dirty status not displayed next to filename")
	}
	clickCodeControl(t, tt, "Document actions")
	if err := tt.ChooseMenuItem("Save"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || !bytes.Contains(data, []byte("edited")) || tt.HasText("— Edited") {
		t.Fatalf("title menu Save: %q, %v", data, err)
	}
	app.NewSample(shell.KindCode)
	tt.Frame()
	clickCodeControl(t, tt, "Document actions")
	if n, ok := tt.Access("Reveal in Finder"); !ok || !n.Disabled || tt.HasText("Source Code Mode") {
		t.Fatal("incorrect untitled code menu")
	}
}

func TestBlankMarkdownBottomHover(t *testing.T) {
	app := shell.NewApp()
	tt := ui.NewTester(app.View, 800, 480)
	tt.Key(ui.Cmd, ui.KeyT)
	if !tt.HasText("Untitled.md") {
		t.Fatal("Cmd+T did not open a blank document from Welcome")
	}
	for _, x := range []float32{8, 400, 792} {
		tt.Move(x, 472)
		img := tt.Image()
		for y := 448; y < 480; y++ {
			for x := 0; x < 800; x++ {
				if img.RGBAAt(x, y) != (color.RGBA{255, 255, 255, 255}) {
					t.Fatalf("bottom hover painted at %d,%d", x, y)
				}
			}
		}
	}
}
