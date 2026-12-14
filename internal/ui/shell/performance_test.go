package shell

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/lgqfhwy/silkpane/internal/engine/textdoc"
)

func TestDropTabReleasesReferences(t *testing.T) {
	for _, idx := range []int{0, 1, 2} {
		a := NewApp()
		for range 3 {
			a.NewBlank(KindMarkdown)
		}
		a.dropTab(idx)
		if len(a.tabs) != 2 || a.activeDoc() != a.tabs[1] || a.tabs[:3][2] != nil {
			t.Fatalf("stale tab or selection after closing index %d", idx)
		}
		a.dropTab(1)
		a.dropTab(0)
		for _, d := range a.tabs[:cap(a.tabs)] {
			if d != nil {
				t.Fatal("tabs still reachable after close")
			}
		}
	}
}

const mixedMarkdown = "## Chapter 23 进度\n\nReview the **current** draft and [link](https://example.org) with some `code` and 中文段落。\n\n- [ ] another item\n- second item\n\n```go\nfunc total() int { return 3 }\n```\n\n"

func TestLiveMarkdownSettles(t *testing.T) {
	a := NewApp()
	a.openTextTab("example.md", KindMarkdown, strings.Repeat(mixedMarkdown, 20))
	d := a.activeDoc()
	defer d.Close()
	d.setMarkdownReading(true)
	tt := ui.NewTester(a.View, 1180, 780)
	d.toggleMarkdownReading()
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("live widgets continue to request frames after layout")
	}
	tt.Scroll(540, 350, 0, 1200)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("scrolled widgets did not settle")
	}
}

func TestOutlineEditsAcrossChunks(t *testing.T) {
	a := NewApp()
	a.openTextTab("test.go", KindCode, strings.Repeat("// 中文\n", 700)+"  func 中文() {\n}\n\ntype Next struct {")
	d := a.activeDoc()
	defer d.Close()
	h := d.outlineHeadings()
	if len(h) != 2 || h[0].Text != "func 中文()" || h[0].Line != 700 || h[1].Line != 703 {
		t.Fatal(h)
	}
	d.Editor.Buffer.Edit(editor.Edit{Start: 0, End: 0, Text: "// added\n"})
	if h = d.outlineHeadings(); len(h) != 2 || h[0].Line != 701 || h[1].Text != "type Next struct" {
		t.Fatal(h)
	}
}

func BenchmarkLongMarkdown(b *testing.B) {
	for _, reading := range []bool{false, true} {
		b.Run(fmt.Sprintf("reading=%t", reading), func(b *testing.B) {
			a := NewApp()
			a.openTextTab("long.md", KindMarkdown, strings.Repeat(mixedMarkdown, 1000))
			d := a.activeDoc()
			defer d.Close()
			d.setMarkdownReading(reading)
			tt := ui.NewTester(a.View, 1180, 780)
			step := float32(80)
			b.ReportAllocs()
			for b.Loop() {
				if reading {
					if d.pageScroll.Y >= 1600 {
						step = -80
					} else if d.pageScroll.Y <= 0 {
						step = 80
					}
					tt.Scroll(540, 350, 0, step)
				} else {
					d.Editor.Insert("a")
					tt.Frame()
				}
			}
		})
	}
}

func TestLongReaderNavigationAndCopy(t *testing.T) {
	var source strings.Builder
	for i := range 350 {
		fmt.Fprintf(&source, "## Chapter %03d\n\nBilingual **chapter** %03d with enough English and 中文正文 to wrap in a narrow reading window.\n\n", i, i)
	}
	a := NewApp()
	a.openTextTab("long.md", KindMarkdown, source.String())
	d := a.activeDoc()
	defer d.Close()
	d.setMarkdownReading(true)
	tt := ui.NewTester(a.View, 1080, 600)
	tt.Frame()
	height := d.pageScroll.MaxY
	if !d.mdPosition.windowed || tt.HasText("Chapter 349") || !tt.HasText("Chapter 000") {
		t.Fatal("reader did not skip offscreen blocks")
	}
	d.revealMarkdownLine(300 * 4)
	tt.Frame()
	if r, ok := tt.Find("Chapter 300"); !ok || r.Y < 0 || r.Y > 110 {
		t.Fatalf("jumped to %v %v y=%f", r, ok, d.pageScroll.Y)
	}
	tt.Scroll(450, 260, 0, 100000)
	tt.Frame()
	if !tt.HasText("Chapter 349") || d.pageScroll.MaxY != height {
		t.Fatalf("last block missing or extent drift %f -> %f", height, d.pageScroll.MaxY)
	}
	tt.SetSize(500, 600)
	tt.Frame()
	tt.Frame()
	if d.pageScroll.MaxY <= height {
		t.Fatalf("expected reflow after resize: %f -> %f", height, d.pageScroll.MaxY)
	}
	d.revealMarkdownLine(0)
	tt.Frame()
	r, ok := tt.Find("Chapter 000")
	if !ok {
		t.Fatal("missing first paragraph after jump")
	}
	tt.ClickAt(r.X+4, r.Y+r.H/2)
	tt.Command("selectAll")
	tt.Command("copy")
	copied := tt.Clipboard()
	if !strings.Contains(copied, "Chapter 349") || !strings.Contains(copied, "Chapter 000") || !strings.Contains(copied, "Chapter 253") {
		t.Fatalf("incomplete selection, got %d bytes, windowed=%v", len(copied), d.mdPosition.windowed)
	}
}

func TestLiveMarkdownCacheTracksRevisionAndMode(t *testing.T) {
	tt, d := liveEditor(t, "a\n\nText **one**\n\n# Header\n")
	if !strings.Contains(liveText(d.Editor), "Text one") {
		t.Fatal(liveText(d.Editor))
	}
	off := strings.Index(d.Editor.Buffer.String(), "one")
	d.Editor.Buffer.Edit(editor.Edit{Start: off, End: off + 3, Text: "中文"})
	tt.Frame()
	if !strings.Contains(liveText(d.Editor), "Text 中文") {
		t.Fatal(liveText(d.Editor))
	}
	d.Editor.Select(off, off)
	tt.Frame()
	if !strings.Contains(liveText(d.Editor), "**中文**") {
		t.Fatal(liveText(d.Editor))
	}
	d.MDMode = mdSource
	tt.Frame()
	if len(d.Editor.Replacements()) != 0 || len(d.Editor.LineStyles()) != 0 {
		t.Fatal("source still decorated")
	}
	d.MDMode = mdLive
	tt.Frame()
	if len(d.Editor.LineStyles()) != 1 {
		t.Fatal("heading missing after restoring live mode")
	}
}

func TestLargeSearchRetiresOldRequests(t *testing.T) {
	path := workspaceFixture(t, t.TempDir(), "sample.log", strings.Repeat("first\n", 30000)+"second\n")
	idx, err := textdoc.OpenLargeText(path)
	if err != nil {
		t.Fatal(err)
	}
	d := &TabDoc{LargeText: idx, findOpen: true, FindQuery: "missing"}
	defer d.Close()
	d.searchLines(func() {})
	old := d.lineSearch
	d.FindQuery = "second"
	ready := make(chan struct{})
	d.searchLines(func() { close(ready) })
	if old == nil || old == d.lineSearch {
		t.Fatal("query change did not replace the old request")
	}
	select {
	case <-ready:
	case <-time.After(3 * time.Second):
		t.Fatal("no search result")
	}
	d.pollLineSearch(22)
	if d.lineSearch != nil || d.lastSearch != "second" || len(d.FindHits) != 1 || d.FindHits[0] != 30000 || d.LargeScroll.Y != 660000 {
		t.Fatal("wrong results", d.FindHits)
	}

	for range 8 {
		d.searchLines(func() {})
	}
	d.Close()
	if d.lineSearch != nil {
		t.Fatal("closing did not retire the worker")
	}
}

func TestLiteralWorkspaceFilterPreservesFolding(t *testing.T) {
	for _, query := range []string{"K", "heLLo", "S", "中文", ".go", "["} {
		for _, options := range []searchOptions{{}, {caseSensitive: true}, {regex: true}, {wholeWord: true}} {
			w := workspaceTree{}
			w.setFilter(query, options)
			for _, name := range []string{"K.txt", "ſ.txt", "hello.go", "中文.md", "foo[1]", "Hello", "script", "K"} {
				if w.matchesName(name) != (w.pattern != nil && w.pattern.MatchString(name)) {
					t.Fatalf("%q %q %+v", name, query, options)
				}
			}
		}
	}
}

func TestPDFPageLayoutReuse(t *testing.T) {
	var p pdfPageLayout
	calls := 0
	size := func(i int) (float64, float64) {
		calls++
		return float64(100 + i), float64(200 + 10*i)
	}
	p.update(1000, 1, size)
	p.update(1000, 1, size)
	if calls != 1000 || p.first(228) != 0 || p.first(229) != 1 || p.tops[2] != 478 || p.first(p.height) != 1000 || p.first(p.tops[980]) != 980 {
		t.Fatal("incorrect PDF range or repeated page size queries", calls)
	}
	p.update(1000, 2, size)
	if calls != 2000 || p.tops[1] != 448 || p.width != 2198 || p.first(300) != 0 {
		t.Fatal("stale layout after zoom")
	}
	p.update(1, 1, size)
	if p.width != 100 || p.height != 276 || len(p.tops) != 1 {
		t.Fatal("stale layout after count change")
	}
}
