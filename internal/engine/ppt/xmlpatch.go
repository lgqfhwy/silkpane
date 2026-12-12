package ppt

import (
	"bytes"
	"strings"

	"github.com/lgqfhwy/my_office/internal/core/ooxml"
)

// XML edits operate on token boundaries in the source. This keeps namespace prefixes,
// extension markup, field codes and other unmodelled DrawingML intact.
func (n *xmlNode) xml() string {
	if n == nil {
		return ""
	}
	return string(n.raw[n.start:n.end])
}

func (n *xmlNode) tag() string {
	start := n.start + 1
	end := start
	for end < n.open && !strings.ContainsRune(" \t\r\n/>", rune(n.raw[end])) {
		end++
	}
	return string(n.raw[start:end])
}

func (n *xmlNode) with(children map[*xmlNode]string, tail string) string {
	var b strings.Builder
	if n.open == n.end {
		if tail == "" {
			return n.xml()
		}
		b.Write(n.raw[n.start : n.open-2])
		b.WriteByte('>')
		b.WriteString(tail)
		b.WriteString("</" + n.tag() + ">")
		return b.String()
	}
	pos := n.start
	for _, c := range n.Children {
		if replacement, ok := children[c]; ok {
			b.Write(n.raw[pos:c.start])
			b.WriteString(replacement)
			pos = c.end
		}
	}
	b.Write(n.raw[pos:n.close])
	b.WriteString(tail)
	b.Write(n.raw[n.close:n.end])
	return b.String()
}

func setAttr(raw, name, value string) string {
	// Walk only start-tag attributes, honoring quotes and XML whitespace.
	i := strings.IndexAny(raw, " \t\r\n/>")
	if i < 0 {
		return raw
	}
	ws := func(c byte) bool { return c == ' ' || c == '\t' || c == '\r' || c == '\n' }
	for i < len(raw) {
		for i < len(raw) && ws(raw[i]) {
			i++
		}
		if i >= len(raw) || raw[i] == '/' || raw[i] == '>' {
			break
		}
		start := i
		for i < len(raw) && !ws(raw[i]) && raw[i] != '=' {
			i++
		}
		attr := raw[start:i]
		for i < len(raw) && (ws(raw[i]) || raw[i] == '=') {
			i++
		}
		if i >= len(raw) {
			break
		}
		q := raw[i]
		i++
		v := i
		for i < len(raw) && raw[i] != q {
			i++
		}
		if attr == name || strings.HasPrefix(name, "r:") && strings.Contains(attr, ":") && strings.HasSuffix(attr, name[1:]) {
			return raw[:v] + esc(value) + raw[i:]
		}
		i++
	}
	return raw[:i] + " " + name + `="` + esc(value) + `"` + raw[i:]
}

func ensureNS(raw string, root *xmlNode) string {
	for _, pair := range [][2]string{{"a", drawNS}, {"p", presNS}, {"r", relNS}} {
		found := false
		for _, a := range root.Attrs {
			if a.Name.Space == "xmlns" && a.Name.Local == pair[0] && a.Value == pair[1] {
				found = true
				break
			}
		}
		if !found {
			raw = setAttr(raw, "xmlns:"+pair[0], pair[1])
		}
	}
	return raw
}

func groupKey(tag string) string {
	switch tag {
	case "noFill", "solidFill", "gradFill", "blipFill", "pattFill", "grpFill":
		return "fill"
	case "srgbClr", "schemeClr", "sysClr", "prstClr", "scrgbClr", "hslClr":
		return "color"
	case "custGeom", "prstGeom":
		return "geometry"
	case "r", "fld", "br":
		return "run"
	case "spcPct", "spcPts":
		return "spacing"
	}
	return tag
}

func nthChild(n *xmlNode, tag string, k int) *xmlNode {
	for _, c := range n.Children {
		if groupKey(c.Local) == tag {
			if k == 0 {
				return c
			}
			k--
		}
	}
	return nil
}

// Merge differences between two model projections into the original subtree.
// Unchanged properties retain their original representation, including inherited styles.
func mergeXML(src, old, next *xmlNode) string {
	if src == nil {
		return next.xml()
	}
	if old == nil {
		return next.xml()
	}
	if bytes.Equal(old.raw[old.start:old.end], next.raw[next.start:next.end]) {
		return src.xml()
	}
	if old.Local != next.Local || src.Local != next.Local && groupKey(src.Local) == groupKey(next.Local) && groupKey(src.Local) != "run" {
		return next.xml()
	}
	if old.Text != next.Text && len(next.Children) == 0 {
		return next.xml()
	}
	edits := map[*xmlNode]string{}
	pending := ""
	counts := map[string]int{}
	for _, c := range next.Children {
		key := groupKey(c.Local)
		i := counts[key]
		counts[key]++
		orig, base := nthChild(src, key, i), nthChild(old, key, i)
		if orig == nil {
			if base == nil || base.xml() != c.xml() {
				pending += c.xml()
			}
			continue
		}
		edits[orig] = pending + mergeXML(orig, base, c)
		pending = ""
	}
	seen := map[string]int{}
	for _, c := range old.Children {
		key := groupKey(c.Local)
		i := seen[key]
		seen[key]++
		if i >= counts[key] {
			if orig := nthChild(src, key, i); orig != nil {
				edits[orig] = ""
			}
		}
	}
	// These optional suffixes are often present only in the source projection.
	// Insert new modelled children before them to maintain DrawingML sequence order.
	for _, child := range src.Children {
		if pending == "" {
			break
		}
		tail := child.Local == "extLst"
		switch src.Local {
		case "p":
			tail = tail || child.Local == "endParaRPr" && next.child("endParaRPr") == nil
		case "spPr":
			tail = tail || child.Local == "effectLst" || child.Local == "effectDag" || child.Local == "scene3d" || child.Local == "sp3d"
		case "rPr", "endParaRPr":
			tail = tail || child.Local == "hlinkClick" || child.Local == "hlinkMouseOver" || child.Local == "rtl"
		case "sp":
			tail = tail || child.Local == "style" && next.child("txBody") == nil
		}
		if tail {
			v, ok := edits[child]
			if !ok {
				v = child.xml()
			}
			edits[child] = pending + v
			pending = ""
		}
	}
	raw := src.with(edits, pending)
	for _, a := range next.Attrs {
		if v, ok := old.attr(a.Name.Local); !ok || v != a.Value {
			name := a.Name.Local
			if a.Name.Space == "r" {
				name = "r:" + name
			}
			raw = setAttr(raw, name, a.Value)
		}
	}
	return raw
}

type shapeSource struct {
	slide    *slideSource
	node     *xmlNode
	original *Shape
	group    groupTransform
}
type slideSource struct {
	pkg    *ooxml.Package
	root   *xmlNode
	part   string
	shapes map[*xmlNode]*shapeSource
	bg     [3]uint8
	bgPart string
	crop   [4]float32
}

func inGroup(sh *Shape, g groupTransform) Shape {
	cp := *sh
	if g.scaleX != 0 && g.scaleY != 0 {
		cp.X = float32((float64(sh.X)-g.offX)/g.scaleX + g.chOffX)
		cp.Y = float32((float64(sh.Y)-g.offY)/g.scaleY + g.chOffY)
		cp.W = float32(float64(sh.W) / g.scaleX)
		cp.H = float32(float64(sh.H) / g.scaleY)
	}
	return cp
}

// Remove the original rows and columns that were deleted before merging cell
// edits. This keeps unmodelled cell formatting attached to the surviving cells.
func retainTableMembers(root *xmlNode, current, original *Table) *xmlNode {
	rows, cols := make(map[int]bool), make(map[int]bool)
	for _, r := range current.Rows {
		if r.sourceIndex > 0 {
			rows[r.sourceIndex] = true
		}
	}
	for _, i := range current.sourceCols {
		if i > 0 {
			cols[i] = true
		}
	}
	if len(rows) == len(original.Rows) && len(cols) == len(original.ColWidths) {
		return root
	}
	tbl := root.find("tbl")
	if tbl == nil {
		return root
	}
	changes := map[*xmlNode]string{}
	for i, r := range tbl.children("tr") {
		if !rows[i+1] {
			changes[r] = ""
			continue
		}
		cells := map[*xmlNode]string{}
		for j, c := range r.children("tc") {
			if !cols[j+1] {
				cells[c] = ""
			}
		}
		if len(cells) > 0 {
			changes[r] = r.with(cells, "")
		}
	}
	if grid := tbl.child("tblGrid"); grid != nil {
		del := map[*xmlNode]string{}
		for i, c := range grid.children("gridCol") {
			if !cols[i+1] {
				del[c] = ""
			}
		}
		changes[grid] = grid.with(del, "")
	}
	raw := string(root.raw[root.start:tbl.start]) + tbl.with(changes, "") + string(root.raw[tbl.end:root.end])
	return parseXMLTree([]byte(raw))
}
