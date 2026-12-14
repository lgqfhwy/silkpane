package shell

import (
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	uimarkdown "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/lgqfhwy/silkpane/internal/theme"
)

// Both layouts use the same source buffer. A rendered paragraph, table or
// image can occupy a very different amount of space from its source lines.
type markdownBlockPosition struct {
	offset int
	top    float32
}

type markdownPosition struct {
	blocks        []markdownBlockPosition
	origin        float32
	width, height float32
	windowed      bool
	restore       bool
	y, maxY       float32
}

func (d *TabDoc) setMarkdownReading(reading bool) {
	d.Editor.ReadOnly = reading
	d.MDMode = mdLive
	if reading {
		d.MDMode = mdReading
	} else {
		d.findOpen, d.findFocus = false, false
	}
}

func (d *TabDoc) toggleMarkdownReading() {
	p := &d.mdPosition
	p.y, p.maxY = d.pageScroll.Y, d.pageScroll.MaxY
	if d.MDMode == mdSplit {
		p.y = float32(d.Editor.ScrollY())
		p.maxY = float32(d.Editor.LineTop(d.Editor.Buffer.LineCount()) - d.Editor.ViewportHeight())
	}
	p.restore = d.MDMode == mdReading || p.y > 0
	d.pageScroll.Y = p.y
	d.setMarkdownReading(d.MDMode != mdReading)
}

func centeredMarkdown(c *ui.Context, d *TabDoc, pal theme.Palette, content func(*ui.Context, float32)) {
	scroll := ui.Scroll(c).Height(0).Grow(1).FillWidth().AlignItems(ui.Center).Background(pal.PaperBg)
	viewport := scroll.Bounds()
	scroll.Children(func() {
		col := ui.Column(c).FillWidth().MaxWidth(readingWidth+72).Shrink(0).Padding(24, 36, 100, 36)
		bounds := col.Bounds()
		pos := &d.mdPosition
		pos.origin = bounds.Y
		// Selection and copying need the entire native text tree. Only
		// substitute previously measured blocks while the reader is unfocused.
		pos.windowed = d.MDMode == mdReading && !col.FocusWithin() && !pos.restore &&
			bounds.W > 0 && pos.width == bounds.W && viewport.H > 0 && d.mdImages != nil && d.mdImages.version == d.Editor.Buffer.Version()
		pos.width, pos.height = bounds.W, viewport.H
		col.Children(func() { content(c, max(0, viewport.H-24-100)) })
	})
	// Bounds and scroll extents describe the last committed layout. Wait for
	// the destination view to have its own metrics before translating offsets.
	if viewport.W == 0 {
		c.Invalidate()
	} else if d.mdPosition.restore {
		d.restoreMarkdownPosition(viewport.H)
	}
	scroll.TrackScroll(&d.pageScroll)
}

func (a *App) renderMarkdownReader(c *ui.Context, d *TabDoc, pal theme.Palette) {
	d.mdPosition.blocks = d.mdPosition.blocks[:0]
	centeredMarkdown(c.Key(pageScrollKey{"md-reader", d.ID}), d, pal, func(c *ui.Context, _ float32) {
		a.renderedMarkdown(c, d).Label("Markdown reader")
	})
	a.officeFind(c, d, pal)
}

// Use the same typography and cached source for reading and split preview.
func (a *App) renderedMarkdown(c *ui.Context, d *TabDoc) ui.Element {
	m := a.markdownImages(d)
	if m.options.Theme == nil {
		t := uimarkdown.DefaultTheme(c.Theme())
		t.FontSize, t.LineHeight, t.Font = bodySize, leading, "sans-serif"
		for i, size := range headingSizes {
			t.Headings[i].Size = size / bodySize
			t.Headings[i].Rule = false
		}
		m.options.Theme = t
	}
	if m.source == "" {
		m.source = d.Editor.Buffer.String()
	}
	return uimarkdown.View(c, m.source, &m.options).FillWidth()
}

// MyGo supplies the source offsets to its block hook. An absolute marker
// measures the block without changing wrapping, selection or pointer input.
func (d *TabDoc) markReaderBlock(c *ui.Context, md *parser.Document, i int) bool {
	b := md.Block(i)
	if b.Parent != 0 && b.Kind != parser.Heading {
		return false
	}
	mark := ui.Box(c).IgnoreInput(true)
	p := &d.mdPosition
	rect := mark.Bounds()
	top := rect.Y - p.origin - 24
	p.blocks = append(p.blocks, markdownBlockPosition{b.Start, top})
	// Leave a viewport of overscan on each side and keep the same
	// block in the flow. Unknown heights and media are always laid out.
	if p.windowed && md.Len() > 300 && b.Parent == 0 && rect.H > 0 &&
		(top+rect.H < d.pageScroll.Y-p.height || top > d.pageScroll.Y+2*p.height) &&
		canDeferMarkdownBlock(md, i) {
		mark.Height(rect.H).Shrink(0)
		return true
	}
	mark.Absolute().Top(0).Bottom(0).Left(-9).Width(3)
	if d.findOpen && d.matchCount > 0 {
		if offset := d.Editor.Cursor(); offset >= b.Start && offset < b.End {
			mark.Background(c.Theme().Accent).Radius(1.5)
		}
	}
	return false
}

// Keep nested headings, asynchronous media and footnotes in the tree.
func canDeferMarkdownBlock(md *parser.Document, i int) bool {
	b := md.Block(i)
	switch b.Kind {
	case parser.CodeBlock:
		return true
	case parser.Heading, parser.Paragraph, parser.List:
		for j := i + 1; j < b.Next; j++ {
			if md.Block(j).Kind == parser.Heading {
				return false
			}
		}
		return !strings.ContainsAny(md.Source()[b.Start:b.End], "!^")
	}
	return false
}

// Use the rendered block containing the top of the viewport as the anchor.
// Only the mode switch needs to look up the editor's source line geometry.
func (d *TabDoc) restoreMarkdownPosition(height float32) {
	p, st := &d.mdPosition, d.Editor
	p.restore = false
	reading := d.MDMode == mdReading
	point := func(i int) (float32, float32) {
		if i == len(p.blocks) {
			return p.maxY, d.pageScroll.MaxY
		}
		b := p.blocks[i]
		top := float32(st.LineTop(st.Buffer.Pos(b.offset).Line))
		if reading {
			return top, b.top
		}
		return b.top, top
	}
	n := len(p.blocks)
	i := sort.Search(n, func(i int) bool { y, _ := point(i); return y > p.y })
	var a, b float32
	if i > 0 {
		a, b = point(i - 1)
	}
	x, y := point(i)
	target := b + (p.y-a)*(y-b)/max(1, x-a)
	if p.y <= 0 {
		target = 0
	} else if p.y >= p.maxY {
		target = d.pageScroll.MaxY
	}
	target = max(0, min(target, d.pageScroll.MaxY))
	d.pageScroll.Y = target
	if !reading {
		// Do not type at a stale caret far outside the page just being read.
		caret, ok := st.Rect(st.Cursor())
		if !ok || caret.Y+24 < target || caret.Y+24+caret.H > target+height {
			line := sort.Search(st.Buffer.LineCount(), func(i int) bool { return float32(st.LineTop(i)) >= target })
			off := st.Buffer.Offset(editor.Pos{Line: min(line, st.Buffer.LineCount()-1)})
			st.Select(off, off)
		}
	}
}

func (d *TabDoc) revealMarkdownLine(line int) {
	off := d.Editor.Buffer.Offset(editor.Pos{Line: line})
	d.revealMarkdownOffset(off)
}

func (d *TabDoc) revealMarkdownOffset(off int) {
	d.Editor.Select(off, off)
	d.mdPosition.restore = false
	blocks := d.mdPosition.blocks
	i := sort.Search(len(blocks), func(i int) bool { return blocks[i].offset > off })
	if i > 0 {
		d.pageScroll.Y = blocks[i-1].top
	}
}
