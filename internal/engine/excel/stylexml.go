package excel

import (
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

const smlNS = "http://schemas.openxmlformats.org/spreadsheetml/2006/main"
const styleOrder = "numFmts fonts fills borders cellStyleXfs cellXfs cellStyles dxfs tableStyles colors extLst"

var fmtCodes = [...]string{"General", "#,##0", "#,##0.00", "0.0%", "¥#,##0.00", "$#,##0.00"}
var alignNames = [...]string{"general", "left", "center", "right"}

func rgbValue(s string) (rgb [3]uint8, ok bool) {
	if len(s) == 8 {
		s = s[2:]
	}
	if len(s) != 6 {
		return
	}
	_, err := hex.Decode(rgb[:], []byte(s))
	return rgb, err == nil
}

func styleGroups(raw []byte) map[string][]xmlPart {
	groups := map[string][]xmlPart{}
	_, _, kids := parts(raw)
	for _, k := range kids {
		_, _, groups[k.Name.Local] = parts(k.raw)
	}
	return groups
}

func formatIDs(g map[string][]xmlPart) map[int]NumberFormat {
	ids := map[int]NumberFormat{1: FmtInteger, 2: FmtDecimal, 3: FmtInteger, 4: FmtDecimal, 7: FmtUSD, 8: FmtUSD, 9: FmtPercent, 10: FmtPercent}
	for _, n := range g["numFmts"] {
		code := strings.NewReplacer("\\", "", "\"", "").Replace(attr(n.StartElement, "formatCode"))
		for i, v := range fmtCodes {
			if v == code {
				ids[atoi(attr(n.StartElement, "numFmtId"))] = NumberFormat(i)
			}
		}
	}
	return ids
}

func (wb *Workbook) loadStyles(raw []byte) error {
	if err := parseXML(raw); err != nil {
		return err
	}
	g := styleGroups(raw)
	formats := formatIDs(g)
	var fonts, fills []CellStyle
	for _, font := range g["fonts"] {
		var st CellStyle
		_, _, props := parts(font.raw)
		for _, p := range props {
			on := attr(p.StartElement, "val") != "0" && attr(p.StartElement, "val") != "false"
			switch p.Name.Local {
			case "b":
				st.Bold = on
			case "i":
				st.Italic = on
			case "color":
				st.TextRGB, st.HasTextRGB = rgbValue(attr(p.StartElement, "rgb"))
			}
		}
		fonts = append(fonts, st)
	}
	for _, fill := range g["fills"] {
		var st CellStyle
		_, _, props := parts(fill.raw)
		for _, p := range props {
			if attr(p.StartElement, "patternType") != "solid" {
				continue
			}
			_, _, colors := parts(p.raw)
			for _, c := range colors {
				if c.Name.Local == "fgColor" {
					st.FillRGB, st.HasFillRGB = rgbValue(attr(c.StartElement, "rgb"))
				}
			}
		}
		fills = append(fills, st)
	}
	xfs := g["cellXfs"]
	if len(xfs) == 0 {
		return nil
	}
	if len(xfs) > 1<<16 {
		return fmt.Errorf("too many cell styles: %d", len(xfs))
	}
	wb.StyleTable = nil
	clear(wb.styleIDs)
	for i, xf := range xfs {
		var st CellStyle
		font, fill := atoi(attr(xf.StartElement, "fontId")), atoi(attr(xf.StartElement, "fillId"))
		if font >= 0 && font < len(fonts) {
			st = fonts[font]
		}
		if fill >= 0 && fill < len(fills) {
			st.HasFillRGB, st.FillRGB = fills[fill].HasFillRGB, fills[fill].FillRGB
		}
		st.NumFmt = formats[atoi(attr(xf.StartElement, "numFmtId"))]
		_, _, props := parts(xf.raw)
		for _, p := range props {
			if p.Name.Local == "alignment" {
				for j, name := range alignNames {
					if name == attr(p.StartElement, "horizontal") {
						st.Align = CellAlign(j)
					}
				}
			}
		}
		wb.StyleTable = append(wb.StyleTable, st)
		if _, ok := wb.styleIDs[st]; !ok {
			wb.styleIDs[st] = uint16(i)
		}
	}
	wb.originalStyles = raw
	wb.originalStyleCount = len(xfs)
	return nil
}

func (wb *Workbook) stylesXML() []byte {
	raw := wb.originalStyles
	start := wb.originalStyleCount
	if len(raw) == 0 {
		raw = []byte(defaultXlsxStyles)
		start = 1
	}
	if start == len(wb.StyleTable) {
		return raw
	}
	g := styleGroups(raw)
	adds := map[string][]string{}
	add := func(group, xml string) int {
		id := len(g[group]) + len(adds[group])
		adds[group] = append(adds[group], xml)
		return id
	}
	ids := map[NumberFormat]int{FmtGeneral: 0, FmtInteger: 3, FmtDecimal: 4}
	next := 164
	for _, n := range g["numFmts"] {
		id := atoi(attr(n.StartElement, "numFmtId"))
		next = max(next, id+1)
		for i, code := range fmtCodes {
			if attr(n.StartElement, "formatCode") == code {
				ids[NumberFormat(i)] = id
			}
		}
	}
	fonts, fills := map[string]int{}, map[string]int{}
	for _, st := range wb.StyleTable[start:] {
		font, fill := 0, 0
		if st.Bold || st.Italic || st.HasTextRGB {
			var b strings.Builder
			b.WriteString("<font>")
			if st.Bold {
				b.WriteString("<b/>")
			}
			if st.Italic {
				b.WriteString("<i/>")
			}
			if st.HasTextRGB {
				fmt.Fprintf(&b, `<color rgb="FF%X"/>`, st.TextRGB)
			}
			b.WriteString(`<sz val="11"/><name val="Calibri"/></font>`)
			key := b.String()
			var ok bool
			if font, ok = fonts[key]; !ok {
				font = add("fonts", key)
				fonts[key] = font
			}
		}
		if st.HasFillRGB {
			key := fmt.Sprintf(`<fill><patternFill patternType="solid"><fgColor rgb="FF%X"/><bgColor indexed="64"/></patternFill></fill>`, st.FillRGB)
			var ok bool
			if fill, ok = fills[key]; !ok {
				fill = add("fills", key)
				fills[key] = fill
			}
		}
		num, ok := ids[st.NumFmt]
		if !ok && int(st.NumFmt) < len(fmtCodes) {
			num = next
			next++
			ids[st.NumFmt] = num
			add("numFmts", fmt.Sprintf(`<numFmt numFmtId="%d" formatCode="%s"/>`, num, esc(fmtCodes[st.NumFmt])))
		}
		align := ""
		if st.Align > 0 && int(st.Align) < len(alignNames) {
			align = `<alignment horizontal="` + alignNames[st.Align] + `"/>`
		}
		add("cellXfs", fmt.Sprintf(`<xf numFmtId="%d" fontId="%d" fillId="%d" borderId="0" xfId="0" applyNumberFormat="1" applyFont="1" applyFill="1" applyAlignment="1">%s</xf>`, num, font, fill, align))
	}
	changes := map[string]string{}
	_, _, oldGroups := parts(raw)
	opening := make(map[string]xmlPart)
	for _, g := range oldGroups {
		opening[g.Name.Local] = g
	}
	for group, extra := range adds {
		var b strings.Builder
		count := strconv.Itoa(len(g[group]) + len(extra))
		end := "</" + group + ">"
		if old, ok := opening[group]; ok {
			head, tail, _ := parts(old.raw)
			b.WriteString(rootTag([]byte(head), map[string]string{"count": count}))
			end = tail
		} else {
			fmt.Fprintf(&b, `<%s count="%s">`, group, count)
		}
		for _, n := range g[group] {
			b.Write(n.raw)
		}
		for _, s := range extra {
			b.WriteString(s)
		}
		b.WriteString(end)
		changes[group] = b.String()
	}
	return patchChildren(raw, styleOrder, changes)
}
