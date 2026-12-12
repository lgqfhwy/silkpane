package excel

import (
	"math"
	"strconv"
	"strings"
)

type CellAlign uint8

const (
	AlignAuto CellAlign = iota
	AlignLeft
	AlignCenter
	AlignRight
)

type NumberFormat uint8

const (
	FmtGeneral NumberFormat = iota
	FmtInteger
	FmtDecimal
	FmtPercent
	FmtCNY
	FmtUSD
)

type CellStyle struct {
	Bold, Italic bool
	HasTextRGB   bool
	TextRGB      [3]uint8
	HasFillRGB   bool
	FillRGB      [3]uint8
	Align        CellAlign
	NumFmt       NumberFormat
}

func (s *Sheet) writableTile(k tileKey, create bool) *tile {
	t := s.tiles[k]
	if t == nil && create {
		t = &tile{}
		s.tiles[k] = t
	} else if t != nil && s.shared != nil && s.shared[k] {
		copyTile := *t
		t = &copyTile
		s.tiles[k] = t
		delete(s.shared, k)
	}
	return t
}

func (wb *Workbook) valid(si, r, c int) bool {
	return si >= 0 && si < len(wb.Sheets) && r >= 0 && c >= 0 && r < MaxRows && c < MaxCols
}

func (s *Sheet) styleID(r, c int) uint16 {
	if t := s.tiles[tileKey{r / TileRows, c / TileCols}]; t != nil {
		return t.styles[(r%TileRows)*TileCols+c%TileCols]
	}
	return 0
}

func (wb *Workbook) GetCellStyle(si, r, c int) CellStyle {
	if !wb.valid(si, r, c) {
		return CellStyle{}
	}
	return wb.StyleTable[wb.Sheets[si].styleID(r, c)]
}

func (wb *Workbook) setStyleID(s *Sheet, r, c int, id uint16) {
	if t := s.writableTile(tileKey{r / TileRows, c / TileCols}, id != 0); t != nil {
		t.styles[r%TileRows*TileCols+c%TileCols] = id
		if id != 0 {
			wb.trackBounds(s, r, c)
		}
	}
}

func (wb *Workbook) SetCellStyle(si, r, c int, st CellStyle) {
	if !wb.valid(si, r, c) || wb.GetCellStyle(si, r, c) == st {
		return
	}
	id, ok := wb.styleIDs[st]
	if !ok {
		if len(wb.StyleTable) >= 1<<16 {
			return
		}
		id = uint16(len(wb.StyleTable))
		wb.styleIDs[st] = id
		wb.StyleTable = append(wb.StyleTable, st)
	}
	wb.Sheets[si].edited = true
	wb.setStyleID(wb.Sheets[si], r, c, id)
	wb.Dirty = true
}

func (wb *Workbook) UpdateRangeStyle(si, r1, c1, r2, c2 int, fn func(*CellStyle)) {
	b := rectangle(r1, c1, r2, c2)
	if !wb.valid(si, b.R1, b.C1) || !wb.valid(si, b.R2, b.C2) || fn == nil {
		return
	}
	for r := b.R1; r <= b.R2; r++ {
		for c := b.C1; c <= b.C2; c++ {
			st := wb.GetCellStyle(si, r, c)
			fn(&st)
			wb.SetCellStyle(si, r, c, st)
		}
	}
}

func FormatDisplay(v CellValue, st CellStyle) string {
	if v.Kind != KindNumber || st.NumFmt == FmtGeneral || math.IsInf(v.Num, 0) || math.IsNaN(v.Num) {
		return v.Display()
	}
	n := v.Num
	if st.NumFmt == FmtPercent {
		return fixedDecimal(n*100, 1) + "%"
	}
	digits := 2
	prefix := ""
	switch st.NumFmt {
	case FmtInteger:
		digits = 0
	case FmtCNY:
		prefix = "¥"
	case FmtUSD:
		prefix = "$"
	}
	if n < 0 {
		prefix = "-" + prefix
	}
	raw := fixedDecimal(math.Abs(n), digits)
	integer, fraction, _ := strings.Cut(raw, ".")
	var b strings.Builder
	b.WriteString(prefix)
	for i := range len(integer) {
		if i > 0 && (len(integer)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteByte(integer[i])
	}
	if fraction != "" {
		b.WriteByte('.')
		b.WriteString(fraction)
	}
	return b.String()
}

// Excel rounds decimal halfway cases away from zero.
func fixedDecimal(n float64, digits int) string {
	scale := math.Pow10(digits)
	if math.Abs(n)*scale < 1<<52 {
		n = math.Round(n*scale) / scale
	}
	return strconv.FormatFloat(n, 'f', digits, 64)
}
