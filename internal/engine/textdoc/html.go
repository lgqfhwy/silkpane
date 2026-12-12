package textdoc

import (
	"strings"

	"golang.org/x/net/html"

	"github.com/lgqfhwy/my_office/internal/core/export"
)

// HTMLBlock is a clean native layout block parsed from HTML5 without any browser engine.
type HTMLBlock struct {
	Kind    string // "heading", "paragraph", "code", "quote", "list", "table", "hr"
	Level   int    // heading level 1..6
	Text    string
	Href    string
	Items   []string
	Ordered bool
	Table   [][]string
}

// ParseHTML parses HTML5 source using Go's official golang.org/x/net/html parser
// into lightweight native blocks for instant zero-browser preview and export.
func ParseHTML(src string) (title string, blocks []HTMLBlock) {
	doc, err := html.Parse(strings.NewReader(src))
	if err != nil {
		return "", []HTMLBlock{{Kind: "paragraph", Text: src}}
	}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			tag := strings.ToLower(n.Data)
			switch tag {
			case "script", "style", "noscript", "head":
				if tag == "head" {
					for c := n.FirstChild; c != nil; c = c.NextSibling {
						if c.Type == html.ElementNode && strings.ToLower(c.Data) == "title" {
							title = strings.TrimSpace(innerText(c))
						}
					}
				}
				return
			case "h1", "h2", "h3", "h4", "h5", "h6":
				lvl := int(tag[1] - '0')
				txt := collapseSpaces(innerText(n))
				if txt != "" {
					blocks = append(blocks, HTMLBlock{Kind: "heading", Level: lvl, Text: txt})
				}
				return
			case "p":
				txt := collapseSpaces(innerText(n))
				if txt != "" {
					blocks = append(blocks, HTMLBlock{Kind: "paragraph", Text: txt})
				}
				return
			case "pre":
				txt := strings.TrimRight(innerTextRaw(n), "\n")
				if txt != "" {
					blocks = append(blocks, HTMLBlock{Kind: "code", Text: txt})
				}
				return
			case "blockquote":
				txt := collapseSpaces(innerText(n))
				if txt != "" {
					blocks = append(blocks, HTMLBlock{Kind: "quote", Text: txt})
				}
				return
			case "ul", "ol":
				var items []string
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					if c.Type == html.ElementNode && strings.ToLower(c.Data) == "li" {
						if t := collapseSpaces(innerText(c)); t != "" {
							items = append(items, t)
						}
					}
				}
				if len(items) > 0 {
					blocks = append(blocks, HTMLBlock{Kind: "list", Items: items, Ordered: tag == "ol"})
				}
				return
			case "table":
				rows := extractHTMLTable(n)
				if len(rows) > 0 {
					blocks = append(blocks, HTMLBlock{Kind: "table", Table: rows})
				}
				return
			case "hr":
				blocks = append(blocks, HTMLBlock{Kind: "hr"})
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return title, blocks
}

// HTMLToMarkdown converts an HTML document cleanly into Markdown.
func HTMLToMarkdown(src string) string {
	_, blocks := ParseHTML(src)
	var sb strings.Builder
	for i, b := range blocks {
		if i > 0 {
			sb.WriteString("\n")
		}
		switch b.Kind {
		case "heading":
			sb.WriteString(strings.Repeat("#", max(1, min(6, b.Level))))
			sb.WriteString(" ")
			sb.WriteString(b.Text)
			sb.WriteString("\n")
		case "paragraph":
			sb.WriteString(b.Text)
			sb.WriteString("\n")
		case "code":
			sb.WriteString("```\n")
			sb.WriteString(b.Text)
			sb.WriteString("\n```\n")
		case "quote":
			sb.WriteString("> ")
			sb.WriteString(b.Text)
			sb.WriteString("\n")
		case "list":
			for idx, it := range b.Items {
				if b.Ordered {
					sb.WriteString(strings.TrimSpace(intToDot(idx+1)) + " " + it + "\n")
				} else {
					sb.WriteString("- " + it + "\n")
				}
			}
		case "table":
			for ri, row := range b.Table {
				sb.WriteString("| " + strings.Join(row, " | ") + " |\n")
				if ri == 0 {
					sep := make([]string, len(row))
					for ci := range sep {
						sep[ci] = "---"
					}
					sb.WriteString("| " + strings.Join(sep, " | ") + " |\n")
				}
			}
		case "hr":
			sb.WriteString("---\n")
		}
	}
	return strings.TrimSpace(sb.String()) + "\n"
}

// HTMLToExportBlocks converts HTML blocks into vector PDF export blocks.
func HTMLToExportBlocks(src string) []export.Block {
	_, blocks := ParseHTML(src)
	out := make([]export.Block, 0, len(blocks))
	for _, b := range blocks {
		switch b.Kind {
		case "heading":
			out = append(out, export.Block{Heading: b.Level, Text: b.Text, Bold: true})
		case "paragraph":
			out = append(out, export.Block{Text: b.Text})
		case "code":
			out = append(out, export.Block{Text: b.Text, Code: true})
		case "quote":
			out = append(out, export.Block{Text: b.Text, Quote: true})
		case "list":
			for idx, it := range b.Items {
				pref := "•"
				if b.Ordered {
					pref = intToDot(idx + 1)
				}
				out = append(out, export.Block{List: pref, Text: it})
			}
		case "table":
			out = append(out, export.Block{Table: b.Table})
		}
	}
	return out
}

func extractHTMLTable(tbl *html.Node) [][]string {
	var rows [][]string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && strings.ToLower(n.Data) == "tr" {
			var row []string
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type == html.ElementNode {
					t := strings.ToLower(c.Data)
					if t == "td" || t == "th" {
						row = append(row, collapseSpaces(innerText(c)))
					}
				}
			}
			if len(row) > 0 {
				rows = append(rows, row)
			}
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(tbl)
	return rows
}

func innerText(n *html.Node) string {
	var sb strings.Builder
	var walk func(*html.Node)
	walk = func(cur *html.Node) {
		if cur.Type == html.ElementNode {
			t := strings.ToLower(cur.Data)
			if t == "script" || t == "style" {
				return
			}
			if t == "br" {
				sb.WriteByte(' ')
				return
			}
		}
		if cur.Type == html.TextNode {
			sb.WriteString(cur.Data)
		}
		for c := cur.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return sb.String()
}

func innerTextRaw(n *html.Node) string {
	var sb strings.Builder
	var walk func(*html.Node)
	walk = func(cur *html.Node) {
		if cur.Type == html.TextNode {
			sb.WriteString(cur.Data)
		}
		for c := cur.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return sb.String()
}

func collapseSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func intToDot(n int) string {
	var buf [16]byte
	i := len(buf) - 1
	buf[i] = '.'
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
