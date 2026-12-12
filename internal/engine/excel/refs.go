package excel

import (
	"strconv"
	"strings"
)

type refPoint struct {
	r, c               int
	fixedRow, fixedCol bool
}

func readPoint(s string) (refPoint, bool) {
	r, c, ok := ParseCellRef(s)
	return refPoint{r, c, strings.Contains(strings.TrimPrefix(s, "$"), "$"), strings.HasPrefix(s, "$")}, ok
}

func (p refPoint) String() string {
	col, row := ColName(p.c), strconv.Itoa(p.r+1)
	if p.fixedCol {
		col = "$" + col
	}
	if p.fixedRow {
		row = "$" + row
	}
	return col + row
}

type formulaRef struct {
	raw, prefix, sheet string
	a, b               refPoint
	span               bool
}

func (ref formulaRef) String() string {
	s := ref.prefix + ref.a.String()
	if ref.span {
		s += ":" + ref.b.String()
	}
	return s
}

func unquoteSheet(s string) string {
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'")
	}
	return s
}

func rewriteRefs(f string, fn func(formulaRef) string) string {
	var out strings.Builder
	last := 0
	for _, t := range tokenizeFormula(f) {
		if t.kind != ftRef {
			continue
		}
		body := t.text
		ref := formulaRef{raw: body}
		if i := strings.LastIndexByte(body, '!'); i >= 0 {
			ref.prefix = body[:i+1]
			ref.sheet = unquoteSheet(body[:i])
			body = body[i+1:]
		}
		a, b, span := strings.Cut(body, ":")
		var ok bool
		ref.a, ok = readPoint(a)
		if !ok {
			continue
		}
		ref.span = span
		if span {
			ref.b, ok = readPoint(b)
			if !ok {
				continue
			}
		}
		replacement := fn(ref)
		if replacement == t.text {
			continue
		}
		out.WriteString(f[last:t.start])
		out.WriteString(replacement)
		last = t.start + len(t.text)
	}
	if last == 0 {
		return f
	}
	out.WriteString(f[last:])
	return out.String()
}

func translateFormula(f string, dr, dc int) string {
	return rewriteRefs(f, func(ref formulaRef) string {
		move := func(p *refPoint) bool {
			if !p.fixedRow {
				p.r += dr
			}
			if !p.fixedCol {
				p.c += dc
			}
			return p.r >= 0 && p.c >= 0 && p.r < MaxRows && p.c < MaxCols
		}
		if !move(&ref.a) || ref.span && !move(&ref.b) {
			return "#REF!"
		}
		return ref.String()
	})
}
