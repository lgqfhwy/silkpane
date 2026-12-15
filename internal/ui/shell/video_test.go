package shell

import (
	"errors"
	"image"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// Exercise controls without assuming the host has any optional media codecs.
type testFrames struct{}

func (testFrames) Next() (ui.VideoFrame, error) {
	return ui.VideoFrame{Image: image.NewRGBA(image.Rect(0, 0, 16, 9)), Duration: time.Second}, nil
}
func (testFrames) Rewind() error           { return nil }
func (testFrames) Duration() time.Duration { return time.Minute }

func TestVideoTab(t *testing.T) {
	dir := t.TempDir()
	for _, ext := range []string{"MP4", "m4v", "mov", "mkv", "webm", "avi", "3gp", "mpg", "wmv", "m2ts"} {
		if DetectKind("film."+ext) != KindVideo {
			t.Fatal(ext)
		}
	}
	if DetectKind("index.ts") != KindCode || DetectKind("index.tsx") != KindCode || DetectKind("index.mts") != KindCode {
		t.Fatal("stole TypeScript")
	}
	path := workspaceFixture(t, dir, "a test.MP4", "original")
	a := NewApp()
	a.OpenPath(path)
	d := a.activeDoc()
	if d == nil || d.video == nil || d.video.player != nil || d.canSave() || d.canExport() || d.Editor != nil || d.LargeText != nil {
		t.Fatal("expected a lazy read-only preview")
	}
	if d.Save(path) == nil || d.ExportPDF(path) == nil {
		t.Fatal("allowed video write")
	}
	if data, _ := os.ReadFile(path); string(data) != "original" {
		t.Fatal("source changed")
	}
	for _, item := range a.commandItems() {
		if item.ID == "file.save" || item.ID == "file.pdf" || item.ID == "file.saveas" {
			t.Fatal("writable command", item.ID)
		}
	}
	p, err := ui.NewVideoPlayer(testFrames{})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	d.video.player = p
	tt := ui.NewTester(a.View, 900, 550)
	tt.Frame()
	checkDocumentMenus(t, tt)
	clickTitleButton(t, tt, "Document actions")
	if !slices.Contains(tt.Menu(), "Open in default player") || hasCommand(a, "view.more") {
		t.Fatal(tt.Menu())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeySpace)
	if p.Playing() {
		t.Fatal("space did not pause")
	}
	tt.Key(0, ui.KeyRight)
	if p.Position() < 5*time.Second {
		t.Fatal("forward", p.Position())
	}
	tt.Key(0, ui.KeyLeft)
	if p.Position() >= time.Second {
		t.Fatal("back", p.Position())
	}
	sidebarClick(t, tt, "Position")
	if p.Position() < 28*time.Second || p.Position() > 32*time.Second {
		t.Fatal("seek slider", p.Position())
	}
	sidebarClick(t, tt, "Volume")
	if p.Volume() < .45 || p.Volume() > .55 {
		t.Fatal("volume slider", p.Volume())
	}
	sidebarClick(t, tt, "Mute")
	sidebarClick(t, tt, "Playback speed")
	sidebarClick(t, tt, "Full screen")
	if !p.Muted() || p.Rate() != 1.25 || !d.Presenting {
		t.Fatal("controls", p.Muted(), p.Rate(), d.Presenting)
	}
	tt.Key(0, ui.KeyEscape)
	if d.Presenting {
		t.Fatal("escape did not restore workspace")
	}
	sidebarClick(t, tt, "Play")
	if !p.Playing() {
		t.Fatal("didn't resume")
	}
	tt.Move(450, 250)
	tt.Advance(3 * time.Second)
	tt.Frame()
	if _, ok := tt.Find("Pause"); ok {
		t.Fatal("controls didn't hide")
	}
	tt.Move(400, 250)
	tt.Frame()
	if _, ok := tt.Find("Pause"); !ok {
		t.Fatal("moving the pointer didn't reveal the controls")
	}
	tt.ClickAt(450, 250)
	tt.ClickAt(450, 250)
	if !d.Presenting {
		t.Fatal("double click didn't enter full screen")
	}
	a.NewBlank(KindCode)
	tt.Frame()
	if p.Playing() || d.Presenting {
		t.Fatal("hidden tab still playing")
	}
	a.OpenPath(path)
	tt.Frame()
	if a.activeDoc() != d || p.Playing() || len(a.tabs) != 2 {
		t.Fatal("lost paused tab")
	}
	a.CloseActiveTab()
	if d.video != nil || p.Playing() {
		t.Fatal("closed tab still playing")
	}
	a.CloseActiveTab()
}

func TestVideoRecoveryAction(t *testing.T) {
	a := NewApp()
	a.OpenPath("../../../testdata/video/pattern.mp4")
	d := a.activeDoc()
	defer d.Close()
	d.video.err = errors.New("No decoder")
	tt := ui.NewTester(a.View, 900, 540)
	clickTitleButton(t, tt, "Document actions")
	if slices.Contains(tt.Menu(), "Open in default player") || hasCommand(a, "view.more") {
		t.Fatal(tt.Menu())
	}
	tt.Key(0, ui.KeyEscape)
	if _, ok := tt.Find("Open in default player"); !ok {
		t.Fatal("missing playback recovery")
	}
	d.video.clip = &slideClip{}
	tt.Frame()
	if _, ok := tt.Find("Open in default player"); ok || !tt.HasText("Close preview") {
		t.Fatal("embedded clip offered external player")
	}
}

func TestMarkdownVideo(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "workspace")
	outside := workspaceFixture(t, dir, "other.mp4", "")
	inside := workspaceFixture(t, root, "media/A B.mp4", "")
	const raw = "# Notes\n\n![demo](../media/A%20B.mp4)\n\n~~~\n![code](other.mp4)\n~~~\n"
	doc := workspaceFixture(t, root, "docs/Notes.md", raw)
	a := NewApp()
	a.OpenFolder(root)
	a.ToggleSidebar()
	a.OpenPath(doc)
	defer a.CloseActiveTab()
	d := a.activeDoc()
	tt := ui.NewTester(a.View, 900, 600)
	tt.Frame()
	m := d.mdImages
	for _, src := range []string{"https://example.org/a.mp4", "//example.org/file.mp4", "file:///tmp/film.mp4", "%2Foutside.mp4", "../../other.mp4", "%2e%2e/%2e%2e/other.mp4", "a.ts", "a.mp4%00", "a.png"} {
		if m.videoPath(src) != "" {
			t.Fatal("accepted", src)
		}
	}
	if err := os.Symlink(outside, filepath.Join(root, "escaped.mp4")); err == nil {
		if _, err := m.resolveVideo("escaped.mp4"); err == nil {
			t.Fatal("followed an escaping symlink")
		}
	}
	resolved, err := m.resolveVideo(m.videoPath("../media/A%20B.mp4"))
	want, _ := filepath.EvalSymlinks(inside)
	if err != nil || resolved != want {
		t.Fatal(resolved, err)
	}
	if !tt.HasText("Play A B.mp4") || d.MDMode != mdReading {
		t.Fatal("video unavailable in reading view")
	}
	clickTitleButton(t, tt, "Edit Markdown")
	for _, mode := range []int{0, 2, 1} {
		d.MDMode = mode
		tt.Frame()
		tt.Frame()
		_, found := tt.Find("Play A B.mp4")
		if found != (mode != 1) || m.preview != nil {
			t.Fatal("video placeholder", mode, tt.Texts())
		}
		if _, ok := tt.Find("Play other.mp4"); ok {
			t.Fatal("video in code fence")
		}
	}
	d.MDMode = 0
	d.Editor.GoTo(editor.Pos{Line: 2, Col: 3})
	tt.Frame()
	if len(d.Editor.Blocks()) != 0 || dirty(d) || d.Editor.Buffer.String() != raw {
		t.Fatal("caret didn't expose intact source")
	}
}

func TestSlideVideoPreview(t *testing.T) {
	a := NewApp()
	a.NewBlank(KindPPT)
	d := a.activeDoc()
	sh, err := d.Deck.InsertImage(0, "poster.png", []byte(samplePNG(t, 64, 48)))
	if err != nil {
		t.Fatal(err)
	}
	sh.VideoPart = "ppt/media/missing.mp4"
	sh.X, sh.Y, sh.W, sh.H = 100, 100, 320, 180
	tt := ui.NewTester(a.View, 1000, 600)
	for _, present := range []bool{false, true} {
		d.Presenting = present
		tt.Frame()
		tt.Frame()
		sidebarClick(t, tt, "Play missing.mp4")
		v := a.activeDoc()
		if v == nil || v.Kind != KindVideo || v.Path != "" || v.canSave() || v.canExport() {
			t.Fatal("invalid slide preview")
		}
		awaitSidebar(t, tt, func() bool { return v.video.err != nil })
		a.activeIdx = 0
		sh.VideoPart = "ppt/media/next.mp4"
		tt.Frame()
		tt.Frame()
		sidebarClick(t, tt, "Play next.mp4")
		if len(a.tabs) != 2 || v.video != nil || a.activeDoc().Title != "next.mp4" {
			t.Fatal("expected one preview per deck")
		}
		sh.VideoPart = "ppt/media/missing.mp4"
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if a.activeDoc() != d || d.Presenting != present || len(a.tabs) != 1 {
			t.Fatal("did not return to slide")
		}
	}
	a.CloseActiveTab()
}
