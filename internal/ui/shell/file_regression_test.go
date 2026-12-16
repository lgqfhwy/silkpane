package shell

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"

	"github.com/lgqfhwy/silkpane/internal/engine/markdown"
)

type fileCase struct {
	kind  DocKind
	check func(*testing.T, *TabDoc)
}

func TestFileRegressions(t *testing.T) {
	const root = "../../../testdata"

	// Keep the expected viewer independent of DetectKind. In particular,
	// falling back to the code editor must not count as opening a document.
	cases := map[string]fileCase{
		"code/utf16.txt": {KindCode, func(t *testing.T, d *TabDoc) {
			if d.Encoding != "UTF-16 LE" || d.CodeLang != plainText || d.Editor.Buffer.String() != "Coffee • 咖啡\n" {
				t.Fatalf("decoded %s as %s: %q", d.Encoding, d.CodeLang, d.Editor.Buffer.String())
			}
		}},
		"code/service.log":     codeFile(plainText, "WARN retry in 2s"),
		"code/config.json":     codeFile("JSON", `"enabled":true`),
		"code/events.jsonl":    codeFile("JSON", "}\n{\"id\":2}"),
		"code/index.html":      codeFile("HTML", "A &amp; B"),
		"code/total.ts":        codeFile("TypeScript", "total: number = 42"),
		"excel/formula.xlsx":   {KindExcel, checkFormula},
		"excel/no-macros.xlsm": {KindExcel, checkFormula},
		"excel/quoted.csv": {KindExcel, func(t *testing.T, d *TabDoc) {
			w := d.Workbook
			a1 := w.GetInputText(0, 0, 0)
			b2 := w.GetInputText(0, 1, 1)
			b3 := w.GetInputText(0, 2, 1)
			if a1 != "Item" || b2 != "Hot, no sugar" || b3 != "Line one\nLine two" {
				t.Fatalf("CSV cells A1=%q B2=%q B3=%q", a1, b2, b3)
			}
		}},
		"excel/tabs.tsv": {KindExcel, func(t *testing.T, d *TabDoc) {
			city := d.Workbook.GetInputText(0, 1, 0)
			score := d.Workbook.GetInputText(0, 1, 1)
			if city != "上海" || score != "42" {
				t.Fatalf("TSV row 2: %q, %q", city, score)
			}
		}},
		"images/bars.svg":             {KindImage, checkPicture},
		"images/pattern.bmp":          {KindImage, checkPicture},
		"images/pattern.gif":          {KindImage, checkPicture},
		"images/pattern.jpg":          {KindImage, checkPicture},
		"images/pattern.png":          {KindImage, checkPicture},
		"images/pattern.webp":         {KindImage, checkPicture},
		"markdown/fenced-shell.md":    {KindMarkdown, checkLiveMarkdown},
		"markdown/code-containers.md": {KindMarkdown, checkLiveMarkdown},
		"markdown/inline-preview.md":  {KindMarkdown, checkLiveMarkdown},
		"markdown/outline.md": {KindMarkdown, func(t *testing.T, d *TabDoc) {
			h := markdown.ExtractOutline(d.Editor.Buffer.String())
			if len(h) != 2 || h[0].Text != "Field notes" || h[1].Level != 2 || h[1].Text != "Day two" {
				t.Fatalf("unexpected outline: %+v", h)
			}
		}},
		"pdf/fit-width.pdf":   {KindPDF, checkFitWidth},
		"pdf/top-edge.pdf":    {KindPDF, checkPDFTopEdge},
		"pdf/bottom-edge.pdf": {KindPDF, checkPDFBottomEdge},
		"pdf/two-pages.pdf": {KindPDF, func(t *testing.T, d *TabDoc) {
			if _, pages := d.pdfPages(); pages != 2 {
				t.Fatalf("got %d PDF pages, want 2", pages)
			}
		}},
		"powerpoint/two-slides.pptx": {KindPPT, func(t *testing.T, d *TabDoc) {
			if len(d.Deck.Slides) != 2 {
				t.Fatalf("got %d slides, want 2", len(d.Deck.Slides))
			}
			for i, title := range []string{"Field notes", "Results & next steps"} {
				shapes := d.Deck.Slides[i].Shapes
				if len(shapes) != 1 || shapes[0].EditableText() != title {
					t.Fatalf("slide %d should contain one text box with %q", i+1, title)
				}
			}
		}},
		"video/pattern.mp4": {KindVideo, func(t *testing.T, d *TabDoc) {
			// The preview must stay lazy even on machines without a decoder.
			if d.video == nil || d.video.player != nil || d.Editor != nil {
				t.Fatal("expected a lazy video preview")
			}
			data, err := os.ReadFile(d.Path)
			if err != nil {
				t.Fatal(err)
			}
			if len(data) < 12 || string(data[4:8]) != "ftyp" || !bytes.Contains(data, []byte("mdat")) {
				t.Fatal("missing MP4 file type or media data")
			}
		}},
		"word/format.docx": {KindWord, func(t *testing.T, d *TabDoc) {
			a := NewApp()
			a.tabs = []*TabDoc{d}
			tt := ui.NewTester(a.View, 1180, 580)
			tt.Move(500, 15)
			if _, ok := tt.AccessByRole(ui.RoleToggleButton, "Format"); !ok {
				t.Fatal("missing wide Format shortcut")
			}
			sidebarClick(t, tt, "More")
			if items := tt.Menu(); slices.Contains(items, "Format") || !slices.Contains(items, "Word Count") {
				t.Fatalf("unexpected wide Word menu %v", items)
			}
		}},
		"word/table.docx": {KindWord, func(t *testing.T, d *TabDoc) {
			text := d.WordRT.Text().PlainText()
			if !strings.Contains(text, "Café & tea") || !strings.Contains(text, "Green tea"+string(richtext.CellSeparator)+"12") {
				t.Fatalf("lost paragraph or table cells: %q", text)
			}
		}},
	}

	// Check both directions so a new file cannot bypass testing and deleting
	// a reproducer cannot make a failing test disappear.
	err := fs.WalkDir(os.DirFS(root), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || name == "README.md" || entry.Name() == ".DS_Store" {
			return nil
		}
		tc, ok := cases[name]
		if !ok {
			t.Errorf("add a regression check for testdata/%s in TestFileRegressions", name)
			return nil
		}
		delete(cases, name)
		t.Run(name, func(t *testing.T) {
			if !entry.Type().IsRegular() {
				t.Fatal("fixtures must be regular files")
			}
			path := filepath.Join(root, filepath.FromSlash(name))
			tc.run(t, path)
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for name := range cases {
		t.Errorf("missing fixture testdata/%s", name)
	}
}

func (tc fileCase) run(t *testing.T, path string) {
	if tc.kind == KindPDF && runtime.GOOS == "windows" {
		t.Skip("Windows PDF backend is not implemented")
	}
	open := func(t *testing.T, path string) *TabDoc {
		t.Helper()
		d, err := openDocument(1, path, nil, true)
		if err != nil && tc.kind == KindPDF && runtime.GOOS == "linux" && strings.Contains(err.Error(), "libpoppler-glib.so.8 not found") {
			t.Skip(err)
		}
		if err != nil {
			t.Fatalf("open %s: %v", path, err)
		}
		t.Cleanup(d.Close)
		if d.Kind != tc.kind {
			t.Fatalf("%s opened as %s, want %s", path, d.Kind.Badge(), tc.kind.Badge())
		}
		tc.check(t, d)
		return d
	}
	doc := open(t, path)
	switch tc.kind {
	case KindPDF, KindImage, KindVideo:
		if doc.canSave() {
			t.Fatal("preview must be read-only")
		}
	default:
		copyPath := filepath.Join(t.TempDir(), filepath.Base(path))
		if err := doc.Save(copyPath); err != nil {
			t.Fatalf("save a copy: %v", err)
		}
		t.Run("reopen", func(t *testing.T) { open(t, copyPath) })
	}
}

func checkPDFTopEdge(t *testing.T, d *TabDoc)    { checkPDFEdge(t, d, false) }
func checkPDFBottomEdge(t *testing.T, d *TabDoc) { checkPDFEdge(t, d, true) }

func checkPDFEdge(t *testing.T, d *TabDoc, bottom bool) {
	if _, n := d.pdfPages(); n != 2 {
		t.Fatalf("got %d pages", n)
	}
	a := NewApp()
	a.OpenPath(d.Path)
	doc := a.activeDoc()
	if doc == nil {
		t.Fatal(a.failure)
	}
	defer doc.Close()
	if doc.PDFNative != nil {
		return // TestPDFKitWindow checks the native view.
	}
	tt := ui.NewTester(a.View, 900, 540)
	check := func() {
		t.Helper()
		tt.Frame()
		if bottom {
			end := doc.pageOffsets[1] + float32(410*doc.PDFZoom)
			if delta := doc.pdfHeight - end; delta < -0.01 || delta > 0.01 {
				t.Fatalf("canvas extends %g points past the last page", delta)
			}
			doc.PDFScroll.Y = doc.PDFScroll.MaxY
			tt.Frame()
		} else if doc.pageOffsets[0] != 0 || doc.PDFScroll.Y != 0 {
			t.Fatalf("first page starts at %g, scroll offset %g", doc.pageOffsets[0], doc.PDFScroll.Y)
		}
		body, ok := tt.Find("Document area")
		if !ok {
			t.Fatal("missing document area")
		}
		// Both fixtures have an orange outer edge and a blue band just inside it.
		awaitSidebar(t, tt, func() bool {
			im := tt.Image()
			scale := float32(im.Bounds().Dx()) / (body.X + body.W)
			x, y := int((body.X+body.W/2)*scale), int(body.Y*scale)
			step := int(12 * float32(doc.PDFZoom) * scale)
			if bottom {
				y = int((body.Y+body.H)*scale) - 1
				step = -step
			}
			first := im.RGBAAt(x, y)
			second := im.RGBAAt(x, y+step)
			return first.R > 180 && first.G < 110 && second.B > 75 && second.R < 50
		})
	}
	check()
	tt.SetSize(721, 540)
	check()
	if doc.pageOffsets[1] <= float32(800*doc.PDFZoom) {
		t.Fatal("lost the gap between pages")
	}
	if bottom {
		tt.SetScale(2)
		tt.Key(ui.Cmd, ui.Key0)
	} else {
		a.navigate(doc, 1)
		tt.Frame()
		a.navigate(doc, 0)
	}
	check()
}

func checkFitWidth(t *testing.T, d *TabDoc) {
	if _, n := d.pdfPages(); n != 3 {
		t.Fatalf("got %d pages", n)
	}
	// Exercise the bitmap surface even when the fixture opened with PDFKit.
	a := NewApp()
	a.OpenPath(d.Path)
	doc := a.activeDoc()
	if doc == nil {
		t.Fatal(a.failure)
	}
	defer doc.Close()
	tt := ui.NewTester(a.View, 960, 520)
	tt.Move(500, 15)
	sidebarClick(t, tt, "More")
	if items := tt.Menu(); slices.Contains(items, "Pages") || slices.Contains(items, "Document Navigation") {
		t.Errorf("page counter already toggles navigation, got %v", items)
	}
	tt.Key(0, ui.KeyEscape)
	if doc.PDFNative != nil {
		return // Native-only builds need a window to measure the page.
	}
	for _, width := range []int{960, 721} {
		tt.SetSize(width, 520)
		tt.Frame()
		if doc.PDFZoom*640 != float64(width) || doc.PDFScroll.MaxX != 0 {
			t.Errorf("viewport %d, page width %g, horizontal scroll %g", width, doc.PDFZoom*640, doc.PDFScroll.MaxX)
		}
	}
	// Check actual edge pixels too. A centered or clipped canvas can have
	// the correct logical width while cutting off the page on one side.
	checkEdges := func(left, right int) {
		t.Helper()
		awaitSidebar(t, tt, func() bool {
			im := tt.Image()
			scale := im.Bounds().Dx() / 721
			for _, x := range []int{left * scale, (right+1)*scale - 1} {
				p := im.RGBAAt(x, 220*scale)
				if p.R > 50 || p.G < 75 || p.B < 65 {
					return false
				}
			}
			return true
		})
	}
	checkEdges(0, 720)
	tt.SetScale(2)
	tt.Frame()
	checkEdges(0, 720)
	tt.Key(ui.Cmd, ui.KeyF)
	if doc.findOpen {
		t.Fatal("bitmap view opened an invisible search bar")
	}
	doc.PDFScroll.Y = doc.pageOffsets[1] + float32(100*doc.PDFZoom)
	tt.Frame()
	checkEdges(0, 720) // Landscape media box with 90-degree page rotation.
	clickTitleButton(t, tt, "Pages")
	tt.Frame()
	if !a.outlineOpen || doc.PDFZoom*640 != float64(721-a.sidebarWidth) || doc.PDFScroll.MaxX != 0 {
		t.Fatalf("fit after sidebar toggle: %v, %+v", doc.PDFZoom, doc.PDFScroll)
	}
	checkEdges(int(a.sidebarWidth), 720)
	anchor := func() {
		t.Helper()
		offset := (doc.PDFScroll.Y - doc.pageOffsets[1]) / float32(doc.PDFZoom)
		if offset < 99 || offset > 101 {
			t.Fatalf("lost page 2 anchor: %v", offset)
		}
	}
	anchor()
	tt.Key(ui.Cmd, ui.Key0)
	tt.Frame()
	tt.SetSize(1180, 520)
	tt.Frame()
	if doc.PDFZoom != 1 {
		t.Fatal("resize changed Actual Size")
	}
	tt.Key(ui.Cmd, ui.KeyEqual)
	tt.Frame()
	if doc.PDFZoom != 1.25 {
		t.Fatal("manual zoom lost")
	}
	tt.Key(ui.Cmd, ui.Key9)
	tt.Frame()
	if doc.PDFZoom*640 != float64(1180-a.sidebarWidth) || doc.PDFScroll.MaxX != 0 {
		t.Fatal("Fit to Width did not resume")
	}
	anchor()
	a.NewBlank(KindCode)
	tt.Frame()
	a.CloseActiveTab()
	tt.Frame()
	anchor()
	// Smaller sheets are centered, with a single scale for the document.
	doc.PDFScroll.Y = doc.pageOffsets[2]
	tt.Frame()
	awaitSidebar(t, tt, func() bool {
		im := tt.Image()
		scale := im.Bounds().Dx() / 1180
		inset := int((a.paneWidth-410*float32(doc.PDFZoom))/2) + 2
		for _, x := range []int{int(a.sidebarWidth) + inset, 1179 - inset} {
			p := im.RGBAAt(x*scale, 200*scale)
			if p.R > 50 || p.G < 75 || p.B < 65 {
				return false
			}
		}
		return true
	})
}

func codeFile(language, text string) fileCase {
	return fileCase{KindCode, func(t *testing.T, d *TabDoc) {
		if d.CodeLang != language || !strings.Contains(d.Editor.Buffer.String(), text) {
			t.Fatalf("want %s containing %q, got %s: %q", language, text, d.CodeLang, d.Editor.Buffer.String())
		}
	}}
}

func checkFormula(t *testing.T, d *TabDoc) {
	w := d.Workbook
	if formula, value := w.GetFormula(0, 3, 1), w.GetValue(0, 3, 1).Num; formula != "=SUM(B2:B3)" || value != 42 {
		t.Fatalf("B4: formula %q, value %v", formula, value)
	}
}

func checkPicture(t *testing.T, d *TabDoc) {
	img, err := (pictureRequest{path: d.Path}).decode(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if w, h := ui.ImageSize(img); w != 48 || h != 32 {
		t.Fatalf("image dimensions %vx%v, want 48x32", w, h)
	}
}
