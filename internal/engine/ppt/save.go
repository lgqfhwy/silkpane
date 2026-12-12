package ppt

import (
	"bytes"
	"fmt"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/lgqfhwy/my_office/internal/core/ooxml"
)

const presentation = "ppt/presentation.xml"
const xmlHeader = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`
const slideType = "application/vnd.openxmlformats-officedocument.presentationml.slide+xml"

func relPath(part string) string { return path.Join(path.Dir(part), "_rels", path.Base(part)+".rels") }
func relative(owner, target string) string {
	r, _ := filepath.Rel(filepath.FromSlash(path.Dir(owner)), filepath.FromSlash(target))
	return filepath.ToSlash(r)
}

func partRoot(pkg *ooxml.Package, part, fallback string) *xmlNode {
	raw, err := pkg.ReadPart(part)
	if err != nil {
		raw = []byte(fallback)
	}
	return parseXMLTree(raw)
}

func put(pkg *ooxml.Package, part string, data []byte) {
	if old, err := pkg.ReadPart(part); err != nil || !bytes.Equal(old, data) {
		pkg.SetPart(part, data)
	}
}

type relationships struct {
	root     *xmlNode
	owner    string
	ids      map[string]bool
	byTarget map[string]string
	edits    map[*xmlNode]string
	add      strings.Builder
}

func readRelationships(pkg *ooxml.Package, owner string) *relationships {
	root := partRoot(pkg, relPath(owner), `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"/>`)
	r := &relationships{root: root, owner: owner, ids: map[string]bool{}, byTarget: map[string]string{}, edits: map[*xmlNode]string{}}
	for _, c := range root.children("Relationship") {
		id := c.attrVal("Id")
		r.ids[id] = true
		if c.attrVal("TargetMode") == "External" {
			r.byTarget[c.attrVal("Type")+" external "+c.attrVal("Target")] = id
		} else {
			r.byTarget[c.attrVal("Type")+" "+resolveRelTarget(owner, c.attrVal("Target"))] = id
		}
	}
	return r
}

func (r *relationships) link(kind, part string) string {
	return r.addLink(relNS+"/"+kind, part, false)
}

func (r *relationships) addLink(typ, part string, external bool) string {
	key := typ + " " + part
	target := relative(r.owner, part)
	mode := ""
	if external {
		key = typ + " external " + part
		target = part
		mode = ` TargetMode="External"`
	}
	if id := r.byTarget[key]; id != "" {
		return id
	}
	i := 1
	for r.ids["rId"+strconv.Itoa(i)] {
		i++
	}
	id := "rId" + strconv.Itoa(i)
	r.ids[id] = true
	r.byTarget[key] = id
	tag := qualified(r.root, "Relationship")
	fmt.Fprintf(&r.add, `<%s Id="%s" Type="%s" Target="%s"%s/>`, tag, id, esc(typ), esc(target), mode)
	return id
}

func qualified(root *xmlNode, local string) string {
	if prefix, _, ok := strings.Cut(root.tag(), ":"); ok {
		return prefix + ":" + local
	}
	return local
}

func (r *relationships) save(pkg *ooxml.Package, owner string) {
	if r.add.Len() == 0 && len(r.edits) == 0 && owner == r.owner && pkg.HasPart(relPath(owner)) {
		return
	}
	put(pkg, relPath(owner), []byte(r.root.with(r.edits, r.add.String())))
}

func (d *Deck) SavePPTX(filename string) error {
	if d.Pkg == nil {
		d.Pkg = ooxml.NewPackage()
	}
	base := d.original
	if base == nil {
		base = d.Pkg
	}
	pkg := base.Fork()
	if !pkg.HasPart(presentation) {
		for part, data := range map[string]string{"_rels/.rels": defaultPptxRootRels, "ppt/slideMasters/slideMaster1.xml": defaultSlideMasterXML, "ppt/slideMasters/_rels/slideMaster1.xml.rels": defaultSlideMasterRels, "ppt/slideLayouts/slideLayout1.xml": defaultSlideLayoutXML, "ppt/slideLayouts/_rels/slideLayout1.xml.rels": defaultSlideLayoutRels, "ppt/theme/theme1.xml": defaultThemeXML} {
			pkg.SetPart(part, []byte(data))
		}
	}
	for _, s := range d.Slides {
		if s.Part == "" {
			s.Part = d.newSlidePart()
		}
		if !s.Dirty && !s.written && pkg.HasPart(s.Part) {
			continue
		}
		owner := s.Part
		if s.source != nil {
			owner = s.source.part
		}
		rels := readRelationships(pkg, owner)
		if s.source == nil {
			for _, part := range pkg.ListParts() {
				if strings.HasPrefix(part, "ppt/slideLayouts/") && strings.HasSuffix(part, ".xml") {
					rels.link("slideLayout", part)
					break
				}
			}
		}
		if owner != s.Part {
			duplicateNotes(pkg, rels, s.Part)
		}
		writer := slideWriter{pkg: pkg, base: base, rels: rels, maxID: 1}
		put(pkg, s.Part, writer.buildSlideXML(s))

		rels.save(pkg, s.Part)
	}
	updatePresentation(pkg, d)
	updateTypes(pkg, d.Slides)
	if err := pkg.Save(filename); err != nil {
		return err
	}
	d.original, d.Pkg, d.Path, d.Dirty = base, pkg, filename, false
	for _, s := range d.Slides {
		s.written = s.written || s.Dirty || !base.HasPart(s.Part)
		s.Dirty = false
	}
	return nil
}

func duplicateNotes(pkg *ooxml.Package, rels *relationships, newSlide string) {
	for _, n := range rels.root.children("Relationship") {
		if !strings.HasSuffix(n.attrVal("Type"), "/notesSlide") {
			continue
		}
		part := resolveRelTarget(rels.owner, n.attrVal("Target"))
		data, err := pkg.ReadPart(part)
		if err != nil {
			continue
		}
		var dest string
		for i := 1; ; i++ {
			dest = fmt.Sprintf("ppt/notesSlides/notesSlide%d.xml", i)
			if !pkg.HasPart(dest) {
				break
			}
		}
		pkg.SetPart(dest, data)
		rels.edits[n] = setAttr(n.xml(), "Target", relative(newSlide, dest))
		nr := readRelationships(pkg, part)
		for _, back := range nr.root.children("Relationship") {
			if strings.HasSuffix(back.attrVal("Type"), "/slide") {
				nr.edits[back] = setAttr(back.xml(), "Target", relative(dest, newSlide))
			}
		}
		nr.save(pkg, dest)
	}
}

type slideWriter struct {
	pkg, base *ooxml.Package
	rels      *relationships
	maxID     int
}

func (w *slideWriter) media(part string, data []byte) string {
	if part == "" {
		return ""
	}
	if len(data) > 0 && !w.pkg.HasPart(part) {
		w.pkg.SetPart(part, data)
	}
	return w.rels.link("image", part)
}

// Rebind links on a shape copied between slides of the same source package.
func (w *slideWriter) relocateShape(origin *shapeSource) *xmlNode {
	source := origin.slide
	rels := partRoot(w.base, relPath(source.part), "<Relationships/>")
	var remap func(*xmlNode) string
	remap = func(n *xmlNode) string {
		children := map[*xmlNode]string{}
		for _, c := range n.Children {
			children[c] = remap(c)
		}
		raw := n.with(children, "")
		for _, a := range n.Attrs {
			if a.Name.Space != relNS {
				continue
			}
			for _, r := range rels.Children {
				if r.attrVal("Id") != a.Value {
					continue
				}
				external := r.attrVal("TargetMode") == "External"
				target := r.attrVal("Target")
				if !external {
					target = resolveRelTarget(source.part, target)
				}
				raw = setAttr(raw, "r:"+a.Name.Local, w.rels.addLink(r.attrVal("Type"), target, external))
				break
			}
		}
		return raw
	}
	raw := remap(origin.node)
	// A copied subtree can inherit namespace declarations from its former group or slide.
	for parent := source.root; parent != nil && parent != origin.node; {
		for _, a := range parent.Attrs {
			if a.Name.Space == "xmlns" {
				raw = setAttr(raw, "xmlns:"+a.Name.Local, a.Value)
			}
		}
		var next *xmlNode
		for _, c := range parent.Children {
			if c.start <= origin.node.start && c.end >= origin.node.end {
				next = c
				break
			}
		}
		parent = next
	}
	return parseXMLTree([]byte(raw))
}

func (w *slideWriter) render(sh *Shape, g groupTransform) string {
	cp := inGroup(sh, g)
	rid := w.media(cp.ImagePart, cp.ImageBytes)
	origin := sh.source
	if origin == nil || origin.slide.pkg != w.base {
		w.maxID++
		return shapeXML(&cp, w.maxID, rid)
	}
	sourceNode := origin.node
	if origin.slide.part != w.rels.owner {
		sourceNode = w.relocateShape(origin)
	}
	base := inGroup(origin.original, origin.group)
	id, _ := strconv.Atoi(sourceNode.find("cNvPr").attrVal("id"))
	oldRID := rid
	if cp.Kind == ShapeImage {
		oldRID = sourceNode.child("blipFill").child("blip").attrNS("embed")
	}
	old := shapeXML(&base, id, oldRID)
	current := shapeXML(&cp, id, rid)
	raw := sourceNode.xml()
	if old != current {
		srcNode, baseNode := sourceNode, parseXMLTree([]byte(old))
		if cp.Table != nil && base.Table != nil {
			srcNode = retainTableMembers(srcNode, cp.Table, base.Table)
			baseNode = retainTableMembers(baseNode, cp.Table, base.Table)
		}
		raw = mergeXML(srcNode, baseNode, parseXMLTree([]byte(current)))
	}
	if sh.copied {
		w.maxID++
		rn := parseXMLTree([]byte(raw))
		nv := rn.find("cNvPr")
		if nv != nil {
			raw = raw[:nv.start] + setAttr(nv.xml(), "id", strconv.Itoa(w.maxID)) + raw[nv.end:]
		}
	}
	return raw
}

func (w *slideWriter) buildSlideXML(s *Slide) []byte {
	bgID := w.media(s.BgImagePart, s.BgImageData)
	src := s.source
	if src == nil || src.root.child("cSld").child("spTree") == nil {
		var b strings.Builder
		b.WriteString(xmlHeader + "<p:sld" + namespaces + "><p:cSld>" + background(s, bgID) + "<p:spTree>" + groupProps)
		for _, sh := range s.Shapes {
			b.WriteString(w.render(sh, identityTransform()))
		}
		b.WriteString("</p:spTree></p:cSld></p:sld>")
		return []byte(b.String())
	}
	root := src.root
	cs := root.child("cSld")
	tree := cs.child("spTree")
	used := map[*shapeSource]bool{}
	for _, sh := range s.Shapes {
		used[sh.source] = true
	}
	// Reserve all original IDs, including unsupported shapes and animation targets.

	var scan func(*xmlNode)
	scan = func(n *xmlNode) {
		if n.Local == "cNvPr" {
			v, _ := strconv.Atoi(n.attrVal("id"))
			w.maxID = max(w.maxID, v)
		}
		for _, c := range n.Children {
			scan(c)
		}
	}
	scan(tree)

	index := 0
	var treeXML func(*xmlNode, bool) string
	treeXML = func(n *xmlNode, top bool) string {
		changes := map[*xmlNode]string{}
		for _, c := range n.Children {
			if orig := src.shapes[c]; orig != nil {
				if !used[orig] {
					changes[c] = ""
					continue
				}
				changes[c] = w.render(s.Shapes[index], orig.group)
				index++
			} else if c.Local == "grpSp" {
				changes[c] = treeXML(c, false)
			}
		}
		var extra strings.Builder
		if top {
			for ; index < len(s.Shapes); index++ {
				extra.WriteString(w.render(s.Shapes[index], identityTransform()))
			}
		}
		if ext := n.child("extLst"); ext != nil {
			changes[ext] = extra.String() + ext.xml()
			extra.Reset()
		}
		return n.with(changes, extra.String())
	}
	changes := map[*xmlNode]string{tree: treeXML(tree, true)}
	if s.bgEdited || s.BgRGB != src.bg || s.BgImagePart != src.bgPart || s.BgSrcRect != src.crop {
		bg := background(s, bgID)
		if orig := cs.child("bg"); orig != nil {
			changes[orig] = bg
		} else {
			changes[tree] = bg + changes[tree]
		}
	}
	raw := ensureNS(root.with(map[*xmlNode]string{cs: cs.with(changes, "")}, ""), root)
	if raw == root.xml() {
		return root.raw
	}
	return []byte(string(root.raw[:root.start]) + raw + string(root.raw[root.end:]))
}

func updatePresentation(pkg *ooxml.Package, d *Deck) {
	w, h := d.StageSize()
	root := partRoot(pkg, presentation, fmt.Sprintf(`<p:presentation%s><p:sldMasterIdLst><p:sldMasterId id="2147483648" r:id="rId1"/></p:sldMasterIdLst><p:sldIdLst/><p:sldSz cx="%d" cy="%d"/><p:notesSz cx="6858000" cy="9144000"/></p:presentation>`, namespaces, emu(w), emu(h)))
	rels := readRelationships(pkg, presentation)
	if !pkg.HasPart(presentation) {
		rels.link("slideMaster", "ppt/slideMasters/slideMaster1.xml")
	}
	list := root.child("sldIdLst")
	existing := map[string]*xmlNode{}
	maxID := 255
	nodes := list.children("sldId")
	for _, n := range nodes {
		existing[n.attrNS("id")] = n
		v, _ := strconv.Atoi(n.attrVal("id"))
		maxID = max(maxID, v)
	}
	var entries strings.Builder
	live := map[string]bool{}
	same := list != nil && len(nodes) == len(d.Slides)
	for i, s := range d.Slides {
		live[s.Part] = true
		rid := rels.link("slide", s.Part)
		if n := existing[rid]; n != nil {
			entries.WriteString(n.xml())
			if same && nodes[i] != n {
				same = false
			}
		} else {
			same = false
			maxID++
			fmt.Fprintf(&entries, `<p:sldId id="%d" r:id="%s"/>`, maxID, rid)
		}
	}
	removed := map[string]bool{}
	deletedIDs := map[string]bool{}
	for _, n := range rels.root.children("Relationship") {
		if n.attrVal("Type") != relNS+"/slide" {
			continue
		}
		part := resolveRelTarget(presentation, n.attrVal("Target"))
		if live[part] {
			continue
		}
		rels.edits[n] = ""
		removed[part] = true
		deletedIDs[n.attrVal("Id")] = true
		for _, rel := range parseRels(pkg, part) {
			if strings.HasSuffix(rel.Type, "/notesSlide") {
				removed[rel.Target] = true
			}
		}
	}
	if len(removed) > 0 {
		removeUnreferenced(pkg, removed)
	}
	if !same {
		changes := map[*xmlNode]string{}
		// Custom shows refer to presentation relationship IDs. Remove deleted entries.
		if shows := root.child("custShowLst"); shows != nil && len(deletedIDs) > 0 {
			showEdits := map[*xmlNode]string{}
			for _, show := range shows.children("custShow") {
				lst := show.child("sldLst")
				entries := map[*xmlNode]string{}
				for _, slide := range lst.children("sld") {
					if deletedIDs[slide.attrNS("id")] {
						entries[slide] = ""
					}
				}
				if len(entries) > 0 {
					showEdits[show] = show.with(map[*xmlNode]string{lst: lst.with(entries, "")}, "")
				}
			}
			changes[shows] = shows.with(showEdits, "")
		}
		if list != nil {
			items := map[*xmlNode]string{}
			nodes := list.children("sldId")
			extra := entries.String()
			for i, n := range nodes {
				items[n] = ""
				if i == 0 {
					items[n] = extra
					extra = ""
				}
			}
			changes[list] = list.with(items, extra)
		} else {
			insert := "<p:sldIdLst>" + entries.String() + "</p:sldIdLst>"
			if n := root.child("sldSz"); n != nil {
				changes[n] = insert + n.xml()
			} else {
				put(pkg, presentation, []byte(ensureNS(root.with(nil, insert), root)))
			}
		}
		if len(changes) > 0 {
			put(pkg, presentation, []byte(ensureNS(root.with(changes, ""), root)))
		}
	}
	rels.save(pkg, presentation)
}

// A slide removed from the presentation can still be the destination of an
// internal hyperlink. Keep such targets and their notes reachable.
func removeUnreferenced(pkg *ooxml.Package, candidates map[string]bool) {
	type edge struct{ from, to string }
	var links []edge
	for _, name := range pkg.ListParts() {
		if !strings.HasSuffix(name, ".rels") || name == relPath(presentation) {
			continue
		}
		owner := strings.TrimSuffix(strings.Replace(name, "/_rels/", "/", 1), ".rels")
		if name == "_rels/.rels" {
			owner = ""
		}
		raw, err := pkg.ReadPart(name)
		if err != nil {
			continue
		}
		for _, n := range parseXMLTree(raw).children("Relationship") {
			target := resolveRelTarget(owner, n.attrVal("Target"))
			if candidates[target] && n.attrVal("TargetMode") != "External" {
				links = append(links, edge{owner, target})
			}
		}
	}
	for {
		count := len(candidates)
		for _, e := range links {
			if !candidates[e.from] {
				delete(candidates, e.to)
			}
		}
		if count == len(candidates) {
			break
		}
	}
	for part := range candidates {
		pkg.DeletePart(part)
		pkg.DeletePart(relPath(part))
	}
}

const baseTypes = `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/ppt/presentation.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.presentation.main+xml"/><Override PartName="/ppt/slideMasters/slideMaster1.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.slideMaster+xml"/><Override PartName="/ppt/slideLayouts/slideLayout1.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.slideLayout+xml"/><Override PartName="/ppt/theme/theme1.xml" ContentType="application/vnd.openxmlformats-officedocument.theme+xml"/></Types>`

func updateTypes(pkg *ooxml.Package, slides []*Slide) {
	const part = "[Content_Types].xml"
	root := partRoot(pkg, part, baseTypes)
	changes := map[*xmlNode]string{}
	known := map[string]bool{}
	for _, n := range root.Children {
		switch n.Local {
		case "Default":
			known[strings.ToLower(n.attrVal("Extension"))] = true
		case "Override":
			name := strings.TrimPrefix(n.attrVal("PartName"), "/")
			known[name] = true
			if (n.attrVal("ContentType") == slideType || strings.HasSuffix(n.attrVal("ContentType"), ".notesSlide+xml")) && !pkg.HasPart(name) {
				changes[n] = ""
			}
		}
	}
	var add strings.Builder
	override := func(name, typ string) {
		if !known[name] {
			fmt.Fprintf(&add, `<%s PartName="/%s" ContentType="%s"/>`, qualified(root, "Override"), esc(name), typ)
			known[name] = true
		}
	}
	for _, s := range slides {
		override(s.Part, slideType)
	}
	def := func(ext, typ string) {
		if !known[ext] {
			fmt.Fprintf(&add, `<%s Extension="%s" ContentType="%s"/>`, qualified(root, "Default"), ext, typ)
			known[ext] = true
		}
	}
	for _, name := range pkg.ListParts() {
		if strings.HasPrefix(name, "ppt/notesSlides/notesSlide") && strings.HasSuffix(name, ".xml") {
			override(name, "application/vnd.openxmlformats-officedocument.presentationml.notesSlide+xml")
		}
		if !strings.HasPrefix(name, "ppt/media/") {
			continue
		}
		switch strings.ToLower(path.Ext(name)) {
		case ".png":
			def("png", "image/png")
		case ".jpg", ".jpeg":
			def("jpg", "image/jpeg")
			def("jpeg", "image/jpeg")
		}
	}
	if len(changes) > 0 || add.Len() > 0 || !pkg.HasPart(part) {
		put(pkg, part, []byte(root.with(changes, add.String())))
	}
}
