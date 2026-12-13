// Package ppt implements a lossless round-trip .pptx (PresentationML + DrawingML)
// vector slide engine built directly on Go's standard library + internal/core/ooxml.
//
// Coordinates use logical typographic points (1 pt = 12,700 EMU), defaulting to the
// canonical 16:9 widescreen stage (960 x 540 pt = 13.333" x 7.5").
package ppt

import (
	"math"
	"strings"

	"github.com/lgqfhwy/silkpane/internal/core/export"
	"github.com/lgqfhwy/silkpane/internal/core/ooxml"
)

const (
	StageW      = 960.0
	StageH      = 540.0
	SlideEMUW   = 12192000.0
	SlideEMUH   = 6858000.0
	EMUPerPt    = 12700.0
	EMUPerUnitX = SlideEMUW / StageW // 12700 EMU per pt
	EMUPerUnitY = SlideEMUH / StageH
)

// ShapeKind identifies the high-level element type drawn on a slide stage.
type ShapeKind string

const (
	ShapeText      ShapeKind = "text"
	ShapeRect      ShapeKind = "rect"
	ShapeRoundRect ShapeKind = "roundrect"
	ShapeEllipse   ShapeKind = "ellipse"
	ShapeLine      ShapeKind = "line"
	ShapeImage     ShapeKind = "image"
	ShapeTable     ShapeKind = "table"
	ShapePreset    ShapeKind = "preset"
)

// TextAlign mirrors DrawingML ST_TextAlignType (a:pPr/@algn).
type TextAlign uint8

const (
	AlignLeft TextAlign = iota
	AlignCenter
	AlignRight
	AlignJustify
)

// VAnchor mirrors DrawingML ST_TextAnchoringType (a:bodyPr/@anchor / a:tcPr/@anchor).
type VAnchor uint8

const (
	AnchorTop VAnchor = iota
	AnchorMiddle
	AnchorBottom
)

// TextInsets holds inner padding around a text box or table cell in stage points.
type TextInsets struct {
	Left, Top, Right, Bottom float32
}

// TextRun is a styled span of text inside a paragraph.
type TextRun struct {
	Text                     string
	LatinFont, EastAsianFont string
	FontFamily               string
	FontSize                 float32 // pt
	Bold                     bool
	Italic                   bool
	Underline                bool
	RGB                      [3]uint8
	Alpha                    uint8 // 0 = opaque (255)
}

// TextParagraph is one DrawingML paragraph (<a:p>) with alignment, spacing, and rich runs.
type TextParagraph struct {
	Align      TextAlign
	LineHeight float32 // multiple of font size (e.g. 1.17); 0 = font natural leading
	SpaceBef   float32 // pt before paragraph
	SpaceAft   float32 // pt after paragraph
	Bullet     string
	Runs       []TextRun
}

// TableBorder describes one edge of an OOXML table cell.
type TableBorder struct {
	Visible bool
	Width   float32 // pt
	RGB     [3]uint8
	Alpha   uint8
}

// TableCell represents one <a:tc> in an OOXML table.
type TableCell struct {
	Paragraphs []TextParagraph
	Anchor     VAnchor
	Insets     TextInsets
	HasFill    bool
	FillRGB    [3]uint8
	FillAlpha  uint8
	BorderL    TableBorder
	BorderR    TableBorder
	BorderT    TableBorder
	BorderB    TableBorder
	GridSpan   int // horizontal merge span (>=1)
	RowSpan    int // vertical merge span (>=1)
	HMerge     bool
	VMerge     bool
}

// TableRow represents one <a:tr> in an OOXML table.
type TableRow struct {
	sourceIndex int     // one-based row index in the original table
	Height      float32 // pt
	Cells       []TableCell
}

// Table represents an OOXML DrawingML table (<a:tbl>).
type Table struct {
	sourceCols []int // one-based column indices, zero for inserted columns
	owner      *Slide
	ColWidths  []float32 // pt
	Rows       []TableRow
}

// Shape is a positioned, rotatable vector, image, or table element in the slide scene graph.
type Shape struct {
	owner      *Slide
	ID         int
	Kind       ShapeKind
	PresetGeom string // exact DrawingML prstGeom name, e.g. "rect", "downArrow", "roundRect"
	X, Y       float32
	W, H       float32
	Rotation   float32 // degrees clockwise
	FlipH      bool
	FlipV      bool

	// Flat text fields (maintained for simple creation, editing, and PDF export)
	Text     string
	FontSize float32
	Bold     bool
	Italic   bool
	Align    TextAlign
	TextRGB  [3]uint8

	// Rich DrawingML text layout
	Paragraphs []TextParagraph
	Insets     TextInsets
	HasInsets  bool
	Anchor     VAnchor

	// Fill & Stroke
	FillRGB     [3]uint8
	FillAlpha   uint8 // 0 treated as 255
	HasFill     bool
	StrokeRGB   [3]uint8
	StrokeAlpha uint8   // 0 treated as 255
	StrokeWidth float32 // pt
	Dashed      bool
	HasStroke   bool
	HeadArrow   bool
	TailArrow   bool

	// Embedded picture (<p:pic>)
	ImagePart  string
	ImageBytes []byte
	VideoPart  string     // Local media related to this poster, loaded only on playback.
	SrcRect    [4]float32 // normalized l, t, r, b crop in [0..1]

	// Embedded OOXML table (<a:tbl>)
	Table  *Table
	source *shapeSource
	copied bool // a duplicate must receive its own DrawingML object ID
}

// Slide represents one slide in a presentation deck.
type Slide struct {
	deck        *Deck
	BgRGB       [3]uint8
	BgImagePart string
	BgImageData []byte
	BgSrcRect   [4]float32
	Shapes      []*Shape
	Notes       string
	Part        string // original OPC part name if loaded from .pptx
	Dirty       bool
	source      *slideSource
	written     bool
	bgEdited    bool
}

// Deck is an editable presentation document backed by an OPC package.
type Deck struct {
	Pkg                 *ooxml.Package
	Path                string
	SlideW              float32 // pt (default 960)
	SlideH              float32 // pt (default 540)
	Slides              []*Slide
	original            *ooxml.Package
	nextPart, nextMedia int
	NextID              int
	Dirty               bool
}

// StageSize returns the slide stage dimensions in points (defaults to 960 x 540).
func (d *Deck) StageSize() (float32, float32) {
	if d != nil && d.SlideW > 0 && d.SlideH > 0 {
		return d.SlideW, d.SlideH
	}
	return StageW, StageH
}

// Guide represents a Figma/Keynote-style smart alignment guide line.
type Guide struct {
	Vertical bool
	Pos      float32 // X if Vertical, Y if horizontal
}

// NewDeck creates a 1-slide widescreen deck with default title and subtitle placeholders.
func NewDeck() *Deck {
	d := &Deck{
		Pkg:    ooxml.NewPackage(),
		SlideW: StageW,
		SlideH: StageH,
		NextID: 1,
	}
	d.AddSlide("Untitled Presentation", "Click to edit subtitle or press ⌘K to add shapes")
	d.Dirty = false
	return d
}

// NewBlankDeck creates an empty 1-slide widescreen deck with no pre-filled shapes.
func NewBlankDeck() *Deck {
	d := &Deck{
		Pkg:    ooxml.NewPackage(),
		SlideW: StageW,
		SlideH: StageH,
		NextID: 1,
	}
	d.AddSlide("", "")
	d.Dirty = false
	return d
}

// AddSlide appends a clean minimalist slide with title and body shapes.
func (d *Deck) AddSlide(title, body string) *Slide {
	s := &Slide{deck: d,
		BgRGB: [3]uint8{255, 255, 255},
		Dirty: true,
	}
	if title != "" {
		s.Shapes = append(s.Shapes, &Shape{
			ID:       d.allocID(),
			Kind:     ShapeText,
			X:        72,
			Y:        68,
			W:        816,
			H:        84,
			Text:     title,
			FontSize: 38,
			Bold:     true,
			TextRGB:  [3]uint8{22, 24, 29},
		})
	}
	if body != "" {
		s.Shapes = append(s.Shapes, &Shape{
			ID:       d.allocID(),
			Kind:     ShapeText,
			X:        72,
			Y:        176,
			W:        816,
			H:        290,
			Text:     body,
			FontSize: 20,
			TextRGB:  [3]uint8{72, 78, 90},
		})
	}
	w, h := d.StageSize()
	for _, sh := range s.Shapes {
		sh.X, sh.W = sh.X*w/StageW, sh.W*w/StageW
		sh.Y, sh.H = sh.Y*h/StageH, sh.H*h/StageH
		sh.attach(s)
	}
	s.Part = d.newSlidePart()
	d.Slides = append(d.Slides, s)
	d.Dirty = true
	return s
}

func (d *Deck) allocID() int {
	id := d.NextID
	d.NextID++
	return id
}

// AddShape appends a new vector shape to slideIdx.
func (d *Deck) AddShape(slideIdx int, kind ShapeKind) *Shape {
	switch kind {
	case ShapeTable:
		return d.InsertTable(slideIdx, 3, 3)
	case ShapeText, ShapeRect, ShapeRoundRect, ShapeEllipse, ShapeLine, ShapePreset:
		return d.addShape(slideIdx, kind)
	default:
		return d.AddPresetShape(slideIdx, string(kind))
	}
}

func (d *Deck) addShape(slideIdx int, kind ShapeKind) *Shape {
	if slideIdx < 0 || slideIdx >= len(d.Slides) {
		return nil
	}
	sh := &Shape{
		ID:          d.allocID(),
		Kind:        kind,
		X:           360,
		Y:           200,
		W:           240,
		H:           120,
		FontSize:    18,
		TextRGB:     [3]uint8{28, 32, 38},
		FillAlpha:   255,
		StrokeAlpha: 255,
		StrokeWidth: 1.5,
	}
	switch kind {
	case ShapeText:
		sh.Text = "New Text"
	case ShapeRect, ShapeRoundRect, ShapePreset:
		sh.HasFill = true
		sh.FillRGB = [3]uint8{239, 244, 255}
		sh.HasStroke = true
		sh.StrokeRGB = [3]uint8{59, 130, 246}
		sh.Text = "Shape"
	case ShapeEllipse:
		sh.W, sh.H = 160, 160
		sh.HasFill = true
		sh.FillRGB = [3]uint8{240, 253, 244}
		sh.HasStroke = true
		sh.StrokeRGB = [3]uint8{34, 197, 94}
		sh.Text = "Node"
	case ShapeLine:
		sh.H = 4
		sh.HasStroke = true
		sh.StrokeRGB = [3]uint8{100, 116, 139}
	}
	w, h := d.StageSize()
	sh.W, sh.H = min(w*.9, sh.W), min(h*.9, sh.H)
	sh.X, sh.Y = (w-sh.W)/2, (h-sh.H)/2
	sh.attach(d.Slides[slideIdx])
	d.Slides[slideIdx].Shapes = append(d.Slides[slideIdx].Shapes, sh)
	d.Slides[slideIdx].Dirty = true
	d.Dirty = true
	return sh
}

// SnapPosition snaps a moving shape to slide center or sibling edges/centers (threshold in stage pt).
func SnapPosition(slide *Slide, moving *Shape, threshold float32) (dx, dy float32, guides []Guide) {
	return snapPosition(slide, moving, threshold, StageW, StageH)
}

func (d *Deck) SnapPosition(slide *Slide, moving *Shape, threshold float32) (float32, float32, []Guide) {
	w, h := d.StageSize()
	return snapPosition(slide, moving, threshold, w, h)
}

func snapPosition(slide *Slide, moving *Shape, threshold, w, h float32) (dx, dy float32, guides []Guide) {
	if slide == nil || moving == nil {
		return 0, 0, nil
	}
	bestDX := threshold + 1
	bestDY := threshold + 1
	var snapX, snapY float32
	hasX, hasY := false, false

	candX := []float32{w / 2}
	candY := []float32{h / 2}
	for _, other := range slide.Shapes {
		if other == moving {
			continue
		}
		candX = append(candX, other.X, other.X+other.W/2, other.X+other.W)
		candY = append(candY, other.Y, other.Y+other.H/2, other.Y+other.H)
	}

	movX := []float32{moving.X, moving.X + moving.W/2, moving.X + moving.W}
	movY := []float32{moving.Y, moving.Y + moving.H/2, moving.Y + moving.H}

	for _, mx := range movX {
		for _, cx := range candX {
			diff := cx - mx
			if abs := float32(math.Abs(float64(diff))); abs <= threshold && abs < bestDX {
				bestDX = abs
				dx = diff
				snapX = cx
				hasX = true
			}
		}
	}
	for _, my := range movY {
		for _, cy := range candY {
			diff := cy - my
			if abs := float32(math.Abs(float64(diff))); abs <= threshold && abs < bestDY {
				bestDY = abs
				dy = diff
				snapY = cy
				hasY = true
			}
		}
	}
	if hasX {
		guides = append(guides, Guide{Vertical: true, Pos: snapX})
	}
	if hasY {
		guides = append(guides, Guide{Vertical: false, Pos: snapY})
	}
	return dx, dy, guides
}

// FromMarkdown splits Markdown source by headings (# / ##) or '---' rules into a clean deck.
func FromMarkdown(mdSrc string) *Deck {
	d := &Deck{Pkg: ooxml.NewPackage(), SlideW: StageW, SlideH: StageH, NextID: 1}
	lines := strings.Split(mdSrc, "\n")
	curTitle := ""
	var curBody []string
	flush := func() {
		body := strings.TrimSpace(strings.Join(curBody, "\n"))
		if curTitle != "" || body != "" {
			d.AddSlide(curTitle, body)
		}
		curTitle = ""
		curBody = nil
	}
	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if trim == "---" {
			flush()
			continue
		}
		if strings.HasPrefix(trim, "# ") || strings.HasPrefix(trim, "## ") {
			if curTitle != "" || len(curBody) > 0 {
				flush()
			}
			curTitle = strings.TrimSpace(strings.TrimLeft(trim, "#"))
			continue
		}
		if trim != "" {
			curBody = append(curBody, trim)
		}
	}
	flush()
	if len(d.Slides) == 0 {
		d.AddSlide("Presentation", "")
	}
	return d
}

// ExportPDF renders the deck into a 16:9 widescreen vector PDF.
func (d *Deck) ExportPDF(outPath string) error {
	pages := make([]export.SlidePage, 0, len(d.Slides))
	for _, s := range d.Slides {
		sp := export.SlidePage{BgRGB: s.BgRGB}
		for _, sh := range s.Shapes {
			k := string(sh.Kind)
			if sh.Kind == ShapeRoundRect {
				k = "rect"
			}
			sp.Items = append(sp.Items, export.SlideItem{
				Kind:      k,
				X:         float64(sh.X),
				Y:         float64(sh.Y),
				W:         float64(sh.W),
				H:         float64(sh.H),
				Text:      sh.Text,
				FontSize:  float64(sh.FontSize),
				Bold:      sh.Bold,
				FillRGB:   sh.FillRGB,
				HasFill:   sh.HasFill,
				StrokeRGB: sh.StrokeRGB,
				HasStroke: sh.HasStroke,
				TextRGB:   sh.TextRGB,
			})
		}
		pages = append(pages, sp)
	}
	return export.ExportSlidesPDF(outPath, pages)
}

// NewSampleDeck creates a crisp Keynote-style sample deck showcasing vector shapes & typography.
func NewSampleDeck() *Deck {
	d := &Deck{Pkg: ooxml.NewPackage(), SlideW: StageW, SlideH: StageH, NextID: 1}
	// Slide 1: Cover
	s1 := &Slide{
		BgRGB: [3]uint8{250, 250, 252},
		Shapes: []*Shape{
			{ID: d.allocID(), Kind: ShapeRoundRect, X: 72, Y: 96, W: 148, H: 36, HasFill: true, FillRGB: [3]uint8{235, 243, 255}, Text: "PURE GO · GPU", FontSize: 13, Bold: true, TextRGB: [3]uint8{37, 99, 235}},
			{ID: d.allocID(), Kind: ShapeText, X: 72, Y: 156, W: 800, H: 110, Text: "Silkpane Presentation", FontSize: 48, Bold: true, TextRGB: [3]uint8{17, 24, 39}},
			{ID: d.allocID(), Kind: ShapeText, X: 72, Y: 274, W: 720, H: 80, Text: "Fastest, cleanest, single-binary cross-platform office suite powered by egoist/mygo.", FontSize: 21, TextRGB: [3]uint8{100, 116, 139}},
			{ID: d.allocID(), Kind: ShapeLine, X: 72, Y: 400, W: 220, H: 3, HasStroke: true, StrokeRGB: [3]uint8{37, 99, 235}},
		},
	}
	// Slide 2: Architecture Pillars
	s2 := &Slide{
		BgRGB: [3]uint8{255, 255, 255},
		Shapes: []*Shape{
			{ID: d.allocID(), Kind: ShapeText, X: 68, Y: 52, W: 820, H: 60, Text: "Three Pillars of Engineering", FontSize: 34, Bold: true, TextRGB: [3]uint8{17, 24, 39}},
			{ID: d.allocID(), Kind: ShapeRoundRect, X: 68, Y: 150, W: 256, H: 290, HasFill: true, FillRGB: [3]uint8{248, 250, 252}, HasStroke: true, StrokeRGB: [3]uint8{226, 232, 240}, Text: "⚡ Ultra Fast\n\n< 80 ms cold boot\n120 fps Metal/D3D11\n0.0% idle CPU", FontSize: 18, TextRGB: [3]uint8{30, 41, 59}},
			{ID: d.allocID(), Kind: ShapeRoundRect, X: 352, Y: 150, W: 256, H: 290, HasFill: true, FillRGB: [3]uint8{248, 250, 252}, HasStroke: true, StrokeRGB: [3]uint8{226, 232, 240}, Text: "🪶 Minimal Binary\n\nPure Go CGO=0\nZero Chromium bloat\n0 MB OS PDF engine", FontSize: 18, TextRGB: [3]uint8{30, 41, 59}},
			{ID: d.allocID(), Kind: ShapeRoundRect, X: 636, Y: 150, W: 256, H: 290, HasFill: true, FillRGB: [3]uint8{248, 250, 252}, HasStroke: true, StrokeRGB: [3]uint8{226, 232, 240}, Text: "✨ Typora Calm\n\nZero Ribbon noise\n⌘K Command Palette\n8 native file formats", FontSize: 18, TextRGB: [3]uint8{30, 41, 59}},
		},
	}
	d.Slides = []*Slide{s1, s2}
	for _, s := range d.Slides {
		s.deck = d
		s.Part = d.newSlidePart()
		for _, sh := range s.Shapes {
			sh.attach(s)
		}
	}
	d.Dirty = false
	return d
}

const defaultPptxRootRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="ppt/presentation.xml"/>
</Relationships>`

const defaultSlideMasterRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/slideLayout" Target="../slideLayouts/slideLayout1.xml"/>
  <Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/theme" Target="../theme/theme1.xml"/>
</Relationships>`

const defaultSlideLayoutRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/slideMaster" Target="../slideMasters/slideMaster1.xml"/>
</Relationships>`

const defaultSlideMasterXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<p:sldMaster xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main">
  <p:cSld><p:spTree><p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr><p:grpSpPr/></p:spTree></p:cSld>
  <p:clrMap bg1="lt1" tx1="dk1" bg2="lt2" tx2="dk2" accent1="accent1" accent2="accent2" accent3="accent3" accent4="accent4" accent5="accent5" accent6="accent6" hlink="hlink" folHlink="folHlink"/>
  <p:sldLayoutIdLst><p:sldLayoutId id="2147483649" r:id="rId1"/></p:sldLayoutIdLst>
</p:sldMaster>`

const defaultSlideLayoutXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<p:sldLayout xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main" type="blank">
  <p:cSld name="Blank"><p:spTree><p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr><p:grpSpPr/></p:spTree></p:cSld>
</p:sldLayout>`

const defaultThemeXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<a:theme xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" name="Silkpane Theme">
  <a:themeElements>
    <a:clrScheme name="Silkpane">
      <a:dk1><a:srgbClr val="111827"/></a:dk1>
      <a:lt1><a:srgbClr val="FFFFFF"/></a:lt1>
      <a:dk2><a:srgbClr val="1E293B"/></a:dk2>
      <a:lt2><a:srgbClr val="F8FAFC"/></a:lt2>
      <a:accent1><a:srgbClr val="2563EB"/></a:accent1>
      <a:accent2><a:srgbClr val="0EA5E9"/></a:accent2>
      <a:accent3><a:srgbClr val="10B981"/></a:accent3>
      <a:accent4><a:srgbClr val="F59E0B"/></a:accent4>
      <a:accent5><a:srgbClr val="8B5CF6"/></a:accent5>
      <a:accent6><a:srgbClr val="EC4899"/></a:accent6>
      <a:hlink><a:srgbClr val="2563EB"/></a:hlink>
      <a:folHlink><a:srgbClr val="7C3AED"/></a:folHlink>
    </a:clrScheme>
    <a:fontScheme name="Silkpane">
      <a:majorFont><a:latin typeface="Helvetica Neue"/><a:ea typeface=""/><a:cs typeface=""/></a:majorFont>
      <a:minorFont><a:latin typeface="Helvetica Neue"/><a:ea typeface=""/><a:cs typeface=""/></a:minorFont>
    </a:fontScheme>
    <a:fmtScheme name="Silkpane">
      <a:fillStyleLst>
        <a:solidFill><a:schemeClr val="phClr"/></a:solidFill>
        <a:solidFill><a:schemeClr val="phClr"/></a:solidFill>
        <a:solidFill><a:schemeClr val="phClr"/></a:solidFill>
      </a:fillStyleLst>
      <a:lnStyleLst>
        <a:ln w="9525"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln>
        <a:ln w="19050"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln>
        <a:ln w="25400"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln>
      </a:lnStyleLst>
      <a:effectStyleLst>
        <a:effectStyle><a:effectLst/></a:effectStyle>
        <a:effectStyle><a:effectLst/></a:effectStyle>
        <a:effectStyle><a:effectLst/></a:effectStyle>
      </a:effectStyleLst>
      <a:bgFillStyleLst>
        <a:solidFill><a:schemeClr val="phClr"/></a:solidFill>
        <a:solidFill><a:schemeClr val="phClr"/></a:solidFill>
        <a:solidFill><a:schemeClr val="phClr"/></a:solidFill>
      </a:bgFillStyleLst>
    </a:fmtScheme>
  </a:themeElements>
</a:theme>`
