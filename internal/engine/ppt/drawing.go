package ppt

import (
	"encoding/xml"
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	drawNS     = "http://schemas.openxmlformats.org/drawingml/2006/main"
	presNS     = "http://schemas.openxmlformats.org/presentationml/2006/main"
	relNS      = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"
	namespaces = ` xmlns:a="` + drawNS + `" xmlns:p="` + presNS + `" xmlns:r="` + relNS + `"`
	groupProps = `<p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr><p:grpSpPr/>`
)

func esc(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func emu(v float32) int64         { return int64(math.Round(float64(v) * EMUPerPt)) }
func scaled(v float32, k int) int { return int(math.Round(float64(v) * float64(k))) }
func fill(rgb [3]uint8, alpha uint8) string {
	a := ""
	if alpha != 0 && alpha != 255 {
		a = fmt.Sprintf(`<a:alpha val="%d"/>`, (int(alpha)*100000+127)/255)
	}
	return fmt.Sprintf(`<a:solidFill><a:srgbClr val="%02X%02X%02X">%s</a:srgbClr></a:solidFill>`, rgb[0], rgb[1], rgb[2], a)
}

func xfrm(sh *Shape, tag string) string {
	return fmt.Sprintf(`<%s rot="%d" flipH="%t" flipV="%t"><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></%s>`, tag, scaled(sh.Rotation, 60000), sh.FlipH, sh.FlipV, emu(sh.X), emu(sh.Y), emu(sh.W), emu(sh.H), tag)
}

func line(tag string, b TableBorder, extras string) string {
	if !b.Visible {
		return "<" + tag + "><a:noFill/></" + tag + ">"
	}
	w := b.Width
	if w <= 0 {
		w = 1.5
	}
	return fmt.Sprintf(`<%s w="%d">%s%s</%s>`, tag, emu(w), fill(b.RGB, b.Alpha), extras, tag)
}

func shapeProps(sh *Shape) string {
	preset := sh.PresetGeom
	if preset == "" {
		switch sh.Kind {
		case ShapeRoundRect:
			preset = "roundRect"
		case ShapeLine, ShapeEllipse:
			preset = string(sh.Kind)
		default:
			preset = "rect"
		}
	}
	f := "<a:noFill/>"
	if sh.HasFill {
		f = fill(sh.FillRGB, sh.FillAlpha)
	}
	var extra string
	if sh.Dashed {
		extra += `<a:prstDash val="dash"/>`
	}
	if sh.HeadArrow {
		extra += `<a:headEnd type="triangle"/>`
	}
	if sh.TailArrow {
		extra += `<a:tailEnd type="triangle"/>`
	}
	return "<p:spPr>" + xfrm(sh, "a:xfrm") + `<a:prstGeom prst="` + esc(preset) + `"><a:avLst/></a:prstGeom>` + f + line("a:ln", TableBorder{sh.HasStroke, sh.StrokeWidth, sh.StrokeRGB, sh.StrokeAlpha}, extra) + "</p:spPr>"
}

func blip(rid string, crop [4]float32) string {
	return fmt.Sprintf(`<a:blip r:embed="%s"/><a:srcRect l="%d" t="%d" r="%d" b="%d"/><a:stretch><a:fillRect/></a:stretch>`, esc(rid), scaled(crop[0], 100000), scaled(crop[1], 100000), scaled(crop[2], 100000), scaled(crop[3], 100000))
}

func background(s *Slide, rid string) string {
	f := fill(s.BgRGB, 255)
	if s.BgImagePart != "" {
		f = "<a:blipFill>" + blip(rid, s.BgSrcRect) + "</a:blipFill>"
	}
	return "<p:bg><p:bgPr>" + f + "<a:effectLst/></p:bgPr></p:bg>"
}

func anchorName(a VAnchor) string { return [...]string{"t", "ctr", "b"}[min(a, AnchorBottom)] }
func runProps(tag string, r TextRun) string {
	size := ""
	if r.FontSize > 0 {
		size = fmt.Sprintf(` sz="%d"`, scaled(r.FontSize, 100))
	}
	u := "none"
	if r.Underline {
		u = "sng"
	}
	latin, ea := r.LatinFont, r.EastAsianFont
	if latin == "" && ea == "" {
		latin, ea = r.FontFamily, r.FontFamily
	}
	fonts := ""
	if latin != "" {
		fonts += `<a:latin typeface="` + esc(latin) + `"/>`
	}
	if ea != "" {
		fonts += `<a:ea typeface="` + esc(ea) + `"/>`
	}
	return fmt.Sprintf(`<%s%s b="%t" i="%t" u="%s">%s%s</%s>`, tag, size, r.Bold, r.Italic, u, fill(r.RGB, r.Alpha), fonts, tag)
}

func writeText(b *strings.Builder, tag string, pp []TextParagraph, ins TextInsets, anchor VAnchor, hasIns bool) {
	fmt.Fprintf(b, `<%s><a:bodyPr anchor="%s"`, tag, anchorName(anchor))
	if hasIns {
		fmt.Fprintf(b, ` lIns="%d" tIns="%d" rIns="%d" bIns="%d"`, emu(ins.Left), emu(ins.Top), emu(ins.Right), emu(ins.Bottom))
	}
	b.WriteString("/><a:lstStyle/>")
	if len(pp) == 0 {
		b.WriteString("<a:p/>")
	}
	for _, p := range pp {
		algn := [...]string{"l", "ctr", "r", "just"}[min(p.Align, AlignJustify)]
		fmt.Fprintf(b, `<a:p><a:pPr algn="%s">`, algn)
		if p.LineHeight > 0 {
			fmt.Fprintf(b, `<a:lnSpc><a:spcPct val="%d"/></a:lnSpc>`, scaled(p.LineHeight, 100000))
		}
		if p.SpaceBef != 0 {
			fmt.Fprintf(b, `<a:spcBef><a:spcPts val="%d"/></a:spcBef>`, scaled(p.SpaceBef, 100))
		}
		if p.SpaceAft != 0 {
			fmt.Fprintf(b, `<a:spcAft><a:spcPts val="%d"/></a:spcAft>`, scaled(p.SpaceAft, 100))
		}
		if p.Bullet != "" {
			fmt.Fprintf(b, `<a:buChar char="%s"/>`, esc(p.Bullet))
		}
		b.WriteString("</a:pPr>")
		for _, r := range p.Runs {
			if r.Text == "" {
				continue
			}
			if r.Text == "\n" {
				b.WriteString("<a:br>" + runProps("a:rPr", r) + "</a:br>")
				continue
			}
			b.WriteString("<a:r>" + runProps("a:rPr", r) + "<a:t>" + esc(r.Text) + "</a:t></a:r>")
		}
		if len(p.Runs) > 0 && p.Runs[len(p.Runs)-1].Text == "" {
			b.WriteString(runProps("a:endParaRPr", p.Runs[len(p.Runs)-1]))
		}
		b.WriteString("</a:p>")
	}
	b.WriteString("</" + tag + ">")
}

func writeTable(b *strings.Builder, sh *Shape) {
	t := sh.Table
	b.WriteString(`<a:graphic><a:graphicData uri="` + drawNS + `/table"><a:tbl><a:tblPr/><a:tblGrid>`)
	var w, h float32
	for _, v := range t.ColWidths {
		w += v
	}
	for _, r := range t.Rows {
		h += r.Height
	}
	for _, v := range t.ColWidths {
		if w > 0 {
			v = v / w * sh.W
		}
		fmt.Fprintf(b, `<a:gridCol w="%d"/>`, emu(v))
	}
	b.WriteString("</a:tblGrid>")
	for _, row := range t.Rows {
		rh := row.Height
		if h > 0 {
			rh = rh / h * sh.H
		}
		fmt.Fprintf(b, `<a:tr h="%d">`, emu(rh))
		for _, c := range row.Cells {
			fmt.Fprintf(b, `<a:tc gridSpan="%d" rowSpan="%d" hMerge="%t" vMerge="%t">`, max(1, c.GridSpan), max(1, c.RowSpan), c.HMerge, c.VMerge)
			writeText(b, "a:txBody", c.Paragraphs, TextInsets{}, c.Anchor, false)
			fmt.Fprintf(b, `<a:tcPr marL="%d" marR="%d" marT="%d" marB="%d" anchor="%s">`, emu(c.Insets.Left), emu(c.Insets.Right), emu(c.Insets.Top), emu(c.Insets.Bottom), anchorName(c.Anchor))
			b.WriteString(line("a:lnL", c.BorderL, "") + line("a:lnR", c.BorderR, "") + line("a:lnT", c.BorderT, "") + line("a:lnB", c.BorderB, ""))
			if c.HasFill {
				b.WriteString(fill(c.FillRGB, c.FillAlpha))
			} else {
				b.WriteString("<a:noFill/>")
			}
			b.WriteString("</a:tcPr></a:tc>")
		}
		b.WriteString("</a:tr>")
	}
	b.WriteString("</a:tbl></a:graphicData></a:graphic>")
}

func shapeXML(sh *Shape, id int, rid string) string {
	prop := `<p:cNvPr id="` + strconv.Itoa(id) + `" name="Shape ` + strconv.Itoa(id) + `"/>`
	var b strings.Builder
	switch sh.Kind {
	case ShapeImage:
		b.WriteString("<p:pic><p:nvPicPr>" + prop + "<p:cNvPicPr/><p:nvPr/></p:nvPicPr><p:blipFill>" + blip(rid, sh.SrcRect) + "</p:blipFill>" + shapeProps(sh) + "</p:pic>")
	case ShapeTable:
		b.WriteString("<p:graphicFrame><p:nvGraphicFramePr>" + prop + "<p:cNvGraphicFramePr/><p:nvPr/></p:nvGraphicFramePr>" + xfrm(sh, "p:xfrm"))
		writeTable(&b, sh)
		b.WriteString("</p:graphicFrame>")
	default:
		txBox := ""
		if sh.Kind == ShapeText {
			txBox = ` txBox="1"`
		}
		b.WriteString("<p:sp><p:nvSpPr>" + prop + "<p:cNvSpPr" + txBox + "/><p:nvPr/></p:nvSpPr>" + shapeProps(sh))
		if sh.Text != "" || len(sh.Paragraphs) > 0 || sh.Kind == ShapeText {
			in, anc, has := sh.Insets, sh.Anchor, sh.HasInsets
			if len(sh.Paragraphs) == 0 && !has {
				in = TextInsets{10, 8, 10, 8}
				has = true
				if sh.Kind == ShapeRoundRect && !strings.Contains(sh.Text, "\n") {
					anc = AnchorMiddle
				}
			}
			writeText(&b, "p:txBody", paragraphs(sh), in, anc, has)
		}
		b.WriteString("</p:sp>")
	}
	return b.String()
}
