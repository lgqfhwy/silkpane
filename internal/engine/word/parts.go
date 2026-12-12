package word

import (
	"fmt"
	"net/url"
	"path"
	"strings"

	"github.com/egoist/mygo/ui/richtext"

	"github.com/lgqfhwy/my_office/internal/core/ooxml"
)

const relPart = "word/_rels/document.xml.rels"
const typesPart = "[Content_Types].xml"

type metadata struct {
	root *element
	// Append only newly required entries, in the root's namespace.
	extra strings.Builder
}

func loadPart(pkg *ooxml.Package, name, fallback string) (metadata, error) {
	if pkg.HasPart(name) {
		data, err := pkg.ReadPart(name)
		if err != nil {
			return metadata{}, err
		}
		fallback = string(data)
	}
	n, err := readXML(fallback)
	return metadata{root: n}, err
}

func (m *metadata) add(local, attrs string) {
	tag := m.root.tag()
	prefix := ""
	if i := strings.IndexByte(tag, ':'); i >= 0 {
		prefix = tag[:i+1]
	}
	fmt.Fprintf(&m.extra, "<%s%s %s/>", prefix, local, attrs)
}

func (m *metadata) save(pkg *ooxml.Package, name string) {
	if m.extra.Len() > 0 || !pkg.HasPart(name) {
		n := m.root
		pkg.SetPart(name, []byte(n.raw[:n.start]+n.rewrite(nil, m.extra.String())+n.raw[n.end:]))
	}
}

type relationship struct{ kind, target, mode string }
type parts struct {
	pkg                   *ooxml.Package
	rels, types           metadata
	byID                  map[string]relationship
	ids                   map[relationship]string
	content               map[string]string
	nextID                int
	numPath, stylePath    string
	nums                  *element
	numRefs               map[string]*element
	abstracts             map[string]*element
	listIDs               map[listMarker]string
	newAbstracts, newNums strings.Builder
	nextAbstract, nextNum int
}

func openParts(pkg *ooxml.Package) (*parts, error) {
	p := &parts{pkg: pkg, byID: map[string]relationship{}, ids: map[relationship]string{}, content: map[string]string{}, numRefs: map[string]*element{}, abstracts: map[string]*element{}, listIDs: map[listMarker]string{}, nextNum: 1, stylePath: "word/styles.xml", numPath: "word/numbering.xml"}
	var err error
	if p.rels, err = loadPart(pkg, relPart, defaultDocxDocRels); err != nil {
		return nil, err
	}
	for _, r := range p.rels.root.kids {
		id := r.attr("Id")
		rel := relationship{r.attr("Type"), r.attr("Target"), r.attr("TargetMode")}
		p.byID[id] = rel
		p.ids[rel] = id
		switch rel.kind {
		case relNS + "/numbering":
			p.numPath = partPath(rel.target)
		case relNS + "/styles":
			p.stylePath = partPath(rel.target)
		}
	}
	if p.types, err = loadPart(pkg, typesPart, defaultDocxContentTypes); err != nil {
		return nil, err
	}
	for _, c := range p.types.root.kids {
		key := c.attr("PartName")
		if key == "" {
			key = strings.ToLower(c.attr("Extension"))
		}
		p.content[key] = c.attr("ContentType")
	}
	num, err := loadPart(pkg, p.numPath, `<w:numbering xmlns:w="`+wNS+`"/>`)
	if err != nil {
		return nil, err
	}
	p.nums = num.root
	for _, n := range p.nums.kids {
		switch n.Name.Local {
		case "num":
			id := n.attr("numId")
			p.numRefs[id] = n
			p.nextNum = max(p.nextNum, number(id)+1)
		case "abstractNum":
			id := n.attr("abstractNumId")
			p.abstracts[id] = n
			p.nextAbstract = max(p.nextAbstract, number(id)+1)
		}
	}
	for _, n := range p.nums.kids {
		if n.Name.Local != "num" || n.child("lvlOverride") != nil {
			continue
		}
		abs := p.abstracts[n.child("abstractNumId").attr("val")]
		if abs.child("name").attr("val") == "MyOffice" {
			id := n.attr("numId")
			p.listIDs[p.marker(id, "0")] = id
		}
	}
	return p, nil
}

func partPath(target string) string {
	if decoded, err := url.PathUnescape(target); err == nil {
		target = decoded
	}
	if strings.HasPrefix(target, "/") {
		return path.Clean(strings.TrimLeft(target, "/"))
	}
	return path.Clean(path.Join("word", target))
}

func (p *parts) relate(kind, target, mode string) string {
	rel := relationship{relNS + "/" + kind, target, mode}
	if id := p.ids[rel]; id != "" {
		return id
	}
	var id string
	for {
		p.nextID++
		id = fmt.Sprintf("rId%d", p.nextID)
		if _, ok := p.byID[id]; !ok {
			break
		}
	}
	p.ids[rel] = id
	p.byID[id] = rel
	attrs := `Id="` + id + `" Type="` + rel.kind + `" Target="` + escape(target) + `"`
	if mode != "" {
		attrs += ` TargetMode="` + mode + `"`
	}
	p.rels.add("Relationship", attrs)
	return id
}

func (p *parts) ensureContent(key, mime string) {
	if p.content[key] != "" {
		return
	}
	p.content[key] = mime
	if strings.HasPrefix(key, "/") {
		p.types.add("Override", `PartName="`+escape(key)+`" ContentType="`+mime+`"`)
	} else {
		p.types.add("Default", `Extension="`+key+`" ContentType="`+mime+`"`)
	}
}

type listMarker struct {
	kind    richtext.ListKind
	checked bool
}

func (p *parts) marker(id, ilvl string) listMarker {
	if id == "0" || id == "" {
		return listMarker{}
	}
	n := p.numRefs[id]
	abs := p.abstracts[n.child("abstractNumId").attr("val")]
	var level *element
	if abs != nil {
		level = abs.child("lvl")
		for _, v := range abs.kids {
			if v.Name.Local == "lvl" && v.attr("ilvl") == ilvl {
				level = v
				break
			}
		}
	}
	if n != nil {
		for _, v := range n.kids {
			if v.Name.Local == "lvlOverride" && v.attr("ilvl") == ilvl && v.child("lvl") != nil {
				level = v.child("lvl")
				break
			}
		}
	}
	switch level.child("lvlText").attr("val") {
	case "☐", "□", "☐︎":
		return listMarker{richtext.Tasks, false}
	case "☑", "☒", "✓", "✔":
		return listMarker{richtext.Tasks, true}
	}
	switch level.child("numFmt").attr("val") {
	case "none":
		return listMarker{}
	case "", "bullet":
		return listMarker{richtext.Bullets, false}
	}
	return listMarker{richtext.Numbers, false}
}

func (p *parts) listID(s richtext.ParagraphStyle) string {
	key := listMarker{s.List, s.Checked}
	if id := p.listIDs[key]; id != "" {
		return id
	}
	id := fmt.Sprint(p.nextNum)
	abstract := fmt.Sprint(p.nextAbstract)
	p.nextNum++
	p.nextAbstract++
	p.listIDs[key] = id
	var b strings.Builder
	fmt.Fprintf(&b, `<w:abstractNum xmlns:w="%s" w:abstractNumId="%s"><w:multiLevelType w:val="multilevel"/><w:name w:val="MyOffice"/>`, wNS, abstract)
	for i := range 9 {
		format, label := "bullet", "•"
		switch s.List {
		case richtext.Numbers:
			format = "decimal"
			label = fmt.Sprintf("%%%d.", i+1)
		case richtext.Tasks:
			label = "☐"
			if s.Checked {
				label = "☑"
			}
		}
		fmt.Fprintf(&b, `<w:lvl w:ilvl="%d"><w:start w:val="1"/>%s%s<w:lvlJc w:val="left"/><w:pPr><w:ind w:left="%d" w:hanging="240"/></w:pPr></w:lvl>`, i, prop("numFmt", format), prop("lvlText", label), (i+1)*720)
	}
	b.WriteString("</w:abstractNum>")
	p.newAbstracts.WriteString(b.String())
	fmt.Fprintf(&p.newNums, `<w:num xmlns:w="%s" w:numId="%s">%s</w:num>`, wNS, id, prop("abstractNumId", abstract))
	return id
}

func (p *parts) save(document string) error {
	// Existing definitions and per-instance overrides keep their original IDs.
	if p.newNums.Len() > 0 {
		n := p.nums
		edits := map[*element]string{}
		defs, nums := p.newAbstracts.String(), p.newNums.String()
		for _, c := range n.kids {
			switch c.Name.Local {
			case "num":
				if defs != "" {
					edits[c] = defs + c.xml()
					defs = ""
				}
			case "numIdMacAtCleanup":
				edits[c] = defs + nums + c.xml()
				defs, nums = "", ""
			}
		}
		p.pkg.SetPart(p.numPath, []byte(n.rewrite(edits, defs+nums)))
	}
	if !p.pkg.HasPart(p.numPath) {
		p.pkg.SetPart(p.numPath, []byte(p.nums.xml()))
	}
	if err := p.ensureStyles(document); err != nil {
		return err
	}
	for _, part := range []struct{ name, kind string }{{p.numPath, "numbering"}, {p.stylePath, "styles"}} {
		found := false
		for _, r := range p.byID {
			if r.kind == relNS+"/"+part.kind {
				found = true
				break
			}
		}
		if !found {
			p.relate(part.kind, strings.TrimPrefix(part.name, "word/"), "")
		}
		p.ensureContent("/"+part.name, "application/vnd.openxmlformats-officedocument.wordprocessingml."+part.kind+"+xml")
	}
	p.types.save(p.pkg, typesPart)
	p.rels.save(p.pkg, relPart)
	return nil
}

func partURI(target string) string { return (&url.URL{Path: target}).EscapedPath() }

// Install only missing built-in styles referenced by generated paragraphs.
// Existing styles keep their IDs, overrides, namespaces and theme references.
func (p *parts) ensureStyles(document string) error {
	if !p.pkg.HasPart(p.stylePath) {
		p.pkg.SetPart(p.stylePath, []byte(defaultDocxStyles))
		return nil
	}
	data, err := p.pkg.ReadPart(p.stylePath)
	if err != nil {
		return err
	}
	if string(data) == defaultDocxStyles {
		return nil
	}
	root, err := readXML(string(data))
	if err != nil {
		return err
	}
	known := map[string]bool{}
	for _, s := range root.children("style") {
		known[s.attr("styleId")] = true
	}
	defaults, _ := readXML(defaultDocxStyles)
	var extra strings.Builder
	for _, s := range defaults.children("style") {
		id := s.attr("styleId")
		if !known[id] && strings.Contains(document, prop("pStyle", id)) {
			extra.WriteString(strings.Replace(s.xml(), "<w:style ", `<w:style xmlns:w="`+wNS+`" `, 1))
		}
	}
	if extra.Len() > 0 {
		p.pkg.SetPart(p.stylePath, []byte(root.raw[:root.start]+root.rewrite(nil, extra.String())+root.raw[root.end:]))
	}
	return nil
}
