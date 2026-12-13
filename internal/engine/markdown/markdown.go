// Package markdown implements Markdown AST analysis, outline extraction,
// CJK-aware word counting, and document export.
package markdown

import (
	"bytes"
	"strconv"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"

	"github.com/lgqfhwy/silkpane/internal/core/export"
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

// ExtractOutline uses the preview parser so hidden markup, fences and
// heading levels match the rendered document. Scan each source byte once.
func ExtractOutline(src string) []Heading {
	doc := parser.Parse(src)
	var out []Heading
	line, at := 0, 0
	for i := 1; i < doc.Len(); i++ {
		b := doc.Block(i)
		if b.Kind == parser.Heading {
			line += strings.Count(src[at:b.Start], "\n")
			at = b.Start
			out = append(out, Heading{Level: b.Level, Text: blockText(doc, i), Line: line})
		}
	}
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
	mdParser := goldmark.New(goldmark.WithExtensions(extension.GFM, extension.Typographer))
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
	doc := parser.Parse(src)
	var blocks []export.Block
	for i := range doc.Children(0) {
		b := doc.Block(i)
		switch b.Kind {
		case parser.Heading, parser.Paragraph, parser.Quote:
			text := blockText(doc, i)
			if text != "" {
				blocks = append(blocks, export.Block{Heading: b.Level, Text: text, Bold: b.Kind == parser.Heading, Quote: b.Kind == parser.Quote})
			}
		case parser.CodeBlock, parser.MathBlock:
			blocks = append(blocks, export.Block{Text: strings.TrimRight(doc.Lines(i), "\n"), Code: true})
		case parser.List:
			number := b.Number
			for item := range doc.Children(i) {
				prefix := "•"
				if b.Ordered {
					prefix = strconv.Itoa(number) + "."
					number++
				}
				blocks = append(blocks, export.Block{List: prefix, Text: blockText(doc, item)})
			}
		case parser.Table:
			var table [][]string
			for row := range doc.Children(i) {
				var cells []string
				for cell := range doc.Children(row) {
					cells = append(cells, blockText(doc, cell))
				}
				table = append(table, cells)
			}
			blocks = append(blocks, export.Block{Table: table})
		}
	}
	return blocks
}

// Inline nodes are already in document order, including link captions.
func blockText(doc *parser.Document, i int) string {
	var out strings.Builder
	for j := i; j < doc.Block(i).Next; j++ {
		switch doc.Block(j).Kind {
		case parser.Heading, parser.Paragraph, parser.TableCell:
			if out.Len() > 0 {
				out.WriteByte(' ')
			}
			for _, in := range doc.Inlines(j) {
				switch in.Kind {
				case parser.LineBreak, parser.SoftBreak:
					out.WriteByte(' ')
				case parser.HTML:
					continue
				default:
					out.WriteString(in.Text)
				}
			}
		case parser.CodeBlock, parser.MathBlock:
			out.WriteString(doc.Lines(j))
		}
	}
	return strings.TrimSpace(out.String())
}

func htmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}
