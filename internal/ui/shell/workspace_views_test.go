package shell

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/lgqfhwy/silkpane/internal/engine/excel"
	"github.com/lgqfhwy/silkpane/internal/engine/ppt"
	"github.com/lgqfhwy/silkpane/internal/engine/textdoc"
)

func TestSaveBeforeClosing(t *testing.T) {
	dir := t.TempDir()
	path := workspaceFixture(t, dir, "notes.md", "draft")
	a := NewApp()
	a.OpenPath(path)
	d := a.activeDoc()
	tt := ui.NewTester(a.View, 840, 540)
	sidebarClick(t, tt, "Code editor")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("revised")
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyW)
	if !tt.HasText("Discard") || a.closeDoc != d {
		t.Fatal("close did not ask", tt.Texts())
	}
	sidebarClick(t, tt, "Cancel")
	if a.activeDoc() != d || d.Editor.Buffer.String() != "revised" || a.closeDoc != nil {
		t.Fatal("cancel changed the buffer")
	}
	d.Path = dir
	a.CloseActiveTab()
	tt.Frame()
	sidebarClick(t, tt, "Save")
	if a.activeDoc() != d || !tt.HasText("Save As…") || !d.Dirty {
		t.Fatal("save error lost the tab", tt.Texts())
	}
	d.Path = path
	a.CloseActiveTab()
	tt.Frame()
	sidebarClick(t, tt, "Save")
	data, err := os.ReadFile(path)
	if string(data) != "revised" || err != nil || len(a.tabs) != 0 {
		t.Fatalf("save and close %q, %v, %d", data, err, len(a.tabs))
	}
	a.OpenPath(filepath.Join(dir, "missing.docx"))
	tt.Frame()
	if !tt.HasText("Retry") {
		t.Fatal("open error is invisible")
	}
	sidebarClick(t, tt, "Dismiss")
	if a.failure != "" {
		t.Fatal("error was not dismissed")
	}
}

func TestQuitCapturesInlineEdits(t *testing.T) {
	a := NewApp()
	a.NewBlank(KindExcel)
	x := a.activeDoc()
	x.EditingCell = true
	x.CellInput = "pending"
	a.NewSample(KindPPT)
	d := a.activeDoc()
	slide := d.Deck.Slides[0]
	shape := d.Deck.AddShape(0, ppt.ShapeText)
	d.inline = &pptInline{slide: slide, shape: shape, text: "changed", original: shape.Text}
	if a.CanClose(true) || a.closeDoc != x || x.Workbook.GetInputText(0, 0, 0) != "pending" {
		t.Fatal("pending cell did not block quit")
	}
	tt := ui.NewTester(a.View, 920, 600)
	sidebarClick(t, tt, "Discard")
	if a.closeDoc != d || shape.Text != "changed" {
		t.Fatal("slide edit did not block quit")
	}
	sidebarClick(t, tt, "Cancel")
	if a.closeAll || a.closeDoc != nil || !d.Dirty || a.CanClose(false) {
		t.Fatal("window close lost the edit")
	}
	tt.Frame()
	sidebarClick(t, tt, "Discard")
	if !a.CanClose(false) || len(a.tabs) > 0 {
		t.Fatal("discard did not finish")
	}
}

func TestQuietWordAndSlides(t *testing.T) {
	a := NewApp()
	a.NewSample(KindWord)
	d := a.activeDoc()
	a.ToggleSidebar()
	tt := ui.NewTester(a.View, 720, 480)
	before, _ := tt.Find("Word Document")
	if tt.HasText("Copy MD") {
		t.Fatal("format strip is pinned by default")
	}
	d.WordRT.SetSelection(0, 4)
	tt.Frame()
	tt.Frame()
	wasBold := d.WordRT.Formatting().Bold
	sidebarClick(t, tt, "Bold")
	if after, _ := tt.Find("Word Document"); after != before || !d.Dirty || d.WordRT.Formatting().Bold == richtext.FormatMixed || d.WordRT.Formatting().Bold == wasBold {
		t.Fatal("selection formatting moved the editor or failed")
	}

	sheet, ok := tt.Find("Document page")
	if !ok || sheet.X < 270 || sheet.X+sheet.W > 720 {
		t.Fatalf("sheet outside viewport %+v", sheet)
	}
	sidebarClick(t, tt, "Switch to Outline")
	heads := d.outlineHeadings()
	if len(heads) < 2 {
		t.Fatalf("missing Word outline %v", heads)
	}
	sidebarClick(t, tt, heads[1].Text)
	if _, caret := d.WordRT.Selection(); caret != heads[1].Line {
		t.Fatal("Word jump missed the heading")
	}
	a.NewSample(KindPPT)
	tt.Frame()
	tt.Frame()
	canvas, ok := tt.Find("Slide canvas")
	if !ok || canvas.W < 300 {
		t.Fatalf("small viewport %+v", canvas)
	}
	chooseTitleAction(t, tt, "Slides")
	if next, _ := tt.Find("Slide canvas"); next != canvas {
		t.Fatalf("picker resized slide %+v to %+v", canvas, next)
	}
	chooseTitleAction(t, tt, "Slides")
	p := a.activeDoc()
	p.SelShapeID = p.Deck.Slides[0].Shapes[0].ID
	tt.Frame()
	sidebarClick(t, tt, "Object properties")
	if next, _ := tt.Find("Slide canvas"); next != canvas {
		t.Fatalf("selection resized slide %+v to %+v", canvas, next)
	}
}

func TestRecordAndCommentViews(t *testing.T) {
	for _, tc := range []struct {
		name, src string
		line      int
		sheet     bool
	}{
		{"events.jsonl", "{\"a\":1}\n{\"b\":2}\n", 0, true},
		{"events.ndjson", "{\"a\":1}\n\n{\"b\":}", 3, false},
		{"settings.jsonc", "{\n// comment\n\"enabled\":true,\n}", 0, false},
		{"mixed.json", "[{\"a\":3},null]", 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := NewApp()
			a.OpenPath(workspaceFixture(t, t.TempDir(), tc.name, tc.src))
			a.ToggleSidebar()
			tt := ui.NewTester(a.View, 720, 480)
			d := a.activeDoc()
			if d.JSONValid != (tc.line == 0) || d.tableReady() != tc.sheet || d.Editor.Buffer.String() != tc.src {
				t.Fatal(d.JSONErrMsg, tt.Texts())
			}
			if tc.line != 0 {
				sidebarClick(t, tt, "Go to error")
				if d.Editor.CursorPos().Line+1 != tc.line {
					t.Fatal("wrong error line")
				}
			} else {
				chooseTitleAction(t, tt, "Tree")
				if d.JSONTree == nil || !tt.HasText("$") {
					t.Fatal("tree is empty")
				}
				chooseTitleAction(t, tt, "JSON Tools")
				sidebarClick(t, tt, "Query path")
				if q, ok := tt.Find("JSON path"); !ok || q.X+q.W > 720 || q.W > 325 {
					t.Fatalf("query clipped %+v", q)
				}
				tt.Key(0, ui.KeyEscape)
				tt.Key(ui.Cmd, ui.KeyF)
				tt.Type("a")
				tt.Frame()
				if field, ok := tt.AccessByRole(ui.RoleTextField, "Find"); !ok || field.Value != "a" || d.Editor.Buffer.String() != tc.src || d.JSONViewMode != 0 || d.findOpen {
					t.Fatal("tree search not focused", tt.Texts())
				}
			}
		})
	}
	d := NewBlankTab(1, KindJSON)
	d.JSONViewMode = 1
	d.rebuildJSON("[" + strings.Repeat("1,", 3000) + "2]")
	if !d.jsonTruncated {
		t.Fatal("truncation is silent")
	}
	d.jsonLimit += 3000
	d.loadTree()
	if d.jsonTruncated || len(d.JSONTree.Children) != 3001 {
		t.Fatal("cannot reveal remaining nodes")
	}
}

func TestSheetVisibilityAndLightTable(t *testing.T) {
	a := NewApp()
	a.OpenPath("../../engine/excel/testdata/chart.xlsx")
	tt := ui.NewTester(a.View, 840, 560)
	d := a.activeDoc()
	if tt.HasText("Notes") || !tt.HasText("Chart or drawing preview unavailable") || !d.Workbook.Sheets[d.SheetIdx].HasDrawing {
		t.Fatal(tt.Texts())
	}
	path := filepath.Join(t.TempDir(), "copy.xlsx")
	if err := d.Save(path); err != nil {
		t.Fatal(err)
	}
	copy, err := excel.OpenXLSX(path)
	if err != nil || !copy.OtherSheets || !copy.Sheets[copy.SheetIndex("Notes")].Hidden {
		t.Fatal("chart sheet or hidden state lost", err)
	}
	a.OpenPath(workspaceFixture(t, t.TempDir(), "cities.tsv", "City\tDistrict\nLong City Name Here\tEast\n"))
	tt.Frame()
	if tt.HasText("Formula bar") || tt.HasText("+") || !tt.HasText("TSV  ·  Tab") {
		t.Fatal(tt.Texts())
	}
	chooseTitleAction(t, tt, "Table")
	if !tt.HasText("Save as XLSX…") || tt.HasText("Merge") {
		t.Fatal("unsupported delimiter formatting")
	}
}

func TestLogNavigation(t *testing.T) {
	file := workspaceFixture(t, t.TempDir(), "build.log", strings.Repeat("WARN slow\n", 201)+"last line\n")
	idx, err := textdoc.OpenLargeText(file)
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()
	a := NewApp()
	a.NewBlank(KindTXT)
	d := a.activeDoc()
	d.Editor = nil
	d.LargeText = idx
	tt := ui.NewTester(a.View, 720, 480)
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("WARN")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tt.HasText("1 · first 200") {
		t.Fatal(tt.Texts())
	}
	sidebarClick(t, tt, "Next match")
	if d.hit != 1 {
		t.Fatal("next result did not advance")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(ui.Cmd, ui.KeyG)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("150")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if d.LargeScroll.Y < 3000 {
		t.Fatalf("jump did not scroll %+v", d.LargeScroll)
	}
	tt.ClickAt(190, 80)
	tt.Frame()
	if !tt.HasText("Copy line") {
		t.Fatal("no full line detail", tt.Texts())
	}
}
func TestOverflowTabsAndFocus(t *testing.T) {
	a := NewApp()
	for _, kind := range []DocKind{KindMarkdown, KindWord, KindExcel, KindPPT, KindHTML, KindJSON, KindCode, KindTXT} {
		a.NewSample(kind)
	}
	tt := ui.NewTester(a.View, 720, 480)
	sidebarClick(t, tt, "All tabs")
	tt.Type("Welcome.md")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.activeDoc() != a.tabs[0] {
		t.Fatal("overflow didn't switch to the selected document")
	}
	before := a.activeDoc().Editor.CursorPos()
	a.runCommand(nil, "view.focus")
	tt.Frame()
	if len(a.activeDoc().Editor.LineBackgrounds) == 0 || a.activeDoc().Editor.CursorPos() != before {
		t.Fatal("focus did not mark the current paragraph in place")
	}
}

func TestHTMLSourceAndFloatingSearch(t *testing.T) {
	a := NewApp()
	raw := "\xef\xbb\xbf<h1>Report</h1>\r\n<script>test()</script>\r\n"
	file := workspaceFixture(t, t.TempDir(), "Article.html", raw)
	a.OpenPath(file)
	d := a.activeDoc()
	tt := ui.NewTester(a.View, 940, 620)
	tt.Frame()
	if d.Editor == nil || d.Editor.ReadOnly || d.Editor.Label != "Source code" {
		t.Fatal("HTML must use the source editor")
	}
	for _, s := range []string{"Reader", "Source", "Split", "Editing", "HTML", "Find", "Read-Only"} {
		if _, ok := tt.Find(s); ok {
			t.Fatal("redundant label", s)
		}
	}
	src, ok := tt.Find("Source code")
	if !ok {
		t.Fatal(tt.Texts())
	}
	if r, ok := tt.Find("Ln 1, Col 1"); !ok || r.Y < 580 || r.X < 700 {
		t.Fatalf("expected position in footer %+v", r)
	}
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("Report")
	tt.Frame()
	field, ok := tt.Find("Find")
	if !ok || field.W > 330 || field.X < 500 {
		t.Fatal("unexpected find input", field)
	}
	if r, _ := tt.Find("Source code"); r != src {
		t.Fatal("find changed viewport", r, src)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if _, ok := tt.Find("Find"); ok {
		t.Fatal("search stayed open")
	}
	d.Editor.Select(4, 10)
	d.Editor.Insert("Annual")
	if err := d.Save(file); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(file); err != nil || string(data) != strings.Replace(raw, "Report", "Annual", 1) {
		t.Fatalf("saved %q: %v", data, err)
	}
}

func TestDocumentPageBreaksAndEditing(t *testing.T) {
	a := NewApp()
	a.NewBlank(KindWord)
	d := a.activeDoc()
	d.WordDoc.RawSectPr = `<w:sectPr><w:pgSz w:w="10800" w:h="8100" w:orient="landscape"/><w:pgMar w:left="540" w:right="720" w:top="600" w:bottom="750"/></w:sectPr>`
	d.WordRT.InsertText(strings.Repeat("Line of text\n", 180) + "Last")
	d.WordRT.SetSelection(0, 0)
	tt := ui.NewTester(a.View, 960, 720)
	for range 6 {
		tt.Frame()
	}
	p := &d.wordPages
	if !p.ready || len(p.heights) < 3 || p.paper.Width != 720 || p.paper.Height != 540 || p.paper.Top != 40 || p.paper.Bottom != 50 || p.paper.Left != 36 || p.paper.Right != 48 {
		t.Fatalf("layout %+v", p)
	}
	verify := func() {
		t.Helper()
		boxes := d.WordRT.VisibleParagraphs()
		if len(boxes) != d.WordRT.Text().ParagraphCount() {
			t.Fatalf("missing paragraph %d of %d", len(boxes), d.WordRT.Text().ParagraphCount())
		}
		for _, b := range boxes {
			top := b.Top - float32(int((b.Top+.5)/(540+pageGap)))*(540+pageGap)
			if top < -.5 || top+b.Height > 450.5 {
				t.Fatalf("paragraph overlaps paper edge %+v top=%f", b, top)
			}
		}
	}
	verify()
	n := len([]rune(d.WordRT.Text().PlainText()))
	a.navigate(d, n)
	for range 3 {
		tt.Frame()
	}
	if d.WordScroll.Y < 500 {
		t.Fatal("did not scroll to last paragraph", d.WordScroll)
	}
	tt.Type("!")
	for range 6 {
		tt.Frame()
	}
	if !strings.HasSuffix(d.WordRT.Text().PlainText(), "Last!") || !d.Dirty {
		t.Fatal("typing on last page failed")
	}
	verify()
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("# Plain")
	for range 6 {
		tt.Frame()
	}
	if len(p.heights) != 1 || d.WordRT.Text().PlainText() != "# Plain" || d.WordScroll.Y > 1 {
		t.Fatalf("didn't repaginate after replacing content: %+v %+v", p, d.WordScroll)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	for range 6 {
		tt.Frame()
	}
	if len(p.heights) < 3 {
		t.Fatal("undo did not restore pages")
	}
	verify()
}
func TestFloatingOfficeFind(t *testing.T) {
	a := NewApp()
	a.NewBlank(KindWord)
	d := a.activeDoc()
	d.WordRT.InsertText("复习 One — one")
	d.WordRT.SetSelection(0, 0)
	tt := ui.NewTester(a.View, 1180, 780)
	tt.Frame()
	original := d.WordRT.Text()
	start, _ := tt.Find("Word Document")
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("one")
	tt.Frame()
	check := func(pos int) {
		t.Helper()
		if first, last := d.WordRT.Selection(); first != pos || last != pos+3 {
			t.Fatalf("selection %d–%d, want %d", first, last, pos)
		}
		if paper, _ := tt.Find("Word Document"); paper != start {
			t.Fatal("paper moved")
		}
	}
	check(3)
	tt.Key(0, ui.KeyEnter)
	check(9)
	tt.Key(ui.Shift, ui.KeyEnter)
	check(3)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if d.findOpen || !d.WordRT.Text().Same(original) {
		t.Fatal("Word search remained open or changed the document")
	}
	a.NewSample(KindPPT)
	slides := a.activeDoc()
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("Slide 2"); !ok {
		t.Fatal("thumbnails missing")
	}
	canvas, _ := tt.Find("Slide canvas")
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("pillars")
	tt.Frame()
	if after, _ := tt.Find("Slide canvas"); after != canvas || slides.SlideIdx != 1 || slides.SelShapeID == 0 || slides.Dirty {
		t.Fatalf("slide %d, shape %d, canvas %+v", slides.SlideIdx, slides.SelShapeID, after)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if slides.findOpen {
		t.Fatal("slide find stayed open")
	}
	a.NewSample(KindExcel)
	tt.Frame()
	grid, _ := tt.Find("Spreadsheet grid")
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("revenue")
	tt.Frame()
	if after, _ := tt.Find("Spreadsheet grid"); after != grid || len(a.activeDoc().xl.hits) == 0 {
		t.Fatal("grid shifted or no results", after, tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.activeDoc().xl.find {
		t.Fatal("cell find stayed open")
	}
}
