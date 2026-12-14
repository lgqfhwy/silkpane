package excel

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

// CellRange represents a rectangular range on a sheet (inclusive 0-based).
type CellRange struct {
	Sheet  int
	R1, C1 int
	R2, C2 int
}

func (r CellRange) contains(a CellAddr) bool {
	return a.Sheet == r.Sheet && a.Row >= r.R1 && a.Row <= r.R2 && a.Col >= r.C1 && a.Col <= r.C2
}

// FormulaDAG maintains cell & range dependencies for fast incremental topological recalculation.
type FormulaDAG struct {
	wb        *Workbook
	cellDeps  map[CellAddr][]CellAddr  // formula cell -> direct cell references
	rangeDeps map[CellAddr][]CellRange // formula cell -> range references (avoids edge explosion on A1:A100000!)
	revCell   map[CellAddr]map[CellAddr]struct{}
	rangeSubs map[CellAddr]struct{} // formula cells that depend on at least one range
}

func newFormulaDAG(wb *Workbook) *FormulaDAG {
	return &FormulaDAG{
		wb:        wb,
		cellDeps:  make(map[CellAddr][]CellAddr),
		rangeDeps: make(map[CellAddr][]CellRange),
		revCell:   make(map[CellAddr]map[CellAddr]struct{}),
		rangeSubs: make(map[CellAddr]struct{}),
	}
}

// UpdateFormula extracts cell and range references from formula and updates the DAG.
func (d *FormulaDAG) UpdateFormula(addr CellAddr, formula string) {
	d.RemoveFormula(addr)
	toks := tokenizeFormula(formula)

	var cdeps []CellAddr
	var rdeps []CellRange
	for _, tok := range toks {
		if tok.kind != ftRef {
			continue
		}
		if rng, isRange, ok := d.parseRefOrRange(addr.Sheet, tok.text); ok {
			if isRange {
				rdeps = append(rdeps, rng)
			} else {
				target := CellAddr{Sheet: rng.Sheet, Row: rng.R1, Col: rng.C1}
				cdeps = append(cdeps, target)
				if d.revCell[target] == nil {
					d.revCell[target] = make(map[CellAddr]struct{})
				}
				d.revCell[target][addr] = struct{}{}
			}
		}
	}
	if len(cdeps) > 0 {
		d.cellDeps[addr] = cdeps
	}
	if len(rdeps) > 0 {
		d.rangeDeps[addr] = rdeps
		d.rangeSubs[addr] = struct{}{}
	}
}

// RemoveFormula detaches a formula cell from the dependency graph.
func (d *FormulaDAG) RemoveFormula(addr CellAddr) {
	if old, ok := d.cellDeps[addr]; ok {
		for _, dep := range old {
			if m := d.revCell[dep]; m != nil {
				delete(m, addr)
				if len(m) == 0 {
					delete(d.revCell, dep)
				}
			}
		}
		delete(d.cellDeps, addr)
	}
	delete(d.rangeDeps, addr)
	delete(d.rangeSubs, addr)
}

func (d *FormulaDAG) parseRefOrRange(defaultSheet int, raw string) (CellRange, bool, bool) {
	sheetIdx := defaultSheet
	body := raw
	if bang := strings.LastIndexByte(raw, '!'); bang >= 0 {
		sname := unquoteSheet(raw[:bang])
		idx := d.wb.SheetIndex(sname)
		if idx < 0 {
			return CellRange{}, false, false
		}
		sheetIdx = idx
		body = raw[bang+1:]
	}
	if colon := strings.IndexByte(body, ':'); colon >= 0 {
		r1, c1, ok1 := ParseCellRef(body[:colon])
		r2, c2, ok2 := ParseCellRef(body[colon+1:])
		if !ok1 || !ok2 {
			return CellRange{}, false, false
		}
		if r1 > r2 {
			r1, r2 = r2, r1
		}
		if c1 > c2 {
			c1, c2 = c2, c1
		}
		return CellRange{Sheet: sheetIdx, R1: r1, C1: c1, R2: r2, C2: c2}, true, true
	}
	r, c, ok := ParseCellRef(body)
	if !ok {
		return CellRange{}, false, false
	}
	return CellRange{Sheet: sheetIdx, R1: r, C1: c, R2: r, C2: c}, false, true
}

// RecalcFrom evaluates addr and all downstream formula cells that depend on it.
func (d *FormulaDAG) RecalcFrom(addr CellAddr) {
	dirty := d.collectDirty(addr, true)
	d.evalSet(dirty)
}

// RecalcDependents evaluates only downstream formula cells that depend on addr.
func (d *FormulaDAG) RecalcDependents(addr CellAddr) {
	dirty := d.collectDirty(addr, false)
	d.evalSet(dirty)
}

// RecalcAll evaluates every formula cell in the workbook in dependency order.
func (d *FormulaDAG) RecalcAll() {
	all := make(map[CellAddr]struct{})
	for si, s := range d.wb.Sheets {
		for ck := range s.formulas {
			row := int(ck >> 20)
			col := int(ck & ((1 << 20) - 1))
			all[CellAddr{Sheet: si, Row: row, Col: col}] = struct{}{}
		}
	}
	d.evalSet(all)
}

func (d *FormulaDAG) collectDirty(root CellAddr, includeRoot bool) map[CellAddr]struct{} {
	dirty := make(map[CellAddr]struct{})
	queue := []CellAddr{root}
	if includeRoot {
		dirty[root] = struct{}{}
	}
	visited := map[CellAddr]bool{root: true}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		for dep := range d.revCell[cur] {
			if !visited[dep] {
				visited[dep] = true
				dirty[dep] = struct{}{}
				queue = append(queue, dep)
			}
		}
		for sub := range d.rangeSubs {
			if visited[sub] {
				continue
			}
			for _, rng := range d.rangeDeps[sub] {
				if rng.contains(cur) {
					visited[sub] = true
					dirty[sub] = struct{}{}
					queue = append(queue, sub)
					break
				}
			}
		}
	}
	return dirty
}

func (d *FormulaDAG) evalSet(dirty map[CellAddr]struct{}) {
	if len(dirty) == 0 {
		return
	}
	// DFS topological evaluation with cycle detection.
	const (
		unvisited = 0
		visiting  = 1
		done      = 2
	)
	state := make(map[CellAddr]uint8, len(dirty))
	var visit func(addr CellAddr)
	visit = func(addr CellAddr) {
		switch state[addr] {
		case done:
			return
		case visiting:
			d.wb.setValueNoRecalc(d.wb.Sheets[addr.Sheet], addr.Row, addr.Col, CellValue{Kind: KindError, Str: "#CYCLE!"})
			return
		}
		state[addr] = visiting

		for _, dep := range d.cellDeps[addr] {
			if _, ok := dirty[dep]; ok {
				visit(dep)
			}
		}
		for _, rng := range d.rangeDeps[addr] {
			// Probe the smaller set. Tiny ranges are common in filled-down
			// formulas, while a whole column may contain very few dirty cells.
			rows, cols := rng.R2-rng.R1+1, rng.C2-rng.C1+1
			if rows <= len(dirty)/cols {
				for r := rng.R1; r <= rng.R2; r++ {
					for c := rng.C1; c <= rng.C2; c++ {
						cand := CellAddr{Sheet: rng.Sheet, Row: r, Col: c}
						if _, ok := dirty[cand]; ok && cand != addr {
							visit(cand)
						}
					}
				}
				continue
			}
			for cand := range dirty {
				if cand != addr && rng.contains(cand) {
					visit(cand)
				}
			}
		}

		formula := d.wb.GetFormula(addr.Sheet, addr.Row, addr.Col)
		if formula != "" {
			val := d.evalFormula(addr.Sheet, formula)
			if val != d.wb.GetValue(addr.Sheet, addr.Row, addr.Col) {
				d.wb.setValueNoRecalc(d.wb.Sheets[addr.Sheet], addr.Row, addr.Col, val)
			}
		}
		state[addr] = done
	}

	for addr := range dirty {
		visit(addr)
	}
}

// --- Fast Recursive-Descent Formula Evaluator ---

type fTokenKind uint8

const (
	ftEOF fTokenKind = iota
	ftNumber
	ftString
	ftIdent // function name or TRUE/FALSE
	ftRef   // A1, Sheet2!B3, A1:B10
	ftOp    // + - * / ^ & = <> < <= > >=
	ftLParen
	ftRParen
	ftComma
)

type fToken struct {
	start int // byte offset of reference in the original formula
	kind  fTokenKind
	text  string
	num   float64
}

func tokenizeFormula(expr string) []fToken {
	s := expr
	offset := len(s) - len(strings.TrimLeft(s, " \t\r\n"))
	if offset < len(s) && s[offset] == '=' {
		offset++
	}
	var out []fToken
	n := len(s)
	for i := offset; i < n; {
		c := s[i]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			i++
			continue
		}
		switch c {
		case '(':
			out = append(out, fToken{kind: ftLParen, text: "("})
			i++
		case ')':
			out = append(out, fToken{kind: ftRParen, text: ")"})
			i++
		case ',':
			out = append(out, fToken{kind: ftComma, text: ","})
			i++
		case '"':
			i++
			var sb strings.Builder
			for i < n {
				if s[i] == '"' {
					if i+1 < n && s[i+1] == '"' {
						sb.WriteByte('"')
						i += 2
						continue
					}
					i++
					break
				}
				sb.WriteByte(s[i])
				i++
			}
			out = append(out, fToken{kind: ftString, text: sb.String()})
		case '+', '-', '*', '/', '^', '&', '=':
			out = append(out, fToken{kind: ftOp, text: string(c)})
			i++
		case '<':
			if i+1 < n && (s[i+1] == '=' || s[i+1] == '>') {
				out = append(out, fToken{kind: ftOp, text: s[i : i+2]})
				i += 2
			} else {
				out = append(out, fToken{kind: ftOp, text: "<"})
				i++
			}
		case '>':
			if i+1 < n && s[i+1] == '=' {
				out = append(out, fToken{kind: ftOp, text: ">="})
				i += 2
			} else {
				out = append(out, fToken{kind: ftOp, text: ">"})
				i++
			}
		default:
			if (c >= '0' && c <= '9') || c == '.' {
				start := i
				for i < n && ((s[i] >= '0' && s[i] <= '9') || s[i] == '.' || s[i] == 'e' || s[i] == 'E') {
					if (s[i] == 'e' || s[i] == 'E') && i+1 < n && (s[i+1] == '+' || s[i+1] == '-') {
						i += 2
						continue
					}
					i++
				}
				num, _ := strconv.ParseFloat(s[start:i], 64)
				out = append(out, fToken{kind: ftNumber, text: s[start:i], num: num})
			} else {
				start := i
				if c == '\'' {
					i++
					for i < n {
						ch := s[i]
						i++
						if ch == '\'' {
							if i < n && s[i] == '\'' {
								i++
								continue
							}
							break
						}
					}
				}
				for i < n && isIdentOrRefChar(s[i]) {
					i++
				}
				if i == start {
					i++
					continue
				}
				txt := s[start:i]
				// Look ahead: if followed by '(', it's a function identifier.
				j := i
				for j < n && s[j] == ' ' {
					j++
				}
				if j < n && s[j] == '(' {
					out = append(out, fToken{kind: ftIdent, text: strings.ToUpper(txt)})
				} else if strings.EqualFold(txt, "TRUE") || strings.EqualFold(txt, "FALSE") {
					out = append(out, fToken{kind: ftIdent, text: strings.ToUpper(txt)})
				} else {
					out = append(out, fToken{kind: ftRef, text: txt, start: start})
				}
			}
		}
	}
	out = append(out, fToken{kind: ftEOF})
	return out
}

func isIdentOrRefChar(c byte) bool {
	return c >= 0x80 || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
		(c >= '0' && c <= '9') || c == '_' || c == '$' || c == ':' || c == '!' || c == '.'
}

type fParser struct {
	dag   *FormulaDAG
	sheet int
	toks  []fToken
	pos   int
}

func (d *FormulaDAG) evalFormula(sheetIdx int, formula string) CellValue {
	p := &fParser{
		dag:   d,
		sheet: sheetIdx,
		toks:  tokenizeFormula(formula),
	}
	return p.parseCompare()
}

func (p *fParser) peek() fToken { return p.toks[p.pos] }
func (p *fParser) next() fToken {
	t := p.toks[p.pos]
	if p.pos+1 < len(p.toks) {
		p.pos++
	}
	return t
}

func (p *fParser) parseCompare() CellValue {
	left := p.parseConcat()
	for p.peek().kind == ftOp {
		op := p.peek().text
		if op != "=" && op != "<>" && op != "<" && op != "<=" && op != ">" && op != ">=" {
			break
		}
		p.next()
		right := p.parseConcat()
		if left.Kind == KindError {
			return left
		}
		if right.Kind == KindError {
			return right
		}
		cmp := compareCellValues(left, right)
		var b bool
		switch op {
		case "=":
			b = cmp == 0
		case "<>":
			b = cmp != 0
		case "<":
			b = cmp < 0
		case "<=":
			b = cmp <= 0
		case ">":
			b = cmp > 0
		case ">=":
			b = cmp >= 0
		}
		left = CellValue{Kind: KindBool, Bool: b}
	}
	return left
}

func (p *fParser) parseConcat() CellValue {
	left := p.parseAddSub()
	for p.peek().kind == ftOp && p.peek().text == "&" {
		p.next()
		right := p.parseAddSub()
		if left.Kind == KindError {
			return left
		}
		if right.Kind == KindError {
			return right
		}
		left = CellValue{Kind: KindString, Str: left.Display() + right.Display()}
	}
	return left
}

func (p *fParser) parseAddSub() CellValue {
	left := p.parseMulDiv()
	for p.peek().kind == ftOp && (p.peek().text == "+" || p.peek().text == "-") {
		op := p.next().text
		right := p.parseMulDiv()
		ln, errL := toFloat(left)
		if errL != "" {
			return CellValue{Kind: KindError, Str: errL}
		}
		rn, errR := toFloat(right)
		if errR != "" {
			return CellValue{Kind: KindError, Str: errR}
		}
		if op == "+" {
			left = CellValue{Kind: KindNumber, Num: ln + rn}
		} else {
			left = CellValue{Kind: KindNumber, Num: ln - rn}
		}
	}
	return left
}

func (p *fParser) parseMulDiv() CellValue {
	left := p.parsePower()
	for p.peek().kind == ftOp && (p.peek().text == "*" || p.peek().text == "/") {
		op := p.next().text
		right := p.parsePower()
		ln, errL := toFloat(left)
		if errL != "" {
			return CellValue{Kind: KindError, Str: errL}
		}
		rn, errR := toFloat(right)
		if errR != "" {
			return CellValue{Kind: KindError, Str: errR}
		}
		if op == "*" {
			left = CellValue{Kind: KindNumber, Num: ln * rn}
		} else {
			if rn == 0 {
				return CellValue{Kind: KindError, Str: "#DIV/0!"}
			}
			left = CellValue{Kind: KindNumber, Num: ln / rn}
		}
	}
	return left
}

func (p *fParser) parsePower() CellValue {
	base := p.parseUnary()
	if p.peek().kind == ftOp && p.peek().text == "^" {
		p.next()
		exp := p.parsePower()
		bn, errB := toFloat(base)
		if errB != "" {
			return CellValue{Kind: KindError, Str: errB}
		}
		en, errE := toFloat(exp)
		if errE != "" {
			return CellValue{Kind: KindError, Str: errE}
		}
		return CellValue{Kind: KindNumber, Num: math.Pow(bn, en)}
	}
	return base
}

func (p *fParser) parseUnary() CellValue {
	if p.peek().kind == ftOp && (p.peek().text == "-" || p.peek().text == "+") {
		op := p.next().text
		v := p.parseUnary()
		n, e := toFloat(v)
		if e != "" {
			return CellValue{Kind: KindError, Str: e}
		}
		if op == "-" {
			return CellValue{Kind: KindNumber, Num: -n}
		}
		return CellValue{Kind: KindNumber, Num: n}
	}
	return p.parsePrimary()
}

func (p *fParser) parsePrimary() CellValue {
	t := p.peek()
	switch t.kind {
	case ftNumber:
		p.next()
		return CellValue{Kind: KindNumber, Num: t.num}
	case ftString:
		p.next()
		return CellValue{Kind: KindString, Str: t.text}
	case ftLParen:
		p.next()
		v := p.parseCompare()
		if p.peek().kind == ftRParen {
			p.next()
		}
		return v
	case ftIdent:
		p.next()
		if t.text == "TRUE" {
			return CellValue{Kind: KindBool, Bool: true}
		}
		if t.text == "FALSE" {
			return CellValue{Kind: KindBool, Bool: false}
		}
		if p.peek().kind == ftLParen {
			return p.evalFunction(t.text)
		}
		return CellValue{Kind: KindError, Str: "#NAME?"}
	case ftRef:
		p.next()
		rng, isRange, ok := p.dag.parseRefOrRange(p.sheet, t.text)
		if !ok || isRange {
			return CellValue{Kind: KindError, Str: "#REF!"}
		}
		return p.dag.wb.GetValue(rng.Sheet, rng.R1, rng.C1)
	default:
		return CellValue{Kind: KindError, Str: "#VALUE!"}
	}
}

type fnArg struct {
	isRange bool
	rng     CellRange
	val     CellValue
}

func (p *fParser) evalFunction(name string) CellValue {
	p.next() // consume '('
	var args []fnArg
	for p.peek().kind != ftRParen && p.peek().kind != ftEOF {
		// Check if argument is a bare range like A1:B10
		if p.peek().kind == ftRef && strings.ContainsRune(p.peek().text, ':') {
			refTok := p.next()
			if rng, isRange, ok := p.dag.parseRefOrRange(p.sheet, refTok.text); ok && isRange {
				args = append(args, fnArg{isRange: true, rng: rng})
			} else {
				args = append(args, fnArg{val: CellValue{Kind: KindError, Str: "#REF!"}})
			}
		} else {
			args = append(args, fnArg{val: p.parseCompare()})
		}
		if p.peek().kind == ftComma {
			p.next()
		} else {
			break
		}
	}
	if p.peek().kind == ftRParen {
		p.next()
	}

	collectNums := func(a []fnArg) ([]float64, string) {
		var nums []float64
		for _, arg := range a {
			if arg.isRange {
				r := arg.rng
				for row := r.R1; row <= r.R2; row++ {
					for col := r.C1; col <= r.C2; col++ {
						v := p.dag.wb.GetValue(r.Sheet, row, col)
						if v.Kind == KindError {
							return nil, v.Str
						}
						if v.Kind == KindNumber {
							nums = append(nums, v.Num)
						}
					}
				}
			} else {
				if arg.val.Kind == KindError {
					return nil, arg.val.Str
				}
				if arg.val.Kind == KindNumber {
					nums = append(nums, arg.val.Num)
				} else if arg.val.Kind == KindBool {
					if arg.val.Bool {
						nums = append(nums, 1)
					} else {
						nums = append(nums, 0)
					}
				}
			}
		}
		return nums, ""
	}

	switch name {
	case "SUM":
		nums, e := collectNums(args)
		if e != "" {
			return CellValue{Kind: KindError, Str: e}
		}
		sum := 0.0
		for _, x := range nums {
			sum += x
		}
		return CellValue{Kind: KindNumber, Num: sum}
	case "AVERAGE":
		nums, e := collectNums(args)
		if e != "" {
			return CellValue{Kind: KindError, Str: e}
		}
		if len(nums) == 0 {
			return CellValue{Kind: KindError, Str: "#DIV/0!"}
		}
		sum := 0.0
		for _, x := range nums {
			sum += x
		}
		return CellValue{Kind: KindNumber, Num: sum / float64(len(nums))}
	case "COUNT":
		nums, e := collectNums(args)
		if e != "" {
			return CellValue{Kind: KindError, Str: e}
		}
		return CellValue{Kind: KindNumber, Num: float64(len(nums))}
	case "COUNTA":
		cnt := 0
		for _, arg := range args {
			if arg.isRange {
				r := arg.rng
				for row := r.R1; row <= r.R2; row++ {
					for col := r.C1; col <= r.C2; col++ {
						if p.dag.wb.GetValue(r.Sheet, row, col).Kind != KindEmpty {
							cnt++
						}
					}
				}
			} else if arg.val.Kind != KindEmpty {
				cnt++
			}
		}
		return CellValue{Kind: KindNumber, Num: float64(cnt)}
	case "MIN":
		nums, e := collectNums(args)
		if e != "" {
			return CellValue{Kind: KindError, Str: e}
		}
		if len(nums) == 0 {
			return CellValue{Kind: KindNumber, Num: 0}
		}
		m := nums[0]
		for _, x := range nums[1:] {
			if x < m {
				m = x
			}
		}
		return CellValue{Kind: KindNumber, Num: m}
	case "MAX":
		nums, e := collectNums(args)
		if e != "" {
			return CellValue{Kind: KindError, Str: e}
		}
		if len(nums) == 0 {
			return CellValue{Kind: KindNumber, Num: 0}
		}
		m := nums[0]
		for _, x := range nums[1:] {
			if x > m {
				m = x
			}
		}
		return CellValue{Kind: KindNumber, Num: m}
	case "MEDIAN":
		nums, e := collectNums(args)
		if e != "" {
			return CellValue{Kind: KindError, Str: e}
		}
		if len(nums) == 0 {
			return CellValue{Kind: KindError, Str: "#NUM!"}
		}
		sort.Float64s(nums)
		mid := len(nums) / 2
		if len(nums)%2 == 0 {
			return CellValue{Kind: KindNumber, Num: (nums[mid-1] + nums[mid]) / 2}
		}
		return CellValue{Kind: KindNumber, Num: nums[mid]}
	case "PRODUCT":
		nums, e := collectNums(args)
		if e != "" {
			return CellValue{Kind: KindError, Str: e}
		}
		if len(nums) == 0 {
			return CellValue{Kind: KindNumber, Num: 0}
		}
		prod := 1.0
		for _, x := range nums {
			prod *= x
		}
		return CellValue{Kind: KindNumber, Num: prod}
	case "IF":
		if len(args) < 2 {
			return CellValue{Kind: KindError, Str: "#VALUE!"}
		}
		if isTruthy(args[0].val) {
			return args[1].val
		}
		if len(args) >= 3 {
			return args[2].val
		}
		return CellValue{Kind: KindBool, Bool: false}
	case "IFERROR":
		if len(args) < 2 {
			return CellValue{Kind: KindError, Str: "#VALUE!"}
		}
		if args[0].val.Kind == KindError {
			return args[1].val
		}
		return args[0].val
	case "AND":
		for _, arg := range args {
			if !isTruthy(arg.val) {
				return CellValue{Kind: KindBool, Bool: false}
			}
		}
		return CellValue{Kind: KindBool, Bool: true}
	case "OR":
		for _, arg := range args {
			if isTruthy(arg.val) {
				return CellValue{Kind: KindBool, Bool: true}
			}
		}
		return CellValue{Kind: KindBool, Bool: false}
	case "NOT":
		if len(args) < 1 {
			return CellValue{Kind: KindError, Str: "#VALUE!"}
		}
		return CellValue{Kind: KindBool, Bool: !isTruthy(args[0].val)}
	case "ABS":
		if len(args) < 1 {
			return CellValue{Kind: KindError, Str: "#VALUE!"}
		}
		n, e := toFloat(args[0].val)
		if e != "" {
			return CellValue{Kind: KindError, Str: e}
		}
		return CellValue{Kind: KindNumber, Num: math.Abs(n)}
	case "ROUND":
		if len(args) < 1 {
			return CellValue{Kind: KindError, Str: "#VALUE!"}
		}
		n, e := toFloat(args[0].val)
		if e != "" {
			return CellValue{Kind: KindError, Str: e}
		}
		digits := 0.0
		if len(args) >= 2 {
			digits, _ = toFloat(args[1].val)
		}
		pow := math.Pow(10, digits)
		return CellValue{Kind: KindNumber, Num: math.Round(n*pow) / pow}
	case "INT":
		if len(args) < 1 {
			return CellValue{Kind: KindError, Str: "#VALUE!"}
		}
		n, e := toFloat(args[0].val)
		if e != "" {
			return CellValue{Kind: KindError, Str: e}
		}
		return CellValue{Kind: KindNumber, Num: math.Floor(n)}
	case "SQRT":
		if len(args) < 1 {
			return CellValue{Kind: KindError, Str: "#VALUE!"}
		}
		n, e := toFloat(args[0].val)
		if e != "" {
			return CellValue{Kind: KindError, Str: e}
		}
		if n < 0 {
			return CellValue{Kind: KindError, Str: "#NUM!"}
		}
		return CellValue{Kind: KindNumber, Num: math.Sqrt(n)}
	case "POWER":
		if len(args) < 2 {
			return CellValue{Kind: KindError, Str: "#VALUE!"}
		}
		a, e1 := toFloat(args[0].val)
		b, e2 := toFloat(args[1].val)
		if e1 != "" {
			return CellValue{Kind: KindError, Str: e1}
		}
		if e2 != "" {
			return CellValue{Kind: KindError, Str: e2}
		}
		return CellValue{Kind: KindNumber, Num: math.Pow(a, b)}
	case "MOD":
		if len(args) < 2 {
			return CellValue{Kind: KindError, Str: "#VALUE!"}
		}
		a, e1 := toFloat(args[0].val)
		b, e2 := toFloat(args[1].val)
		if e1 != "" || e2 != "" || b == 0 {
			return CellValue{Kind: KindError, Str: "#DIV/0!"}
		}
		return CellValue{Kind: KindNumber, Num: math.Mod(a, b)}
	case "LEN":
		if len(args) < 1 {
			return CellValue{Kind: KindError, Str: "#VALUE!"}
		}
		return CellValue{Kind: KindNumber, Num: float64(len([]rune(args[0].val.Display())))}
	case "UPPER":
		if len(args) < 1 {
			return CellValue{Kind: KindError, Str: "#VALUE!"}
		}
		return CellValue{Kind: KindString, Str: strings.ToUpper(args[0].val.Display())}
	case "LOWER":
		if len(args) < 1 {
			return CellValue{Kind: KindError, Str: "#VALUE!"}
		}
		return CellValue{Kind: KindString, Str: strings.ToLower(args[0].val.Display())}
	case "TRIM":
		if len(args) < 1 {
			return CellValue{Kind: KindError, Str: "#VALUE!"}
		}
		return CellValue{Kind: KindString, Str: strings.TrimSpace(args[0].val.Display())}
	case "CONCAT", "CONCATENATE":
		var sb strings.Builder
		for _, arg := range args {
			if arg.isRange {
				r := arg.rng
				for row := r.R1; row <= r.R2; row++ {
					for col := r.C1; col <= r.C2; col++ {
						sb.WriteString(p.dag.wb.GetValue(r.Sheet, row, col).Display())
					}
				}
			} else {
				sb.WriteString(arg.val.Display())
			}
		}
		return CellValue{Kind: KindString, Str: sb.String()}
	case "VLOOKUP":
		if len(args) < 3 || !args[1].isRange {
			return CellValue{Kind: KindError, Str: "#VALUE!"}
		}
		needle := args[0].val
		rng := args[1].rng
		colIdxF, e := toFloat(args[2].val)
		if e != "" || int(colIdxF) < 1 || rng.C1+int(colIdxF)-1 > rng.C2 {
			return CellValue{Kind: KindError, Str: "#REF!"}
		}
		colIdx := int(colIdxF) - 1
		for row := rng.R1; row <= rng.R2; row++ {
			cand := p.dag.wb.GetValue(rng.Sheet, row, rng.C1)
			if compareCellValues(cand, needle) == 0 {
				return p.dag.wb.GetValue(rng.Sheet, row, rng.C1+colIdx)
			}
		}
		return CellValue{Kind: KindError, Str: "#N/A"}
	case "SUMIF":
		if len(args) < 2 || !args[0].isRange {
			return CellValue{Kind: KindError, Str: "#VALUE!"}
		}
		critRange := args[0].rng
		sumRange := critRange
		if len(args) >= 3 && args[2].isRange {
			sumRange = args[2].rng
		}
		crit := args[1].val
		sum := 0.0
		for dr := 0; dr <= critRange.R2-critRange.R1; dr++ {
			for dc := 0; dc <= critRange.C2-critRange.C1; dc++ {
				cv := p.dag.wb.GetValue(critRange.Sheet, critRange.R1+dr, critRange.C1+dc)
				if matchCriteria(cv, crit) {
					sv := p.dag.wb.GetValue(sumRange.Sheet, sumRange.R1+dr, sumRange.C1+dc)
					if sv.Kind == KindNumber {
						sum += sv.Num
					}
				}
			}
		}
		return CellValue{Kind: KindNumber, Num: sum}
	case "COUNTIF":
		if len(args) < 2 || !args[0].isRange {
			return CellValue{Kind: KindError, Str: "#VALUE!"}
		}
		critRange := args[0].rng
		crit := args[1].val
		cnt := 0
		for row := critRange.R1; row <= critRange.R2; row++ {
			for col := critRange.C1; col <= critRange.C2; col++ {
				if matchCriteria(p.dag.wb.GetValue(critRange.Sheet, row, col), crit) {
					cnt++
				}
			}
		}
		return CellValue{Kind: KindNumber, Num: float64(cnt)}
	case "PI":
		return CellValue{Kind: KindNumber, Num: math.Pi}
	case "TODAY":
		return CellValue{Kind: KindString, Str: time.Now().Format("2006-01-02")}
	case "NOW":
		return CellValue{Kind: KindString, Str: time.Now().Format("2006-01-02 15:04")}
	default:
		return CellValue{Kind: KindError, Str: "#NAME?"}
	}
}

func matchCriteria(v, crit CellValue) bool {
	if crit.Kind == KindString {
		cs := strings.TrimSpace(crit.Str)
		for _, op := range []string{">=", "<=", "<>", ">", "<", "="} {
			if strings.HasPrefix(cs, op) {
				rhs := parseLiteral(strings.TrimSpace(cs[len(op):]))
				cmp := compareCellValues(v, rhs)
				switch op {
				case ">=":
					return cmp >= 0
				case "<=":
					return cmp <= 0
				case "<>":
					return cmp != 0
				case ">":
					return cmp > 0
				case "<":
					return cmp < 0
				case "=":
					return cmp == 0
				}
			}
		}
	}
	return compareCellValues(v, crit) == 0
}

func toFloat(v CellValue) (float64, string) {
	switch v.Kind {
	case KindEmpty:
		return 0, ""
	case KindNumber:
		return v.Num, ""
	case KindBool:
		if v.Bool {
			return 1, ""
		}
		return 0, ""
	case KindString:
		f, err := strconv.ParseFloat(strings.TrimSpace(v.Str), 64)
		if err != nil {
			return 0, "#VALUE!"
		}
		return f, ""
	case KindError:
		return 0, v.Str
	default:
		return 0, "#VALUE!"
	}
}

func isTruthy(v CellValue) bool {
	switch v.Kind {
	case KindBool:
		return v.Bool
	case KindNumber:
		return v.Num != 0
	case KindString:
		return strings.EqualFold(strings.TrimSpace(v.Str), "TRUE")
	default:
		return false
	}
}

func compareCellValues(a, b CellValue) int {
	if a.Kind == KindNumber && b.Kind == KindNumber {
		if a.Num < b.Num {
			return -1
		}
		if a.Num > b.Num {
			return 1
		}
		return 0
	}
	return strings.Compare(strings.ToLower(a.Display()), strings.ToLower(b.Display()))
}
