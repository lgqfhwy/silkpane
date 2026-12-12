package word

import (
	"fmt"
	"path"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"

	"github.com/lgqfhwy/my_office/internal/core/ooxml"
)

type sourceBlock struct {
	node *element
	rows []richtext.Paragraph
}
type documentSource struct {
	root, body *element
	containers []*element
	blocks     map[string]*sourceBlock
	baseline   richtext.Text
	inlines    map[*element][]richtext.Run
	paragraphs map[*element]richtext.Paragraph
}
type reader struct {
	*parts
	images     map[string]*richtext.Attachment
	styles     map[string]*element
	sourceRuns map[*element][]richtext.Run
	paragraphs map[*element]richtext.Paragraph
}

func openFromPackage(pkg *ooxml.Package, filename string) (*Document, error) {
	data, err := pkg.ReadPart("word/document.xml")
	if err != nil {
		return nil, err
	}
	parts, err := openParts(pkg)
	if err != nil {
		return nil, err
	}
	r := reader{parts: parts, images: map[string]*richtext.Attachment{}, styles: map[string]*element{}, sourceRuns: map[*element][]richtext.Run{}, paragraphs: map[*element]richtext.Paragraph{}}
	if pkg.HasPart(parts.stylePath) {
		styles, err := loadPart(pkg, parts.stylePath, "")
		if err != nil {
			return nil, err
		}
		for _, s := range styles.root.kids {
			if s.Name.Local == "style" {
				r.styles[s.attr("styleId")] = s
			}
		}
	}
	return r.parseDocumentXML(string(data), filename)
}

func (r *reader) parseDocumentXML(data, filename string) (*Document, error) {
	root, err := readXML(data)
	if err != nil {
		return nil, err
	}
	body := root.child("body")
	if body == nil || root.Name.Space != wNS {
		return nil, fmt.Errorf("word: missing WordprocessingML body")
	}
	src := &documentSource{root: root, body: body, blocks: map[string]*sourceBlock{}, inlines: r.sourceRuns, paragraphs: r.paragraphs}
	var paras []richtext.Paragraph
	var visit func(*element)
	visit = func(parent *element) {
		for _, n := range parent.kids {
			if n.Name.Space != wNS {
				continue
			}
			switch n.Name.Local {
			case "sdt", "sdtContent", "customXml", "ins":
				visit(n)
				src.containers = append(src.containers, n)
				continue
			}
			var rows []richtext.Paragraph
			switch n.Name.Local {
			case "p":
				rows = []richtext.Paragraph{r.paragraph(n)}
			case "tbl":
				rows = r.table(n)
			default:
				continue
			}
			block := &sourceBlock{node: n, rows: rows}
			for i := range rows {
				rows[i].Runs = canonical(rows[i].Runs)
				id := fmt.Sprintf("word-%d-%d", n.start, i)
				rows[i].Style.ID = id
				src.blocks[id] = block
			}
			paras = append(paras, rows...)
		}
	}
	visit(body)
	src.baseline = richtext.TextOf(paras...)
	return &Document{Pkg: r.pkg, Path: filename, Text: src.baseline, RawSectPr: body.child("sectPr").xml(), source: src}, nil
}

func (r *reader) paragraph(n *element) richtext.Paragraph {
	var p richtext.Paragraph
	pp := n.child("pPr")
	styleID := pp.child("pStyle").attr("val")
	style := r.styles[styleID]
	name := strings.ToLower(strings.ReplaceAll(styleID, " ", ""))
	for _, s := range []string{name, strings.ToLower(strings.ReplaceAll(style.child("name").attr("val"), " ", ""))} {
		switch {
		case strings.HasPrefix(s, "heading"):
			p.Style.Heading = number(strings.TrimPrefix(s, "heading"))
		case s == "title" || s == "1":
			p.Style.Heading = 1
		case s == "subtitle" || s == "2":
			p.Style.Heading = 2
		case len(s) == 1 && s >= "3" && s <= "6":
			p.Style.Heading = number(s)
		case strings.Contains(s, "quote"):
			p.Style.Quote = true
		case strings.Contains(s, "code"):
			p.Style.CodeBlock = true
		}
	}
	for _, props := range []*element{style.child("pPr"), pp} {
		if lvl := props.child("outlineLvl"); lvl != nil {
			level := number(lvl.attr("val"))
			if level < 6 {
				p.Style.Heading = level + 1
			}
		}
		if np := props.child("numPr"); np != nil {
			id, level := np.child("numId").attr("val"), np.child("ilvl").attr("val")
			m := r.marker(id, level)
			p.Style.List, p.Style.Checked, p.Style.Indent = m.kind, m.checked, number(level)
		}
		if ind := props.child("ind"); ind != nil && (props == pp || !p.Style.Quote) {
			left := ind.attr("left")
			if left == "" {
				left = ind.attr("start")
			}
			if left != "" {
				p.Style.Indent = max(0, (number(left)+360)/720)
			}
		}
		if jc := props.child("jc"); jc != nil {
			p.Style.Align = alignment(jc.attr("val"))
		}
	}
	if p.Style.CodeBlock && pp.child("pBdr").child("left") != nil {
		p.Style.Quote = true
	}
	r.inlines(n, "", &p)
	r.paragraphs[n] = p
	return p
}

func alignment(val string) ui.Align {
	switch val {
	case "center":
		return ui.Center
	case "right", "end":
		return ui.End
	case "both", "distribute":
		return ui.Stretch
	}
	return ui.Start
}

const checkboxNS = "http://schemas.microsoft.com/office/word/2010/wordml"

func (r *reader) inlines(n *element, link string, p *richtext.Paragraph) {
	for _, c := range n.kids {
		if c.Name.Space != wNS {
			continue
		}
		start := len(p.Runs)
		switch c.Name.Local {
		case "r":
			a := attributes(c.child("rPr"))
			a.Link = link
			for _, item := range c.kids {
				if item.Name.Space != wNS {
					continue
				}
				s := ""
				attrs := a
				switch item.Name.Local {
				case "t":
					s = item.text
				case "tab":
					s = "\t"
				case "br", "cr":
					s = string(richtext.CellLineBreak)
				case "noBreakHyphen":
					s = "‑"
				case "drawing":
					if att := r.drawing(item); att != nil {
						attrs.Attachment = att
						s = string(richtext.ObjectReplacement)
					}
				}
				if s != "" {
					p.Runs = append(p.Runs, richtext.Run{Text: s, Attributes: attrs})
					r.sourceRuns[item] = p.Runs[len(p.Runs)-1:]
				}
			}
		case "hyperlink":
			target := r.byID[c.attr("id")].target
			if target == "" && c.attr("anchor") != "" {
				target = "#" + c.attr("anchor")
			}
			r.inlines(c, target, p)
		case "sdt":
			if cb := c.child("sdtPr").find(checkboxNS, "checkbox"); cb != nil {
				p.Style.List = richtext.Tasks
				p.Style.Checked = enabled(cb.child("checked"))
				continue
			}
			if content := c.child("sdtContent"); content != nil {
				r.inlines(content, link, p)
				r.sourceRuns[content] = p.Runs[start:]
			}
		case "ins", "smartTag", "fldSimple", "customXml":
			r.inlines(c, link, p)
		}
		if len(p.Runs) > start {
			r.sourceRuns[c] = p.Runs[start:]
		}
	}
}

func enabled(n *element) bool {
	if n == nil {
		return false
	}
	switch n.attr("val") {
	case "false", "0", "off", "none":
		return false
	}
	return true
}

var highlights = map[string]string{
	"black": "000000", "blue": "0000FF", "cyan": "00FFFF", "green": "00FF00", "magenta": "FF00FF", "red": "FF0000", "yellow": "FFFF00", "white": "FFFFFF", "darkBlue": "000080", "darkCyan": "008080", "darkGreen": "008000", "darkMagenta": "800080", "darkRed": "800000", "darkYellow": "808000", "darkGray": "808080", "lightGray": "C0C0C0",
}

func attributes(n *element) richtext.Attributes {
	var a richtext.Attributes
	if enabled(n.child("b")) {
		a.Weight = 700
	}
	a.Italic = enabled(n.child("i"))
	a.Underline = enabled(n.child("u"))
	a.Strikethrough = enabled(n.child("strike")) || enabled(n.child("dstrike"))
	a.Font = n.child("rFonts").attr("ascii")
	a.Code = monospace(a.Font)
	a.Size = float32(number(n.child("sz").attr("val"))) * 2 / 3 // half-points to 96-DPI DIPs
	a.Color, _ = parseHexColor(n.child("color").attr("val"))
	a.Background, _ = parseHexColor(n.child("shd").attr("fill"))
	if c, ok := parseHexColor(highlights[n.child("highlight").attr("val")]); ok {
		a.Background = c
	}
	return a
}

func (r *reader) drawing(n *element) *richtext.Attachment {
	blip := n.find(aNS, "blip")
	id := blip.attr("embed")
	if id == "" {
		if rel := r.byID[blip.attr("link")]; rel.kind == relNS+"/image" && rel.mode == "External" {
			return imagePlacement(n, richtext.Attachment{URL: rel.target, Name: path.Base(rel.target)})
		}
	}
	rel := r.byID[id]
	if rel.kind != relNS+"/image" || rel.mode == "External" {
		return nil
	}
	part := partPath(rel.target)
	base, ok := r.images[part]
	if !ok {
		if b, err := r.pkg.ReadPart(part); err == nil {
			base, _ = NewImageAttachment(path.Base(part), b)
		}
		if base != nil {
			base.Data.(*ImageData).Part = part
		}
		r.images[part] = base
	}
	if base == nil {
		return nil
	}
	return imagePlacement(n, *base)
}

func imagePlacement(n *element, a richtext.Attachment) *richtext.Attachment {
	ex := n.find(wpNS, "extent")
	w, _ := strconv.ParseInt(ex.attr("cx"), 10, 64)
	h, _ := strconv.ParseInt(ex.attr("cy"), 10, 64)
	if w > 0 && h > 0 {
		a.Width = float32(w) / 9525
		a.Height = float32(h) / 9525
	}
	if name := n.find(wpNS, "docPr").attr("descr"); name != "" {
		a.Name = name
	}
	return &a
}

func (r *reader) table(n *element) []richtext.Paragraph {
	var rows []richtext.Paragraph
	cols := ""
	for _, tr := range n.kids {
		if tr.Name.Local != "tr" || tr.Name.Space != wNS {
			continue
		}
		row := richtext.Paragraph{Style: richtext.ParagraphStyle{Row: richtext.BodyRow}}
		if len(rows) == 0 {
			row.Style.Row = richtext.HeaderRow
		}
		count := 0
		for _, tc := range tr.kids {
			if tc.Name.Local != "tc" || tc.Name.Space != wNS {
				continue
			}
			if count > 0 {
				row.Runs = append(row.Runs, richtext.Run{Text: string(richtext.CellSeparator)})
			}
			first := true
			align := byte('-')
			for _, n := range tc.kids {
				if n.Name.Local != "p" || n.Name.Space != wNS {
					continue
				}
				p := r.paragraph(n)
				if first {
					switch p.Style.Align {
					case ui.Center:
						align = 'c'
					case ui.End:
						align = 'r'
					default:
						if n.child("pPr").child("jc") != nil {
							align = 'l'
						}
					}
				} else {
					row.Runs = append(row.Runs, richtext.Run{Text: string(richtext.CellLineBreak)})
				}
				first = false
				for _, run := range p.Runs {
					run.Text = strings.ReplaceAll(run.Text, "\t", "    ")
					row.Runs = append(row.Runs, run)
				}
			}
			if count >= len(cols) {
				cols += string(align)
			}
			count++
		}
		rows = append(rows, row)
	}
	for i := range rows {
		rows[i].Style.Columns = cols
	}
	return rows
}

func monospace(font string) bool {
	f := strings.ToLower(font)
	return strings.Contains(f, "mono") || strings.Contains(f, "courier") || strings.Contains(f, "consolas")
}
