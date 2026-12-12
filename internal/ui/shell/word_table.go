package shell

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui/richtext"

	"github.com/lgqfhwy/my_office/internal/engine/word"
)

func blankRow(kind richtext.TableRow, columns string) richtext.Paragraph {
	return richtext.Paragraph{Style: richtext.ParagraphStyle{Row: kind, Columns: columns}, Runs: []richtext.Run{{Text: strings.Repeat("\t", max(0, len(columns)-1))}}}
}

func insertWordTable(rt *richtext.Document, rows, cols int) {
	rt.Edit(func(e *richtext.Edit) {
		a, z := e.Selection()
		if a > z {
			a, z = z, a
		}
		t := e.Text()
		start, _ := t.ParagraphRange(a)
		var paras []richtext.Paragraph
		if a > start {
			paras = append(paras, richtext.Paragraph{Style: t.ParagraphStyleAt(a)})
		}
		first := a + len(paras)
		columns := strings.Repeat("-", cols)
		for i := range rows {
			kind := richtext.BodyRow
			if i == 0 {
				kind = richtext.HeaderRow
			}
			paras = append(paras, blankRow(kind, columns))
		}
		style := t.ParagraphStyleAt(z)
		if style.Row != richtext.NoRow {
			style = richtext.ParagraphStyle{}
		}
		paras = append(paras, richtext.Paragraph{Style: style})
		e.Replace(a, z, richtext.TextOf(paras...))
		// A replacement at the edge of an existing paragraph can inherit its style.
		at := first
		for i := range rows {
			s := paras[len(paras)-rows-1+i].Style
			e.FormatParagraphs(at, at, func(p *richtext.ParagraphStyle) { *p = s })
			at += cols
		}
		e.Select(first, first)
	})
}

func editWordTable(rt *richtext.Document, action string) {
	rt.Edit(func(e *richtext.Edit) {
		t := e.Text()
		_, caret := e.Selection()
		start, _ := t.ParagraphRange(caret)
		if t.ParagraphStyleAt(caret).Row == richtext.NoRow {
			return
		}
		first := start
		for first > 0 && t.ParagraphStyleAt(first).Row == richtext.BodyRow && t.ParagraphStyleAt(first-1).Row != richtext.NoRow {
			first, _ = t.ParagraphRange(first - 1)
		}
		var rows []richtext.Paragraph
		last, ri := first, 0
		for at := first; ; {
			_, last = t.ParagraphRange(at)
			s := t.ParagraphStyleAt(at)
			p := richtext.Paragraph{Style: s}
			for _, r := range t.Runs(at, last) {
				p.Runs = append(p.Runs, r)
			}
			if at == start {
				ri = len(rows)
			}
			rows = append(rows, p)
			if last >= t.Len() || t.ParagraphStyleAt(last+1).Row != richtext.BodyRow {
				break
			}
			at = last + 1
		}
		ci := strings.Count(t.Slice(start, caret).String(), "\t")
		cols := len(rows[0].Style.Columns)
		for _, r := range rows {
			cols = max(cols, len(word.SplitCells(r.Runs)))
		}
		columns := rows[0].Style.Columns + strings.Repeat("-", cols-len(rows[0].Style.Columns))
		switch action {
		case "+ Row":
			ri++
			rows = slices.Insert(rows, ri, blankRow(richtext.BodyRow, columns))
		case "− Row":
			rows = slices.Delete(rows, ri, ri+1)
			ri = max(0, min(ri, len(rows)-1))
		case "+ Col", "− Col":
			if action == "− Col" && cols == 1 {
				rows = nil
				break
			}
			if action == "+ Col" {
				ci++
				columns = columns[:ci] + "-" + columns[ci:]
			} else {
				columns = columns[:ci] + columns[ci+1:]
			}
			for i := range rows {
				cells := word.SplitCells(rows[i].Runs)
				for len(cells) < cols {
					cells = append(cells, nil)
				}
				if action == "+ Col" {
					cells = slices.Insert(cells, ci, []richtext.Run(nil))
				} else {
					cells = slices.Delete(cells, ci, ci+1)
				}
				rows[i].Runs = nil
				for j, cell := range cells {
					if j > 0 {
						rows[i].Runs = append(rows[i].Runs, richtext.Run{Text: "\t"})
					}
					rows[i].Runs = append(rows[i].Runs, cell...)
				}
				rows[i].Style.Columns = columns
			}
			ci = min(ci, len(columns)-1)
		}
		if len(rows) == 0 {
			if last < t.Len() {
				e.Replace(first, last+1, richtext.Text{})
			} else if first > 0 {
				e.Replace(first-1, last, richtext.Text{})
			} else {
				e.Replace(first, last, richtext.Text{})
				e.FormatParagraphs(0, 0, func(s *richtext.ParagraphStyle) { *s = richtext.ParagraphStyle{} })
			}
			e.Select(min(first, e.Text().Len()), min(first, e.Text().Len()))
			return
		}
		rows[0].Style.Row = richtext.HeaderRow
		e.Replace(first, last, richtext.TextOf(rows...))
		at, pos := first, first
		for i, row := range rows {
			e.FormatParagraphs(at, at, func(s *richtext.ParagraphStyle) { *s = row.Style })
			if i == ri {
				pos = at
				cells := word.SplitCells(row.Runs)
				for _, cell := range cells[:min(ci, len(cells)-1)] {
					pos++
					for _, r := range cell {
						pos += utf8.RuneCountInString(r.Text)
					}
				}
			}
			_, end := e.Text().ParagraphRange(at)
			at = end + 1
		}
		e.Select(pos, pos)
	})
}
