package shell

import (
	"context"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	uimarkdown "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
)

type markdownThumbnail struct {
	path string
	src  ui.ImageSource
}

// MyGo caches each image URL in Options. All Markdown views share the
// same options until the document changes location or leaves the screen.
type markdownImages struct {
	root, dir string
	ctx       context.Context
	cancel    context.CancelFunc
	options   uimarkdown.Options
	loaded    sync.Map // destination -> markdownThumbnail after successful decoding
	loadMu    sync.Mutex
	pixels    int64
	version   uint64
	source    string
	lines     map[string]string
	preview   *markdownVideo
}

func (a *App) markdownImages(d *TabDoc) *markdownImages {
	dir, root := "", ""
	if d.Path != "" {
		dir = filepath.Dir(d.Path)
		root = dir
		if a.inWorkspace(d.Path) {
			root = a.workspaceRoot
		}
	}
	m := d.mdImages
	if m == nil || m.dir != dir || m.root != root {
		if m != nil {
			m.close()
		}
		m = &markdownImages{root: root, dir: dir, lines: make(map[string]string)}
		m.ctx, m.cancel = context.WithCancel(context.Background())
		m.options.WrapCode = true
		if dir != "" {
			m.options.LoadImage = m.load
		}
		m.options.Block = func(c *ui.Context, md *parser.Document, i int) bool {
			if d.MDMode == mdReading {
				d.markReaderBlock(c, md, i)
			}
			dest := standaloneImage(md, i)
			if rel := m.videoPath(dest); rel != "" {
				m.videoBlock(c, i, rel, a.OpenPath)
				return true
			}
			if dest != "" && d.MDMode == mdReading {
				if loaded, ok := m.loaded.Load(dest); ok {
					thumb := loaded.(markdownThumbnail)
					button := imageButton(c, thumb.path, a.OpenPath)
					button.Children(func() {
						w, h := ui.ImageSize(thumb.src)
						ui.Image(c, thumb.src).AspectRatio(w / h).MaxWidthPercent(100).Radius(4).
							Label(parser.PlainText(md.Inlines(i)[1:]))
					})
					return true
				}
			}
			return false
		}
		d.mdImages = m
	}
	if v := d.Editor.Buffer.Version(); v != m.version {
		m.stopVideo()
		clear(m.lines)
		m.source = ""
		m.version = v
	}
	return m
}

// Resolve only relative URLs. os.Root also checks the final symlink targets.
func (m *markdownImages) localPath(dest string) (string, error) {
	return m.relativePath(dest, pictureExtensions)
}

func (m *markdownImages) relativePath(dest string, extensions []string) (string, error) {
	u, err := url.Parse(dest)
	if m.dir == "" || err != nil || u.Scheme != "" || u.Host != "" || u.User != nil || u.Opaque != "" ||
		strings.HasPrefix(u.Path, "/") || strings.ContainsAny(u.Path, ":\\\x00") || !slices.Contains(extensions, pictureExt(u.Path)) {
		return "", os.ErrNotExist
	}
	path := filepath.Join(m.dir, filepath.FromSlash(u.Path))
	rel, err := filepath.Rel(m.root, path)
	if err != nil || !filepath.IsLocal(rel) {
		return "", os.ErrPermission
	}
	return rel, nil
}

func (m *markdownImages) load(dest string) (ui.ImageSource, error) {
	const maxPixels = 16 << 20 // 64 MiB of RGBA thumbnail pixels
	path, err := m.localPath(dest)
	if err != nil {
		return nil, err
	}
	// MyGo starts a goroutine per destination. Check the remaining budget
	// after waiting, so a long document can't queue unbounded full decodes.
	m.loadMu.Lock()
	defer m.loadMu.Unlock()
	left := maxPixels - m.pixels
	if left < 128*128 || pictureExt(path) == "svg" && left < 512*512 {
		return nil, os.ErrInvalid
	}
	size := min(int(readingWidth*2), int(math.Sqrt(float64(left))))
	src, err := (pictureRequest{path: path, root: m.root, thumbnail: size}).decode(m.ctx)
	if err != nil {
		return nil, err
	}
	w, h := ui.ImageSize(src)
	if w <= 0 || h <= 0 {
		return nil, os.ErrInvalid
	}
	cost := max(int64(w*h), 128*128)
	if _, svg := src.(*ui.SVG); svg {
		cost = 512 * 512
	}
	m.pixels += cost
	m.loaded.Store(dest, markdownThumbnail{filepath.Join(m.root, path), src})
	return src, nil
}

// Only replace a complete, standalone image. Let MyGo parse escaping,
// balanced parentheses, angle-bracket paths and optional link titles.
func (m *markdownImages) destination(line string) string {
	if dest, ok := m.lines[line]; ok {
		return dest
	}
	var dest string
	d := parser.Parse(line)
	if d.Len() == 2 {
		dest = standaloneImage(d, 1)
	}
	m.lines[line] = dest
	return dest
}

func standaloneImage(d *parser.Document, i int) string {
	if d.Block(i).Kind == parser.Paragraph {
		if in := d.Inlines(i); len(in) > 0 && in[0].Kind == parser.Image && in[0].Next == len(in) {
			return in[0].Dest
		}
	}
	return ""
}

func imageButton(c *ui.Context, path string, open func(string)) ui.Element {
	b := ui.ButtonBase(c).KeepFocus().AlignSelf(ui.Start).MaxWidthPercent(100)
	if path == "" {
		return b.Disabled(true)
	}
	b.Cursor(ui.CursorPointer).Label("Open " + filepath.Base(path))
	if b.Clicked() {
		open(path)
	}
	return b
}

func (m *markdownImages) block(i int, line, dest string, open func(string)) editor.Block {
	if rel := m.videoPath(dest); rel != "" {
		return editor.Block{Line: i, Height: 40, Label: "Inline video", Interactive: true, Content: func(c *ui.Context, e ui.Element, _ editor.Block) {
			e.Children(func() { m.videoBlock(c, i, rel, open) })
		}}
	}
	return editor.Block{Line: i, Height: 32, Label: "Inline image", Interactive: true, Content: func(c *ui.Context, e ui.Element, _ editor.Block) {
		e.Children(func() {
			// Let the surrounding button own clicks instead of the nested
			// Markdown view's selection handler.
			var path string
			if loaded, ok := m.loaded.Load(dest); ok {
				path = loaded.(markdownThumbnail).path
			}
			imageButton(c, path, open).Children(func() {
				uimarkdown.View(c, line, &m.options).MaxWidthPercent(100).IgnoreInput(true)
			})
		})
	}}
}
