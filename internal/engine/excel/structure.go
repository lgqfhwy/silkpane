package excel

import (
	"maps"
	"math"
	"slices"
	"strings"
	"unicode/utf8"
)

type MergeRange struct{ R1, C1, R2, C2 int }

func rectangle(r1, c1, r2, c2 int) MergeRange {
	return MergeRange{min(r1, r2), min(c1, c2), max(r1, r2), max(c1, c2)}
}

func (a MergeRange) intersects(b MergeRange) bool {
	return a.R1 <= b.R2 && a.R2 >= b.R1 && a.C1 <= b.C2 && a.C2 >= b.C1
}

func (wb *Workbook) MergeCells(si, r1, c1, r2, c2 int) {
	b := rectangle(r1, c1, r2, c2)
	if !wb.valid(si, b.R1, b.C1) || !wb.valid(si, b.R2, b.C2) || (r1 == r2 && c1 == c2) {
		return
	}
	s := wb.Sheets[si]
	for _, m := range s.Merges {
		if m.intersects(b) {
			return
		}
	}
	s.edited = true
	s.Merges = append(s.Merges, b)
	wb.trackBounds(s, b.R2, b.C2)
	wb.Dirty = true
}

func (wb *Workbook) UnmergeCells(si, r1, c1, r2, c2 int) {
	if !wb.valid(si, r1, c1) {
		return
	}
	s := wb.Sheets[si]
	b := rectangle(r1, c1, r2, c2)
	s.edited = true
	s.Merges = slices.DeleteFunc(s.Merges, func(m MergeRange) bool { return m.intersects(b) })
	wb.Dirty = true
}

func (wb *Workbook) FindMerge(si, r, c int) (MergeRange, bool) {
	if wb.valid(si, r, c) {
		for _, m := range wb.Sheets[si].Merges {
			if m.intersects(MergeRange{r, c, r, c}) {
				return m, true
			}
		}
	}
	return MergeRange{}, false
}

func (s *Sheet) SetRowHeight(r int, h float32) {
	if r >= 0 && r < MaxRows && h > 0 && !math.IsInf(float64(h), 0) {
		s.edited = true
		s.rowHeight[r] = h
		s.geometry++
	}
}

// Each stored coordinate is visited once, including formatted empty cells.
func (s *Sheet) eachCell(fn func(r, c int)) {
	for k, t := range s.tiles {
		for i, kind := range t.kinds {
			if kind != KindEmpty || t.styles[i] != 0 {
				fn(k.tr*TileRows+i/TileCols, k.tc*TileCols+i%TileCols)
			}
		}
	}
	for k := range s.formulas {
		r, c := int(k>>20), int(k&(1<<20-1))
		t := s.tiles[tileKey{r / TileRows, c / TileCols}]
		i := r%TileRows*TileCols + c%TileCols
		if t == nil || t.kinds[i] == KindEmpty && t.styles[i] == 0 {
			fn(r, c)
		}
	}
}

func (wb *Workbook) rebuildDAG() {
	wb.DAG = newFormulaDAG(wb)
	for si, s := range wb.Sheets {
		for k, f := range s.formulas {
			wb.DAG.UpdateFormula(CellAddr{si, int(k >> 20), int(k & (1<<20 - 1))}, f)
		}
	}
}

func (wb *Workbook) rebuild() { wb.rebuildDAG(); wb.RecalcAll() }

func (wb *Workbook) InsertRow(si, at int) { wb.shift(si, at, true, 1) }

func (wb *Workbook) DeleteRow(si, at int) { wb.shift(si, at, true, -1) }

func (wb *Workbook) InsertCol(si, at int) { wb.shift(si, at, false, 1) }

func (wb *Workbook) DeleteCol(si, at int) { wb.shift(si, at, false, -1) }

func movedIndex(i, at, delta int) int {
	if i < at {
		return i
	}
	if i == at && delta < 0 {
		return -1
	}
	return i + delta
}

// Inserting within a range expands it. Deleting an endpoint contracts it.
func movedInterval(lo, hi, at, delta, limit int) (int, int, bool) {
	if delta < 0 && lo == at && hi == at {
		return 0, 0, false
	}
	if delta < 0 && lo == at {
		lo++
	}
	if delta < 0 && hi == at {
		hi--
	}
	lo = movedIndex(lo, at, delta)
	hi = min(limit-1, movedIndex(hi, at, delta))
	return lo, hi, lo <= hi
}

func (wb *Workbook) shift(si, at int, rows bool, delta int) {
	limit := MaxCols
	if rows {
		limit = MaxRows
	}
	if !wb.valid(si, 0, 0) || at < 0 || at >= limit {
		return
	}
	old := wb.Sheets[si]
	// Excel refuses an insert that would push existing data or formatting off the grid.
	if delta > 0 {
		last := old.maxCol
		sizes := old.colWidths
		if rows {
			last = old.maxRow
			sizes = old.rowHeight
		}
		if sizes[limit-1] > 0 {
			return
		}
		if last == limit-1 {
			occupied := false
			old.eachCell(func(r, c int) {
				if rows && r == last || !rows && c == last {
					occupied = true
				}
			})
			for _, m := range old.Merges {
				if rows && m.R2 == last || !rows && m.C2 == last {
					occupied = true
				}
			}
			if occupied {
				return
			}
		}
	}
	next := *old
	next.geometry++
	next.edited = true
	if !rows {
		next.widthsEdited = true
	}
	next.tiles = make(map[tileKey]*tile)
	next.shared = nil
	next.formulas = make(map[uint64]string)
	next.maxCol, next.maxRow = 0, 0
	old.eachCell(func(r, c int) {
		nr, nc := r, c
		if rows {
			nr = movedIndex(r, at, delta)
		} else {
			nc = movedIndex(c, at, delta)
		}
		if !wb.valid(si, nr, nc) {
			return
		}
		wb.setValueNoRecalc(&next, nr, nc, wb.GetValue(si, r, c))
		wb.setStyleID(&next, nr, nc, old.styleID(r, c))
		if f := old.formulas[cellKey(r, c)]; f != "" {
			next.formulas[cellKey(nr, nc)] = f
			wb.trackBounds(&next, nr, nc)
		}
	})
	sizes := old.colWidths
	freeze := &next.FreezeCol
	if rows {
		sizes = old.rowHeight
		freeze = &next.FreezeRow
	}
	shifted := make(map[int]float32, len(sizes))
	for i, v := range sizes {
		if n := movedIndex(i, at, delta); n >= 0 && n < limit {
			shifted[n] = v
		}
	}
	if rows {
		next.rowHeight = shifted
	} else {
		next.colWidths = shifted
	}
	if at < *freeze {
		*freeze = min(limit-1, *freeze+delta)
	}
	next.Merges = nil
	for _, m := range old.Merges {
		var ok bool
		if rows {
			m.R1, m.R2, ok = movedInterval(m.R1, m.R2, at, delta, limit)
		} else {
			m.C1, m.C2, ok = movedInterval(m.C1, m.C2, at, delta, limit)
		}
		if ok && (m.R1 != m.R2 || m.C1 != m.C2) {
			next.Merges = append(next.Merges, m)
			wb.trackBounds(&next, m.R2, m.C2)
		}
	}
	*old = next
	wb.rewriteAll(func(def int, ref formulaRef) string {
		if ref.sheet != "" {
			def = wb.SheetIndex(ref.sheet)
		}
		if def != si {
			return ref.raw
		}
		a, b := &ref.a.r, &ref.b.r
		if !rows {
			a, b = &ref.a.c, &ref.b.c
		}
		if ref.span {
			rev := *a > *b
			lo, hi, ok := movedInterval(min(*a, *b), max(*a, *b), at, delta, limit)
			if !ok {
				return "#REF!"
			}
			if rev {
				lo, hi = hi, lo
			}
			*a, *b = lo, hi
		} else {
			*a = movedIndex(*a, at, delta)
			if *a < 0 || *a >= limit {
				return "#REF!"
			}
		}
		return ref.String()
	})
}

func (wb *Workbook) rewriteAll(fn func(int, formulaRef) string) {
	for si, s := range wb.Sheets {
		for k, f := range s.formulas {
			if rewritten := rewriteRefs(f, func(ref formulaRef) string { return fn(si, ref) }); rewritten != f {
				s.formulas[k] = rewritten
				s.edited = true
			}
		}
	}
	wb.rebuild()
	wb.Dirty = true
}

func (wb *Workbook) RenameSheet(si int, name string) bool {
	name = strings.TrimSpace(name)
	other := wb.SheetIndex(name)
	if !wb.valid(si, 0, 0) || name == "" || utf8.RuneCountInString(name) > 31 || strings.ContainsAny(name, "[]:*?/\\") || strings.HasPrefix(name, "'") || strings.HasSuffix(name, "'") || other >= 0 && other != si {
		return false
	}
	old := wb.Sheets[si].Name
	wb.Sheets[si].Name = name
	wb.rewriteAll(func(_ int, ref formulaRef) string {
		if !strings.EqualFold(ref.sheet, old) {
			return ref.raw
		}
		ref.prefix = "'" + strings.ReplaceAll(name, "'", "''") + "'!"
		return ref.String()
	})
	return true
}

func (wb *Workbook) DeleteSheet(si int) bool {
	if len(wb.Sheets) <= 1 || !wb.valid(si, 0, 0) {
		return false
	}
	old := wb.Sheets[si].Name
	wb.Sheets = slices.Delete(wb.Sheets, si, si+1)
	wb.rewriteAll(func(_ int, ref formulaRef) string {
		if strings.EqualFold(ref.sheet, old) {
			return "#REF!"
		}
		return ref.raw
	})
	return true
}

type excelSnapshot struct {
	sheets []*Sheet
	styles []CellStyle
	ids    map[CellStyle]uint16
}

// ExcelHistory keeps at most fifty edit boundaries. The UI calls Push before
// a gesture or command. Shared tiles are immutable until the next write.
type ExcelHistory struct{ undo, redo []excelSnapshot }

func snapshot(wb *Workbook) excelSnapshot {
	ss := excelSnapshot{styles: slices.Clone(wb.StyleTable), ids: maps.Clone(wb.styleIDs)}
	for _, s := range wb.Sheets {
		q := *s
		q.tiles = maps.Clone(s.tiles)
		q.shared = nil
		s.shared = make(map[tileKey]bool, len(s.tiles))
		for k := range s.tiles {
			s.shared[k] = true
		}
		q.formulas = maps.Clone(s.formulas)
		q.colWidths = maps.Clone(s.colWidths)
		q.rowHeight = maps.Clone(s.rowHeight)
		q.Merges = slices.Clone(s.Merges)
		ss.sheets = append(ss.sheets, &q)
	}
	return ss
}

// SaveSnapshot returns an isolated serialization view for SaveXLSX and
// SaveCSV. Call on the editing thread. Tiles use history's copy-on-write
// scheme, and the append-only string pool synchronizes its readers.
func (wb *Workbook) SaveSnapshot() *Workbook {
	ss := snapshot(wb)
	cp := *wb
	cp.Sheets, cp.StyleTable, cp.styleIDs = ss.sheets, ss.styles, ss.ids
	cp.DAG = nil
	if wb.Pkg != nil {
		cp.Pkg = wb.Pkg.Fork()
	}
	return &cp
}

func (h *ExcelHistory) Push(wb *Workbook) {
	if len(h.undo) == 50 {
		h.undo = slices.Delete(h.undo, 0, 1)
	}
	h.undo = append(h.undo, snapshot(wb))
	h.redo = nil
}

func (h *ExcelHistory) Undo(wb *Workbook) bool { return travel(wb, &h.undo, &h.redo) }

func (h *ExcelHistory) Redo(wb *Workbook) bool { return travel(wb, &h.redo, &h.undo) }

func travel(wb *Workbook, from, to *[]excelSnapshot) bool {
	n := len(*from)
	if n == 0 {
		return false
	}
	*to = append(*to, snapshot(wb))
	ss := (*from)[n-1]
	(*from)[n-1] = excelSnapshot{}
	*from = (*from)[:n-1]
	wb.Sheets, wb.StyleTable, wb.styleIDs = ss.sheets, ss.styles, ss.ids
	for _, s := range wb.Sheets {
		s.shared = make(map[tileKey]bool, len(s.tiles))
		for k := range s.tiles {
			s.shared[k] = true
		}
	}
	wb.rebuildDAG() // Cached values belong to the same snapshot.
	wb.Dirty = true
	return true
}

// visitRange walks allocated tiles in row-major cell order. Distant used cells
// do not turn selection statistics or Find into a scan of the empty rectangle.
func (s *Sheet) visitRange(b MergeRange, visit func(r, c int, t *tile, i int) bool) {
	var keys []tileKey
	for k := range s.tiles {
		if k.tr >= b.R1/TileRows && k.tr <= b.R2/TileRows && k.tc >= b.C1/TileCols && k.tc <= b.C2/TileCols {
			keys = append(keys, k)
		}
	}
	slices.SortFunc(keys, func(a, z tileKey) int {
		if a.tr != z.tr {
			return a.tr - z.tr
		}
		return a.tc - z.tc
	})
	for len(keys) > 0 {
		n := 1
		for n < len(keys) && keys[n].tr == keys[0].tr {
			n++
		}
		base := keys[0].tr * TileRows
		for r := max(b.R1, base); r <= min(b.R2, base+TileRows-1); r++ {
			for _, k := range keys[:n] {
				t := s.tiles[k]
				left := k.tc * TileCols
				for c := max(b.C1, left); c <= min(b.C2, left+TileCols-1); c++ {
					i := r%TileRows*TileCols + c%TileCols
					if t.kinds[i] != KindEmpty && !visit(r, c, t, i) {
						return
					}
				}
			}
		}
		keys = keys[n:]
	}
}
