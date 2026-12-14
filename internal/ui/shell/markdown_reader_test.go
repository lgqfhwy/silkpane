package shell

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestMarkdownOpensForReading(t *testing.T) {
	const text = "# Notes\n\nFirst **paragraph**.\n\n- [ ] Milk\n\n[Reference](https://example.com)"
	a := NewApp()
	path := workspaceFixture(t, t.TempDir(), "Notes.md", text)
	a.OpenPath(path)
	d := a.activeDoc()
	tt := ui.NewTester(a.View, 900, 560)
	tt.Move(420, 260)
	if tt.HasText("Edit Markdown") || !tt.HasText("Markdown reader") || tt.HasText("Code editor") || tt.HasText("# Notes") || !d.Editor.ReadOnly {
		t.Fatal("expected a formatted document with the pencil hidden", tt.Texts())
	}
	r, ok := tt.Find("First paragraph.")
	if !ok {
		t.Fatal("unrendered Markdown", tt.Texts())
	}
	tt.ClickAt(r.X+4, r.Y+r.H/2)
	tt.Command("selectAll")
	tt.Command("copy")
	if !strings.Contains(tt.Clipboard(), "First paragraph.") || strings.Contains(tt.Clipboard(), "**") {
		t.Fatalf("reader copied %q", tt.Clipboard())
	}
	tt.SetClipboard("wrong")
	tt.Command("paste")
	tt.Command("cut")
	tt.Type("wrong")
	tt.Key(0, ui.KeyBackspace)
	tt.ClickAt(300, 390)
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleCheckBox {
			tt.ClickAt(n.Bounds.X+5, n.Bounds.Y+5)
		}
	}
	link, ok := tt.AccessByRole(ui.RoleLink, "Reference")
	if !ok {
		t.Fatal("missing reader link")
	}
	tt.ClickAt(link.Bounds.X+link.Bounds.W/2, link.Bounds.Y+link.Bounds.H/2)
	if !slices.Equal(tt.OpenedURLs(), []string{"https://example.com"}) {
		t.Fatal("reader link did not open", tt.OpenedURLs())
	}
	tt.Key(ui.Cmd, ui.KeySlash)
	a.runCommand(nil, "view.mdmode")
	tt.Frame()
	if d.MDMode != mdReading || dirty(d) || d.Editor.Buffer.String() != text {
		t.Fatal("reading input edited the document or switched views")
	}
	tt.Move(450, 16)
	pencil, ok := tt.Find("Edit Markdown")
	if !ok || !tt.HasText("Outline") || !tt.HasText("Toggle sidebar") {
		t.Fatal("title hover did not reveal the pencil with its neighboring controls")
	}
	sidebarClick(t, tt, "Document actions")
	if slices.Contains(tt.Menu(), "Source Code Mode") {
		t.Fatal("reading menu exposed a way to bypass the pencil")
	}
	tt.Key(0, ui.KeyEscape)
	sidebarClick(t, tt, "Edit Markdown")
	if d.MDMode != mdLive || d.Editor.ReadOnly || !d.Editor.Focused() || dirty(d) {
		t.Fatal("pencil did not enter Live editing with a clean buffer")
	}
	if book, ok := tt.Find("Reading view"); !ok || book != pencil {
		t.Fatal("the book should replace the pencil in place")
	}
	tt.Move(420, 260)
	if tt.HasText("Reading view") {
		t.Fatal("book stayed visible after leaving the title bar")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("# 修改后的标题")
	clickTitleButton(t, tt, "Reading view")
	tt.Move(420, 260)
	if tt.HasText("Edit Markdown") {
		t.Fatal("pencil stayed visible after leaving the title bar")
	}
	if !tt.HasText("修改后的标题") || tt.HasText("# 修改后的标题") || !dirty(d) {
		t.Fatal("book did not render unsaved changes", tt.Texts())
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != text {
		t.Fatal("switching views wrote to disk", err)
	}
	tt.Command("undo")
	tt.Type("wrong")
	if d.Editor.Buffer.String() != "# 修改后的标题" {
		t.Fatal("read-only view accepted edits")
	}
	clickTitleButton(t, tt, "Edit Markdown")
	tt.Key(ui.Cmd, ui.KeyZ)
	if d.Editor.Buffer.String() != text {
		t.Fatal("switching views lost undo history", d.Editor.Buffer.String())
	}
}

func TestMarkdownViewBelongsToTab(t *testing.T) {
	a := NewApp()
	dir := t.TempDir()
	tt := ui.NewTester(a.View, 840, 540)
	for _, name := range []string{"a.md", "b.MARKDOWN", "c.mdown"} {
		path := workspaceFixture(t, dir, name, "")
		a.OpenPath(path)
		tt.Frame()
		d := a.activeDoc()
		if d.MDMode != mdReading || !d.Editor.ReadOnly {
			t.Fatal("existing empty file must start in reading view", name)
		}
		clickTitleButton(t, tt, "Edit Markdown")
		a.NewBlank(KindMarkdown)
		tt.Frame()
		if a.activeDoc().MDMode != mdLive || a.activeDoc().Editor.ReadOnly {
			t.Fatal("blank tab not editable")
		}
		a.OpenPath(path)
		tt.Frame()
		if a.activeDoc() != d || d.MDMode != mdLive {
			t.Fatal("existing tab lost its mode")
		}
		tt.Key(ui.Cmd, ui.KeyW)
		a.OpenPath(path)
		tt.Frame()
		if a.activeDoc() == d || a.activeDoc().MDMode != mdReading {
			t.Fatal("reopening file did not reset reading view")
		}
	}
}

func TestMarkdownReadingPosition(t *testing.T) {
	var text strings.Builder
	for i := range 55 {
		fmt.Fprintf(&text, "## Section %d\n\nOne **short** paragraph.\n\n", i)
	}
	a := NewApp()
	a.OpenPath(workspaceFixture(t, t.TempDir(), "notes.md", text.String()))
	tt := ui.NewTester(a.View, 910, 540)
	d := a.activeDoc()
	tt.Scroll(450, 320, 0, 1300)
	tt.Frame()
	start := d.pageScroll.Y
	if start <= 0 {
		t.Fatal("expected scrollable reading view")
	}
	clickTitleButton(t, tt, "Edit Markdown")
	checkHeadingInViewport(t, tt, d)
	clickTitleButton(t, tt, "Reading view")
	if math.Abs(float64(d.pageScroll.Y-start)) > 3 {
		t.Errorf("lost reading position: %g -> %g", start, d.pageScroll.Y)
	}
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("Section 43")
	tt.Frame()
	if d.matchCount != 1 || d.MDMode != mdReading || d.Editor.CursorPos().Line != 172 || d.pageScroll.Y <= start {
		t.Fatalf("reader find lost target: matches=%d, scroll=%g, line=%d", d.matchCount, d.pageScroll.Y, d.Editor.CursorPos().Line)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	a.navigate(d, 40)
	tt.Frame()
	heading, ok := tt.Find("Section 10")
	if !ok || heading.Y < 32 || heading.Y > 100 {
		t.Fatalf("wrong section after outline jump: %+v at %g", heading, d.pageScroll.Y)
	}
	clickTitleButton(t, tt, "Edit Markdown")
	if d.Editor.CursorPos().Line != 40 {
		t.Fatal("outline jump lost while entering editor")
	}
	d.Editor.GoTo(editor.Pos{Line: 180})
	tt.Frame()
	clickTitleButton(t, tt, "Reading view")
	heading, ok = tt.Find("Section 45")
	if !ok || heading.Y < 32 || heading.Y > 540 {
		t.Fatalf("lost edited section: %+v at %g", heading, d.pageScroll.Y)
	}
	tt.Scroll(450, 320, 0, -10000)
	tt.Frame()
	clickTitleButton(t, tt, "Edit Markdown")
	if d.pageScroll.Y != 0 || d.Editor.CursorPos().Line != 0 {
		t.Fatal("returning to the top left the caret off screen")
	}
}
