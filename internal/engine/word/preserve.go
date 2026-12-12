package word

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
)

// Patch only properties whose editor values changed. Word often stores the
// same value in a style, or adds attributes (theme colors, languages, etc).
func patchProps(src *element, before, after string, order string) string {
	if before == after {
		return src.xml()
	}
	if src == nil {
		return after
	}
	old, _ := readXML(before)
	next, _ := readXML(after)
	edits := map[*element]string{}
	pending := ""
	for _, key := range strings.Fields(order) {
		a, b, c := old.child(key), next.child(key), src.child(key)
		if c != nil {
			v := c.xml()
			if key == "highlight" && old.child("shd").xml() != next.child("shd").xml() || key == "dstrike" && old.child("strike").xml() != next.child("strike").xml() {
				v = ""
			}
			if a.xml() != b.xml() {
				v = b.xml()
			}
			edits[c] = pending + v
			pending = ""
		} else if a.xml() != b.xml() {
			pending += b.xml()
		}
	}
	return src.rewrite(edits, pending)
}

const paragraphOrder = "pStyle keepNext keepLines pageBreakBefore framePr widowControl numPr suppressLineNumbers pBdr shd tabs suppressAutoHyphens kinsoku wordWrap overflowPunct topLinePunct autoSpaceDE autoSpaceDN bidi adjustRightInd snapToGrid spacing ind contextualSpacing mirrorIndents suppressOverlap jc textDirection textAlignment textboxTightWrap outlineLvl divId cnfStyle rPr sectPr pPrChange"
const runOrder = "rStyle rFonts b bCs i iCs caps smallCaps strike dstrike outline shadow emboss imprint noProof snapToGrid vanish webHidden color spacing w kern position sz szCs highlight u effect bdr shd fitText vertAlign rtl cs em lang eastAsianLayout specVanish oMath rPrChange"

func runString(runs []richtext.Run) string {
	var b strings.Builder
	for _, r := range runs {
		b.WriteString(r.Text)
	}
	return b.String()
}

func canonical(runs []richtext.Run) []richtext.Run {
	var out []richtext.Run
	for i := 0; i < len(runs); {
		j := i + 1
		for j < len(runs) && runs[j].Attributes == runs[i].Attributes {
			j++
		}
		run := runs[i]
		if j > i+1 {
			run.Text = runString(runs[i:j])
		}
		if run.Text != "" {
			out = append(out, run)
		}
		i = j
	}
	return out
}

func runeSlice(runs []richtext.Run, start, end int) []richtext.Run {
	var out []richtext.Run
	for _, r := range runs {
		n := utf8.RuneCountInString(r.Text)
		if start < n && end > 0 {
			if start > 0 || end < n {
				r.Text = string([]rune(r.Text)[max(0, start):min(end, n)])
			}
			out = append(out, r)
		}
		start -= n
		end -= n
		if end <= 0 {
			break
		}
	}
	return out
}

func (w *writer) editParagraph(n *element, old, p richtext.Paragraph) string {
	before, after := old.Style, p.Style
	edits := map[*element]string{}
	if control := checkboxControl(n); control != nil {
		// Keep an imported checkbox as an interactive Word content control.
		before.List = richtext.NoList
		if after.List == richtext.Tasks {
			after.List = richtext.NoList
			if old.Style.Checked != p.Style.Checked {
				edits[control] = setCheckbox(control, p.Style.Checked)
			}
		} else {
			edits[control] = ""
		}
	}
	pp := n.child("pPr")
	props := pp.xml()
	if before != after {
		oldID := pp.child("numPr").child("numId").attr("val")
		if oldID == "" {
			oldID = "0"
		}
		newID := ""
		if before.List == after.List && before.Checked == after.Checked {
			newID = oldID
		}
		props = patchProps(pp, w.paragraphProps(before, oldID), w.paragraphProps(after, newID), paragraphOrder)
	}
	if pp != nil {
		edits[pp] = props
		props = ""
	}
	return w.editContents(n, old.Runs, p.Runs, edits, props, "")
}

func checkboxControl(p *element) *element {
	for _, c := range p.kids {
		if c.Name.Local == "sdt" && c.child("sdtPr").find(checkboxNS, "checkbox") != nil {
			return c
		}
	}
	return nil
}

func setCheckbox(control *element, on bool) string {
	pr := control.child("sdtPr")
	cb := pr.find(checkboxNS, "checkbox")
	val, symbol, style := "0", "☐", "uncheckedState"
	if on {
		val, symbol, style = "1", "☑", "checkedState"
	}
	if code, err := strconv.ParseUint(cb.child(style).attr("val"), 16, 32); err == nil {
		symbol = string(rune(code))
	}
	flag := `<w14:checked xmlns:w14="` + checkboxNS + `" w14:val="` + val + `"/>`
	ce := map[*element]string{}
	if old := cb.child("checked"); old != nil {
		ce[old] = flag
		flag = ""
	} else if len(cb.kids) > 0 {
		first := cb.kids[0]
		ce[first] = flag + first.xml()
		flag = ""
	}
	edits := map[*element]string{pr: pr.rewrite(map[*element]string{cb: cb.rewrite(ce, flag)}, "")}
	content := control.child("sdtContent")
	if content != nil {
		if r := content.child("r"); r != nil {
			if t := r.child("t"); t != nil {
				edits[content] = content.rewrite(map[*element]string{r: r.rewrite(map[*element]string{t: "<w:t>" + escape(symbol) + "</w:t>"}, "")}, "")
			}
		}
	}
	return control.rewrite(edits, "")
}

// Map original run boundaries through a text replacement. Bookmarks, fields,
// content controls and tracked-change wrappers stay next to their source text.
func (w *writer) editContents(n *element, was, next []richtext.Run, edits map[*element]string, head, inheritedLink string) string {
	before, after := []rune(runString(was)), []rune(runString(next))
	prefix := 0
	for prefix < min(len(before), len(after)) && before[prefix] == after[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < min(len(before), len(after))-prefix && before[len(before)-1-suffix] == after[len(after)-1-suffix] {
		suffix++
	}
	oldAt, newAt := 0, 0
	for _, c := range n.kids {
		if _, handled := edits[c]; handled {
			continue
		}

		runs := w.source.inlines[c]
		if len(runs) == 0 {

			continue
		}
		oldAt += utf8.RuneCountInString(runString(runs))
		end := oldAt
		if oldAt >= len(before)-suffix {
			end = len(after) - (len(before) - oldAt)
		} else if oldAt > prefix {
			end = min(oldAt, len(after)-suffix)
		}
		edits[c] = w.editInline(c, runs, runeSlice(next, newAt, end), inheritedLink)
		newAt = end
	}
	tail := runeSlice(next, newAt, len(after))
	for i := range tail {
		if tail[i].Attributes.Link == inheritedLink {
			tail[i].Attributes.Link = ""
		}
	}
	if head != "" && len(n.kids) > 0 {
		first := n.kids[0]
		v, ok := edits[first]
		if !ok {
			v = first.xml()
		}
		edits[first] = head + v
		head = ""
	}
	return n.rewrite(edits, head+w.runs(tail, false))
}

func (w *writer) editInline(c *element, was, next []richtext.Run, inheritedLink string) string {
	if slices.Equal(canonical(was), canonical(next)) && (c.Name.Local != "r" || was[0].Attributes.Link == inheritedLink) {
		return c.xml()
	}
	if c.Name.Local != "r" {
		unwrap := false
		if c.Name.Local == "hyperlink" {
			inheritedLink = was[0].Attributes.Link
			for _, run := range next {
				if run.Attributes.Link != inheritedLink {
					unwrap = true
					inheritedLink = ""
					break
				}
			}
		}
		raw := w.editContents(c, was, next, map[*element]string{}, "", inheritedLink)
		if unwrap {
			raw = raw[c.open-c.start : len(raw)-(c.end-c.close)]
		}
		return raw
	}
	// Retain non-text run contents and attributes when editing normal text.
	original := was[0].Attributes
	rp := c.child("rPr")
	var b strings.Builder
	for i, run := range next {
		link := run.Attributes.Link
		if link == inheritedLink {
			link = ""
		}
		run.Attributes.Link = ""
		props := patchProps(rp, runProps(original, false), runProps(run.Attributes, false), runOrder)
		edits := map[*element]string{}
		if rp != nil {
			edits[rp] = props
			props = ""
		}
		var content string
		if att := run.Attributes.Attachment; att != nil && run.Text == string(richtext.ObjectReplacement) {
			for _, item := range c.kids {
				if rr := w.source.inlines[item]; len(rr) == 1 && rr[0].Attributes.Attachment == att {
					content = item.xml()
					break
				}
			}
		}
		if content == "" {
			content = w.runContent(run)
		}
		for _, item := range c.kids {
			if item == rp {
				continue
			}
			if len(w.source.inlines[item]) > 0 {
				edits[item] = props + content
				props, content = "", ""
			} else if i > 0 {
				edits[item] = ""
			} else if props != "" {
				edits[item] = props + item.xml()
				props = ""
			}
		}
		raw := w.link(link, c.rewrite(edits, props+content))
		b.WriteString(raw)
	}
	return b.String()
}

func (n *element) children(key string) []*element {
	var out []*element
	for _, c := range n.kids {
		if c.Name.Space == n.Name.Space && c.Name.Local == key {
			out = append(out, c)
		}
	}
	return out
}

// Retain table/row/cell properties, including merged cells, when editing
// imported text. Native row IDs follow the editor's row insertions/deletions.
func (w *writer) editTable(block *sourceBlock, rows []richtext.Paragraph, width int) string {
	src := block.node
	trs := src.children("tr")
	byID := map[string]int{}
	edits := map[*element]string{}
	for i, p := range block.rows {
		byID[p.Style.ID] = i
		edits[trs[i]] = ""
	}
	if grid := src.child("tblGrid"); grid != nil && width != len(block.rows[0].Style.Columns) {
		var b strings.Builder
		cols := grid.children("gridCol")
		removed := map[*element]string{}
		for i := width; i < len(cols); i++ {
			removed[cols[i]] = ""
		}
		for i := len(cols); i < width; i++ {
			fmt.Fprintf(&b, `<w:gridCol w:w="%d"/>`, 9000/width)
		}
		edits[grid] = grid.rewrite(removed, b.String())
	}
	var pending strings.Builder
	for _, p := range rows {
		i, found := byID[p.Style.ID]
		if !found {
			pending.WriteString(w.tableRow(p, width))
			continue
		}
		tr, old := trs[i], block.rows[i]
		if old.Style == p.Style && slices.Equal(old.Runs, p.Runs) {
			pending.WriteString(tr.xml())
		} else {
			pending.WriteString(w.editRow(tr, old, p, width))
		}
		edits[tr] = pending.String()
		pending.Reset()
	}
	return src.rewrite(edits, pending.String())
}

func (w *writer) editRow(tr *element, old, p richtext.Paragraph, width int) string {
	tcs := tr.children("tc")
	before, after := SplitCells(old.Runs), SplitCells(p.Runs)
	edits := map[*element]string{}
	for _, tc := range tcs {
		edits[tc] = ""
	}
	suffix := 0
	for suffix < min(len(before), len(after)) && slices.Equal(before[len(before)-1-suffix], after[len(after)-1-suffix]) {
		suffix++
	}
	var pending strings.Builder
	for j, cell := range after {
		i := j
		if j >= len(after)-suffix {
			i = len(before) - (len(after) - j)
		} else if i >= len(before)-suffix {
			i = -1
		}
		header := p.Style.Row == richtext.HeaderRow
		if i < 0 || i >= len(tcs) {
			pending.WriteString(w.tableCell(cell, header, p.Style.Columns, j, 9000/width))
			continue
		}
		tc := tcs[i]
		align := func(cols string, i int) byte {
			if i < len(cols) {
				return cols[i]
			}
			return '-'
		}
		oldAlign, nextAlign := align(old.Style.Columns, i), align(p.Style.Columns, j)
		if slices.Equal(before[i], cell) && oldAlign == nextAlign {
			pending.WriteString(tc.xml())
		} else {
			paras := tc.children("p")
			// Keep original paragraph boundaries inside a cell with multiple lines.
			lines := [][]richtext.Run{cell}
			if len(paras) > 1 {
				lines = splitRuns(cell, string(richtext.CellLineBreak))
			}
			changes := map[*element]string{}
			for _, n := range paras {
				changes[n] = ""
			}
			tail := ""
			for k, runs := range lines {
				var original richtext.Paragraph
				if k < len(paras) {
					original = w.source.paragraphs[paras[k]]
				}
				next := original
				next.Runs = runs
				if oldAlign != nextAlign {
					next.Style.Align = ui.Start
					if nextAlign == 'c' {
						next.Style.Align = ui.Center
					} else if nextAlign == 'r' {
						next.Style.Align = ui.End
					}
				}
				if k < len(paras) {
					changes[paras[k]] = w.editParagraph(paras[k], original, next)
				} else {
					tail += w.paragraph(next)
				}
			}
			pending.WriteString(tc.rewrite(changes, tail))
		}
		edits[tc] = pending.String()
		pending.Reset()
	}
	return tr.rewrite(edits, pending.String())
}
