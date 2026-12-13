// Package excel implements a high-performance spreadsheet engine with:
//   - Sparse columnar tile storage (256x16 pointer-free numeric slices for minimal Go GC pause)
//   - Workbook-wide string interning pool (matching OOXML sharedStrings.xml)
//   - Incremental DAG dependency graph formula recalculation
//   - Zero-bloat lossless round-trip .xlsx I/O (internal/core/ooxml) and fast .csv/.tsv I/O
package excel

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"

	"github.com/lgqfhwy/silkpane/internal/core/ooxml"
)

const (
	MaxRows  = 1_048_576
	MaxCols  = 16_384
	TileRows = 256
	TileCols = 16
	TileSize = TileRows * TileCols
)

// CellKind identifies the compact storage representation of a cell's cached value.
type CellKind uint8

const (
	KindEmpty CellKind = iota
	KindNumber
	KindString
	KindBool
	KindError
)

// CellAddr is a zero-allocation value-type cell coordinate (0-based row and col).
type CellAddr struct {
	Sheet int
	Row   int
	Col   int
}

type tileKey struct {
	tr int
	tc int
}

// tile stores 256x16 cells in flat, pointer-free parallel arrays so Go's GC
// skips scanning numeric spreadsheet data completely.
type tile struct {
	styles [TileSize]uint16
	kinds  [TileSize]CellKind
	nums   [TileSize]float64 // KindNumber value (or 1/0 for KindBool)
	strs   [TileSize]uint32  // KindString or KindError interned string ID
}

// StringPool deduplicates repeated cell strings across an entire workbook.
type StringPool struct {
	mu      sync.RWMutex
	strings []string
	index   map[string]uint32
}

func newStringPool() *StringPool {
	return &StringPool{
		strings: []string{""},
		index:   map[string]uint32{"": 0},
	}
}

func (p *StringPool) Intern(s string) uint32 {
	if s == "" {
		return 0
	}
	p.mu.RLock()
	id, ok := p.index[s]
	p.mu.RUnlock()
	if ok {
		return id
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if id, ok := p.index[s]; ok {
		return id
	}
	id = uint32(len(p.strings))
	p.strings = append(p.strings, s)
	p.index[s] = id
	return id
}

func (p *StringPool) Get(id uint32) string {
	if id == 0 {
		return ""
	}
	p.mu.RLock()
	defer p.mu.RUnlock()
	if int(id) < len(p.strings) {
		return p.strings[id]
	}
	return ""
}

// CellValue is a decoded value passed across the formula engine and UI renderer.
type CellValue struct {
	Kind CellKind
	Num  float64
	Str  string
	Bool bool
}

// Display returns the formatted display string for the cell value.
func (v CellValue) Display() string {
	switch v.Kind {
	case KindEmpty:
		return ""
	case KindNumber:
		if math.IsNaN(v.Num) || math.IsInf(v.Num, 0) {
			return "#NUM!"
		}
		if v.Num == math.Trunc(v.Num) && math.Abs(v.Num) < 1e15 {
			return strconv.FormatInt(int64(v.Num), 10)
		}
		return strconv.FormatFloat(v.Num, 'f', -1, 64)
	case KindString, KindError:
		return v.Str
	case KindBool:
		if v.Bool {
			return "TRUE"
		}
		return "FALSE"
	default:
		return ""
	}
}

// Sheet holds sparse columnar tiles, formulas, column widths, and view freeze metadata.
type Sheet struct {
	Hidden, HasDrawing               bool
	geometry                         uint64
	Merges                           []MergeRange
	shared                           map[tileKey]bool // snapshot tiles that must be copied before writing
	sourceXML                        []byte
	sourceFreezeRow, sourceFreezeCol int
	edited, widthsEdited             bool
	relID                            string
	sheetID                          int
	Name                             string
	Part                             string // original OPC part name if loaded from .xlsx
	tiles                            map[tileKey]*tile
	formulas                         map[uint64]string // key = (uint64(row) << 20) | uint64(col)
	colWidths                        map[int]float32
	rowHeight                        map[int]float32
	maxRow                           int
	maxCol                           int
	FreezeRow                        int
	FreezeCol                        int
}

func newSheet(name string) *Sheet {
	return &Sheet{
		Name:      name,
		tiles:     make(map[tileKey]*tile),
		formulas:  make(map[uint64]string),
		colWidths: make(map[int]float32),
		rowHeight: make(map[int]float32),
	}
}

func cellKey(row, col int) uint64 {
	return (uint64(row) << 20) | uint64(col)
}

func (s *Sheet) ColWidth(col int) float32 {
	if w, ok := s.colWidths[col]; ok && w > 0 {
		return w
	}
	return 108
}

func (s *Sheet) SetColWidth(col int, w float32) {
	if col < 0 || col >= MaxCols || math.IsNaN(float64(w)) {
		return
	}
	s.widthsEdited = true
	s.geometry++
	if w < 32 {
		w = 32
	}
	if w > 600 {
		w = 600
	}
	s.colWidths[col] = w
}

func (s *Sheet) RowHeight(row int) float32 {
	if h, ok := s.rowHeight[row]; ok && h > 0 {
		return h
	}
	return 28
}

// GeometryVersion changes when cached row or column offsets need rebuilding.
func (s *Sheet) GeometryVersion() uint64 { return s.geometry }

func (s *Sheet) UsedRows() int { return s.maxRow + 1 }
func (s *Sheet) UsedCols() int { return s.maxCol + 1 }

// Workbook is the root spreadsheet document containing multiple sheets, shared string pool,
// lossless OPC package, and incremental DAG formula calculation engine.
type Workbook struct {
	OtherSheets        bool
	StyleTable         []CellStyle
	styleIDs           map[CellStyle]uint16
	originalStyles     []byte
	originalStyleCount int
	Sheets             []*Sheet
	Pool               *StringPool
	DAG                *FormulaDAG
	Pkg                *ooxml.Package
	Path               string
	Dirty              bool
}

// NewWorkbook creates a fresh workbook with a single Sheet1.
func NewWorkbook() *Workbook {
	wb := &Workbook{
		StyleTable: []CellStyle{{}},
		styleIDs:   map[CellStyle]uint16{{}: 0},
		Sheets:     []*Sheet{newSheet("Sheet1")},
		Pool:       newStringPool(),
		Pkg:        ooxml.NewPackage(),
	}
	wb.DAG = newFormulaDAG(wb)
	return wb
}

// AddSheet appends a new empty sheet and returns its index.
func (wb *Workbook) AddSheet(name string) int {
	wb.Sheets = append(wb.Sheets, newSheet(name))
	wb.rebuild() // Previously unresolved sheet-qualified references can now bind.
	wb.Dirty = true
	return len(wb.Sheets) - 1
}

// SheetIndex looks up a sheet by case-insensitive name.
func (wb *Workbook) SheetIndex(name string) int {
	for i, s := range wb.Sheets {
		if strings.EqualFold(s.Name, name) {
			return i
		}
	}
	return -1
}

// SetRaw sets a user-typed input string at (sheet, row, col).
func (wb *Workbook) SetRaw(sheetIdx, row, col int, raw string) {
	if sheetIdx < 0 || sheetIdx >= len(wb.Sheets) || row < 0 || col < 0 || row >= MaxRows || col >= MaxCols {
		return
	}
	s := wb.Sheets[sheetIdx]
	addr := CellAddr{Sheet: sheetIdx, Row: row, Col: col}
	ck := cellKey(row, col)

	if strings.HasPrefix(raw, "=") {
		s.edited = true
		s.formulas[ck] = raw
		wb.trackBounds(s, row, col)
		wb.DAG.UpdateFormula(addr, raw)
		wb.DAG.RecalcFrom(addr)
		wb.Dirty = true
		return
	}

	if _, hadFormula := s.formulas[ck]; hadFormula {
		delete(s.formulas, ck)
		wb.DAG.RemoveFormula(addr)
	}

	wb.setValueNoRecalc(s, row, col, parseLiteral(raw))
	wb.DAG.RecalcDependents(addr)
	wb.Dirty = true
}

// SetLiteralFast bulk-loads a value without triggering per-cell recalculation.
func (wb *Workbook) SetLiteralFast(sheetIdx, row, col int, raw string) {
	if sheetIdx < 0 || sheetIdx >= len(wb.Sheets) || row < 0 || col < 0 || row >= MaxRows || col >= MaxCols {
		return
	}
	s := wb.Sheets[sheetIdx]
	if strings.HasPrefix(raw, "=") {
		s.edited = true
		s.formulas[cellKey(row, col)] = raw
		wb.trackBounds(s, row, col)
		wb.DAG.UpdateFormula(CellAddr{Sheet: sheetIdx, Row: row, Col: col}, raw)
		return
	}
	if len(s.formulas) > 0 {
		key := cellKey(row, col)
		if _, ok := s.formulas[key]; ok {
			delete(s.formulas, key)
			wb.DAG.RemoveFormula(CellAddr{sheetIdx, row, col})
		}
	}
	wb.setValueNoRecalc(s, row, col, parseLiteral(raw))
}

func (wb *Workbook) setValueNoRecalc(s *Sheet, row, col int, v CellValue) {
	s.edited = true
	tk := tileKey{tr: row / TileRows, tc: col / TileCols}
	t := s.writableTile(tk, v.Kind != KindEmpty)
	if v.Kind == KindEmpty {
		if t == nil {
			return
		}
		idx := (row%TileRows)*TileCols + (col % TileCols)
		t.kinds[idx] = KindEmpty
		t.nums[idx] = 0
		t.strs[idx] = 0
		return
	}
	idx := (row%TileRows)*TileCols + (col % TileCols)
	t.kinds[idx] = v.Kind
	switch v.Kind {
	case KindNumber:
		t.nums[idx] = v.Num
		t.strs[idx] = 0
	case KindBool:
		if v.Bool {
			t.nums[idx] = 1
		} else {
			t.nums[idx] = 0
		}
		t.strs[idx] = 0
	case KindString, KindError:
		t.nums[idx] = 0
		t.strs[idx] = wb.Pool.Intern(v.Str)
	}
	wb.trackBounds(s, row, col)
}

func (wb *Workbook) trackBounds(s *Sheet, row, col int) {
	if row > s.maxRow {
		s.maxRow = row
	}
	if col > s.maxCol {
		s.maxCol = col
	}
}

// GetValue returns the evaluated CellValue in O(1) time.
func (wb *Workbook) GetValue(sheetIdx, row, col int) CellValue {
	if sheetIdx < 0 || sheetIdx >= len(wb.Sheets) || row < 0 || col < 0 || row >= MaxRows || col >= MaxCols {
		return CellValue{}
	}
	s := wb.Sheets[sheetIdx]
	t := s.tiles[tileKey{tr: row / TileRows, tc: col / TileCols}]
	if t == nil {
		return CellValue{}
	}
	idx := (row%TileRows)*TileCols + (col % TileCols)
	k := t.kinds[idx]
	switch k {
	case KindEmpty:
		return CellValue{}
	case KindNumber:
		return CellValue{Kind: KindNumber, Num: t.nums[idx]}
	case KindBool:
		return CellValue{Kind: KindBool, Bool: t.nums[idx] != 0}
	case KindString, KindError:
		return CellValue{Kind: k, Str: wb.Pool.Get(t.strs[idx])}
	default:
		return CellValue{}
	}
}

// GetFormula returns the raw formula string (starting with '=') if present.
func (wb *Workbook) GetFormula(sheetIdx, row, col int) string {
	if sheetIdx < 0 || sheetIdx >= len(wb.Sheets) || row < 0 || col < 0 {
		return ""
	}
	return wb.Sheets[sheetIdx].formulas[cellKey(row, col)]
}

// GetInputText returns the formula if present, otherwise the displayed cell value.
func (wb *Workbook) GetInputText(sheetIdx, row, col int) string {
	if f := wb.GetFormula(sheetIdx, row, col); f != "" {
		return f
	}
	return wb.GetValue(sheetIdx, row, col).Display()
}

// RecalcAll evaluates all formulas across the workbook in topological order.
func (wb *Workbook) RecalcAll() {
	wb.DAG.RecalcAll()
}

func parseLiteral(raw string) CellValue {
	if raw == "" {
		return CellValue{Kind: KindEmpty}
	}
	trim := strings.TrimSpace(raw)
	if strings.EqualFold(trim, "TRUE") {
		return CellValue{Kind: KindBool, Bool: true}
	}
	if strings.EqualFold(trim, "FALSE") {
		return CellValue{Kind: KindBool, Bool: false}
	}
	if trim != "" && strings.ContainsRune("0123456789.+-", rune(trim[0])) {
		if f, err := strconv.ParseFloat(trim, 64); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
			return CellValue{Kind: KindNumber, Num: f}
		}
	}
	return CellValue{Kind: KindString, Str: raw}
}

// ColName converts a 0-based column index to Excel column letters (0 -> "A", 26 -> "AA").
func ColName(col int) string {
	if col < 0 {
		return ""
	}
	var buf [8]byte
	i := len(buf)
	for n := col + 1; n > 0; {
		n--
		i--
		buf[i] = byte('A' + (n % 26))
		n /= 26
	}
	return string(buf[i:])
}

// CellName returns the A1 coordinate string for 0-based (row, col).
func CellName(row, col int) string {
	return fmt.Sprintf("%s%d", ColName(col), row+1)
}

// ParseCellRef parses "A1" or "$B$12" into 0-based (row, col).
func ParseCellRef(ref string) (row, col int, ok bool) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return 0, 0, false
	}
	i := 0
	if i < len(ref) && ref[i] == '$' {
		i++
	}
	colStart := i
	colVal := 0
	for i < len(ref) {
		c := ref[i]
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		if c >= 'A' && c <= 'Z' {
			colVal = colVal*26 + int(c-'A'+1)
			i++
		} else {
			break
		}
	}
	if i == colStart {
		return 0, 0, false
	}
	if i < len(ref) && ref[i] == '$' {
		i++
	}
	if i >= len(ref) {
		return 0, 0, false
	}
	rowVal, err := strconv.Atoi(ref[i:])
	if err != nil || rowVal < 1 || rowVal > MaxRows || colVal < 1 || colVal > MaxCols {
		return 0, 0, false
	}
	return rowVal - 1, colVal - 1, true
}

// ExportMarkdownTable exports a bounded region of sheetIdx as a GitHub-Flavored Markdown table.
func (wb *Workbook) ExportMarkdownTable(sheetIdx, maxR, maxC int) string {
	if sheetIdx < 0 || sheetIdx >= len(wb.Sheets) {
		return ""
	}
	s := wb.Sheets[sheetIdx]
	rows := min(s.UsedRows(), maxR)
	cols := min(s.UsedCols(), maxC)
	if rows <= 0 || cols <= 0 {
		return ""
	}
	var sb strings.Builder
	for r := 0; r < rows; r++ {
		sb.WriteString("|")
		for c := 0; c < cols; c++ {
			sb.WriteString(" ")
			sb.WriteString(strings.ReplaceAll(wb.GetValue(sheetIdx, r, c).Display(), "|", "\\|"))
			sb.WriteString(" |")
		}
		sb.WriteString("\n")
		if r == 0 {
			sb.WriteString("|")
			for c := 0; c < cols; c++ {
				sb.WriteString(" --- |")
			}
			sb.WriteString("\n")
		}
	}
	return sb.String()
}
