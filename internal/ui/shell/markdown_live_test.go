package shell

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// Inspect the ranges actually accepted by the editor after sorting and
// overlap resolution. The buffer itself always contains the original syntax.
func liveText(st *editor.State) string {
	src := st.Buffer.String()
	var out strings.Builder
	at := 0
	for _, r := range st.Replacements() {
		out.WriteString(src[at:r.Start])
		out.WriteString(r.Text)
		at = r.End
	}
	out.WriteString(src[at:])
	return out.String()
}

func checkLiveMarkdown(t *testing.T, d *TabDoc) {
	t.Helper()
	a := NewApp()
	a.OpenPath(d.Path)
	defer a.CloseActiveTab()
	tt := ui.NewTester(a.View, 870, 680)
	clickTitleButton(t, tt, "Edit Markdown")
	doc := a.activeDoc()
	st := doc.Editor
	if doc.MDMode != mdLive || st.Cursor() != 0 {
		t.Fatal("expected a live editor at the first line")
	}
	src := d.Editor.Buffer.String()
	check := func(want string) {
		t.Helper()
		if got := liveText(st); got != want {
			t.Errorf("line %d: got %q, want %q", st.CursorPos().Line+1, got, want)
		}
	}
	switch d.Title {
	case "fenced-shell.md":
		const shown = "Before.\n\n\necho \"Hello, world!\"\n\n\nAfter.\n"
		check(shown)
		for _, line := range []int{2, 3, 4, 6} {
			st.GoTo(editor.Pos{Line: line, Col: 1})
			tt.Frame()
			if line == 6 {
				check(shown)
			} else {
				check(src)
			}
		}
	case "code-containers.md":
		got := liveText(st)
		if strings.Contains(got, "~~~") || strings.Contains(got, "```md") || !strings.Contains(got, "**literal** [Doc](a.md)") || !strings.Contains(got, "\n```\n# example\n") {
			t.Errorf("bad code boundaries %q", got)
		}
		var headings []int
		for _, ls := range st.LineStyles() {
			if ls.Font.Weight == 700 {
				headings = append(headings, ls.Line)
			}
		}
		if len(headings) != 1 || headings[0] != 16 {
			t.Errorf("expected only the heading outside the fences, got %v", headings)
		}
	case "inline-preview.md":
		got := liveText(st)
		for _, want := range []string{"│ Indented", "│ │ Use a*b here", "[Doc](a.md) and Doc and Notes"} {
			if !strings.Contains(got, want) {
				t.Errorf("missing %q in %q", want, got)
			}
		}
	default:
		t.Fatal("unrecognized sample", d.Title)
	}
	if st.Buffer.String() != src || dirty(doc) {
		t.Fatal("preview changed Markdown source")
	}
}

func liveEditor(t *testing.T, src string) (*ui.Tester, *TabDoc) {
	t.Helper()
	a := NewApp()
	a.OpenPath(workspaceFixture(t, t.TempDir(), "preview.md", src))
	d := a.activeDoc()
	t.Cleanup(d.Close)
	tt := ui.NewTester(a.View, 620, 680)
	clickTitleButton(t, tt, "Edit Markdown")
	return tt, d
}

func TestMarkdownLiveCodeInteraction(t *testing.T) {
	const cmd = "echo '中文' && echo \"**literal**\""
	const src = "Before.\n\n```sh\n" + cmd + "\n```\n\nAfter."
	tt, d := liveEditor(t, src)
	st := d.Editor
	checkPreview := func() {
		t.Helper()
		if !tt.HasText("Code, sh") || !tt.HasText("Copy code") || strings.Contains(liveText(st), "```") || !strings.Contains(liveText(st), cmd) {
			t.Fatal("invalid inactive code preview", tt.Texts(), liveText(st))
		}
	}
	checkPreview()
	title, hasTitle := tt.Find("sh")
	button, hasButton := tt.Find("Copy code")
	if !hasTitle || !hasButton || button.X < title.X+title.W || button.Y >= title.Y+title.H || title.Y >= button.Y+button.H {
		t.Fatalf("language and copy button must share the header row: %v, %v", title, button)
	}
	sidebarClick(t, tt, "Copy code")
	if tt.Clipboard() != cmd+"\n" || st.Cursor() != 0 || dirty(d) || !st.Focused() {
		t.Fatal("copy changed focus, source or caret", tt.Clipboard(), st.CursorPos())
	}
	checkPreview()
	// A click in code must reach the corresponding source character in
	// one click, including after the header has changed back to a fence.
	box, ok := tt.Find("Code editor")
	off := strings.Index(src, "echo") + 2
	caret, visible := st.Rect(off)
	if !ok || !visible {
		t.Fatal("missing editor geometry")
	}
	tt.ClickAt(box.X+caret.X+1, box.Y+caret.Y+caret.H/2)
	tt.Frame()
	if st.Cursor() != off || liveText(st) != src || tt.HasText("Copy code") {
		t.Fatal(st.Cursor(), off, liveText(st))
	}
	tt.Type("X")
	if st.Buffer.String() != src[:off]+"X"+src[off:] {
		t.Fatal("typed at wrong location", st.Buffer.String())
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
	if st.Buffer.String() != src {
		t.Fatal("undo lost code")
	}
	for range 3 {
		tt.Key(0, ui.KeyDown)
	}
	tt.Frame()
	checkPreview()
	st.Select(0, strings.Index(src, "```"))
	tt.Frame()
	checkPreview()
	st.Select(len(src), off)
	tt.Frame()
	if liveText(st) != src {
		t.Fatal("selection crossing block did not reveal it")
	}
	st.SetSelections(editor.Selection{Anchor: off, Head: off}, editor.Selection{Anchor: len(src), Head: len(src)})
	tt.Frame()
	if liveText(st) != src {
		t.Fatal("secondary caret did not expose code")
	}
	st.Select(0, 0)
	tt.Frame()
	checkPreview()
	tt.Key(ui.Cmd, ui.KeySlash)
	tt.Frame()
	if d.MDMode != mdSource || liveText(st) != src || len(st.LineStyles())+len(st.LineBackgrounds)+len(st.TextBackgrounds) != 0 || tt.HasText("Copy code") {
		t.Fatal("source mode retained preview")
	}
	tt.Key(ui.Cmd, ui.KeySlash)
	tt.Frame()
	checkPreview()
	clickTitleButton(t, tt, "Reading view")
	if !tt.HasText(cmd) || !tt.HasText("Code, sh") || tt.HasText("```") || st.Buffer.String() != src {
		t.Fatal("reader lost code", tt.Texts())
	}
}

func TestMarkdownLiveCodeBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{"plain", "```\nfoo\n```", "\nfoo\n"},
		{"empty", "```go\n```", "\n"},
		{"wider", "~~~sh\n## comment\n~~~~", "\n## comment\n"},
		{"shorter", "````go\n```\n**raw**\n````", "\n```\n**raw**\n"},
		{"mismatch", "```\n~~~\n```", "\n~~~\n"},
		{"list", "- ```\n  **raw**\n  ```", "• \n  **raw**\n  "},
		{"quoted", "> ```md\n> > text\n> ```", "│ \n│ > text\n│ "},
		{"unclosed", "```md\n# test\n**literal**", "```md\n# test\n**literal**"},
		{"indented", "    ```\n    # test\n    **literal**", "    ```\n    # test\n    **literal**"},
		{"inline", "```a`b```", "a`b"},
		{"indented opener", "   ~~~md\n   *x*\n   ~~~", "   \n   *x*\n   "},
		{"different blocks", "```\n1\n```\n~~~\n2\n~~~", "\n1\n\n\n2\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const prefix = "Start\n\n"
			_, d := liveEditor(t, prefix+tc.body)
			if got := liveText(d.Editor); got != prefix+tc.want {
				t.Errorf("got %q want %q", got, prefix+tc.want)
			}
		})
	}
}

func TestMarkdownLiveInline(t *testing.T) {
	const src = "Text **bold** and `a*b` then [go](a(b).md)\n\n`` a`b `` **`code`** `![alt](x.png)`\n\n> > ## 引用\n\n| just prose\n| still prose"
	tt, d := liveEditor(t, src)
	st := d.Editor
	for _, tc := range []struct{ where, want string }{
		{"Text", "Text bold and a*b then go"},
		{"bold", "Text **bold** and a*b then go"},
		{"a*b", "Text bold and `a*b` then go"},
		{"go", "Text bold and a*b then [go](a(b).md)"},
	} {
		at := strings.Index(src, tc.where) + 1
		st.Select(at, at)
		tt.Frame()
		if got := liveText(st); got != tc.want+"\n\na`b code ![alt](x.png)\n\n│ │ 引用\n\n| just prose\n| still prose" {
			t.Errorf("%s: %q", tc.where, got)
		}
	}
	if len(st.Blocks()) != 0 || len(st.TextBackgrounds) != 4 {
		t.Fatal("false image/table or missing code highlight")
	}
}

func TestMarkdownLiveTableAndTask(t *testing.T) {
	const src = "Before\n\nName | Value\n--- | ---\n**item** | a\\|b\n\n- [ ] Buy milk\n\nAfter"
	tt, d := liveEditor(t, src)
	st := d.Editor
	if !tt.HasText("Markdown Table") || !tt.HasText("item") || !tt.HasText("a|b") || !tt.HasText("Task") {
		t.Fatal("bad table or task", tt.Texts())
	}
	r, _ := tt.Find("Task")
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	if !dirty(d) || st.Buffer.String() != strings.Replace(src, "[ ]", "[x]", 1) {
		t.Fatal("task changed unrelated source", st.Buffer.String())
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
	if st.Buffer.String() != src {
		t.Fatal("undo checkbox")
	}
	st.GoTo(editor.Pos{Line: 4, Col: 3})
	tt.Frame()
	if tt.HasText("Markdown Table") || !strings.Contains(liveText(st), "**item** | a\\|b") {
		t.Fatal("table did not expand", liveText(st))
	}
}

func TestMarkdownLiveReparse(t *testing.T) {
	const src = "Before\n\n```sh\necho hi\n```\n\n## After"
	tt, d := liveEditor(t, src)
	st := d.Editor
	end := strings.LastIndex(src, "```")
	st.Select(end, end+3)
	tt.Key(0, ui.KeyBackspace)
	st.Select(0, 0)
	tt.Frame()
	if tt.HasText("Copy code") || !strings.Contains(liveText(st), "## After") {
		t.Fatal("unclosed fence hid source", liveText(st))
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	st.Select(0, 0)
	tt.Frame()
	if st.Buffer.String() != src || !tt.HasText("Copy code") || strings.Contains(liveText(st), "## After") {
		t.Fatal("closing fence not restored", liveText(st))
	}
	tt.Type("新")
	tt.Frame()
	if !strings.HasPrefix(liveText(st), "新Before") || strings.Contains(liveText(st), "```") {
		t.Fatal("stale byte offsets after UTF-8 insert", liveText(st))
	}
}

func TestMarkdownLiveContainers(t *testing.T) {
	const src = "Start\n\n> | A | B |\n> | --- | --- |\n> | one | two |\n\n> ```md\n> **literal**\n> ```\n\nAfter"
	tt, d := liveEditor(t, src)
	st := d.Editor
	if !tt.HasText("one") || strings.Contains(liveText(st), "| A |") {
		t.Fatal("table displayed alongside its source", liveText(st))
	}
	st.GoTo(editor.Pos{Line: 3, Col: 4})
	tt.Frame()
	if tt.HasText("Markdown Table") || !strings.Contains(liveText(st), "> | A | B |\n> | --- | --- |\n> | one | two |") {
		t.Fatal("missing table source", liveText(st))
	}
	st.GoTo(editor.Pos{Line: 7, Col: 4})
	tt.Frame()
	if !strings.Contains(liveText(st), "> ```md\n> **literal**\n> ```") {
		t.Fatal("missing quoted code source", liveText(st))
	}
}

func TestMarkdownLiveFormatting(t *testing.T) {
	const src = "Start\n\nTitle\n=====\n\n> [!NOTE]\n> See **bold**[^note] and \\*literal\\*.\n\n[^note]: Details\n\nUnresolved [ref][missing] and [^missing]."
	tt, d := liveEditor(t, src)
	st := d.Editor
	got := liveText(st)
	for _, want := range []string{"Title\n\n", "│ Note", "│ See bold[1] and *literal*.", "[1] Details", "Unresolved [ref][missing] and [^missing]."} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Frame()
	if liveText(st) != src || st.SelectedText() != src {
		t.Fatal("select all must reveal all markup", liveText(st))
	}
}

func TestMarkdownLiveAdjacentMedia(t *testing.T) {
	const src = "Before\n![a](first.mp4)\n![b](second.mp4)\nAfter\n\n`![fake](fake.mp4)`"
	tt, d := liveEditor(t, src)
	if !tt.HasText("Play first.mp4") || !tt.HasText("Play second.mp4") || tt.HasText("Play fake.mp4") {
		t.Fatal("standalone media lines", tt.Texts())
	}
	d.Editor.GoTo(editor.Pos{Line: 1, Col: 5})
	tt.Frame()
	if tt.HasText("Play first.mp4") || !tt.HasText("Play second.mp4") || !strings.Contains(liveText(d.Editor), "![a](first.mp4)") {
		t.Fatal("media editing leaked across lines", tt.Texts())
	}
}

func TestMarkdownLiveLongCommand(t *testing.T) {
	const command = "GOTOOLCHAIN=auto CGO_ENABLED=0 go test -count=1 -v ./internal/ui/shell -run '^TestFileRegressions$'"
	const raw = "Before\n\n```sh\n" + command + "\n```\n\nAfter\n\n~~~go\nvar label = \"测试\"\n~~~"
	tt, d := liveEditor(t, raw)
	st := d.Editor
	start := strings.Index(raw, command)
	first, _ := st.Rect(start)
	end, _ := st.Rect(start + len(command))
	if first.Y >= end.Y {
		t.Fatal("expected a wrapped shell command")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if st.CursorPos().Line != 3 || !strings.Contains(liveText(st), "```sh") || strings.Contains(liveText(st), "~~~go") {
		t.Fatal("wrong fence expanded by keyboard", st.CursorPos(), liveText(st))
	}
	st.Select(start, start+len(command))
	tt.Frame()
	tt.Command("copy")
	if tt.Clipboard() != command {
		t.Fatalf("wrapped selection copied %q", tt.Clipboard())
	}
	st.Select(0, 0)
	tt.Frame()
	if strings.Contains(liveText(st), "```") {
		t.Fatal("old fence stayed open")
	}
	sidebarClick(t, tt, "sh")
	if st.CursorPos().Line != 2 || !strings.Contains(liveText(st), "```sh") {
		t.Fatal("language label did not reveal opening fence", st.CursorPos())
	}
	st.Select(len(raw), len(raw))
	tt.Frame()
	if !tt.HasText("Code, sh") || tt.HasText("Code, go") || !strings.Contains(liveText(st), "~~~go") {
		t.Fatal("last line without newline", liveText(st))
	}
	d.MDMode = mdSplit
	tt.Frame()
	if liveText(st) != raw || !tt.HasText("Code, sh") || !tt.HasText("Code, go") || dirty(d) {
		t.Fatal("split view did not restore source and preview", tt.Texts())
	}
}
