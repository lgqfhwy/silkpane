package ppt

import (
	"bytes"
	"encoding/xml"
	"io"
	"math"
	"path"
	"strconv"
	"strings"
	"unicode"

	"github.com/lgqfhwy/silkpane/internal/core/ooxml"
)

// OpenPPTX reads an existing .pptx archive preserving untouched parts for lossless round-trip.
func OpenPPTX(filePath string) (*Deck, error) {
	pkg, err := ooxml.Open(filePath)
	if err != nil {
		return nil, err
	}
	return openFromPackage(pkg, filePath)
}

// OpenPPTXBytes reads a .pptx from in-memory bytes.
func OpenPPTXBytes(data []byte) (*Deck, error) {
	pkg, err := ooxml.OpenBytes(data)
	if err != nil {
		return nil, err
	}
	return openFromPackage(pkg, "")
}

func openFromPackage(pkg *ooxml.Package, filePath string) (*Deck, error) {
	slideW, slideH := parsePresentationSize(pkg)
	theme := parseThemeContext(pkg)
	slidePaths := resolveSlideParts(pkg)

	d := &Deck{
		Pkg:    pkg,
		Path:   filePath,
		SlideW: slideW,
		SlideH: slideH,
		NextID: 1,
	}

	for _, sp := range slidePaths {
		raw, err := pkg.ReadPart(sp)
		if err != nil {
			continue
		}
		slide := parseSlidePart(pkg, raw, sp, theme, d.allocID)
		slide.deck = d
		d.Slides = append(d.Slides, slide)
	}
	if len(d.Slides) == 0 {
		d.AddSlide("Empty Deck", "")
	}
	d.Dirty = false
	return d, nil
}

// --- Lightweight XML DOM for fast single-pass OOXML parsing ---

type xmlNode struct {
	raw                     []byte
	start, open, close, end int
	Local                   string
	Attrs                   []xml.Attr
	Text                    string
	Children                []*xmlNode
}

func parseXMLTree(raw []byte) *xmlNode {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	var stack []*xmlNode
	var root *xmlNode
	for {
		start := int(dec.InputOffset())
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil
		}
		switch t := tok.(type) {
		case xml.StartElement:
			attrs := make([]xml.Attr, len(t.Attr))
			copy(attrs, t.Attr)
			n := &xmlNode{raw: raw, start: start, open: int(dec.InputOffset()), Local: t.Name.Local, Attrs: attrs}
			if len(stack) > 0 {
				parent := stack[len(stack)-1]
				parent.Children = append(parent.Children, n)
			} else {
				root = n
			}
			stack = append(stack, n)
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].Text += string(t)
			}
		case xml.EndElement:
			if len(stack) > 0 {
				n := stack[len(stack)-1]
				n.close = start
				n.end = int(dec.InputOffset())
				stack = stack[:len(stack)-1]
			}
		}
	}
	return root
}

func (n *xmlNode) attr(local string) (string, bool) {
	if n == nil {
		return "", false
	}
	for _, a := range n.Attrs {
		if a.Name.Local == local {
			return a.Value, true
		}
	}
	return "", false
}

func (n *xmlNode) attrVal(local string) string {
	v, _ := n.attr(local)
	return v
}

func (n *xmlNode) attrNS(local string) string {
	if n == nil {
		return ""
	}
	// Prefer namespaced attribute (e.g. r:embed, r:id), fall back to un-namespaced.
	fallback := ""
	for _, a := range n.Attrs {
		if a.Name.Local == local {
			if a.Name.Space != "" {
				return a.Value
			}
			fallback = a.Value
		}
	}
	return fallback
}

func (n *xmlNode) child(local string) *xmlNode {
	if n == nil {
		return nil
	}
	for _, c := range n.Children {
		if c.Local == local {
			return c
		}
	}
	return nil
}

func (n *xmlNode) children(local string) []*xmlNode {
	if n == nil {
		return nil
	}
	var out []*xmlNode
	for _, c := range n.Children {
		if c.Local == local {
			out = append(out, c)
		}
	}
	return out
}

func (n *xmlNode) find(local string) *xmlNode {
	if n == nil {
		return nil
	}
	for _, c := range n.Children {
		if c.Local == local {
			return c
		}
		if f := c.find(local); f != nil {
			return f
		}
	}
	return nil
}

// --- Theme & Color Resolution ---

type themeContext struct {
	colors    map[string][3]uint8
	clrMap    map[string]string
	majorFont string
	minorFont string
	majorEA   string
	minorEA   string
}

func parseThemeContext(pkg *ooxml.Package) *themeContext {
	tc := &themeContext{
		colors: map[string][3]uint8{
			"dk1":      {0, 0, 0},
			"lt1":      {255, 255, 255},
			"dk2":      {30, 41, 59},
			"lt2":      {241, 245, 249},
			"accent1":  {37, 99, 235},
			"accent2":  {234, 88, 12},
			"accent3":  {22, 163, 74},
			"accent4":  {14, 165, 233},
			"accent5":  {147, 51, 234},
			"accent6":  {101, 163, 13},
			"hlink":    {37, 99, 235},
			"folHlink": {124, 58, 237},
		},
		clrMap: map[string]string{
			"bg1":      "lt1",
			"tx1":      "dk1",
			"bg2":      "lt2",
			"tx2":      "dk2",
			"accent1":  "accent1",
			"accent2":  "accent2",
			"accent3":  "accent3",
			"accent4":  "accent4",
			"accent5":  "accent5",
			"accent6":  "accent6",
			"hlink":    "hlink",
			"folHlink": "folHlink",
		},
	}

	// Parse clrMap from slideMaster1.xml if present.
	if raw, err := pkg.ReadPart("ppt/slideMasters/slideMaster1.xml"); err == nil {
		if root := parseXMLTree(raw); root != nil {
			if cm := root.find("clrMap"); cm != nil {
				for _, a := range cm.Attrs {
					tc.clrMap[a.Name.Local] = a.Value
				}
			}
		}
	}

	// Parse clrScheme & fontScheme from theme1.xml (or first ppt/theme/*.xml).
	themePath := "ppt/theme/theme1.xml"
	if !pkg.HasPart(themePath) {
		for _, p := range pkg.ListParts() {
			if strings.HasPrefix(p, "ppt/theme/") && strings.HasSuffix(p, ".xml") {
				themePath = p
				break
			}
		}
	}
	if raw, err := pkg.ReadPart(themePath); err == nil {
		if root := parseXMLTree(raw); root != nil {
			if cs := root.find("clrScheme"); cs != nil {
				for _, c := range cs.Children {
					if srgb := c.child("srgbClr"); srgb != nil {
						if rgb, ok := parseHexRGB(srgb.attrVal("val")); ok {
							tc.colors[c.Local] = rgb
						}
					} else if sys := c.child("sysClr"); sys != nil {
						if rgb, ok := parseHexRGB(sys.attrVal("lastClr")); ok {
							tc.colors[c.Local] = rgb
						}
					}
				}
			}
			if fs := root.find("fontScheme"); fs != nil {
				if mj := fs.child("majorFont"); mj != nil {
					if l := mj.child("latin"); l != nil {
						tc.majorFont = l.attrVal("typeface")
					}
					if ea := mj.child("ea"); ea != nil {
						tc.majorEA = ea.attrVal("typeface")
					}
				}
				if mn := fs.child("minorFont"); mn != nil {
					if l := mn.child("latin"); l != nil {
						tc.minorFont = l.attrVal("typeface")
					}
					if ea := mn.child("ea"); ea != nil {
						tc.minorEA = ea.attrVal("typeface")
					}
				}
			}
		}
	}
	return tc
}

func (tc *themeContext) resolveFont(typeface string) string {
	switch typeface {
	case "+mj-lt":
		return tc.majorFont
	case "+mn-lt":
		return tc.minorFont
	case "+mj-ea":
		if tc.majorEA != "" {
			return tc.majorEA
		}
		return tc.majorFont
	case "+mn-ea":
		if tc.minorEA != "" {
			return tc.minorEA
		}
		return tc.minorFont
	default:
		return typeface
	}
}

func (tc *themeContext) resolveColor(fillParent *xmlNode) ([3]uint8, uint8, bool) {
	if fillParent == nil {
		return [3]uint8{}, 255, false
	}
	for _, c := range fillParent.Children {
		var base [3]uint8
		var ok bool
		switch c.Local {
		case "srgbClr":
			base, ok = parseHexRGB(c.attrVal("val"))
		case "schemeClr":
			name := c.attrVal("val")
			if mapped, exists := tc.clrMap[name]; exists {
				name = mapped
			}
			base, ok = tc.colors[name]
		case "sysClr":
			base, ok = parseHexRGB(c.attrVal("lastClr"))
		}
		if !ok {
			continue
		}
		rgb, alpha := applyColorTransforms(base, c)
		return rgb, alpha, true
	}
	return [3]uint8{}, 255, false
}

func applyColorTransforms(rgb [3]uint8, clrNode *xmlNode) ([3]uint8, uint8) {
	alpha := uint8(255)
	r, g, b := float64(rgb[0])/255.0, float64(rgb[1])/255.0, float64(rgb[2])/255.0
	for _, mod := range clrNode.Children {
		val, err := strconv.ParseFloat(mod.attrVal("val"), 64)
		if err != nil {
			continue
		}
		f := val / 100000.0
		switch mod.Local {
		case "alpha":
			a := math.Round(f * 255.0)
			if a < 0 {
				a = 0
			} else if a > 255 {
				a = 255
			}
			alpha = uint8(a)
		case "tint":
			r = r*f + (1.0 - f)
			g = g*f + (1.0 - f)
			b = b*f + (1.0 - f)
		case "shade":
			r *= f
			g *= f
			b *= f
		case "lumMod":
			h, s, l := rgbToHSL(r, g, b)
			l = clamp01(l * f)
			r, g, b = hslToRGB(h, s, l)
		case "lumOff":
			h, s, l := rgbToHSL(r, g, b)
			l = clamp01(l + f)
			r, g, b = hslToRGB(h, s, l)
		}
	}
	return [3]uint8{
		uint8(math.Round(clamp01(r) * 255.0)),
		uint8(math.Round(clamp01(g) * 255.0)),
		uint8(math.Round(clamp01(b) * 255.0)),
	}, alpha
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func rgbToHSL(r, g, b float64) (h, s, l float64) {
	mx := math.Max(r, math.Max(g, b))
	mn := math.Min(r, math.Min(g, b))
	l = (mx + mn) / 2.0
	if mx == mn {
		return 0, 0, l
	}
	d := mx - mn
	if l > 0.5 {
		s = d / (2.0 - mx - mn)
	} else {
		s = d / (mx + mn)
	}
	switch mx {
	case r:
		h = (g - b) / d
		if g < b {
			h += 6
		}
	case g:
		h = (b-r)/d + 2
	case b:
		h = (r-g)/d + 4
	}
	h /= 6.0
	return h, s, l
}

func hslToRGB(h, s, l float64) (r, g, b float64) {
	if s == 0 {
		return l, l, l
	}
	var q float64
	if l < 0.5 {
		q = l * (1 + s)
	} else {
		q = l + s - l*s
	}
	p := 2*l - q
	hue2rgb := func(t float64) float64 {
		if t < 0 {
			t++
		}
		if t > 1 {
			t--
		}
		if t < 1.0/6.0 {
			return p + (q-p)*6*t
		}
		if t < 1.0/2.0 {
			return q
		}
		if t < 2.0/3.0 {
			return p + (q-p)*(2.0/3.0-t)*6
		}
		return p
	}
	return hue2rgb(h + 1.0/3.0), hue2rgb(h), hue2rgb(h - 1.0/3.0)
}

// --- Relationships & Presentation Structure ---

type relEntry struct {
	Type     string
	Target   string
	external bool
}

func parseRels(pkg *ooxml.Package, partPath string) map[string]relEntry {
	dir, base := path.Split(partPath)
	relPath := path.Join(dir, "_rels", base+".rels")
	out := map[string]relEntry{}
	raw, err := pkg.ReadPart(relPath)
	if err != nil {
		return out
	}
	root := parseXMLTree(raw)
	if root == nil {
		return out
	}
	for _, c := range root.children("Relationship") {
		id := c.attrVal("Id")
		target := c.attrVal("Target")
		if id == "" || target == "" {
			continue
		}
		out[id] = relEntry{
			Type:     c.attrVal("Type"),
			Target:   resolveRelTarget(partPath, target),
			external: strings.EqualFold(c.attrVal("TargetMode"), "External"),
		}
	}
	return out
}

func resolveRelTarget(ownerPart, target string) string {
	if strings.HasPrefix(target, "/") {
		return strings.TrimPrefix(path.Clean(target), "/")
	}
	baseDir := path.Dir(ownerPart)
	return strings.TrimPrefix(path.Clean(path.Join(baseDir, target)), "/")
}

func parsePresentationSize(pkg *ooxml.Package) (float32, float32) {
	raw, err := pkg.ReadPart("ppt/presentation.xml")
	if err != nil {
		return StageW, StageH
	}
	root := parseXMLTree(raw)
	if root == nil {
		return StageW, StageH
	}
	if sz := root.find("sldSz"); sz != nil {
		cx, err1 := strconv.ParseFloat(sz.attrVal("cx"), 64)
		cy, err2 := strconv.ParseFloat(sz.attrVal("cy"), 64)
		if err1 == nil && err2 == nil && cx > 0 && cy > 0 {
			return float32(cx / EMUPerPt), float32(cy / EMUPerPt)
		}
	}
	return StageW, StageH
}

func resolveSlideParts(pkg *ooxml.Package) []string {
	rels := parseRels(pkg, "ppt/presentation.xml")
	var ordered []string
	if raw, err := pkg.ReadPart("ppt/presentation.xml"); err == nil {
		if root := parseXMLTree(raw); root != nil {
			if list := root.find("sldIdLst"); list != nil {
				for _, sid := range list.children("sldId") {
					rid := sid.attrNS("id")
					if entry, ok := rels[rid]; ok && entry.Target != "" {
						ordered = append(ordered, entry.Target)
					}
				}
			}
		}
	}
	if len(ordered) > 0 {
		return ordered
	}
	for _, name := range pkg.ListParts() {
		if strings.HasPrefix(name, "ppt/slides/slide") && strings.HasSuffix(name, ".xml") {
			ordered = append(ordered, name)
		}
	}
	return ordered
}

// --- Slide Parsing ---

func parseSlidePart(pkg *ooxml.Package, raw []byte, partName string, theme *themeContext, allocID func() int) *Slide {
	slide := &Slide{
		BgRGB: [3]uint8{255, 255, 255},
		Part:  partName,
	}
	root := parseXMLTree(raw)
	if root == nil {
		return slide
	}
	slide.source = &slideSource{pkg: pkg, root: root, part: partName, shapes: map[*xmlNode]*shapeSource{}}
	rels := parseRels(pkg, partName)

	// Find linked slideLayout & slideMaster for background inheritance.
	var layoutPart, masterPart string
	for _, entry := range rels {
		if strings.HasSuffix(entry.Type, "/slideLayout") {
			layoutPart = entry.Target
			break
		}
	}
	if layoutPart != "" {
		lRels := parseRels(pkg, layoutPart)
		for _, entry := range lRels {
			if strings.HasSuffix(entry.Type, "/slideMaster") {
				masterPart = entry.Target
				break
			}
		}
	}

	// 1. Parse background (slide -> slideLayout -> slideMaster).
	cSld := root.child("cSld")
	bgSet := false
	if cSld != nil {
		bgSet = applyBgNode(pkg, slide, cSld.child("bg"), rels, theme)
	}
	if !bgSet && layoutPart != "" {
		if lRaw, err := pkg.ReadPart(layoutPart); err == nil {
			if lRoot := parseXMLTree(lRaw); lRoot != nil {
				if lCSld := lRoot.child("cSld"); lCSld != nil {
					bgSet = applyBgNode(pkg, slide, lCSld.child("bg"), parseRels(pkg, layoutPart), theme)
				}
			}
		}
	}
	if !bgSet && masterPart != "" {
		if mRaw, err := pkg.ReadPart(masterPart); err == nil {
			if mRoot := parseXMLTree(mRaw); mRoot != nil {
				if mCSld := mRoot.child("cSld"); mCSld != nil {
					applyBgNode(pkg, slide, mCSld.child("bg"), parseRels(pkg, masterPart), theme)
				}
			}
		}
	}

	// 2. Parse shape tree in exact Z-order.
	if cSld != nil {
		if spTree := cSld.child("spTree"); spTree != nil {
			slide.Shapes = parseShapeTree(pkg, spTree, rels, theme, allocID, identityTransform())
		}
	}
	slide.source.bg = slide.BgRGB
	slide.source.bgPart = slide.BgImagePart
	slide.source.crop = slide.BgSrcRect
	for _, sh := range slide.Shapes {
		sh.source.slide = slide.source
		sh.attach(slide)
		slide.source.shapes[sh.source.node] = sh.source
	}
	return slide
}

func applyBgNode(pkg *ooxml.Package, slide *Slide, bg *xmlNode, rels map[string]relEntry, theme *themeContext) bool {
	if bg == nil {
		return false
	}
	if bgPr := bg.child("bgPr"); bgPr != nil {
		if sf := bgPr.child("solidFill"); sf != nil {
			if rgb, _, ok := theme.resolveColor(sf); ok {
				slide.BgRGB = rgb
				return true
			}
		}
		if bf := bgPr.child("blipFill"); bf != nil {
			if blip := bf.child("blip"); blip != nil {
				rid := blip.attrNS("embed")
				if entry, ok := rels[rid]; ok {
					if data, err := pkg.ReadPart(entry.Target); err == nil && len(data) > 0 {
						slide.BgImagePart = entry.Target
						slide.BgImageData = data
						slide.BgSrcRect = parseSrcRect(bf.child("srcRect"))
						return true
					}
				}
			}
		}
		if gf := bgPr.child("gradFill"); gf != nil {
			if gs := gf.find("gs"); gs != nil {
				if rgb, _, ok := theme.resolveColor(gs); ok {
					slide.BgRGB = rgb
					return true
				}
			}
		}
	}
	if bgRef := bg.child("bgRef"); bgRef != nil {
		if rgb, _, ok := theme.resolveColor(bgRef); ok {
			slide.BgRGB = rgb
			return true
		}
	}
	return false
}

// --- Group Coordinate Transform ---

type groupTransform struct {
	offX, offY     float64
	chOffX, chOffY float64
	scaleX, scaleY float64
}

func identityTransform() groupTransform {
	return groupTransform{scaleX: 1, scaleY: 1}
}

func (g groupTransform) mapRect(x, y, w, h float64) (float32, float32, float32, float32) {
	nx := g.offX + (x-g.chOffX)*g.scaleX
	ny := g.offY + (y-g.chOffY)*g.scaleY
	nw := w * g.scaleX
	nh := h * g.scaleY
	return float32(nx), float32(ny), float32(nw), float32(nh)
}

func (g groupTransform) compose(xfrm *xmlNode) groupTransform {
	if xfrm == nil {
		return g
	}
	off := xfrm.child("off")
	ext := xfrm.child("ext")
	chOff := xfrm.child("chOff")
	chExt := xfrm.child("chExt")
	if off == nil || ext == nil || chOff == nil || chExt == nil {
		return g
	}
	ox, oy := emuPt(off.attrVal("x")), emuPt(off.attrVal("y"))
	ew, eh := emuPt(ext.attrVal("cx")), emuPt(ext.attrVal("cy"))
	cox, coy := emuPt(chOff.attrVal("x")), emuPt(chOff.attrVal("y"))
	cew, ceh := emuPt(chExt.attrVal("cx")), emuPt(chExt.attrVal("cy"))
	if cew <= 0 || ceh <= 0 {
		return g
	}
	sx := ew / cew
	sy := eh / ceh
	// Compose child group transform inside parent transform.
	return groupTransform{
		offX:   g.offX + (ox-g.chOffX)*g.scaleX,
		offY:   g.offY + (oy-g.chOffY)*g.scaleY,
		chOffX: cox,
		chOffY: coy,
		scaleX: g.scaleX * sx,
		scaleY: g.scaleY * sy,
	}
}

func parseShapeTree(pkg *ooxml.Package, tree *xmlNode, rels map[string]relEntry, theme *themeContext, allocID func() int, xf groupTransform) []*Shape {
	var out []*Shape
	for _, c := range tree.Children {
		var sh *Shape
		switch c.Local {
		case "sp":
			sh = parseSpNode(c, theme, allocID, xf)
		case "pic":
			sh = parsePicNode(pkg, c, rels, theme, allocID, xf)
		case "graphicFrame":
			sh = parseGraphicFrameNode(c, theme, allocID, xf)
		case "cxnSp":
			sh = parseCxnSpNode(c, theme, allocID, xf)
		case "grpSp":
			subXf := xf
			if grpSpPr := c.child("grpSpPr"); grpSpPr != nil {
				subXf = xf.compose(grpSpPr.child("xfrm"))
			}
			out = append(out, parseShapeTree(pkg, c, rels, theme, allocID, subXf)...)
		}
		if sh != nil {
			sh.source = &shapeSource{node: c, original: sh.Clone(), group: xf}
			out = append(out, sh)
		}
	}
	return out
}

func parseXfrm(xfrm *xmlNode, g groupTransform) (x, y, w, h, rot float32, flipH, flipV, ok bool) {
	if xfrm == nil {
		return 0, 0, 0, 0, 0, false, false, false
	}
	off := xfrm.child("off")
	ext := xfrm.child("ext")
	if off == nil || ext == nil {
		return 0, 0, 0, 0, 0, false, false, false
	}
	ox, oy := emuPt(off.attrVal("x")), emuPt(off.attrVal("y"))
	ew, eh := emuPt(ext.attrVal("cx")), emuPt(ext.attrVal("cy"))
	x, y, w, h = g.mapRect(ox, oy, ew, eh)
	if r, err := strconv.ParseFloat(xfrm.attrVal("rot"), 64); err == nil {
		rot = float32(r / 60000.0)
	}
	flipH = xfrm.attrVal("flipH") == "1" || xfrm.attrVal("flipH") == "true"
	flipV = xfrm.attrVal("flipV") == "1" || xfrm.attrVal("flipV") == "true"
	return x, y, w, h, rot, flipH, flipV, true
}

func parseSpNode(sp *xmlNode, theme *themeContext, allocID func() int, xf groupTransform) *Shape {
	sh := &Shape{
		ID:          allocID(),
		Kind:        ShapeRect,
		PresetGeom:  "rect",
		FontSize:    18,
		TextRGB:     [3]uint8{28, 30, 36},
		FillAlpha:   255,
		StrokeAlpha: 255,
	}

	spPr := sp.child("spPr")
	if spPr != nil {
		if x, y, w, h, rot, fh, fv, ok := parseXfrm(spPr.child("xfrm"), xf); ok {
			sh.X, sh.Y, sh.W, sh.H = x, y, w, h
			sh.Rotation = rot
			sh.FlipH, sh.FlipV = fh, fv
		}
		if pg := spPr.child("prstGeom"); pg != nil {
			prst := pg.attrVal("prst")
			if prst != "" {
				sh.PresetGeom = prst
			}
			switch prst {
			case "rect":
				sh.Kind = ShapeRect
			case "roundRect", "round1Rect", "round2SameRect", "round2DiagRect", "snipRoundRect":
				sh.Kind = ShapeRoundRect
			case "ellipse":
				sh.Kind = ShapeEllipse
			case "line", "straightConnector1":
				sh.Kind = ShapeLine
			default:
				if prst != "" {
					sh.Kind = ShapePreset
				}
			}
		}
		// Fill
		if spPr.child("noFill") != nil {
			sh.HasFill = false
		} else if sf := spPr.child("solidFill"); sf != nil {
			if rgb, alpha, ok := theme.resolveColor(sf); ok {
				sh.FillRGB = rgb
				sh.FillAlpha = alpha
				sh.HasFill = true
			}
		} else if gf := spPr.child("gradFill"); gf != nil {
			if gs := gf.find("gs"); gs != nil {
				if rgb, alpha, ok := theme.resolveColor(gs); ok {
					sh.FillRGB = rgb
					sh.FillAlpha = alpha
					sh.HasFill = true
				}
			}
		}
		// Stroke
		if ln := spPr.child("ln"); ln != nil {
			parseLineProps(ln, sh, theme)
		}
	}

	if txBody := sp.child("txBody"); txBody != nil {
		paras, insets, anchor, hasInsets := parseTxBody(txBody, theme, defaultRunStyle())
		sh.Paragraphs = paras
		sh.Insets = insets
		sh.HasInsets = hasInsets
		sh.Anchor = anchor
		syncFlatTextFromParagraphs(sh)
	}

	txBox := sp.child("nvSpPr").child("cNvSpPr").attrVal("txBox")
	if txBox == "1" || txBox == "true" || sh.Kind == ShapeRect && !sh.HasFill && !sh.HasStroke && len(sh.Paragraphs) > 0 {
		sh.Kind = ShapeText
	}
	if sh.Text == "" && !sh.HasFill && !sh.HasStroke && sh.Kind != ShapeText && spPr.child("xfrm") == nil {
		return nil
	}
	return sh
}

func parseCxnSpNode(cxn *xmlNode, theme *themeContext, allocID func() int, xf groupTransform) *Shape {
	sh := &Shape{
		ID:          allocID(),
		Kind:        ShapeLine,
		PresetGeom:  "line",
		StrokeAlpha: 255,
		StrokeWidth: 1.0,
	}
	spPr := cxn.child("spPr")
	if spPr == nil {
		return nil
	}
	if x, y, w, h, rot, fh, fv, ok := parseXfrm(spPr.child("xfrm"), xf); ok {
		sh.X, sh.Y, sh.W, sh.H = x, y, w, h
		sh.Rotation = rot
		sh.FlipH, sh.FlipV = fh, fv
	}
	if ln := spPr.child("ln"); ln != nil {
		parseLineProps(ln, sh, theme)
	}
	if !sh.HasStroke {
		return nil
	}
	return sh
}

func parseLineProps(ln *xmlNode, sh *Shape, theme *themeContext) {
	if ln.child("noFill") != nil {
		sh.HasStroke = false
		return
	}
	wStr, hasW := ln.attr("w")
	if hasW {
		wPt := float32(emuPt(wStr))
		if wPt <= 0 {
			sh.HasStroke = false
			return
		}
		sh.StrokeWidth = wPt
	} else if sh.StrokeWidth <= 0 {
		sh.StrokeWidth = 0.75
	}
	if sf := ln.child("solidFill"); sf != nil {
		if rgb, alpha, ok := theme.resolveColor(sf); ok {
			sh.StrokeRGB = rgb
			sh.StrokeAlpha = alpha
			sh.HasStroke = true
		}
	}
	if dash := ln.child("prstDash"); dash != nil {
		v := dash.attrVal("val")
		sh.Dashed = v != "" && v != "solid"
	}
	if he := ln.child("headEnd"); he != nil {
		t := he.attrVal("type")
		sh.HeadArrow = t != "" && t != "none"
	}
	if te := ln.child("tailEnd"); te != nil {
		t := te.attrVal("type")
		sh.TailArrow = t != "" && t != "none"
	}
}

// A poster can carry a legacy videoFile link and/or a PowerPoint media embed.
// Only resolve internal package relationships, never a linked filesystem URL.
func videoPart(pkg *ooxml.Package, pic *xmlNode, rels map[string]relEntry) string {
	props := pic.child("nvPicPr").child("nvPr")
	for _, id := range []string{props.find("media").attrNS("embed"), props.child("videoFile").attrNS("link")} {
		r, ok := rels[id]
		if !ok || r.external || (!strings.HasSuffix(r.Type, "/video") && !strings.HasSuffix(r.Type, "/media")) ||
			!strings.HasPrefix(r.Target, "ppt/media/") {
			continue
		}
		switch strings.ToLower(path.Ext(r.Target)) {
		case ".mp4", ".m4v", ".mov", ".avi", ".wmv", ".webm", ".mkv", ".mpg", ".mpeg":
			if pkg.HasPart(r.Target) {
				return r.Target
			}
		}
	}
	return ""
}

func parsePicNode(pkg *ooxml.Package, pic *xmlNode, rels map[string]relEntry, theme *themeContext, allocID func() int, xf groupTransform) *Shape {
	bf := pic.child("blipFill")
	if bf == nil {
		return nil
	}
	blip := bf.child("blip")
	if blip == nil {
		return nil
	}
	rid := blip.attrNS("embed")
	entry, ok := rels[rid]
	if !ok || entry.Target == "" {
		return nil
	}
	imgBytes, err := pkg.ReadPart(entry.Target)
	if err != nil || len(imgBytes) == 0 {
		return nil
	}

	sh := &Shape{
		ID:          allocID(),
		Kind:        ShapeImage,
		PresetGeom:  "rect",
		ImagePart:   entry.Target,
		ImageBytes:  imgBytes,
		VideoPart:   videoPart(pkg, pic, rels),
		SrcRect:     parseSrcRect(bf.child("srcRect")),
		FillAlpha:   255,
		StrokeAlpha: 255,
	}

	if spPr := pic.child("spPr"); spPr != nil {
		if x, y, w, h, rot, fh, fv, ok := parseXfrm(spPr.child("xfrm"), xf); ok {
			sh.X, sh.Y, sh.W, sh.H = x, y, w, h
			sh.Rotation = rot
			sh.FlipH, sh.FlipV = fh, fv
		}
		if pg := spPr.child("prstGeom"); pg != nil {
			if prst := pg.attrVal("prst"); prst != "" {
				sh.PresetGeom = prst
			}
		}
		if ln := spPr.child("ln"); ln != nil {
			parseLineProps(ln, sh, theme)
		}
	}
	if sh.W <= 0 || sh.H <= 0 {
		return nil
	}
	return sh
}

func parseSrcRect(n *xmlNode) [4]float32 {
	if n == nil {
		return [4]float32{}
	}
	pct := func(k string) float32 {
		v, err := strconv.ParseFloat(n.attrVal(k), 64)
		if err != nil {
			return 0
		}
		f := float32(v / 100000.0)
		if f < 0 {
			return 0
		}
		if f > 0.95 {
			return 0.95
		}
		return f
	}
	return [4]float32{pct("l"), pct("t"), pct("r"), pct("b")}
}

// --- OOXML Table Parsing (<p:graphicFrame><a:graphic><a:graphicData><a:tbl>) ---

func parseGraphicFrameNode(gf *xmlNode, theme *themeContext, allocID func() int, xf groupTransform) *Shape {
	tblNode := gf.find("tbl")
	if tblNode == nil {
		return nil
	}
	xfrm := gf.child("xfrm")
	if xfrm == nil {
		xfrm = gf.find("xfrm")
	}
	x, y, w, h, rot, fh, fv, ok := parseXfrm(xfrm, xf)
	if !ok {
		return nil
	}

	tbl := &Table{}
	if grid := tblNode.child("tblGrid"); grid != nil {
		for i, gc := range grid.children("gridCol") {
			tbl.sourceCols = append(tbl.sourceCols, i+1)
			tbl.ColWidths = append(tbl.ColWidths, float32(emuPt(gc.attrVal("w"))))
		}
	}
	for i, trNode := range tblNode.children("tr") {
		row := TableRow{sourceIndex: i + 1,
			Height: float32(emuPt(trNode.attrVal("h"))),
		}
		for _, tcNode := range trNode.children("tc") {
			cell := TableCell{
				Anchor:    AnchorTop,
				Insets:    TextInsets{Left: 7.2, Top: 3.6, Right: 7.2, Bottom: 3.6},
				FillAlpha: 255,
				GridSpan:  1,
				RowSpan:   1,
			}
			if gs, err := strconv.Atoi(tcNode.attrVal("gridSpan")); err == nil && gs > 1 {
				cell.GridSpan = gs
			}
			if rs, err := strconv.Atoi(tcNode.attrVal("rowSpan")); err == nil && rs > 1 {
				cell.RowSpan = rs
			}
			cell.HMerge = tcNode.attrVal("hMerge") == "1" || tcNode.attrVal("hMerge") == "true"
			cell.VMerge = tcNode.attrVal("vMerge") == "1" || tcNode.attrVal("vMerge") == "true"

			tcPr := tcNode.child("tcPr")
			if tcPr != nil {
				if tcPr.child("noFill") != nil {
					cell.HasFill = false
				} else if sf := tcPr.child("solidFill"); sf != nil {
					if rgb, alpha, ok := theme.resolveColor(sf); ok {
						cell.HasFill = true
						cell.FillRGB = rgb
						cell.FillAlpha = alpha
					}
				}
			}
			// Apply the built-in medium header color before resolving paragraph
			// and run overrides. One explicit color must not reset its siblings.
			base := defaultRunStyle()
			if props := tblNode.child("tblPr"); i == 0 && props != nil && props.attrVal("firstRow") == "1" &&
				props.child("tableStyleId") != nil && strings.EqualFold(props.child("tableStyleId").Text, "{5C22544A-7EE6-4342-B048-85BDC9FD1C3A}") &&
				cell.HasFill && cell.FillAlpha >= 200 {
				rgb := cell.FillRGB
				if int(rgb[0])*3+int(rgb[1])*6+int(rgb[2]) < 1200 {
					base.rgb = [3]uint8{255, 255, 255}
				}
			}
			if txBody := tcNode.child("txBody"); txBody != nil {
				paras, bodyIns, bodyAnchor, hasBodyIns := parseTxBody(txBody, theme, base)
				cell.Paragraphs = paras
				cell.Anchor = bodyAnchor
				if hasBodyIns {
					cell.Insets = bodyIns
				}
			}
			if tcPr != nil {
				// In PowerPoint DrawingML, tcPr margins (marL/marR/marT/marB) override bodyPr insets on table cells.
				if v, ok := tcPr.attr("marL"); ok {
					cell.Insets.Left = float32(emuPt(v))
				}
				if v, ok := tcPr.attr("marR"); ok {
					cell.Insets.Right = float32(emuPt(v))
				}
				if v, ok := tcPr.attr("marT"); ok {
					cell.Insets.Top = float32(emuPt(v))
				}
				if v, ok := tcPr.attr("marB"); ok {
					cell.Insets.Bottom = float32(emuPt(v))
				}
				if anc, ok := tcPr.attr("anchor"); ok {
					cell.Anchor = parseVAnchor(anc)
				}
				cell.BorderL = parseTableBorder(tcPr.child("lnL"), theme)
				cell.BorderR = parseTableBorder(tcPr.child("lnR"), theme)
				cell.BorderT = parseTableBorder(tcPr.child("lnT"), theme)
				cell.BorderB = parseTableBorder(tcPr.child("lnB"), theme)
			}
			row.Cells = append(row.Cells, cell)
		}
		tbl.Rows = append(tbl.Rows, row)
	}
	if len(tbl.Rows) == 0 {
		return nil
	}

	return &Shape{
		ID:       allocID(),
		Kind:     ShapeTable,
		X:        x,
		Y:        y,
		W:        w,
		H:        h,
		Rotation: rot,
		FlipH:    fh,
		FlipV:    fv,
		Table:    tbl,
	}
}

func parseTableBorder(ln *xmlNode, theme *themeContext) TableBorder {
	if ln == nil || ln.child("noFill") != nil {
		return TableBorder{}
	}
	w := float32(0.75)
	if wStr, ok := ln.attr("w"); ok {
		wPt := float32(emuPt(wStr))
		if wPt <= 0 {
			return TableBorder{}
		}
		w = wPt
	}
	if sf := ln.child("solidFill"); sf != nil {
		if rgb, alpha, ok := theme.resolveColor(sf); ok {
			return TableBorder{
				Visible: true,
				Width:   w,
				RGB:     rgb,
				Alpha:   alpha,
			}
		}
	}
	return TableBorder{}
}

// --- Rich Text Body Parsing (<p:txBody> / <a:txBody>) ---

type runStyle struct {
	fontSize  float32
	bold      bool
	italic    bool
	underline bool
	rgb       [3]uint8
	alpha     uint8
	latinFont string
	eaFont    string
}

type paraStyle struct {
	align      TextAlign
	lineHeight float32
	spaceBef   float32
	spaceAft   float32
	bullet     string
	noBullet   bool
	run        runStyle
}

func defaultRunStyle() runStyle {
	return runStyle{
		fontSize: 18,
		rgb:      [3]uint8{28, 30, 36},
		alpha:    255,
	}
}

func parseTxBody(txBody *xmlNode, theme *themeContext, base runStyle) ([]TextParagraph, TextInsets, VAnchor, bool) {
	insets := TextInsets{Left: 7.2, Top: 3.6, Right: 7.2, Bottom: 3.6}
	anchor := AnchorTop
	hasInsets := false

	if bodyPr := txBody.child("bodyPr"); bodyPr != nil {
		if v, ok := bodyPr.attr("lIns"); ok {
			insets.Left = float32(emuPt(v))
			hasInsets = true
		}
		if v, ok := bodyPr.attr("tIns"); ok {
			insets.Top = float32(emuPt(v))
			hasInsets = true
		}
		if v, ok := bodyPr.attr("rIns"); ok {
			insets.Right = float32(emuPt(v))
			hasInsets = true
		}
		if v, ok := bodyPr.attr("bIns"); ok {
			insets.Bottom = float32(emuPt(v))
			hasInsets = true
		}
		if v, ok := bodyPr.attr("anchor"); ok {
			anchor = parseVAnchor(v)
		}
	}

	// Parse lstStyle defaults: defPPr and lvl1pPr..lvl9pPr.
	baseDef := paraStyle{run: base}
	lvlStyles := [9]paraStyle{}
	hasLvl := [9]bool{}
	if lst := txBody.child("lstStyle"); lst != nil {
		if dp := lst.child("defPPr"); dp != nil {
			applyPPrNode(dp, &baseDef, theme)
		}
		for i := 0; i < 9; i++ {
			tag := "lvl" + strconv.Itoa(i+1) + "pPr"
			if lp := lst.child(tag); lp != nil {
				st := baseDef
				applyPPrNode(lp, &st, theme)
				lvlStyles[i] = st
				hasLvl[i] = true
			}
		}
	}

	var paragraphs []TextParagraph
	for _, pNode := range txBody.children("p") {
		lvl := 0
		pPr := pNode.child("pPr")
		if pPr != nil {
			if lv, err := strconv.Atoi(pPr.attrVal("lvl")); err == nil && lv >= 0 && lv < 9 {
				lvl = lv
			}
		}
		pStyle := baseDef
		if hasLvl[lvl] {
			pStyle = lvlStyles[lvl]
		}
		if pPr != nil {
			applyPPrNode(pPr, &pStyle, theme)
		}

		para := TextParagraph{
			Align:      pStyle.align,
			LineHeight: pStyle.lineHeight,
			SpaceBef:   pStyle.spaceBef,
			SpaceAft:   pStyle.spaceAft,
		}
		if !pStyle.noBullet && pStyle.bullet != "" {
			para.Bullet = pStyle.bullet
		}

		for _, child := range pNode.Children {
			switch child.Local {
			case "r", "fld":
				rSt := pStyle.run
				if rPr := child.child("rPr"); rPr != nil {
					applyRPrNode(rPr, &rSt, theme)
				}
				txt := ""
				if tNode := child.child("t"); tNode != nil {
					txt = tNode.Text
				}
				if txt == "" {
					continue
				}
				para.Runs = append(para.Runs, TextRun{
					Text:      txt,
					LatinFont: rSt.latinFont, EastAsianFont: rSt.eaFont,
					FontFamily: chooseRunFont(txt, rSt),
					FontSize:   rSt.fontSize,
					Bold:       rSt.bold,
					Italic:     rSt.italic,
					Underline:  rSt.underline,
					RGB:        rSt.rgb,
					Alpha:      rSt.alpha,
				})
			case "br":
				rSt := pStyle.run
				if rPr := child.child("rPr"); rPr != nil {
					applyRPrNode(rPr, &rSt, theme)
				}
				para.Runs = append(para.Runs, TextRun{
					Text: "\n", Bold: rSt.bold, Italic: rSt.italic, Underline: rSt.underline,
					LatinFont: rSt.latinFont, EastAsianFont: rSt.eaFont,
					FontFamily: chooseRunFont("", rSt),
					FontSize:   rSt.fontSize,
					RGB:        rSt.rgb,
					Alpha:      rSt.alpha,
				})
			}
		}
		// Preserve empty paragraphs (e.g. blank lines) with endParaRPr font size.
		if len(para.Runs) == 0 {
			rSt := pStyle.run
			if endPr := pNode.child("endParaRPr"); endPr != nil {
				applyRPrNode(endPr, &rSt, theme)
			}
			para.Runs = append(para.Runs, TextRun{
				Text: "", Bold: rSt.bold, Italic: rSt.italic, Underline: rSt.underline,
				LatinFont: rSt.latinFont, EastAsianFont: rSt.eaFont,
				FontFamily: chooseRunFont("", rSt),
				FontSize:   rSt.fontSize,
				RGB:        rSt.rgb,
				Alpha:      rSt.alpha,
			})
		}
		paragraphs = append(paragraphs, para)
	}
	return paragraphs, insets, anchor, hasInsets
}

func applyPPrNode(pPr *xmlNode, st *paraStyle, theme *themeContext) {
	if algn, ok := pPr.attr("algn"); ok {
		switch algn {
		case "ctr":
			st.align = AlignCenter
		case "r":
			st.align = AlignRight
		case "just", "justLow", "dist":
			st.align = AlignJustify
		default:
			st.align = AlignLeft
		}
	}
	if defR := pPr.child("defRPr"); defR != nil {
		applyRPrNode(defR, &st.run, theme)
	}
	if lnSpc := pPr.child("lnSpc"); lnSpc != nil {
		if pct := lnSpc.child("spcPct"); pct != nil {
			if v, err := strconv.ParseFloat(pct.attrVal("val"), 64); err == nil && v > 0 {
				st.lineHeight = float32(v / 100000.0)
			}
		} else if pts := lnSpc.child("spcPts"); pts != nil {
			if v, err := strconv.ParseFloat(pts.attrVal("val"), 64); err == nil && v > 0 && st.run.fontSize > 0 {
				st.lineHeight = float32((v / 100.0) / float64(st.run.fontSize))
			}
		}
	}
	if sb := pPr.child("spcBef"); sb != nil {
		st.spaceBef = parseSpacingPt(sb, st.run.fontSize)
	}
	if sa := pPr.child("spcAft"); sa != nil {
		st.spaceAft = parseSpacingPt(sa, st.run.fontSize)
	}
	if pPr.child("buNone") != nil {
		st.noBullet = true
		st.bullet = ""
	} else if bc := pPr.child("buChar"); bc != nil {
		st.noBullet = false
		st.bullet = bc.attrVal("char")
	}
}

func parseSpacingPt(n *xmlNode, fontSize float32) float32 {
	if pts := n.child("spcPts"); pts != nil {
		if v, err := strconv.ParseFloat(pts.attrVal("val"), 64); err == nil {
			return float32(v / 100.0)
		}
	}
	if pct := n.child("spcPct"); pct != nil {
		if v, err := strconv.ParseFloat(pct.attrVal("val"), 64); err == nil {
			return float32(v/100000.0) * fontSize
		}
	}
	return 0
}

func applyRPrNode(rPr *xmlNode, st *runStyle, theme *themeContext) {
	if szStr, ok := rPr.attr("sz"); ok {
		if v, err := strconv.ParseFloat(szStr, 64); err == nil && v > 0 {
			st.fontSize = float32(v / 100.0)
		}
	}
	if bStr, ok := rPr.attr("b"); ok {
		st.bold = bStr == "1" || bStr == "true"
	}
	if iStr, ok := rPr.attr("i"); ok {
		st.italic = iStr == "1" || iStr == "true"
	}
	if uStr, ok := rPr.attr("u"); ok {
		st.underline = uStr != "" && uStr != "none"
	}
	if sf := rPr.child("solidFill"); sf != nil {
		if rgb, alpha, ok := theme.resolveColor(sf); ok {
			st.rgb = rgb
			st.alpha = alpha
		}
	}
	if l := rPr.child("latin"); l != nil {
		if tf := theme.resolveFont(l.attrVal("typeface")); tf != "" {
			st.latinFont = tf
		}
	}
	if ea := rPr.child("ea"); ea != nil {
		if tf := theme.resolveFont(ea.attrVal("typeface")); tf != "" {
			st.eaFont = tf
		}
	}
}

func chooseRunFont(text string, st runStyle) string {
	hasCJK := false
	for _, r := range text {
		if unicode.Is(unicode.Han, r) || (r >= 0x3000 && r <= 0x303F) || (r >= 0xFF00 && r <= 0xFFEF) {
			hasCJK = true
			break
		}
	}
	if hasCJK {
		if st.eaFont != "" {
			return st.eaFont
		}
		return st.latinFont
	}
	if st.latinFont != "" {
		return st.latinFont
	}
	return st.eaFont
}

func parseVAnchor(v string) VAnchor {
	switch v {
	case "ctr":
		return AnchorMiddle
	case "b":
		return AnchorBottom
	default:
		return AnchorTop
	}
}

func syncFlatTextFromParagraphs(sh *Shape) {
	if len(sh.Paragraphs) == 0 {
		return
	}
	var lines []string
	sh.Align = sh.Paragraphs[0].Align
	setStyle := false
	for _, p := range sh.Paragraphs {
		var sb strings.Builder
		if p.Bullet != "" {
			sb.WriteString(p.Bullet)
			sb.WriteByte(' ')
		}
		for _, r := range p.Runs {
			sb.WriteString(r.Text)
			if !setStyle && (r.Text != "" || len(sh.Paragraphs) == 1) {
				if r.FontSize > 0 {
					sh.FontSize = r.FontSize
				}
				sh.Bold = r.Bold
				sh.Italic = r.Italic
				sh.TextRGB = r.RGB
				setStyle = true
			}
		}
		lines = append(lines, sb.String())
	}
	sh.Text = strings.Join(lines, "\n")
}

func emuPt(s string) float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return v / EMUPerPt
}

func parseHexRGB(hex string) ([3]uint8, bool) {
	if len(hex) != 6 {
		return [3]uint8{}, false
	}
	var out [3]uint8
	for i := 0; i < 3; i++ {
		v, err := strconv.ParseUint(hex[2*i:2*i+2], 16, 8)
		if err != nil {
			return [3]uint8{}, false
		}
		out[i] = uint8(v)
	}
	return out, true
}
