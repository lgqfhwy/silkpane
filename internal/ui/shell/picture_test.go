package shell

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown/parser"
)

func samplePNG(t *testing.T, w, h int) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(w/2, h/2, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestImageFileProtection(t *testing.T) {
	dir := t.TempDir()
	for _, ext := range []string{"png", "JpG", "jpeg", "jfif", "webp", "bmp", "gif", "svg", "tiff", "heic", "AVIF", "psd", "ico"} {
		if DetectKind("photo."+ext) != KindImage {
			t.Errorf(".%s went to the wrong viewer", ext)
		}
	}
	raw := samplePNG(t, 12, 8)
	for _, name := range []string{"image.PNG", "download", "renamed.txt", "wrong.md", "wrong.json", "wrong.go"} {
		path := workspaceFixture(t, dir, name, raw)
		d, err := OpenDocument(1, path, nil)
		if err != nil || d.Kind != KindImage || d.Editor != nil || d.picture.ready != nil {
			t.Fatalf("unexpected editable or eagerly loaded image %s: %v", name, err)
		}
		if d.Save(path) == nil || d.ExportPDF(path) == nil {
			t.Fatal("accepted an image write")
		}
		if got, _ := os.ReadFile(path); string(got) != raw {
			t.Fatal("overwrote an image")
		}
		d.Close()
	}
	for _, test := range []struct{ name, body, problem string }{
		{"broken.png", "bad data", "Cannot read"},
		{"unsupported.heic", "bad data", "Preview unavailable"},
		{"huge.png", samplePNG(t, maxPictureSide+1, 1), "too large"},
		{"invalid.svg", "not an svg", "SVG"},
		{"oversize.svg", strings.Repeat(" ", maxSVGBytes+1), "1 MiB"},
	} {
		p := workspaceFixture(t, dir, test.name, test.body)
		req := pictureRequest{path: p}
		if _, err := req.decode(context.Background()); err == nil || !strings.Contains(err.Error(), test.problem) {
			t.Errorf("%s: %v", test.name, err)
		}
	}
}

func TestPictureViewer(t *testing.T) {
	dir := t.TempDir()
	path := workspaceFixture(t, dir, "a.png", samplePNG(t, 980, 700))
	workspaceFixture(t, dir, "b.txt", "ignore")
	workspaceFixture(t, dir, "b.heic", "ignore")
	next := workspaceFixture(t, dir, "c.PNG", samplePNG(t, 16, 20))
	a := NewApp()
	var save, saveAs, export, find, zoom, actual, fit mygo.MenuItem
	a.BindDocumentMenu(&save, &saveAs, &export, []*mygo.MenuItem{&find}, []*mygo.MenuItem{&zoom, nil, &actual, &fit})
	a.OpenPath(path)
	d := a.activeDoc()
	v := d.picture
	tt := ui.NewTester(a.View, 800, 540)
	tt.SetScale(2)
	awaitSidebar(t, tt, func() bool { return v.src != nil })
	tt.Frame()
	checkDocumentMenus(t, tt)
	if v.w != 980 || v.h != 700 || !v.fit || v.zoom >= 1 || v.zoom == 0 || v.areaW < 780 {
		t.Fatalf("wrong initial geometry %+v", v)
	}
	if save.IsEnabled() || saveAs.IsEnabled() || export.IsEnabled() || find.IsEnabled() || !zoom.IsEnabled() {
		t.Fatal("invalid native menu state")
	}
	for _, item := range a.commandItems() {
		if item.ID == "file.save" || item.ID == "file.saveas" || item.ID == "file.pdf" {
			t.Fatal("command palette offered", item.ID)
		}
	}
	if actual.Label != actualPixels || fit.Label != fitWindow {
		t.Fatal("image zoom labels", actual.Label, fit.Label)
	}
	tt.Move(400, 15)
	if _, ok := tt.Find(actualPixels); !ok {
		t.Fatal("missing actual-pixels toggle")
	}
	initial := v.zoom
	tt.Pinch(400, 270, 2)
	tt.Frame()
	if v.fit || v.zoom <= initial {
		t.Fatal("pinch didn't zoom")
	}
	x := v.dx
	tt.Press(400, 270)
	tt.Move(350, 270)
	tt.Release(350, 270)
	tt.Frame()
	if x == v.dx {
		t.Fatal("drag didn't pan")
	}
	chooseTitleAction(t, tt, "Actual Pixels")
	tt.Move(400, 15)
	if _, ok := tt.Find(fitWindow); !ok {
		t.Fatal("missing fit toggle after zoom")
	}
	if v.zoom*v.screenScale != 1 {
		t.Fatal("not at actual pixels")
	}
	tt.Key(ui.Cmd, ui.Key9)
	tt.Frame()
	if !v.fit || v.dx != 0 || v.dy != 0 || v.zoom != initial {
		t.Fatal("fit didn't reset")
	}
	if err := tt.RightClick("Image preview"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Transparency Grid"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !v.grid {
		t.Fatal("grid not toggled")
	}
	a.OpenPath(path)
	tt.Key(0, ui.KeyRight)
	awaitSidebar(t, tt, func() bool { return a.activeDoc().Path == next && a.activeDoc().picture.src != nil })
	if len(a.tabs) != 1 || v.src != nil || d.picture != nil {
		t.Fatal("did not reuse tab or retire pixels")
	}
	tt.Key(0, ui.KeyLeft)
	awaitSidebar(t, tt, func() bool { return a.activeDoc().Path == path && a.activeDoc().picture.src != nil })
	v = a.activeDoc().picture
	a.NewBlank(KindCode)
	tt.Frame()
	if actual.Label != actualSize || fit.Label != fitWidth || v.src != nil || !save.IsEnabled() || zoom.IsEnabled() {
		t.Fatal("inactive image state leaked into text editor")
	}
	a.CloseActiveTab()
	awaitSidebar(t, tt, func() bool { return v.src != nil })
	a.CloseActiveTab()
}

func TestSVGSourceRoundTrip(t *testing.T) {
	const original = `<svg width="100" height="50"><rect width="88" height="11"/></svg>`
	path := workspaceFixture(t, t.TempDir(), "figure.svg", original)
	a := NewApp()
	a.OpenPath(path)
	d := a.activeDoc()
	tt := ui.NewTester(a.View, 860, 560)
	awaitSidebar(t, tt, func() bool { return d.picture.src != nil })
	choose := func(item string) {
		t.Helper()
		sidebarClick(t, tt, "Document actions")
		if err := tt.ChooseMenuItem(item); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	clickTitleButton(t, tt, "More")
	if slices.Contains(tt.Menu(), "Edit SVG Source") {
		t.Fatal("duplicate SVG action")
	}
	tt.Key(0, ui.KeyEscape)
	choose("Edit SVG Source")
	if hasCommand(a, "view.more") {
		t.Fatal("duplicate source actions")
	}
	if d.Kind != KindCode || d.Editor == nil || d.Editor.Buffer.String() != original {
		t.Fatal("SVG source missing")
	}
	buf := d.Editor.Buffer
	modified := strings.Replace(original, "100", "230", 1)
	buf.Edit(editor.Edit{End: buf.Len(), Text: modified})
	tt.Frame()
	choose("Preview SVG")
	awaitSidebar(t, tt, func() bool { return d.picture.src != nil })
	if d.picture.w != 230 || !dirty(d) {
		t.Fatal("preview did not show current source")
	}
	if raw, _ := os.ReadFile(path); string(raw) != original {
		t.Fatal("preview saved the file")
	}
	choose("Edit SVG Source")
	if d.Editor.Buffer != buf || !buf.Undo() || buf.String() != original || !buf.Redo() {
		t.Fatal("lost editor history")
	}
	choose("Preview SVG")
	a.SaveActive(false)
	if raw, _ := os.ReadFile(path); string(raw) != modified || dirty(d) {
		t.Fatal("explicit save from preview failed")
	}
	a.CloseActiveTab()
}

func TestMarkdownImagePreview(t *testing.T) {
	dir := t.TempDir()
	img := workspaceFixture(t, dir, "assets/Rose (1).png", samplePNG(t, 380, 190))
	raw := "# Notes\n\n![Yellow rose](../assets/Rose%20(1).png \"Title\")\n\n![Again](<../assets/Rose (1).png>)\n\n~~~\n![Code](image.png)\n~~~\n"
	path := workspaceFixture(t, dir, "docs/Notes.md", raw)
	a := NewApp()
	a.OpenFolder(dir)
	a.ToggleSidebar()
	a.OpenPath(path)
	d := a.activeDoc()
	tt := ui.NewTester(a.View, 850, 620)
	awaitSidebar(t, tt, func() bool { _, ok := tt.Find("Open Rose (1).png"); return ok })
	sidebarClick(t, tt, "Open Rose (1).png")
	if a.activeDoc().Path != img || d.MDMode != mdReading || dirty(d) {
		t.Fatal("reader did not open the image independently")
	}
	a.CloseActiveTab()
	awaitSidebar(t, tt, func() bool { _, ok := tt.Find("Open Rose (1).png"); return ok })
	clickTitleButton(t, tt, "Edit Markdown")
	if len(d.Editor.Blocks()) != 2 {
		t.Fatalf("expected two rendered images, got %d blocks", len(d.Editor.Blocks()))
	}
	m := d.mdImages
	d.Editor.GoTo(editor.Pos{Line: 2, Col: 4})
	tt.Frame()
	if b := d.Editor.Blocks(); len(b) != 1 || b[0].Line != 4 {
		t.Fatal("did not expose markup at the caret")
	}
	d.MDMode = 1
	tt.Frame()
	if len(d.Editor.Blocks()) != 0 {
		t.Fatal("source mode replaced a line")
	}
	d.MDMode = 2
	tt.Frame()
	if d.mdImages != m || !tt.HasText("Yellow rose") {
		t.Fatal("split view didn't render the same image", tt.Texts())
	}
	d.MDMode = 0
	d.Editor.GoTo(editor.Pos{Line: 0})
	tt.Frame()
	tt.Frame()
	if d.Editor.Buffer.String() != raw || dirty(d) {
		t.Fatal("rendering changed the text")
	}
	sidebarClick(t, tt, "Open Rose (1).png")
	if a.activeDoc().Path != img || len(a.tabs) != 2 || d.mdImages != nil || m.ctx.Err() == nil {
		t.Fatal("click did not open a separate image tab or release cache")
	}
	a.CloseActiveTab()
	tt.Frame()
	if a.activeDoc() != d || dirty(d) {
		t.Fatal("navigation changed Markdown content")
	}
	a.CloseActiveTab()
}

func TestMarkdownImagePaths(t *testing.T) {
	dir := t.TempDir()
	outside := workspaceFixture(t, dir, "outside.png", samplePNG(t, 3, 3))
	doc := workspaceFixture(t, dir, "workspace/Notes.md", "")
	a := NewApp()
	a.OpenPath(doc)
	m := a.markdownImages(a.activeDoc())
	defer a.CloseActiveTab()
	for _, dest := range []string{"https://example.com/a.png", "//example.com/a.png", "data:image/png,foo", "file:///test.png", outside, "../outside.png", "%2e%2e/outside.png", "%2foutside.png", "a.txt", "x%00.png", "C:\\images\\x.png"} {
		if _, err := m.localPath(dest); err == nil {
			t.Errorf("accepted %q", dest)
		}
	}
	if err := os.Symlink(outside, filepath.Join(m.dir, "link.png")); err == nil {
		if _, err := m.load("link.png"); err == nil {
			t.Fatal("followed a link outside the workspace")
		}
	}
	if standaloneImage(parser.Parse("![ok](test.jpg) and text"), 1) != "" || standaloneImage(parser.Parse("![alt](test.jpg)"), 1) != "test.jpg" {
		t.Fatal("wrong standalone image detection")
	}
}
