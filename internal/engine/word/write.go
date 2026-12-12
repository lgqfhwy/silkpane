package word

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"

	"github.com/lgqfhwy/my_office/internal/core/ooxml"
)

const documentPart = "word/document.xml"
const defaultSection = `<w:sectPr><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440" w:header="720" w:footer="720" w:gutter="0"/></w:sectPr>`

type writer struct {
	*parts
	drawingID int
	source    *documentSource
	media     map[*ImageData]string
	err       error
}

func (d *Document) SaveDOCX(filename string) error {
	pkg := ooxml.NewPackage()
	if d.Pkg != nil {
		pkg = d.Pkg.Fork()
	}
	if d.source != nil && d.Text.Equal(d.source.baseline) && d.RawSectPr == d.source.body.child("sectPr").xml() {
		raw := d.source.root.raw
		if current, _ := pkg.ReadPart(documentPart); string(current) != raw {
			pkg.SetPart(documentPart, []byte(raw))
		}
	} else {
		p, err := openParts(pkg)
		if err != nil {
			return err
		}
		w := writer{parts: p, source: d.source, media: map[*ImageData]string{}}
		if d.source != nil {
			w.reserveDrawings(d.source.root)
		}
		data := w.buildDocumentXML(d)
		if w.err != nil {
			return w.err
		}
		pkg.SetPart(documentPart, []byte(data))
		if !pkg.HasPart("_rels/.rels") {
			pkg.SetPart("_rels/.rels", []byte(defaultDocxRootRels))
		}
		if err := p.save(data); err != nil {
			return err
		}
	}
	if err := pkg.Save(filename); err != nil {
		return err
	}
	d.Pkg, d.Path, d.Dirty = pkg, filename, false
	return nil
}

func (w *writer) reserveDrawings(n *element) {
	if n.Name.Local == "docPr" && n.Name.Space == wpNS {
		w.drawingID = max(w.drawingID, number(n.attr("id")))
	}
	for _, c := range n.kids {
		w.reserveDrawings(c)
	}
}

func equalRows(a, b []richtext.Paragraph) bool {
	return slices.EqualFunc(a, b, func(p, q richtext.Paragraph) bool { return p.Style == q.Style && slices.Equal(p.Runs, q.Runs) })
}

func (w *writer) buildDocumentXML(d *Document) string {
	var paras []richtext.Paragraph
	for _, p := range d.Text.Paragraphs() {
		paras = append(paras, p)
	}
	var pending strings.Builder
	edits := map[*element]string{}
	src := d.source
	if src != nil {
		for _, b := range src.blocks {
			edits[b.node] = ""
		}
	}
	lastAnchor := -1
	for i := 0; i < len(paras); {
		j := i + 1
		if paras[i].Style.Row != richtext.NoRow {
			for j < len(paras) && paras[j].Style.Row == richtext.BodyRow {
				j++
			}
		}
		rows := paras[i:j]
		var original *sourceBlock
		if src != nil {
			original = src.blocks[rows[0].Style.ID]
		}
		switch {
		case original != nil && equalRows(original.rows, rows):
			pending.WriteString(original.node.xml())
		case rows[0].Style.Row != richtext.NoRow:
			pending.WriteString(w.table(rows, original))
		case original != nil && original.node.Name.Local == "p":
			pending.WriteString(w.editParagraph(original.node, original.rows[0], rows[0]))
		default:
			pending.WriteString(w.paragraph(rows[0]))
		}
		if original != nil && original.node.start > lastAnchor {
			lastAnchor = original.node.start
			edits[original.node] = pending.String()
			pending.Reset()
		}
		i = j
	}
	if src == nil {
		section := d.RawSectPr
		if section == "" {
			section = defaultSection
		}
		return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:document xmlns:w="` + wNS + `" xmlns:r="` + relNS + `"><w:body>` + pending.String() + section + "</w:body></w:document>"
	}
	if sect := src.body.child("sectPr"); sect != nil {
		edits[sect] = pending.String() + d.RawSectPr
		pending.Reset()
	} else {
		pending.WriteString(d.RawSectPr)
	}
	for _, n := range src.containers {
		edits[n] = n.rewrite(edits, "")
	}
	body := src.body.rewrite(edits, pending.String())
	// Generated markup also works inside documents that use other prefixes.
	root := src.root
	raw := root.rewrite(map[*element]string{src.body: body}, "")
	for _, ns := range [][2]string{{"w", wNS}, {"r", relNS}} {
		declared := false
		for _, a := range root.Attr {
			if a.Name.Space == "xmlns" && a.Name.Local == ns[0] {
				declared = true
				break
			}
		}
		if !declared {
			at := 1 + len(root.tag())
			raw = raw[:at] + ` xmlns:` + ns[0] + `="` + ns[1] + `"` + raw[at:]
		}
	}
	return root.raw[:root.start] + raw + root.raw[root.end:]
}

func (w *writer) paragraph(p richtext.Paragraph) string {
	return "<w:p>" + w.paragraphProps(p.Style, "") + w.runs(p.Runs, false) + "</w:p>"
}

func (w *writer) paragraphProps(s richtext.ParagraphStyle, listID string) string {
	var b strings.Builder
	switch {
	case s.CodeBlock:
		b.WriteString(prop("pStyle", "Code"))
	case s.Quote:
		b.WriteString(prop("pStyle", "Quote"))
	case s.Heading > 0:
		b.WriteString(prop("pStyle", fmt.Sprint("Heading", s.Heading)))
	}
	if s.List != richtext.NoList {
		if listID == "" {
			listID = w.listID(s)
		}
		b.WriteString("<w:numPr>" + prop("ilvl", strconv.Itoa(s.Indent)) + prop("numId", listID) + "</w:numPr>")
	}
	if s.CodeBlock && s.Quote {
		b.WriteString(`<w:pBdr><w:left w:val="single" w:sz="12" w:color="CBD5E1"/></w:pBdr>`)
	}
	if s.Indent > 0 {
		fmt.Fprintf(&b, `<w:ind w:left="%d"/>`, s.Indent*720)
	}
	switch s.Align {
	case ui.Center:
		b.WriteString(prop("jc", "center"))
	case ui.End:
		b.WriteString(prop("jc", "right"))
	case ui.Stretch:
		b.WriteString(prop("jc", "both"))
	default:
		b.WriteString(prop("jc", "left"))
	}
	if s.Heading > 0 {
		b.WriteString(prop("outlineLvl", strconv.Itoa(s.Heading-1)))
	}
	return "<w:pPr>" + b.String() + "</w:pPr>"
}

func colorHex(c ui.Color) string { return fmt.Sprintf("%02X%02X%02X", c.R, c.G, c.B) }
func runProps(a richtext.Attributes, header bool) string {
	var b strings.Builder
	font := a.Font
	if a.Code && !monospace(font) {
		font = "Courier New"
	}
	if font != "" {
		f := escape(font)
		b.WriteString(`<w:rFonts w:ascii="` + f + `" w:hAnsi="` + f + `"/>`)
	}
	if a.Bold() || header {
		b.WriteString("<w:b/>")
	}
	if a.Italic {
		b.WriteString("<w:i/>")
	}
	if a.Strikethrough {
		b.WriteString("<w:strike/>")
	}
	if a.Color.A != 0 {
		b.WriteString(prop("color", colorHex(a.Color)))
	}
	if a.Size > 0 {
		size := strconv.Itoa(max(1, int(math.Round(float64(a.Size)*1.5))))
		b.WriteString(prop("sz", size) + prop("szCs", size))
	}
	if a.Underline {
		b.WriteString(prop("u", "single"))
	}
	if a.Background.A != 0 {
		b.WriteString(`<w:shd w:val="clear" w:fill="` + colorHex(a.Background) + `"/>`)
	}
	if b.Len() == 0 {
		return ""
	}
	return "<w:rPr>" + b.String() + "</w:rPr>"
}

func (w *writer) runs(runs []richtext.Run, header bool) string {
	var b strings.Builder
	for _, r := range runs {
		if r.Text == "" {
			continue
		}
		a := r.Attributes
		b.WriteString(w.link(a.Link, "<w:r>"+runProps(a, header)+w.runContent(r)+"</w:r>"))
	}
	return b.String()
}

func (w *writer) link(url, raw string) string {
	if url == "" {
		return raw
	}
	if strings.HasPrefix(url, "#") {
		return `<w:hyperlink w:anchor="` + escape(url[1:]) + `">` + raw + "</w:hyperlink>"
	}
	return `<w:hyperlink r:id="` + w.relate("hyperlink", url, "External") + `">` + raw + "</w:hyperlink>"
}

func (w *writer) runContent(r richtext.Run) string {
	var b strings.Builder
	a := r.Attributes
	start := 0
	put := func(s string) {
		if s != "" {
			b.WriteString(`<w:t xml:space="preserve">` + escape(s) + "</w:t>")
		}
	}
	for i, ch := range r.Text {
		var tag string
		switch ch {
		case '\t':
			tag = "<w:tab/>"
		case '\n', richtext.CellLineBreak:
			tag = "<w:br/>"
		case richtext.ObjectReplacement:
			if a.Attachment != nil {
				tag = w.drawing(a.Attachment)
			}
		}
		if tag != "" {
			put(r.Text[start:i])
			b.WriteString(tag)
			start = i + len(string(ch))
		}
	}
	put(r.Text[start:])
	return b.String()
}

func (w *writer) drawing(att *richtext.Attachment) string {
	data, _ := att.Data.(*ImageData)
	ref := "embed"
	var id string
	if data == nil && att.URL != "" {
		ref = "link"
		id = w.relate("image", att.URL, "External")
	} else if data == nil || len(data.Bytes) == 0 {
		w.err = fmt.Errorf("word: image %q has no encoded data", att.Name)
		return ""
	}
	if id == "" {
		id = w.media[data]
	}
	if id == "" {
		part := data.Part
		for i := 1; ; i++ {
			if part == "" {
				part = fmt.Sprintf("word/media/image%d.%s", i, data.Ext)
			}
			if !w.pkg.HasPart(part) {
				break
			}
			existing, _ := w.pkg.ReadPart(part)
			if bytes.Equal(existing, data.Bytes) {
				break
			}
			part = ""
		}
		if !w.pkg.HasPart(part) {
			w.pkg.SetPart(part, data.Bytes)
		}
		target := strings.TrimPrefix(part, "word/")
		if target == part {
			target = "/" + part
		}
		id = w.relate("image", partURI(target), "")
		w.media[data] = id
		for _, ext := range []string{"png", "jpeg", "jpg"} {
			mime := "image/jpeg"
			if ext == "png" {
				mime = "image/png"
			}
			w.ensureContent(ext, mime)
		}
	}
	w.drawingID++
	cx, cy := max(1, int64(math.Round(float64(att.Width)*9525))), max(1, int64(math.Round(float64(att.Height)*9525)))
	return fmt.Sprintf(`<w:drawing><wp:inline xmlns:wp="%s" xmlns:a="%s" xmlns:pic="%s"><wp:extent cx="%d" cy="%d"/><wp:docPr id="%d" name="Picture %d" descr="%s"/><a:graphic><a:graphicData uri="%s"><pic:pic><pic:nvPicPr><pic:cNvPr id="0" name="%s"/><pic:cNvPicPr/></pic:nvPicPr><pic:blipFill><a:blip r:%s="%s"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill><pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="%d" cy="%d"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr></pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing>`, wpNS, aNS, picNS, cx, cy, w.drawingID, w.drawingID, escape(att.Name), picNS, escape(att.Name), ref, id, cx, cy)
}
