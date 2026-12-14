package shell

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	uimarkdown "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"

	"github.com/lgqfhwy/silkpane/internal/theme"
)

// The editor prelays out widgets just past the viewport. If one requested
// approximate tokens, cover that line with the next budgeted pass as well.
// Otherwise it can keep requesting an animation frame while idle.
type markdownHighlighter struct {
	editor.Highlighter
	pending int
}

func markdownLanguage(lang *editor.Language) *editor.Language {
	if lang == nil || lang.Tokenizer == nil || lang.Highlighter != nil {
		return lang
	}
	custom := *lang
	custom.Highlighter = func(text editor.Snapshot, _ func()) editor.Highlighter {
		return &markdownHighlighter{Highlighter: editor.NewTokenHighlighter(lang.Tokenizer, text)}
	}
	return &custom
}

func (h *markdownHighlighter) Tokens(line int, text string, dst []editor.Token) ([]editor.Token, bool) {
	tokens, final := h.Highlighter.Tokens(line, text, dst)
	if !final {
		h.pending = max(h.pending, line)
	}
	return tokens, final
}

func (h *markdownHighlighter) Highlight(last int, budget time.Duration) bool {
	ready := h.Highlighter.Highlight(max(last, h.pending), budget)
	if ready {
		h.pending = 0
	}
	return ready
}

// Build line starts in one pass over the same normalized text given to
// the parser. Repeated rope lookups in every block dominated long edits.
type markdownLines struct {
	source string
	starts []int
}

func (t *markdownLines) reset(source string) {
	t.source = source
	t.starts = append(t.starts[:0], 0)
	for i := 0; i < len(source); {
		n := strings.IndexByte(source[i:], '\n')
		if n < 0 {
			break
		}
		i += n + 1
		t.starts = append(t.starts, i)
	}
}
func (t *markdownLines) LineOf(off int) int {
	i, found := slices.BinarySearch(t.starts, off)
	if found {
		return i
	}
	return max(0, i-1)
}
func (t *markdownLines) LineStart(line int) int { return t.starts[line] }
func (t *markdownLines) LineEnd(line int) int {
	if line+1 < len(t.starts) {
		return t.starts[line+1] - 1
	}
	return len(t.source)
}
func (t *markdownLines) Line(line int) string { return t.source[t.LineStart(line):t.LineEnd(line)] }
func (t *markdownLines) LineCount() int       { return len(t.starts) }
func (t *markdownLines) Len() int             { return len(t.source) }

type liveMarkdown struct {
	text         markdownLines
	md           *parser.Document
	selections   []editor.Selection
	rawLines     []bool
	notes        map[int]string
	pal          theme.Palette
	replacements []editor.Replacement
	blocks       []editor.Block
	styles       []editor.LineStyle
	backgrounds  []editor.LineBackground
	inlineCode   []editor.TextBackground
}

func markdownLivePreview(st *editor.State, pal theme.Palette, m *markdownImages, open func(string)) *liveMarkdown {
	if m.live == nil {
		m.live = &liveMarkdown{md: parser.New(parser.Default)}
	}
	p := m.live
	selections := st.Selections()
	if p.selections != nil && pal == p.pal && slices.Equal(selections, p.selections) {
		return p
	}
	// A source revision clears selections. A cursor move only changes decorations.
	if p.selections == nil {
		if m.source == "" {
			m.source = st.Buffer.String()
		}
		p.text.reset(m.source)
		p.md.Set(m.source)
	}
	p.pal, p.selections = pal, selections
	clear(p.replacements)
	clear(p.blocks)
	p.replacements = p.replacements[:0]
	p.blocks = p.blocks[:0]
	p.styles = p.styles[:0]
	p.backgrounds = p.backgrounds[:0]
	p.inlineCode = p.inlineCode[:0]
	clear(p.notes)
	p.decorate(st, m, open)
	st.SetReplacements(p.replacements)
	st.SetBlocks(p.blocks)
	// MyGo rebases styles on edit. Reinstalling identical styles resolves
	// every line through the rope again. Compare in document order first.
	slices.SortStableFunc(p.styles, func(a, b editor.LineStyle) int { return a.Line - b.Line })
	if !slices.Equal(st.LineStyles(), p.styles) {
		st.SetLineStyles(p.styles)
	}
	return p
}

func (p *liveMarkdown) decorate(st *editor.State, m *markdownImages, open func(string)) {
	text := &p.text
	// Resolve whole blocks before decorating lists and quotes. A table
	// owns its complete source range, including any container prefixes.
	p.rawLines = slices.Grow(p.rawLines[:0], text.LineCount())[:text.LineCount()]
	clear(p.rawLines)
	for _, sel := range p.selections {
		p.markRaw(text.LineOf(sel.Start()), text.LineOf(max(sel.Start(), sel.End()-1)))
	}
	for i := 1; i < p.md.Len(); i++ {
		b := p.md.Block(i)
		switch b.Kind {
		case parser.Table, parser.CodeBlock:
			first, last := text.LineOf(b.Start), text.LineOf(b.End)
			active := p.linesActive(first, last)
			if b.Kind == parser.Table {
				if !active {
					p.table(m, first, last)
				}
				p.markRaw(first, last)
			} else {
				p.code(st, i, first, last, active)
			}
		case parser.FootnoteDefinition:
			if id, ok := p.md.Footnote(b.Label()); ok && id == i {
				if p.notes == nil {
					p.notes = make(map[int]string)
				}
				label := "[" + strconv.Itoa(len(p.notes)+1) + "]"
				p.notes[i] = label
				line := text.LineOf(b.Start)
				if k := strings.Index(m.source[b.Start:text.LineEnd(line)], "]:"); k >= 0 && !p.rawLines[line] {
					p.replace(b.Start, b.Start+k+2, label)
				}
			}
		}
	}
	var quotes []int
	for i := 1; i < p.md.Len(); i++ {
		b := p.md.Block(i)
		first := text.LineOf(b.Start)
		switch b.Kind {
		case parser.Quote:
			if quotes == nil {
				quotes = make([]int, text.LineCount())
			}
			p.quote(b, first, quotes)
		case parser.Item:
			if p.rawLines[first] {
				continue
			}
			raw := m.source[b.Start:text.LineEnd(first)]
			if b.Task != parser.NoTask {
				if k := strings.IndexByte(raw, '['); k >= 0 && k+3 <= len(raw) {
					p.replacements = append(p.replacements, mdTaskCheckbox(st, b.Start, b.Start+k+3, b.Task == parser.Checked, p.pal))
				}
			} else if !p.md.Block(b.Parent).Ordered && len(raw) > 0 {
				p.replace(b.Start, b.Start+1, "•")
			}
		case parser.Heading, parser.Paragraph:
			if b.Kind == parser.Heading {
				p.heading(b, first, text.LineOf(b.End))
			}
			nodes := p.md.Inlines(i)
			if b.Kind == parser.Paragraph && b.Parent == 0 {
				for j := range nodes {
					n := &nodes[j]
					if n.Kind != parser.Image || n.Dest == "" {
						continue
					}
					line := text.LineOf(n.Start)
					if p.rawLines[line] || text.LineOf(n.End) != line {
						continue
					}
					raw := strings.TrimSpace(text.Line(line))
					if raw != m.source[n.Start:n.End] {
						continue
					}
					p.replace(n.Start, n.End, "")
					p.blocks = append(p.blocks, m.block(line, raw, n.Dest, open))
				}
			}
			p.inlines(nodes)
		}
	}
}

func (p *liveMarkdown) markRaw(first, last int) {
	for line := first; line <= last; line++ {
		p.rawLines[line] = true
	}
}

func (p *liveMarkdown) table(m *markdownImages, first, last int) {
	start, end := p.text.LineStart(first), p.text.LineEnd(last)
	table := p.md.Source()[start:end]
	p.replace(start, min(end+1, p.text.Len()), "")
	p.blocks = append(p.blocks, editor.Block{
		Line: first, Label: "Markdown Table", Height: float32(last-first)*32 + 12,
		Content: func(c *ui.Context, e ui.Element, _ editor.Block) {
			e.Children(func() { uimarkdown.View(c, table, &m.options).FillWidth().IgnoreInput(true) })
		},
	})
}

// Consume one marker per actual level. A '>' after the last marker in
// a quoted code example belongs to the literal code.
func (p *liveMarkdown) quote(b *parser.Block, first int, consumed []int) {
	src := p.md.Source()
	last := p.text.LineOf(b.End)
	for line := first; line <= last; line++ {
		if p.rawLines[line] {
			continue
		}
		start := max(p.text.LineStart(line), consumed[line])
		if line == first {
			start = b.Start
		}
		end := p.text.LineEnd(line)
		pos := start
		for pos < end && (src[pos] == ' ' || src[pos] == '\t') {
			pos++
		}
		if pos >= end || src[pos] != '>' {
			continue
		}
		pos++
		if pos < end && src[pos] == ' ' {
			pos++
		}
		consumed[line] = pos
		p.replace(start, pos, "│ ")
		if line == first && b.Alert != parser.NoAlert {
			p.replace(pos, end, b.Alert.String())
		}
	}
}

func (p *liveMarkdown) replace(from, to int, with string) {
	if from < to {
		p.replacements = append(p.replacements, editor.Replacement{Start: from, End: to, Text: with})
	}
}

// Selections are half-open. Selecting through a newline does not also
// select the following block. A lone caret can edit at either boundary.
func (p *liveMarkdown) active(start, end int) bool {
	for _, s := range p.selections {
		if s.Start() == s.End() {
			if s.Head >= start && s.Head <= end {
				return true
			}
		} else if s.Start() < end && s.End() > start {
			return true
		}
	}
	return false
}

func (p *liveMarkdown) linesActive(first, last int) bool {
	for _, active := range p.rawLines[first : last+1] {
		if active {
			return true
		}
	}
	return false
}

func (p *liveMarkdown) heading(b *parser.Block, first, last int) {
	font := ui.Font{Size: headingSizes[b.Level-1], Weight: 700}
	for line := first; line <= last; line++ {
		p.styles = append(p.styles, editor.LineStyle{Line: line, Font: font, LineHeight: 1.5})
	}
	src := p.md.Source()
	if p.linesActive(first, last) {
		return
	}
	if b.Start >= b.End || src[b.Start] != '#' {
		// Setext underlines follow the heading's source span.
		if last+1 < p.text.LineCount() && !p.rawLines[last+1] {
			s := strings.TrimSpace(p.text.Line(last + 1))
			if s != "" && strings.Trim(s, "=-") == "" {
				p.replace(p.text.LineStart(last+1), p.text.LineEnd(last+1), "")
			}
		}
		return
	}
	// Only ATX headings have an opening marker. A Setext heading can
	// itself start with a literal hash.
	k := b.Start
	for k < b.End && src[k] == '#' {
		k++
	}
	if k < b.End && src[k] != ' ' && src[k] != '\t' {
		return
	}
	for k < b.End && (src[k] == ' ' || src[k] == '\t') {
		k++
	}
	p.replace(b.Start, k, "")
	p.replace(b.End, p.text.LineEnd(last), "")
}

func (p *liveMarkdown) code(st *editor.State, i, first, last int, active bool) {
	b := p.md.Block(i)
	p.backgrounds = append(p.backgrounds, editor.LineBackground{First: first, Last: last, Color: p.pal.CodeBg})
	for line := first; line <= last; line++ {
		p.styles = append(p.styles, editor.LineStyle{Line: line, Font: ui.Font{Family: "monospace", Size: 14}, LineHeight: 1.6})
	}
	if active {
		p.markRaw(first, last)
		return
	}
	// An unfinished fence can also end when its parent quote or list ends.
	// Require two actual fence lines before hiding anything.
	if !b.Fenced || last-first != p.md.LineCount(i)+1 {
		return
	}
	// Keep every code line in the native editor for wrapping, hit testing,
	// selection, find, undo and editing. Only decorate the two delimiters.
	md, pal := p.md, p.pal
	lang := b.Language()
	if lang == "" {
		lang = "Code"
	}
	p.replacements = append(p.replacements, editor.Replacement{
		Start: b.Start, End: p.text.LineEnd(first), Label: "Code, " + lang, Width: 138, Interactive: true,
		Content: func(c *ui.Context, e ui.Element, r editor.Replacement) {
			e.Row().AlignItems(ui.Center).Gap(10).Padding(0, 6).Children(func() {
				title := ui.ButtonBase(c).KeepFocus().Cursor(ui.CursorText).MaxWidth(76).Clip()
				title.Children(func() { ui.Text(c, lang).NoWrap().FontSize(12).TextColor(pal.TextMuted) })
				if title.Clicked() {
					st.Select(r.End, r.End)
				}
				copyButton := ui.ButtonBase(c).KeepFocus().Label("Copy code").Cursor(ui.CursorPointer).Padding(2, 5).Radius(4)
				if copyButton.Hovered() {
					copyButton.Background(pal.Border)
				}
				copyButton.Children(func() { ui.Text(c, "Copy").FontSize(12).TextColor(pal.TextMuted) })
				if copyButton.Clicked() {
					c.WriteClipboard(md.Lines(i))
					c.Toast("Code copied")
				}
			})
		},
	})
	// A closing line can also carry a quote prefix. Its space already
	// belongs to the quote decoration and must stay outside this range.
	start, end := p.text.LineStart(last), p.text.LineEnd(last)
	src := md.Source()
	if k := strings.IndexByte(src[start:end], src[b.Start]); k >= 0 {
		p.replace(start+k, end, "")
	}
}

func (p *liveMarkdown) inlines(nodes []parser.Inline) {
	src := p.md.Source()
	for i := range nodes {
		n := &nodes[i]
		if n.End <= n.Start || p.active(n.Start, n.End) {
			continue
		}
		switch n.Kind {
		case parser.FootnoteRef:
			if id, ok := p.md.Footnote(n.Text); ok && p.notes[id] != "" {
				p.replace(n.Start, n.End, p.notes[id])
			}
		case parser.Text:
			if raw := src[n.Start:n.End]; raw != n.Text && strings.Contains(raw, "\\") {
				for j := 0; j+1 < len(raw); j++ {
					if raw[j] == '\\' && strings.ContainsRune("!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~", rune(raw[j+1])) {
						p.replace(n.Start+j, n.Start+j+1, "")
						j++
					}
				}
			}
		case parser.Strong, parser.Emphasis, parser.Strikethrough, parser.Link, parser.Image:
			if n.Next > i+1 {
				p.replace(n.Start, nodes[i+1].Start, "")
				p.replace(nodes[n.Next-1].End, n.End, "")
			}
		case parser.Code:
			start, end := n.Start, n.End
			for start < end && src[start] == '`' && src[end-1] == '`' {
				start++
				end--
			}
			if end-start >= 2 && src[start] == ' ' && src[end-1] == ' ' && strings.TrimSpace(n.Text) != "" {
				start++
				end--
			}
			p.replace(n.Start, start, "")
			p.replace(end, n.End, "")
			p.inlineCode = append(p.inlineCode, editor.TextBackground{Start: start, End: end, Color: p.pal.CodeBg})
		}
	}
}
