package shell

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/lgqfhwy/silkpane/internal/theme"
)

func findCard(bar ui.Element, p theme.Palette) ui.Element {
	return bar.Width(328).MaxWidthPercent(95).Padding(5).Gap(3).Radius(8).
		Background(p.PaperBg).Border(1, p.Border).Shadow(0, 3, 14, 0, ui.RGBA(0, 0, 0, .12))
}

func floatingFind(c *ui.Context, p theme.Palette) ui.Element {
	return findCard(ui.Row(c.Key("floating-find")).Absolute().Top(10).Right(12), p).AlignItems(ui.Center)
}

func renderEditorFind(c *ui.Context, bar ui.Element, f *editor.FindBar) {
	p := theme.Default()
	findCard(bar, p).Column().Children(func() {
		ui.Row(c).FillWidth().Gap(2).AlignItems(ui.Center).Children(func() {
			chevron := "›"
			if f.Replacing() {
				chevron = "⌄"
			}
			if f.CanReplace() && quiet(c, p, "Show replace", chevron, f.Replacing()).Clicked() {
				f.SetReplacing(!f.Replacing())
			}
			f.QueryInput(ui.TextInput(c.Key("query"), f.Query()).Placeholder("Find").Label("Find").Grow(1).Width(0).Height(26))
			if *f.Query() != "" {
				n, i := f.Matches()
				status := fmt.Sprintf("%d/%d", i+1, n)
				if f.Err() != nil {
					status = "!"
				}
				ui.Text(c, status).FontSize(11).TextColor(p.TextMuted).SingleLine()
			}
			if quiet(c, p, "Previous match", "↑", false).Clicked() {
				f.Previous()
			}
			if quiet(c, p, "Next match", "↓", false).Clicked() {
				f.Next()
			}
			if quiet(c, p, "Close find", "×", false).Clicked() {
				f.Close()
			}
		})
		if f.Replacing() {
			ui.Row(c).FillWidth().Gap(2).AlignItems(ui.Center).Children(func() {
				f.ReplacementInput(ui.TextInput(c.Key("replace"), f.Replacement()).Placeholder("Replace").Label("Replace text").Grow(1).Width(0).Height(26))
				if quiet(c, p, "Replace", "Replace", false).Clicked() {
					f.Replace()
				}
				if quiet(c, p, "Replace all", "All", false).Clicked() {
					f.ReplaceAll()
				}
			})
			ui.Row(c).FillWidth().Gap(2).AlignItems(ui.Center).Children(func() {
				option := func(label, caption string, value *bool) {
					if quiet(c, p, label, caption, *value).Role(ui.RoleToggleButton).Checked(*value).Clicked() {
						*value = !*value
					}
				}
				option("Match case", "Aa", f.CaseSensitive())
				option("Whole word", "Word", f.WholeWord())
				option("Regular expression", ".*", f.Regexp())
				option("In selection", "Selection", f.InSelection())
			})
		}
	})
}

// Word uses rune offsets (including embedded objects). Slides select the
// matching shape or cell, once per object even if it repeats the query.
type officeMatch struct {
	start, end             int
	slide, shape, row, col int
}

func (d *TabDoc) officeMatches() []officeMatch {
	q := strings.ToLower(d.FindQuery)
	if q == "" {
		return nil
	}
	var matches []officeMatch
	if d.Kind == KindMarkdown && d.mdImages != nil {
		// Keep byte offsets in the original source even when case folding changes length.
		re, err := regexp.Compile("(?i)" + regexp.QuoteMeta(d.FindQuery))
		if err != nil {
			return nil
		}
		for _, hit := range re.FindAllStringIndex(d.mdImages.source, -1) {
			matches = append(matches, officeMatch{start: hit[0], end: hit[1]})
		}
	} else if d.WordRT != nil {
		text := strings.ToLower(d.WordRT.Text().String())
		size := utf8.RuneCountInString(q)
		offset := 0
		for {
			i := strings.Index(text, q)
			if i < 0 {
				break
			}
			offset += utf8.RuneCountInString(text[:i])
			matches = append(matches, officeMatch{start: offset, end: offset + size})
			offset += size
			text = text[i+len(q):]
		}
	} else if d.Deck != nil {
		for i, sl := range d.Deck.Slides {
			for _, sh := range sl.Shapes {
				if sh.Table == nil {
					if strings.Contains(strings.ToLower(sh.EditableText()), q) {
						matches = append(matches, officeMatch{slide: i, shape: sh.ID})
					}
					continue
				}
				for r, row := range sh.Table.Rows {
					for col, cell := range row.Cells {
						if strings.Contains(strings.ToLower(cell.Text()), q) {
							matches = append(matches, officeMatch{slide: i, shape: sh.ID, row: r, col: col})
						}
					}
				}
			}
		}
	}
	return matches
}

func (a *App) officeFind(c *ui.Context, d *TabDoc, p theme.Palette) {
	if d.Presenting {
		return
	}
	if !a.palette.Open && !a.filterFocused && c.Shortcut(ui.Cmd, ui.KeyF) {
		d.finishInline(true)
		d.findOpen, d.findFocus = true, true
		d.inspector = false
	}
	if !d.findOpen {
		return
	}
	floatingFind(c, p).Children(func() {
		field := ui.TextInput(c.Key("office-query"), &d.FindQuery).Label("Find text").Placeholder("Find").Grow(1).Width(0).Height(26)
		opened := d.findFocus
		if opened {
			field.Focus().SetTextSelection(0, utf8.RuneCountInString(d.FindQuery))
			d.findFocus = false
		}
		direction := 0
		if field.Submitted() {
			direction = 1
			if c.Modifiers()&ui.Shift != 0 {
				direction = -1
			}
		}
		if quiet(c, p, "Previous match", "↑", false).Clicked() {
			direction = -1
		}
		if quiet(c, p, "Next match", "↓", false).Clicked() {
			direction = 1
		}
		if opened || field.Changed() || direction != 0 {
			matches := d.officeMatches()
			d.matchCount = len(matches)
			if n := len(matches); n > 0 {
				if direction == 0 {
					d.hit = 0
				} else {
					d.hit = (d.hit + n + direction) % n
				}
				m := matches[d.hit]
				if d.Kind == KindMarkdown {
					d.revealMarkdownOffset(m.start)
				} else if d.WordRT != nil {
					d.WordRT.SetSelection(m.start, m.end)
					text := d.WordRT.Text()
					base, _ := text.ParagraphRange(m.start)
					mark := &d.wordPages.mark
					mark.paragraph = text.Slice(0, m.start).ParagraphCount() - 1
					mark.start, mark.end = m.start-base, m.end-base
					mark.version = d.WordRT.Version()
					mark.revision++
				} else {
					d.selectSlide(m.slide)
					d.SelShapeID, d.SelTableRow, d.SelTableCol = m.shape, m.row, m.col
				}
				c.Invalidate()
			}
		}
		if d.FindQuery != "" {
			ui.Textf(c, "%d/%d", min(d.hit+1, d.matchCount), d.matchCount).FontSize(11).TextColor(p.TextMuted).SingleLine()
		}
		if quiet(c, p, "Close find", "×", false).Clicked() || c.Shortcut(0, ui.KeyEscape) {
			d.findOpen = false
			d.focusEditor = d.WordRT != nil
		}
	})
}

// Highlight the active match while the query has keyboard focus.
// Never write a search color into the rich text or the DOCX.
type wordMatch struct {
	paragraph, start, end, revision int
	version                         uint64
}

func (m wordMatch) highlight(p int, _ richtext.ParagraphStyle, spans []ui.Span) []ui.Span {
	if p != m.paragraph {
		return spans
	}
	out := make([]ui.Span, 0, len(spans)+2)
	pos := 0
	for _, s := range spans {
		next := pos + utf8.RuneCountInString(s.Text)
		if next <= m.start || pos >= m.end {
			out = append(out, s)
		} else {
			text := []rune(s.Text)
			first, last := max(m.start-pos, 0), min(m.end-pos, len(text))
			if first > 0 {
				before := s
				before.Text = string(text[:first])
				out = append(out, before)
			}
			hit := s
			hit.Text = string(text[first:last])
			hit.Background = ui.RGB(255, 226, 139)
			out = append(out, hit)
			if last < len(text) {
				s.Text = string(text[last:])
				out = append(out, s)
			}
		}
		pos = next
	}
	return out
}
