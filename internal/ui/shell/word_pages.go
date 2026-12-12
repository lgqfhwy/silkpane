package shell

import (
	"fmt"
	"strings"
	"unicode/utf16"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"

	"github.com/lgqfhwy/my_office/internal/engine/word"
	"github.com/lgqfhwy/my_office/internal/theme"
)

// All measures are DIPs. The preview scales an A4 sheet to a 680-DIP width.
const (
	sheetWidth  = float32(680)
	sheetHeight = sheetWidth * 297 / 210
	marginX     = float32(58)
	marginY     = float32(54)
	bodyWidth   = sheetWidth - 2*marginX
	bodyHeight  = sheetHeight - 2*marginY - 22
)

type pageLink struct {
	bounds ui.TextInputRange
	url    string
}
type printCell struct {
	links  []pageLink
	layout *ui.TextLayout
	images []ui.ImageSource
	label  string
}
type printRow struct {
	cells                []printCell
	indent, height       float32
	table, header, quote bool
}
type pagePiece struct {
	row            *printRow
	offset, height float32
}

func layoutCell(runs []richtext.Run, s richtext.ParagraphStyle, width float32, pal theme.Palette) printCell {
	cell := printCell{}
	var spans []ui.Span
	var label strings.Builder
	units := 0
	for _, r := range runs {
		a := r.Attributes
		sp := ui.Span{Text: strings.ReplaceAll(r.Text, string(richtext.CellLineBreak), "\n"), Size: 14.5, Font: a.Font, Weight: a.Weight, Italic: a.Italic || s.Quote, Underline: a.Underline, Strikethrough: a.Strikethrough, Color: pal.Text, Background: a.Background}
		if s.Quote {
			sp.Color = pal.TextMuted
		}
		if s.Heading > 0 {
			sp.Size = []float32{0, 26, 21, 18, 16, 15, 14}[s.Heading]
			sp.Weight = 700
		}
		if s.Row == richtext.HeaderRow {
			sp.Weight = 700
		}
		if s.CodeBlock || a.Code {
			sp.Font = "monospace"
			sp.Size = 13
		}
		if a.Size > 0 {
			sp.Size = a.Size
		}
		if a.Link != "" {
			sp.Color = pal.Accent
			sp.Underline = true
		}
		if a.Color.A > 0 {
			sp.Color = a.Color
		}
		if att := a.Attachment; att != nil && att.Image != nil {
			scale := min(float32(1), width/max(1, att.Width), (bodyHeight-20)/max(1, att.Height))
			sp.ObjectWidth = max(1, att.Width*scale)
			sp.ObjectHeight = max(1, att.Height*scale)
			for range sp.Text {
				cell.images = append(cell.images, att.Image)
			}
			label.WriteString(att.Name)
		} else {
			label.WriteString(r.Text)
		}
		start := units
		for _, ch := range sp.Text {
			units += utf16.RuneLen(ch)
		}
		if a.Link != "" && ui.SafeToOpen(a.Link) {
			cell.links = append(cell.links, pageLink{ui.TextInputRange{Start: start, End: units}, a.Link})
		}
		spans = append(spans, sp)
	}
	if len(spans) == 0 {
		spans = []ui.Span{{Text: " "}}
	}
	align := s.Align
	if align == ui.Stretch {
		align = ui.Start
	}
	cell.layout = ui.ShapeRichTextWith(spans, ui.Font{Size: 14.5}, ui.TextShape{Width: width, Align: align, Justify: s.Align == ui.Stretch})
	cell.label = label.String()
	return cell
}

func printPages(text richtext.Text, pal theme.Palette) [][]pagePiece {
	pages := [][]pagePiece{nil}
	used := float32(0)
	var counts [9]int
	for _, p := range text.Paragraphs() {
		s := p.Style
		row := &printRow{indent: float32(s.Indent) * 20, table: s.Row != richtext.NoRow, header: s.Row == richtext.HeaderRow, quote: s.Quote}
		if s.Quote {
			row.indent += 12
		}
		cells := [][]richtext.Run{p.Runs}
		for i := s.Indent + 1; i < len(counts); i++ {
			counts[i] = 0
		}
		prefix := ""
		if s.List != richtext.Numbers {
			counts[s.Indent] = 0
		}
		switch s.List {
		case richtext.Numbers:
			counts[s.Indent]++
			prefix = fmt.Sprintf("%d.  ", counts[s.Indent])
		case richtext.Bullets:
			prefix = "•  "
		case richtext.Tasks:
			prefix = "☐  "
			if s.Checked {
				prefix = "☑  "
			}
		}
		if prefix != "" {
			cells[0] = append([]richtext.Run{{Text: prefix}}, p.Runs...)
		}
		if row.table {
			cells = word.SplitCells(p.Runs)
			for len(cells) < len(s.Columns) {
				cells = append(cells, nil)
			}
		}
		width := (bodyWidth - row.indent) / float32(len(cells))
		for i, cs := range cells {
			style := s
			inner := width
			if row.table {
				inner -= 14
				if i < len(s.Columns) {
					switch s.Columns[i] {
					case 'c':
						style.Align = ui.Center
					case 'r':
						style.Align = ui.End
					}
				}
			}
			cell := layoutCell(cs, style, max(1, inner), pal)
			row.cells = append(row.cells, cell)
			_, h := cell.layout.Size()
			row.height = max(row.height, h)
		}
		pad := float32(8)
		if row.table {
			pad = 10
		}
		row.height = max(18, row.height) + pad
		if used > 0 && used+row.height > bodyHeight {
			pages = append(pages, nil)
			used = 0
		}
		for off := float32(0); off < row.height; {
			h := min(row.height-off, bodyHeight)
			if off+h < row.height && len(row.cells) == 1 {
				// Break between shaped lines, including those containing inline images.
				for _, line := range row.cells[0].layout.Lines() {
					if line.Rect.Y > off && line.Rect.Y+line.Rect.H > off+h {
						h = line.Rect.Y - off
						break
					}
				}
			}
			k := len(pages) - 1
			pages[k] = append(pages[k], pagePiece{row, off, h})
			used += h
			off += h
			if off < row.height {
				pages = append(pages, nil)
				used = 0
			}
		}
	}
	return pages
}

func renderWordPaginatedView(c *ui.Context, doc *TabDoc, rt *richtext.Document, pal theme.Palette) {
	text := rt.Text()
	if doc.printPages == nil || !doc.printText.Same(text) || doc.printPalette != pal {
		doc.printPages = printPages(text, pal)
		doc.printText = text
		doc.printPalette = pal
	}
	pages := doc.printPages
	ui.Scroll(c.Key("word-pages")).TrackScroll(&doc.WordScroll).Grow(1).FillWidth().Background(pal.DeskBg).Children(func() {
		ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(24, 12).Gap(22).Children(func() {
			for i, pg := range pages {
				ui.Column(c.Key(i)).Width(sheetWidth).Height(sheetHeight).Padding(marginY, marginX).Shrink(0).Background(pal.PaperBg).Border(1, pal.Border).Children(func() {
					for j, piece := range pg {
						row := piece.row
						ui.Row(c.Key(j)).Width(bodyWidth - row.indent).MarginLeft(row.indent).Height(piece.height).Shrink(0).Clip().Children(func() {
							width := (bodyWidth - row.indent) / float32(len(row.cells))
							for k, cell := range row.cells {
								x, y := float32(0), -piece.offset
								box := ui.Box(c.Key(k)).Width(width).Height(piece.height).Shrink(0).Clip().Label(cell.label)
								if row.table {
									box.Border(0.5, pal.Border)
									x, y = 7, y+5
									if row.header {
										box.Background(pal.Surface)
									}
								}
								if row.quote {
									box.BorderWidth(0, 0, 0, 2).BorderColor(pal.Border)
									x += 4
								}
								box.Draw(func(p *ui.Painter, r ui.Rect) { p.TextLayout(cell.layout, r.X+x, r.Y+y, pal.Text) }).Children(func() {
									for _, link := range cell.links {
										for _, r := range cell.layout.SelectionRects(link.bounds) {
											target := ui.Box(c).Absolute().Left(x + r.X).Top(y + r.Y).Width(r.W).Height(r.H).Tooltip(link.url).Label(link.url).Role(ui.RoleLink).Cursor(ui.CursorPointer)
											if target.Clicked() {
												c.OpenURL(link.url)
											}
										}
									}
									if len(cell.images) > 0 {
										for n, obj := range cell.layout.Objects() {
											if n < len(cell.images) {
												r := obj.Rect
												ui.Image(c.Key(n), cell.images[n]).Absolute().Left(x + r.X).Top(y + r.Y).Width(r.W).Height(r.H)
											}
										}
									}
								})
							}
						})
					}
					ui.Box(c).Grow(1)
					ui.Textf(c, "%d / %d", i+1, len(pages)).FillWidth().TextAlign(ui.Center).FontSize(11).TextColor(pal.TextMuted)
				})
			}
		})
	})
}
