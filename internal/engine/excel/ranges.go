package excel

import (
	"encoding/csv"
	"math"
	"sort"
	"strings"
)

type storedCell struct {
	value   CellValue
	formula string
	style   uint16
}

func (wb *Workbook) readCell(si, r, c int) storedCell {
	return storedCell{wb.GetValue(si, r, c), wb.GetFormula(si, r, c), wb.Sheets[si].styleID(r, c)}
}

func (wb *Workbook) putCell(si, r, c int, v storedCell) {
	s := wb.Sheets[si]
	wb.setValueNoRecalc(s, r, c, v.value)
	wb.setStyleID(s, r, c, v.style)
	k := cellKey(r, c)
	if v.formula == "" {
		delete(s.formulas, k)
	} else {
		s.formulas[k] = v.formula
		wb.trackBounds(s, r, c)
	}
}

func (wb *Workbook) boundsOK(si int, b MergeRange) bool {
	return wb.valid(si, b.R1, b.C1) && wb.valid(si, b.R2, b.C2)
}

// SortRangeByCol stably sorts records by a zero-based worksheet column.
func (wb *Workbook) SortRangeByCol(si, r1, c1, r2, c2, key int, asc bool) {
	b := rectangle(r1, c1, r2, c2)
	if !wb.boundsOK(si, b) || key < b.C1 || key > b.C2 {
		return
	}
	type record struct {
		r     int
		cells []storedCell
	}
	rows := make([]record, b.R2-b.R1+1)
	for i := range rows {
		r := b.R1 + i
		rows[i].r = r
		for c := b.C1; c <= b.C2; c++ {
			rows[i].cells = append(rows[i].cells, wb.readCell(si, r, c))
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, z := rows[i].cells[key-b.C1].value, rows[j].cells[key-b.C1].value
		if a.Kind == KindEmpty || z.Kind == KindEmpty {
			return a.Kind != KindEmpty && z.Kind == KindEmpty
		}
		cmp := compareCellValues(a, z)
		if a.Kind != z.Kind {
			cmp = int(a.Kind) - int(z.Kind)
		}
		if asc {
			return cmp < 0
		}
		return cmp > 0
	})
	for i, row := range rows {
		r := b.R1 + i
		for j, v := range row.cells {
			if v.formula != "" {
				v.formula = translateFormula(v.formula, r-row.r, 0)
			}
			wb.putCell(si, r, b.C1+j, v)
		}
	}
	wb.rebuild()
	wb.Dirty = true
}

func (wb *Workbook) AutoSum(si, r1, c1, r2, c2 int) (int, int, bool) {
	b := rectangle(r1, c1, r2, c2)
	if !wb.boundsOK(si, b) {
		return 0, 0, false
	}
	r, c := b.R2+1, b.C1
	switch {
	case b.R1 == b.R2 && b.C1 == b.C2 && wb.GetValue(si, b.R1, b.C1).Kind == KindEmpty:
		r = b.R1
		b.R2 = r - 1
		for b.R1 > 0 && wb.GetValue(si, b.R1-1, c).Kind == KindNumber {
			b.R1--
		}
	case b.R1 == b.R2 && b.C1 != b.C2:
		r, c = b.R1, b.C2+1
	}
	if !wb.valid(si, r, c) || b.R2 < b.R1 {
		return 0, 0, false
	}
	_, n, _, _ := wb.RangeStats(si, b.R1, b.C1, b.R2, b.C2)
	if n == 0 {
		return 0, 0, false
	}
	wb.SetRaw(si, r, c, "=SUM("+CellName(b.R1, b.C1)+":"+CellName(b.R2, b.C2)+")")
	return r, c, true
}

func (wb *Workbook) RangeStats(si, r1, c1, r2, c2 int) (count, numCount int, sum, avg float64) {
	b := rectangle(r1, c1, r2, c2)
	if !wb.boundsOK(si, b) {
		return
	}
	s := wb.Sheets[si]
	s.visitRange(b, func(r, c int, t *tile, i int) bool {
		count++
		if t.kinds[i] == KindNumber {
			sum += t.nums[i]
			numCount++
		}
		return true
	})
	if numCount != 0 {
		avg = sum / float64(numCount)
	}
	return
}

func (wb *Workbook) FindCells(si int, query string, maxHits int) [][2]int {
	query = strings.ToLower(query)
	if query == "" || !wb.valid(si, 0, 0) || maxHits <= 0 {
		return nil
	}
	var hits [][2]int
	s := wb.Sheets[si]
	s.visitRange(MergeRange{0, 0, s.maxRow, s.maxCol}, func(r, c int, t *tile, i int) bool {
		v := wb.GetValue(si, r, c)
		if strings.Contains(strings.ToLower(FormatDisplay(v, wb.GetCellStyle(si, r, c))), query) || strings.Contains(strings.ToLower(wb.GetFormula(si, r, c)), query) {
			hits = append(hits, [2]int{r, c})
		}
		return len(hits) < maxHits
	})
	return hits
}

// CopyRangeTSV writes evaluated values with Excel-compatible field quoting.
func (wb *Workbook) CopyRangeTSV(si, r1, c1, r2, c2 int) string {
	b := rectangle(r1, c1, r2, c2)
	if !wb.boundsOK(si, b) {
		return ""
	}
	var out strings.Builder
	w := csv.NewWriter(&out)
	w.Comma = '\t'
	rec := make([]string, b.C2-b.C1+1)
	for r := b.R1; r <= b.R2; r++ {
		for i := range rec {
			rec[i] = wb.GetValue(si, r, b.C1+i).Display()
		}
		if len(rec) == 1 && rec[0] == "" {
			w.Flush()
			out.WriteString("\"\"\n")
		} else {
			_ = w.Write(rec)
		}
	}
	w.Flush()
	return strings.TrimSuffix(out.String(), "\n")
}

// PasteRangeTSV accepts LF or CRLF records and returns the inclusive last cell.
func (wb *Workbook) PasteRangeTSV(si, sr, sc int, tsv string) (int, int) {
	er, ec := sr, sc
	if !wb.valid(si, sr, sc) {
		return er, ec
	}
	_ = readDelimited(tsv, '\t', func(offset int, rec []string) bool {
		r := sr + offset
		if r >= MaxRows {
			return false
		}
		er = r
		for i, raw := range rec {
			c := sc + i
			if c >= MaxCols {
				break
			}
			v := storedCell{style: wb.Sheets[si].styleID(r, c)}
			if strings.HasPrefix(raw, "=") {
				v.formula = raw
			} else {
				v.value = parseLiteral(raw)
			}
			wb.putCell(si, r, c, v)
			ec = max(ec, c)
		}
		return true
	})

	wb.rebuild()
	wb.Dirty = true
	return er, ec
}

// FillRange repeats an inclusive source rectangle across its destination.
// Arithmetic lanes extend in either direction and formulas retain their absolute axes.
func (wb *Workbook) FillRange(si, sr, sc, sr2, sc2, dr, dc, dr2, dc2 int) {
	src, dst := rectangle(sr, sc, sr2, sc2), rectangle(dr, dc, dr2, dc2)
	if !wb.boundsOK(si, src) || !wb.boundsOK(si, dst) {
		return
	}
	h, w := src.R2-src.R1+1, src.C2-src.C1+1
	vertical := dst.R2 > src.R2 || dst.R1 < src.R1
	lanes, steps := h, w
	if vertical {
		lanes, steps = w, h
	}
	type sequence struct {
		first, step float64
		ok          bool
	}
	seq := make([]sequence, lanes)
	for i := range seq {
		if steps < 2 {
			break
		}
		s := sequence{ok: true}
		for j := range steps {
			r, c := src.R1+i, src.C1+j
			if vertical {
				r, c = src.R1+j, src.C1+i
			}
			v := wb.readCell(si, r, c)
			if v.formula != "" || v.value.Kind != KindNumber {
				s.ok = false
				break
			}
			n := v.value.Num
			switch j {
			case 0:
				s.first = n
			case 1:
				s.step = n - s.first
			default:
				if math.Abs(n-(s.first+float64(j)*s.step)) > 1e-10*max(1, math.Abs(n)) {
					s.ok = false
				}
			}
		}
		seq[i] = s
	}
	for r := dst.R1; r <= dst.R2; r++ {
		for c := dst.C1; c <= dst.C2; c++ {
			if r >= src.R1 && r <= src.R2 && c >= src.C1 && c <= src.C2 {
				continue
			}
			i, j := ((r-src.R1)%h+h)%h, ((c-src.C1)%w+w)%w
			v := wb.readCell(si, src.R1+i, src.C1+j)
			lane, offset := i, c-src.C1
			if vertical {
				lane, offset = j, r-src.R1
			}
			if s := seq[lane]; s.ok {
				v.value.Num = s.first + float64(offset)*s.step
			} else if v.formula != "" {
				v.formula = translateFormula(v.formula, r-src.R1-i, c-src.C1-j)
			}
			wb.putCell(si, r, c, v)
		}
	}
	wb.rebuild()
	wb.Dirty = true
}

// ClearRange removes contents while preserving cell formats.
func (wb *Workbook) ClearRange(si, r1, c1, r2, c2 int) {
	b := rectangle(r1, c1, r2, c2)
	if !wb.boundsOK(si, b) {
		return
	}
	s := wb.Sheets[si]
	s.visitRange(b, func(r, c int, t *tile, i int) bool { wb.setValueNoRecalc(s, r, c, CellValue{}); return true })
	for key := range s.formulas {
		r, c := int(key>>20), int(key&(1<<20-1))
		if r >= b.R1 && r <= b.R2 && c >= b.C1 && c <= b.C2 {
			delete(s.formulas, key)
		}
	}
	s.edited = true
	wb.rebuild()
	wb.Dirty = true
}
