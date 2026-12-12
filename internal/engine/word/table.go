package word

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui/richtext"
)

// SplitCells preserves the attributes of runs crossing a native table separator.
func SplitCells(runs []richtext.Run) [][]richtext.Run {
	return splitRuns(runs, string(richtext.CellSeparator))
}

func splitRuns(runs []richtext.Run, separator string) [][]richtext.Run {
	cells := [][]richtext.Run{nil}
	for _, r := range runs {
		parts := strings.Split(r.Text, separator)
		for i, s := range parts {
			if i > 0 {
				cells = append(cells, nil)
			}
			if s != "" {
				r.Text = s
				k := len(cells) - 1
				cells[k] = append(cells[k], r)
			}
		}
	}
	return cells
}

func (w *writer) table(rows []richtext.Paragraph, original *sourceBlock) string {
	width := 1
	for _, p := range rows {
		width = max(width, len(p.Style.Columns), len(SplitCells(p.Runs)))
	}
	if original != nil && original.node.Name.Local == "tbl" {
		return w.editTable(original, rows, width)
	}
	colW := 9000 / width
	var b strings.Builder
	b.WriteString(`<w:tbl><w:tblPr><w:tblW w:w="5000" w:type="pct"/><w:tblBorders>`)
	for _, edge := range []string{"top", "left", "bottom", "right", "insideH", "insideV"} {
		fmt.Fprintf(&b, `<w:%s w:val="single" w:sz="4" w:color="CBD5E1"/>`, edge)
	}
	b.WriteString("</w:tblBorders><w:tblCellMar>")
	for _, edge := range []string{"top", "left", "bottom", "right"} {
		fmt.Fprintf(&b, `<w:%s w:w="80" w:type="dxa"/>`, edge)
	}
	b.WriteString("</w:tblCellMar></w:tblPr><w:tblGrid>")
	for range width {
		fmt.Fprintf(&b, `<w:gridCol w:w="%d"/>`, colW)
	}
	b.WriteString("</w:tblGrid>")
	for _, p := range rows {
		b.WriteString(w.tableRow(p, width))
	}
	b.WriteString("</w:tbl>")
	return b.String()
}

func (w *writer) tableRow(p richtext.Paragraph, width int) string {
	var b strings.Builder
	header := p.Style.Row == richtext.HeaderRow
	b.WriteString("<w:tr>")
	if header {
		b.WriteString("<w:trPr><w:tblHeader/></w:trPr>")
	}
	cells := SplitCells(p.Runs)
	for j := range width {
		var runs []richtext.Run
		if j < len(cells) {
			runs = cells[j]
		}
		b.WriteString(w.tableCell(runs, header, p.Style.Columns, j, 9000/width))
	}
	b.WriteString("</w:tr>")
	return b.String()
}

func (w *writer) tableCell(runs []richtext.Run, header bool, columns string, j, colW int) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<w:tc><w:tcPr><w:tcW w:w="%d" w:type="dxa"/>`, colW)
	if header {
		b.WriteString(`<w:shd w:val="clear" w:fill="F1F5F9"/>`)
	}
	b.WriteString("</w:tcPr><w:p>")
	if j < len(columns) {
		switch columns[j] {
		case 'l':
			b.WriteString("<w:pPr>" + prop("jc", "left") + "</w:pPr>")
		case 'c':
			b.WriteString("<w:pPr>" + prop("jc", "center") + "</w:pPr>")
		case 'r':
			b.WriteString("<w:pPr>" + prop("jc", "right") + "</w:pPr>")
		}
	}
	b.WriteString(w.runs(runs, header))
	b.WriteString("</w:p></w:tc>")
	return b.String()
}
