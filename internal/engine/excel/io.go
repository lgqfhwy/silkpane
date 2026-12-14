package excel

import (
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/lgqfhwy/silkpane/internal/core/export"
	"github.com/lgqfhwy/silkpane/internal/core/ooxml"
	"github.com/lgqfhwy/silkpane/internal/engine/textdoc"
	"github.com/lgqfhwy/silkpane/internal/platform/osutil"
)

// OpenXLSX streams an .xlsx workbook directly via our lossless internal/core/ooxml OPC
// container and the standard library XML decoder. Unedited parts remain in the source ZIP.
func OpenXLSX(path string) (*Workbook, error) {
	pkg, err := ooxml.Open(path)
	if err != nil {
		return nil, err
	}
	return openXLSXPackage(pkg, path)
}

func openXLSXPackage(pkg *ooxml.Package, path string) (*Workbook, error) {
	shared := parseSharedStrings(pkg)
	sheetSpecs := parseWorkbookSheets(pkg)
	if len(sheetSpecs) == 0 {
		return nil, fmt.Errorf("workbook has no readable worksheets")
	}

	wb := NewWorkbook()
	wb.Sheets = nil
	wb.Pkg = pkg
	wb.OtherSheets = len(bookSheets(pkg)) > len(sheetSpecs)
	wb.Path = path
	if raw, err := pkg.ReadPart("xl/styles.xml"); err == nil {
		if err = wb.loadStyles(raw); err != nil {
			return nil, err
		}
	}
	for _, spec := range sheetSpecs {
		sh := newSheet(spec.name)
		sh.Hidden = spec.hidden
		sh.Part, sh.relID, sh.sheetID = spec.part, spec.rid, spec.id
		wb.Sheets = append(wb.Sheets, sh)
	}
	for si, sh := range wb.Sheets {
		raw, err := pkg.ReadPart(sh.Part)
		if err != nil {
			return nil, err
		}
		if err = parseWorksheetXML(wb, si, raw, shared); err != nil {
			return nil, err
		}
	}
	wb.RecalcAll()
	for _, sh := range wb.Sheets {
		sh.edited, sh.widthsEdited = false, false
		sh.sourceFreezeRow, sh.sourceFreezeCol = sh.FreezeRow, sh.FreezeCol
	}
	wb.Dirty = false
	return wb, nil
}

type sheetSpec struct {
	hidden bool
	rid    string
	id     int
	name   string
	part   string
}

func parseSharedStrings(pkg *ooxml.Package) []string {
	b, err := pkg.ReadPart("xl/sharedStrings.xml")
	if err != nil {
		return nil
	}
	var out []string
	dec := xml.NewDecoder(bytes.NewReader(b))
	var cur strings.Builder
	inSI := false
	inT := false
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "si":
				inSI = true
				cur.Reset()
			case "t":
				if inSI {
					inT = true
				}
			}
		case xml.CharData:
			if inSI && inT {
				cur.Write(t)
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "t":
				inT = false
			case "si":
				if inSI {
					out = append(out, cur.String())
					inSI = false
				}
			}
		}
	}
	return out
}

func parseWorkbookSheets(pkg *ooxml.Package) []sheetSpec {
	rels := map[string]string{}
	if b, err := pkg.ReadPart("xl/_rels/workbook.xml.rels"); err == nil {
		dec := xml.NewDecoder(bytes.NewReader(b))
		for {
			tok, err := dec.Token()
			if err != nil {
				break
			}
			if se, ok := tok.(xml.StartElement); ok && se.Name.Local == "Relationship" {
				var id, target string
				if attr(se, "Type") != officeRels+"/worksheet" {
					continue
				}
				for _, a := range se.Attr {
					switch a.Name.Local {
					case "Id":
						id = a.Value
					case "Target":
						target = a.Value
					}
				}
				if id != "" && target != "" {
					rels[id] = target
				}
			}
		}
	}

	var specs []sheetSpec
	if b, err := pkg.ReadPart("xl/workbook.xml"); err == nil {
		dec := xml.NewDecoder(bytes.NewReader(b))
		for {
			tok, err := dec.Token()
			if err != nil {
				break
			}
			if se, ok := tok.(xml.StartElement); ok && se.Name.Local == "sheet" {
				var name, rid string
				for _, a := range se.Attr {
					switch a.Name.Local {
					case "name":
						name = a.Value
					case "id":
						if a.Name.Space != "" {
							rid = a.Value
						}
					}
				}
				target := rels[rid]
				if target == "" {
					continue
				}
				target = strings.TrimPrefix(target, "/")
				if !strings.HasPrefix(target, "xl/") {
					target = "xl/" + strings.TrimPrefix(target, "../")
				}
				specs = append(specs, sheetSpec{hidden: attr(se, "state") == "hidden" || attr(se, "state") == "veryHidden", name: name, part: target, rid: rid, id: atoi(attr(se, "sheetId"))})
			}
		}
	}
	return specs
}

func parseWorksheetXML(wb *Workbook, sheetIdx int, raw []byte, shared []string) error {
	style := 0
	sheet := wb.Sheets[sheetIdx]
	type sharedFormula struct {
		r, c    int
		formula string
	}
	anchors := map[string]sharedFormula{}
	var pending []struct {
		r, c int
		id   string
	}
	sharedID := ""
	dec := xml.NewDecoder(bytes.NewReader(raw))
	curRow := 0
	curCol := 0
	inCell := false
	cellType := ""
	cellRef := ""
	inFormula := false
	inVal := false
	inInlineT := false
	var formulaBuf, valBuf, inlineBuf strings.Builder
	// Unedited sheets are copied from the original package. When edited,
	// sheetData is regenerated in full. Keep its envelope and all opaque
	// siblings, without retaining or parsing the old rows again at save time.
	sheet.sourceXML = raw
	var depth, bodyStart int

	for {
		before := int(dec.InputOffset())
		tok, err := dec.Token()
		if err == io.EOF {
			for _, v := range pending {
				a, ok := anchors[v.id]
				if !ok {
					return fmt.Errorf("missing shared formula %s", v.id)
				}
				wb.SetLiteralFast(sheetIdx, v.r, v.c, translateFormula(a.formula, v.r-a.r, v.c-a.c))
			}
			return nil
		}
		if err != nil {
			return err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			if depth == 2 && t.Name.Local == "sheetData" {
				bodyStart = int(dec.InputOffset())
			}
			switch t.Name.Local {
			case "mergeCell":
				a, b, _ := strings.Cut(attr(t, "ref"), ":")
				r1, c1, ok := ParseCellRef(a)
				r2, c2, ok2 := ParseCellRef(b)
				if ok && ok2 {
					wb.MergeCells(sheetIdx, r1, c1, r2, c2)
				}
			case "pane":
				if state := attr(t, "state"); state != "frozen" && state != "frozenSplit" {
					continue
				}
				for _, a := range t.Attr {
					switch a.Name.Local {
					case "ySplit":
						if v, err := strconv.Atoi(a.Value); err == nil && v > 0 {
							wb.Sheets[sheetIdx].FreezeRow = v
						}
					case "xSplit":
						if v, err := strconv.Atoi(a.Value); err == nil && v > 0 {
							wb.Sheets[sheetIdx].FreezeCol = v
						}
					}
				}
			case "col":
				var minC, maxC int
				var w float64
				for _, a := range t.Attr {
					switch a.Name.Local {
					case "min":
						minC, _ = strconv.Atoi(a.Value)
					case "max":
						maxC, _ = strconv.Atoi(a.Value)
					case "width":
						w, _ = strconv.ParseFloat(a.Value, 64)
					}
				}
				if minC >= 1 && maxC >= minC && w > 0 {
					px := float32(w * 7.5)
					for c := minC - 1; c <= maxC-1 && c < MaxCols; c++ {
						sheet.colWidths[c] = px
					}
				}
			case "drawing":
				sheet.HasDrawing = true
			case "row":
				curCol = 0
				for _, a := range t.Attr {
					if a.Name.Local == "r" {
						if r, err := strconv.Atoi(a.Value); err == nil && r > 0 {
							curRow = r - 1
						}
					}
				}
				if ht, err := strconv.ParseFloat(attr(t, "ht"), 32); err == nil {
					sheet.SetRowHeight(curRow, float32(ht)*4/3)
				}
			case "c":
				sharedID = ""
				style = atoi(attr(t, "s"))
				inCell = true
				cellType = ""
				cellRef = ""
				formulaBuf.Reset()
				valBuf.Reset()
				inlineBuf.Reset()
				for _, a := range t.Attr {
					switch a.Name.Local {
					case "r":
						cellRef = a.Value
					case "t":
						cellType = a.Value
					}
				}
			case "f":
				if inCell {
					inFormula = true
					if attr(t, "t") == "shared" {
						sharedID = attr(t, "si")
					}
				}
			case "v":
				if inCell {
					inVal = true
				}
			case "t":
				if inCell && cellType == "inlineStr" {
					inInlineT = true
				}
			}
		case xml.CharData:
			switch {
			case inFormula:
				formulaBuf.Write(t)
			case inVal:
				valBuf.Write(t)
			case inInlineT:
				inlineBuf.Write(t)
			}
		case xml.EndElement:
			depth--
			if depth == 1 && t.Name.Local == "sheetData" && bodyStart > 0 && before > bodyStart {
				sheet.sourceXML = append(raw[:bodyStart:bodyStart], raw[before:]...)
			}
			switch t.Name.Local {
			case "f":
				inFormula = false
			case "v":
				inVal = false
			case "t":
				inInlineT = false
			case "c":
				if inCell {
					r, c := curRow, curCol
					if cellRef != "" {
						if pr, pc, ok := ParseCellRef(cellRef); ok {
							r, c = pr, pc
						}
					}
					if !wb.valid(sheetIdx, r, c) {
						inCell = false
						continue
					}
					if style > 0 && style < len(wb.StyleTable) {
						wb.setStyleID(sheet, r, c, uint16(style))
					}
					if f := strings.TrimSpace(formulaBuf.String()); f != "" {
						if !strings.HasPrefix(f, "=") {
							f = "=" + f
						}
						wb.SetLiteralFast(sheetIdx, r, c, f)
						if sharedID != "" {
							anchors[sharedID] = sharedFormula{r, c, f}
						}
					} else if sharedID != "" {
						pending = append(pending, struct {
							r, c int
							id   string
						}{r, c, sharedID})
					} else {
						vStr := valBuf.String()
						switch cellType {
						case "s":
							if idx, err := strconv.Atoi(strings.TrimSpace(vStr)); err == nil && idx >= 0 && idx < len(shared) {
								wb.setValueNoRecalc(wb.Sheets[sheetIdx], r, c, CellValue{Kind: KindString, Str: shared[idx]})
							}
						case "inlineStr":
							wb.setValueNoRecalc(wb.Sheets[sheetIdx], r, c, CellValue{Kind: KindString, Str: inlineBuf.String()})
						case "b":
							wb.setValueNoRecalc(wb.Sheets[sheetIdx], r, c, CellValue{Kind: KindBool, Bool: strings.TrimSpace(vStr) == "1"})
						case "str":
							wb.setValueNoRecalc(wb.Sheets[sheetIdx], r, c, CellValue{Kind: KindString, Str: vStr})
						case "e":
							wb.setValueNoRecalc(wb.Sheets[sheetIdx], r, c, CellValue{Kind: KindError, Str: vStr})
						default:
							if vStr != "" {
								wb.SetLiteralFast(sheetIdx, r, c, vStr)
							}
						}
					}
					curCol = c + 1
					inCell = false
				}
			case "row":
				curRow++
			}
		}
	}
}

// SaveXLSX writes the workbook atomically as a standards-compliant .xlsx archive,
// preserving untouched OPC parts (charts, themes, styles, drawings) via ooxml.Package.
func (wb *Workbook) SaveXLSX(path string) error {
	if wb.Pkg == nil {
		wb.Pkg = ooxml.NewPackage()
	}
	pkg := wb.Pkg.Fork()
	if !pkg.HasPart("_rels/.rels") {
		pkg.SetPart("_rels/.rels", []byte(defaultXlsxRootRels))
	}
	pkg.SetPart("xl/styles.xml", wb.stylesXML())
	wb.prepareSheetParts(pkg)
	// Build shared string table for all string cells across sheets.
	ssList := parseSharedStrings(pkg)
	originalCount := len(ssList)
	ssMap := make(map[string]int, len(ssList))
	for i, s := range ssList {
		ssMap[s] = i
	}
	internSS := func(s string) int {
		if id, ok := ssMap[s]; ok {
			return id
		}
		id := len(ssList)
		ssList = append(ssList, s)
		ssMap[s] = id
		return id
	}

	for si, sh := range wb.Sheets {
		if len(sh.sourceXML) > 0 && !sh.edited && !sh.widthsEdited && sh.FreezeRow == sh.sourceFreezeRow && sh.FreezeCol == sh.sourceFreezeCol {
			continue
		}
		pkg.SetPart(sh.Part, buildWorksheetXML(wb, si, internSS))
	}
	if raw, err := pkg.ReadPart("xl/sharedStrings.xml"); err != nil {
		pkg.SetPart("xl/sharedStrings.xml", buildSharedStringsXML(nil, ssList))
	} else if len(ssList) > originalCount {
		pkg.SetPart("xl/sharedStrings.xml", buildSharedStringsXML(raw, ssList[originalCount:]))
	}
	wb.writeBookParts(pkg)
	if err := pkg.Save(path); err != nil {
		return err
	}
	wb.Path = path
	wb.Dirty = false
	return nil
}

func buildWorksheetXML(wb *Workbook, sheetIdx int, internSS func(string) int) []byte {
	s := wb.Sheets[sheetIdx]
	source := s.sourceXML
	if len(source) == 0 {
		source = []byte(`<worksheet xmlns="` + smlNS + `"></worksheet>`)
	}
	changes := map[string]string{"dimension": "", "cols": "", "sheetData": "", "mergeCells": "", "sheetViews": ""}
	if s.FreezeRow > 0 || s.FreezeCol > 0 {
		var pane strings.Builder
		pane.WriteString(`<sheetViews><sheetView workbookViewId="0"><pane`)
		active := "bottomLeft"
		if s.FreezeCol > 0 {
			fmt.Fprintf(&pane, ` xSplit="%d"`, s.FreezeCol)
			active = "topRight"
		}
		if s.FreezeRow > 0 {
			fmt.Fprintf(&pane, ` ySplit="%d"`, s.FreezeRow)
			if s.FreezeCol > 0 {
				active = "bottomRight"
			}
		}
		fmt.Fprintf(&pane, ` topLeftCell="%s" activePane="%s" state="frozen"/></sheetView></sheetViews>`, CellName(s.FreezeRow, s.FreezeCol), active)
		changes["sheetViews"] = pane.String()
	}
	if len(s.sourceXML) > 0 && s.FreezeRow == s.sourceFreezeRow && s.FreezeCol == s.sourceFreezeCol {
		delete(changes, "sheetViews")
	}
	if len(s.sourceXML) > 0 && !s.widthsEdited {
		delete(changes, "cols")
	} else if len(s.colWidths) > 0 {
		var b strings.Builder
		b.WriteString("<cols>")
		for _, c := range slices.Sorted(maps.Keys(s.colWidths)) {
			fmt.Fprintf(&b, `<col min="%d" max="%d" width="%.9g" customWidth="1"/>`, c+1, c+1, float64(s.colWidths[c])/7.5)
		}
		b.WriteString("</cols>")
		changes["cols"] = b.String()
	}
	var cells []uint64
	s.eachCell(func(r, c int) { cells = append(cells, cellKey(r, c)) })
	// A sentinel after the last column carries an otherwise empty row's height.
	for r := range s.rowHeight {
		cells = append(cells, cellKey(r, MaxCols))
	}
	slices.Sort(cells)
	var b strings.Builder
	b.Grow(len(cells) * 32)
	var rowNumber string
	b.WriteString("<sheetData>")
	row := -1
	for _, k := range cells {
		r, c := int(k>>20), int(k&(1<<20-1))
		if r != row {
			if row >= 0 {
				b.WriteString("</row>")
			}
			row = r
			rowNumber = strconv.Itoa(r + 1)
			b.WriteString(`<row r="`)
			b.WriteString(rowNumber)
			b.WriteByte('"')
			if h, ok := s.rowHeight[r]; ok {
				fmt.Fprintf(&b, ` ht="%.9g" customHeight="1"`, float64(h)*.75)
			}
			b.WriteByte('>')
		}
		if c == MaxCols {
			continue
		}
		b.WriteString(`<c r="`)
		b.WriteString(ColName(c))
		b.WriteString(rowNumber)
		b.WriteByte('"')
		if id := s.styleID(r, c); id > 0 {
			fmt.Fprintf(&b, ` s="%d"`, id)
		}
		v, f := wb.GetValue(sheetIdx, r, c), s.formulas[k]
		val := v.Display()
		switch v.Kind {
		case KindString:
			if f == "" {
				b.WriteString(` t="s"`)
				val = strconv.Itoa(internSS(v.Str))
			} else {
				b.WriteString(` t="str"`)
			}
		case KindError:
			b.WriteString(` t="e"`)
		case KindBool:
			b.WriteString(` t="b"`)
			val = "0"
			if v.Bool {
				val = "1"
			}
		}
		b.WriteByte('>')
		if f != "" {
			b.WriteString("<f>")
			b.WriteString(esc(strings.TrimPrefix(f, "=")))
			b.WriteString("</f>")
		}
		if v.Kind != KindEmpty {
			b.WriteString("<v>")
			if v.Kind == KindError || v.Kind == KindString && f != "" {
				b.WriteString(esc(val))
			} else {
				// Numeric values, booleans and shared string indexes are XML-safe.
				b.WriteString(val)
			}
			b.WriteString("</v>")
		}
		b.WriteString("</c>")
	}
	if row >= 0 {
		b.WriteString("</row>")
	}
	b.WriteString("</sheetData>")
	changes["sheetData"] = b.String()
	if len(s.Merges) > 0 {
		var m strings.Builder
		fmt.Fprintf(&m, `<mergeCells count="%d">`, len(s.Merges))
		for _, v := range s.Merges {
			fmt.Fprintf(&m, `<mergeCell ref="%s:%s"/>`, CellName(v.R1, v.C1), CellName(v.R2, v.C2))
		}
		m.WriteString("</mergeCells>")
		changes["mergeCells"] = m.String()
	}
	return patchChildren(source, "sheetPr dimension sheetViews sheetFormatPr cols sheetData sheetCalcPr sheetProtection protectedRanges scenarios autoFilter sortState dataConsolidate customSheetViews mergeCells", changes)
}

func buildSharedStringsXML(original []byte, added []string) []byte {
	var sb strings.Builder
	for _, s := range added {
		sb.WriteString("<si><t>")
		sb.WriteString(esc(s))
		sb.WriteString("</t></si>")
	}
	if len(original) == 0 {
		return []byte(`<sst xmlns="` + smlNS + `">` + sb.String() + "</sst>")
	}
	// Both counts are optional. Preserve original rich-text runs, indexes and namespace declarations.
	head, tail, kids := parts(original)
	var out strings.Builder
	out.WriteString(rootTag([]byte(head), map[string]string{"count": "", "uniqueCount": ""}))
	for _, k := range kids {
		if k.Name.Local != "si" && sb.Len() > 0 {
			out.WriteString(sb.String())
			sb.Reset()
		}
		out.Write(k.raw)
	}
	out.WriteString(sb.String())
	out.WriteString(tail)
	return []byte(out.String())
}

const defaultXlsxRootRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>
</Relationships>`

const defaultXlsxStyles = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
  <fonts count="1"><font><sz val="11"/><name val="Calibri"/></font></fonts>
  <fills count="2"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill></fills>
  <borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders>
  <cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>
  <cellXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/></cellXfs>
</styleSheet>`

// OpenCSV loads a .csv or .tsv file into a Workbook with automatic UTF-8/GB18030 detection.
func OpenCSV(path string) (*Workbook, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	decoded, _ := textdoc.DetectAndDecode(raw)
	comma := ','
	if strings.EqualFold(filepath.Ext(path), ".tsv") {
		comma = '\t'
	}
	wb := NewWorkbook()
	wb.Sheets[0].Name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	wb.Path = path

	err = readDelimited(decoded, comma, func(r int, rec []string) bool {
		if r >= MaxRows {
			return false
		}
		for c, val := range rec {
			if val != "" {
				wb.SetLiteralFast(0, r, c, val)
				if r < 100 && c < MaxCols {
					// Approximate display width using a wider advance for CJK text.
					width := float32(20)
					for _, ch := range val {
						width += 7
						if ch >= 0x2e80 {
							width += 7
						}
						if width >= 320 {
							break
						}
					}
					sh := wb.Sheets[0]
					if width > sh.ColWidth(c) {
						sh.SetColWidth(c, min(320, width))
					}
				}
			}
		}
		return true
	})
	if err != nil {
		return nil, err
	}
	wb.RecalcAll()
	wb.Dirty = false
	return wb, nil
}

// SaveCSV writes sheetIdx atomically as CSV (or TSV if extension is .tsv).
func (wb *Workbook) SaveCSV(sheetIdx int, path string) error {
	if sheetIdx < 0 || sheetIdx >= len(wb.Sheets) {
		return fmt.Errorf("invalid sheet index %d", sheetIdx)
	}
	s := wb.Sheets[sheetIdx]
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if strings.EqualFold(filepath.Ext(path), ".tsv") {
		w.Comma = '\t'
	}
	rows := s.UsedRows()
	cols := s.UsedCols()
	rec := make([]string, cols)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			rec[c] = wb.GetValue(sheetIdx, r, c).Display()
		}
		if err := w.Write(rec); err != nil {
			return err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return err
	}
	if err := osutil.WriteFileAtomic(path, buf.Bytes(), 0o644); err != nil {
		return err
	}
	wb.Path = path
	wb.Dirty = false
	return nil
}

// ExportPDF exports sheetIdx into an A4 vector PDF table.
func (wb *Workbook) ExportPDF(sheetIdx int, outPath string) error {
	if sheetIdx < 0 || sheetIdx >= len(wb.Sheets) {
		return fmt.Errorf("invalid sheet index")
	}
	s := wb.Sheets[sheetIdx]
	rows := min(s.UsedRows(), 200)
	cols := min(s.UsedCols(), 12)
	tbl := make([][]string, rows)
	for r := 0; r < rows; r++ {
		row := make([]string, cols)
		for c := 0; c < cols; c++ {
			row[c] = wb.GetValue(sheetIdx, r, c).Display()
		}
		tbl[r] = row
	}
	return export.ExportDocumentPDF(outPath, s.Name, []export.Block{
		{Heading: 2, Text: s.Name, Bold: true},
		{Table: tbl},
	})
}

// FromTable creates a fresh Workbook from headers and string rows (used for JSON -> Excel).
func FromTable(name string, headers []string, rows [][]string) *Workbook {
	wb := NewWorkbook()
	wb.Sheets[0].Name = name
	wb.Sheets[0].FreezeRow = 1
	for c, h := range headers {
		wb.SetLiteralFast(0, 0, c, h)
	}
	for r, row := range rows {
		for c, val := range row {
			wb.SetLiteralFast(0, r+1, c, val)
		}
	}
	wb.RecalcAll()
	return wb
}

// NewSampleWorkbook creates a ready-to-edit financial dashboard workbook demonstrating live formulas.
func NewSampleWorkbook() *Workbook {
	wb := NewWorkbook()
	wb.Sheets[0].Name = "Q4 Revenue"
	wb.Sheets[0].FreezeRow = 1
	wb.Sheets[0].SetColWidth(0, 160)
	wb.Sheets[0].SetColWidth(5, 130)

	headers := []string{"Product Line", "Q1", "Q2", "Q3", "Q4", "Annual Total", "Target Status"}
	for c, h := range headers {
		wb.SetLiteralFast(0, 0, c, h)
	}
	wb.Sheets[0].SetColWidth(6, 132)
	data := [][]string{
		{"Silkpane Desktop", "128000", "164000", "215000", "298000", "=SUM(B2:E2)", "=IF(F2>750000,\"Beat\",\"Track\")"},
		{"Enterprise Pack", "95000", "112000", "148000", "192000", "=SUM(B3:E3)", "=IF(F3>500000,\"Beat\",\"Track\")"},
		{"Cloud Sync Addon", "42000", "58000", "76000", "104000", "=SUM(B4:E4)", "=IF(F4>250000,\"Beat\",\"Track\")"},
		{"Developer SDK", "31000", "44000", "59000", "82000", "=SUM(B5:E5)", "=IF(F5>200000,\"Beat\",\"Track\")"},
		{"Total Revenue", "=SUM(B2:B5)", "=SUM(C2:C5)", "=SUM(D2:D5)", "=SUM(E2:E5)", "=SUM(F2:F5)", "=COUNTIF(G2:G5,\"Beat\")&\"/4 Beat\""},
		{"Average / Line", "=AVERAGE(B2:B5)", "=AVERAGE(C2:C5)", "=AVERAGE(D2:D5)", "=AVERAGE(E2:E5)", "=AVERAGE(F2:F5)", "=ROUND((E6-B6)/B6*100,1)&\"% Q4/Q1\""},
	}
	for r, row := range data {
		for c, val := range row {
			wb.SetLiteralFast(0, r+1, c, val)
		}
	}
	wb.UpdateRangeStyle(0, 0, 0, 0, 6, func(st *CellStyle) { st.Bold = true })
	wb.UpdateRangeStyle(0, 5, 0, 5, 6, func(st *CellStyle) { st.Bold = true })
	wb.UpdateRangeStyle(0, 1, 1, 6, 5, func(st *CellStyle) { st.NumFmt = FmtInteger })
	wb.RecalcAll()
	wb.Dirty = false
	return wb
}

// encoding/csv skips empty lines. They represent empty spreadsheet rows,
// including between quoted, multiline records copied from another application.
func readDelimited(src string, comma rune, visit func(int, []string) bool) error {
	if src == "" {
		visit(0, []string{""})
		return nil
	}
	d := csv.NewReader(strings.NewReader(src))
	d.Comma = comma
	d.FieldsPerRecord = -1
	d.LazyQuotes = true
	d.ReuseRecord = true
	var row int
	for {
		start := d.InputOffset()
		record, err := d.Read()
		for line := src[start:d.InputOffset()]; len(line) > 0; {
			switch {
			case line[0] == '\n':
				line = line[1:]
			case strings.HasPrefix(line, "\r\n"):
				line = line[2:]
			default:
				line = ""
				continue
			}
			if !visit(row, []string{""}) {
				return nil
			}
			row++
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if !visit(row, record) {
			return nil
		}
		row++
	}
}
