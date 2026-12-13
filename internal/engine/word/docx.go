// Package word implements a lossless round-trip .docx (WordprocessingML) engine
// built directly on Go's standard library + internal/core/ooxml — zero low-star
// third-party DOCX dependencies.
//
// It converts bidirectionally to github.com/egoist/mygo/ui/richtext.Text for
// editing on paper, Markdown
// conversion, and pure-Go vector PDF export.
package word

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"

	"github.com/lgqfhwy/silkpane/internal/core/export"
	"github.com/lgqfhwy/silkpane/internal/core/ooxml"
)

// Document holds an open .docx document with its lossless round-trip OPC package.
type Document struct {
	Pkg       *ooxml.Package
	Path      string
	Text      richtext.Text
	source    *documentSource
	RawSectPr string // preserved trailing <w:sectPr> XML for lossless page geometry
	Dirty     bool
}

// PageLayout is the document's final section geometry in device-independent pixels.
type PageLayout struct{ Width, Height, Left, Right, Top, Bottom float32 }

// PageLayout uses the same default A4 paper as a new document. Word stores
// page dimensions and margins in twentieths of a point (15 per DIP).
func (d *Document) PageLayout() PageLayout {
	var section *element
	if d.source != nil {
		section = d.source.body.child("sectPr")
	}
	if d.RawSectPr != section.xml() {
		section, _ = readXML(d.RawSectPr)
	}
	measure := func(n *element, attr string, fallback, minimum int) float32 {
		v, err := strconv.Atoi(n.attr(attr))
		if err != nil || v < minimum || v > 31680 {
			v = fallback
		}
		return float32(v) / 15
	}
	size, m := section.child("pgSz"), section.child("pgMar")
	w, h := measure(size, "w", 11906, 1440), measure(size, "h", 16838, 1440)
	margin := func(side string, extent float32) float32 { return min(measure(m, side, 1440, 0), extent*.45) }
	return PageLayout{Width: w, Height: h, Left: margin("left", w), Right: margin("right", w), Top: margin("top", h), Bottom: margin("bottom", h)}
}

// NewDocument creates an empty Word document.
func NewDocument() *Document {
	return &Document{
		Pkg:  ooxml.NewPackage(),
		Text: richtext.TextOf(richtext.Paragraph{}),
	}
}

// OpenDOCX opens an existing .docx archive, preserving all untouched OPC parts
// (themes, styles, headers, footers, comments, media, SmartArt) for lossless save.
func OpenDOCX(path string) (*Document, error) {
	pkg, err := ooxml.Open(path)
	if err != nil {
		return nil, err
	}
	return openFromPackage(pkg, path)
}

// OpenDOCXBytes opens a .docx from in-memory bytes.
func OpenDOCXBytes(data []byte) (*Document, error) {
	pkg, err := ooxml.OpenBytes(data)
	if err != nil {
		return nil, err
	}
	return openFromPackage(pkg, "")
}

// ExportPDF exports the Word document to an A4 vector PDF.
func (d *Document) ExportPDF(outPath string) error {
	return export.ExportDocumentPDF(outPath, "Word Document", d.exportBlocks())
}

func (d *Document) exportBlocks() []export.Block {
	var counts [9]int
	var blocks []export.Block
	for _, p := range d.Text.Paragraphs() {
		if p.Style.Row != richtext.NoRow {
			if p.Style.Row == richtext.HeaderRow || len(blocks) == 0 || blocks[len(blocks)-1].Table == nil {
				blocks = append(blocks, export.Block{})
			}
			var row []string
			for _, cell := range SplitCells(p.Runs) {
				row = append(row, strings.ReplaceAll(runString(cell), string(richtext.CellLineBreak), "\n"))
			}
			block := &blocks[len(blocks)-1]
			block.Table = append(block.Table, row)
			continue
		}
		for i := p.Style.Indent + 1; i < len(counts); i++ {
			counts[i] = 0
		}
		if p.Style.List != richtext.Numbers {
			counts[p.Style.Indent] = 0
		}
		b := export.Block{
			Heading: p.Style.Heading,
			Text:    strings.ReplaceAll(runString(p.Runs), string(richtext.CellLineBreak), "\n"),
			Quote:   p.Style.Quote,
			Code:    p.Style.CodeBlock,
		}
		switch p.Style.List {
		case richtext.Bullets:
			b.List = "•"
		case richtext.Numbers:
			counts[p.Style.Indent]++
			b.List = strconv.Itoa(counts[p.Style.Indent]) + "."
		case richtext.Tasks:
			if p.Style.Checked {
				b.List = "☑"
			} else {
				b.List = "☐"
			}
		}
		blocks = append(blocks, b)
	}
	return blocks
}

// FromMarkdown builds a Word Document directly from Markdown source.
func FromMarkdown(mdSrc string) *Document {
	return &Document{Pkg: ooxml.NewPackage(), Text: richtext.ParseMarkdown(mdSrc)}
}

// NewSampleDocument creates an elegant sample Word document ready for editing & round-trip saving.
func NewSampleDocument() *Document {
	return FromMarkdown("# Silkpane project brief\n\nUse this page to outline the project and record decisions.\n\n## Next steps\n\n- Define the first milestone.\n- Share the draft for review.")
}

func parseHexColor(hex string) (ui.Color, bool) {
	if len(hex) != 6 {
		return ui.Color{}, false
	}
	v, err := strconv.ParseUint(hex, 16, 24)
	if err != nil {
		return ui.Color{}, false
	}
	return ui.RGB(uint8(v>>16), uint8(v>>8), uint8(v)), true
}

const defaultDocxContentTypes = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Default Extension="xml" ContentType="application/xml"/>
  <Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
  <Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>
  <Override PartName="/word/numbering.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.numbering+xml"/>
</Types>`

const defaultDocxRootRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>
</Relationships>`

const defaultDocxDocRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>
  <Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/numbering" Target="numbering.xml"/>
</Relationships>`

const defaultDocxStyles = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:docDefaults>
    <w:rPrDefault><w:rPr><w:rFonts w:ascii="Helvetica" w:hAnsi="Helvetica" w:eastAsia="PingFang SC"/><w:color w:val="1F2328"/><w:sz w:val="22"/><w:szCs w:val="22"/></w:rPr></w:rPrDefault>
    <w:pPrDefault><w:pPr><w:spacing w:after="160" w:line="300" w:lineRule="auto"/></w:pPr></w:pPrDefault>
  </w:docDefaults>
  <w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/></w:style>
  <w:style w:type="paragraph" w:styleId="Heading1"><w:name w:val="heading 1"/><w:basedOn w:val="Normal"/><w:pPr><w:spacing w:before="240" w:after="140"/></w:pPr><w:rPr><w:b/><w:sz w:val="44"/><w:szCs w:val="44"/></w:rPr></w:style>
  <w:style w:type="paragraph" w:styleId="Heading2"><w:name w:val="heading 2"/><w:basedOn w:val="Normal"/><w:pPr><w:spacing w:before="220" w:after="120"/></w:pPr><w:rPr><w:b/><w:sz w:val="34"/><w:szCs w:val="34"/></w:rPr></w:style>
  <w:style w:type="paragraph" w:styleId="Heading3"><w:name w:val="heading 3"/><w:basedOn w:val="Normal"/><w:pPr><w:spacing w:before="180" w:after="100"/></w:pPr><w:rPr><w:b/><w:sz w:val="28"/><w:szCs w:val="28"/></w:rPr></w:style>
  <w:style w:type="paragraph" w:styleId="Heading4"><w:name w:val="heading 4"/><w:basedOn w:val="Normal"/><w:pPr><w:outlineLvl w:val="3"/></w:pPr><w:rPr><w:b/></w:rPr></w:style>
  <w:style w:type="paragraph" w:styleId="Heading5"><w:name w:val="heading 5"/><w:basedOn w:val="Normal"/><w:pPr><w:outlineLvl w:val="4"/></w:pPr><w:rPr><w:b/></w:rPr></w:style>
  <w:style w:type="paragraph" w:styleId="Heading6"><w:name w:val="heading 6"/><w:basedOn w:val="Normal"/><w:pPr><w:outlineLvl w:val="5"/></w:pPr><w:rPr><w:b/></w:rPr></w:style>
  <w:style w:type="paragraph" w:styleId="Quote"><w:name w:val="Quote"/><w:basedOn w:val="Normal"/><w:pPr><w:pBdr><w:left w:val="single" w:sz="18" w:space="12" w:color="CBD5E1"/></w:pBdr><w:ind w:left="360"/></w:pPr><w:rPr><w:i/><w:color w:val="57606A"/></w:rPr></w:style>
  <w:style w:type="paragraph" w:styleId="Code"><w:name w:val="Code"/><w:basedOn w:val="Normal"/><w:rPr><w:rFonts w:ascii="Courier New" w:hAnsi="Courier New"/><w:sz w:val="20"/></w:rPr></w:style>
</w:styles>`
