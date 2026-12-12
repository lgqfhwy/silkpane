// Package markdown implements Markdown AST analysis, outline extraction,
// CJK-aware word counting, and lossless export pipelines powered by yuin/goldmark.
package markdown

import (
	"bytes"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"

	"github.com/lgqfhwy/my_office/internal/core/export"
)

var mdParser = goldmark.New(
	goldmark.WithExtensions(
		extension.GFM,
		extension.Typographer,
	),
)

// Heading represents an entry in the Typora-style document outline sidebar.
type Heading struct {
	Level int
	Text  string
	Line  int // 0-based line number in source
}

// Stats holds CJK-aware document statistics.
type Stats struct {
	Words int
	Chars int
	Lines int
}

// ExtractOutline walks the goldmark AST and extracts headings with exact 0-based line numbers.
func ExtractOutline(src string) []Heading {
	if src == "" {
		return nil
	}
	raw := []byte(src)
	doc := mdParser.Parser().Parse(text.NewReader(raw))

	// Precompute line starts only when headings exist.
	var lineStarts []int
	byteToLine := func(off int) int {
		if lineStarts == nil {
			lineStarts = make([]int, 1, 64)
			lineStarts[0] = 0
			for i := 0; i < len(raw); i++ {
				if raw[i] == '\n' {
					lineStarts = append(lineStarts, i+1)
				}
			}
		}
		lo, hi := 0, len(lineStarts)-1
		for lo < hi {
			mid := (lo + hi + 1) / 2
			if lineStarts[mid] <= off {
				lo = mid
			} else {
				hi = mid - 1
			}
		}
		return lo
	}

	var out []Heading
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		if h, ok := n.(*ast.Heading); ok {
			title := strings.TrimSpace(extractNodeText(h, raw))
			line := 0
			if h.Lines().Len() > 0 {
				line = byteToLine(h.Lines().At(0).Start)
			}
			out = append(out, Heading{
				Level: h.Level,
				Text:  title,
				Line:  line,
			})
			return ast.WalkSkipChildren, nil
		}
		return ast.WalkContinue, nil
	})
	return out
}

// ComputeStats counts words (treating each CJK ideograph as 1 word), runes, and lines.
func ComputeStats(src string) Stats {
	var c WordCounter
	for _, r := range src {
		c.AddRune(r)
	}
	return c.Stats()
}

// WordCounter applies the same counting rules to text arriving in pieces.
type WordCounter struct {
	stats  Stats
	inWord bool
}

func (c *WordCounter) AddRune(r rune) {
	c.stats.Chars++
	if r == '\n' {
		c.stats.Lines++
	}
	if isCJK(r) {
		c.stats.Words++
		c.inWord = false
	} else {
		word := unicode.IsLetter(r) || unicode.IsDigit(r)
		if word && !c.inWord {
			c.stats.Words++
		}
		c.inWord = word
	}
}

func (c *WordCounter) Stats() Stats {
	s := c.stats
	s.Lines++ // Even an empty document has a first line.
	return s
}

func isCJK(r rune) bool {
	return (r >= 0x4E00 && r <= 0x9FFF) ||
		(r >= 0x3400 && r <= 0x4DBF) ||
		(r >= 0x3040 && r <= 0x30FF) ||
		(r >= 0xAC00 && r <= 0xD7AF)
}

// ToHTML converts Markdown source into a clean, Typora-styled standalone HTML document.
func ToHTML(title, src string) (string, error) {
	var body bytes.Buffer
	if err := mdParser.Convert([]byte(src), &body); err != nil {
		return "", err
	}
	var out strings.Builder
	out.WriteString("<!doctype html>\n<html><head><meta charset=\"utf-8\"><title>")
	out.WriteString(htmlEscape(title))
	out.WriteString("</title><style>")
	out.WriteString("body{max-width:740px;margin:48px auto;padding:0 24px;font:16px/1.75 -apple-system,BlinkMacSystemFont,'PingFang SC','Segoe UI',sans-serif;color:#1f2328;background:#fff;}")
	out.WriteString("h1,h2,h3{font-weight:600;line-height:1.35;margin-top:1.6em;}code{background:#f3f4f6;padding:2px 5px;border-radius:4px;font-size:0.9em;}")
	out.WriteString("pre{background:#f6f8fa;padding:14px;border-radius:8px;overflow:auto;}blockquote{margin:1em 0;padding-left:1em;border-left:3px solid #d0d7de;color:#57606a;}")
	out.WriteString("table{border-collapse:collapse;width:100%;margin:1em 0;}th,td{border:1px solid #d0d7de;padding:8px 12px;text-align:left;}th{background:#f6f8fa;}")
	out.WriteString("</style></head><body>\n")
	out.Write(body.Bytes())
	out.WriteString("\n</body></html>")
	return out.String(), nil
}

// ToExportBlocks converts Markdown AST into structured layout blocks for vector PDF or DOCX export.
func ToExportBlocks(src string) []export.Block {
	raw := []byte(src)
	doc := mdParser.Parser().Parse(text.NewReader(raw))
	var blocks []export.Block

	for child := doc.FirstChild(); child != nil; child = child.NextSibling() {
		switch n := child.(type) {
		case *ast.Heading:
			blocks = append(blocks, export.Block{
				Heading: n.Level,
				Text:    strings.TrimSpace(extractNodeText(n, raw)),
				Bold:    true,
			})
		case *ast.Paragraph:
			txt := strings.TrimSpace(extractNodeText(n, raw))
			if txt != "" {
				blocks = append(blocks, export.Block{Text: txt})
			}
		case *ast.FencedCodeBlock:
			var sb strings.Builder
			for i := 0; i < n.Lines().Len(); i++ {
				seg := n.Lines().At(i)
				sb.Write(seg.Value(raw))
			}
			blocks = append(blocks, export.Block{
				Text: strings.TrimRight(sb.String(), "\n"),
				Code: true,
			})
		case *ast.CodeBlock:
			var sb strings.Builder
			for i := 0; i < n.Lines().Len(); i++ {
				seg := n.Lines().At(i)
				sb.Write(seg.Value(raw))
			}
			blocks = append(blocks, export.Block{
				Text: strings.TrimRight(sb.String(), "\n"),
				Code: true,
			})
		case *ast.Blockquote:
			txt := strings.TrimSpace(extractNodeText(n, raw))
			if txt != "" {
				blocks = append(blocks, export.Block{Text: txt, Quote: true})
			}
		case *ast.List:
			idx := 1
			for item := n.FirstChild(); item != nil; item = item.NextSibling() {
				prefix := "•"
				if n.IsOrdered() {
					prefix = string(rune('0'+idx%10)) + "."
					if idx >= 10 {
						prefix = strings.TrimSpace(extractListNum(idx))
					}
				}
				blocks = append(blocks, export.Block{
					List: prefix,
					Text: strings.TrimSpace(extractNodeText(item, raw)),
				})
				idx++
			}
		case *extast.Table:
			var rows [][]string
			for row := n.FirstChild(); row != nil; row = row.NextSibling() {
				var cols []string
				for cell := row.FirstChild(); cell != nil; cell = cell.NextSibling() {
					cols = append(cols, strings.TrimSpace(extractNodeText(cell, raw)))
				}
				if len(cols) > 0 {
					rows = append(rows, cols)
				}
			}
			if len(rows) > 0 {
				blocks = append(blocks, export.Block{Table: rows})
			}
		}
	}
	return blocks
}

func extractListNum(n int) string {
	var buf [16]byte
	i := len(buf)
	buf[i-1] = '.'
	i--
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func extractNodeText(n ast.Node, src []byte) string {
	var sb strings.Builder
	_ = ast.Walk(n, func(cur ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch t := cur.(type) {
		case *ast.Text:
			sb.Write(t.Segment.Value(src))
			if t.SoftLineBreak() || t.HardLineBreak() {
				sb.WriteByte(' ')
			}
		case *ast.CodeSpan:
			for c := t.FirstChild(); c != nil; c = c.NextSibling() {
				if tx, ok := c.(*ast.Text); ok {
					sb.Write(tx.Segment.Value(src))
				}
			}
			return ast.WalkSkipChildren, nil
		case *ast.String:
			sb.Write(t.Value)
		}
		return ast.WalkContinue, nil
	})
	return sb.String()
}

func htmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}
