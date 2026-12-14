package shell

import (
	"regexp"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/lgqfhwy/silkpane/internal/theme"
)

const (
	mdLive = iota
	mdSource
	mdSplit
	mdReading
)

func (d *TabDoc) editingMarkdown() bool {
	return d != nil && d.Kind == KindMarkdown && d.MDMode != mdReading
}

var (
	reMDEmphasis = regexp.MustCompile("(\\*\\*|\\*|`)([^*`]+)(\\*\\*|\\*|`)")
	reMDLink     = regexp.MustCompile(`(\[)[^\]]+(\]\([^)]*\))`)
	reMDHeading  = regexp.MustCompile(`^#{1,6} `)
	reMDBullet   = regexp.MustCompile(`^\s*(-) `)
	reMDTask     = regexp.MustCompile(`^\s*(- \[[ xX]\])`)
	reMDQuote    = regexp.MustCompile(`^>\s?`)
)

func (a *App) renderMarkdownView(c *ui.Context, doc *TabDoc, pal theme.Palette) {
	st := doc.Editor
	if st == nil {
		return
	}
	// Audible players keep playing while hidden unless explicitly stopped.
	if m := doc.mdImages; m != nil && m.preview != nil {
		m.preview.visible = false
		defer func() {
			if m.preview != nil && !m.preview.visible {
				m.stopVideo()
			}
		}()
	}

	if doc.MDMode == mdReading {
		a.renderMarkdownReader(c, doc, pal)
		return
	}
	if doc.MDMode == mdLive {
		st.LineNumbers = editor.LineNumbersOff
		st.NoActiveLine = true
		st.NoIndentGuides = true
		st.NoFolding = true
		st.Font = ui.Font{Family: "sans-serif", Size: bodySize}
		st.LineHeight = leading
		st.Theme = typoraEditorTheme(c.Theme(), pal)

		rs, blocks := buildTyporaLivePreview(st, pal, a.markdownImages(doc), a.OpenPath)
		st.SetReplacements(rs)
		st.SetBlocks(blocks)
		st.SetLineStyles(buildMarkdownLineStyles(st))
		st.LineBackgrounds = nil
		if doc.FocusMode {
			start, end := st.CursorPos().Line, st.CursorPos().Line
			for start > 0 && strings.TrimSpace(st.Buffer.Line(start-1)) != "" {
				start--
			}
			for end+1 < st.Buffer.LineCount() && strings.TrimSpace(st.Buffer.Line(end+1)) != "" {
				end++
			}
			st.LineBackgrounds = []editor.LineBackground{{First: start, Last: end, Color: pal.Accent.Alpha(.055)}}
		}
	} else {
		st.LineNumbers = editor.LineNumbersOn
		st.NoActiveLine = false
		st.NoIndentGuides = false
		st.NoFolding = false
		st.Font = ui.Font{Size: 13.5}
		st.LineHeight = 1.6
		st.Theme = syntaxTheme(c, pal)
		st.LineBackgrounds = nil

		st.SetReplacements(nil)
		st.SetBlocks(nil)
		st.SetLineStyles(nil)
	}

	switch doc.MDMode {
	case mdLive, mdSource:
		st.FitContent = true
		centeredMarkdown(c.Key(pageScrollKey{"md-scroll", doc.ID}), doc, pal, func(c *ui.Context, height float32) {
			// Keep the space below short documents clickable in the editor.
			editor.View(c, st).FillWidth().MinHeight(height).AutoFocus(ui.FocusOptions{PreventScroll: true})
		})
	case mdSplit: // Source on left, native GPU Markdown reader on right
		st.FitContent = false
		ui.Row(c).Grow(1).FillWidth().Background(pal.PaperBg).Children(func() {
			ui.Column(c).Grow(1).Width(0).FillHeight().Padding(18, 24).BorderWidth(0, 1, 0, 0).BorderColor(pal.Border).Children(func() {
				editor.View(c.Key(doc.ID), st).Grow(1).FillWidth()
			})
			ui.Scroll(c.Key("md-preview")).Grow(1).Width(0).FillHeight().Padding(24, 36).Children(func() {
				a.renderedMarkdown(c.Key(doc.ID), doc)
			})
		})
	}
}

func buildTyporaLivePreview(st *editor.State, pal theme.Palette, images *markdownImages, open func(string)) ([]editor.Replacement, []editor.Block) {
	b := st.Buffer
	carets := map[int]bool{}
	for _, s := range st.Selections() {
		for line := b.Pos(s.Start()).Line; line <= b.Pos(s.End()).Line; line++ {
			carets[line] = true
		}
	}

	var out []editor.Replacement
	var blocks []editor.Block
	var fence string
	for i := 0; i < b.LineCount(); i++ {
		line := b.Line(i)
		trimmed := strings.TrimSpace(line)
		if fence != "" {
			if strings.HasPrefix(trimmed, fence) && strings.Trim(trimmed, fence[:1]) == "" {
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			fence = trimmed[:len(trimmed)-len(strings.TrimLeft(trimmed, trimmed[:1]))]
			continue
		}
		start := b.Offset(editor.Pos{Line: i})

		// Render GFM tables cleanly inline when caret is outside the table.
		if strings.HasPrefix(line, "|") {
			last, touched := i, carets[i]
			for last+1 < b.LineCount() && strings.HasPrefix(b.Line(last+1), "|") {
				last++
				touched = touched || carets[last]
			}
			if !touched && last > i {
				endOff := b.Len()
				if last+1 < b.LineCount() {
					endOff = b.Offset(editor.Pos{Line: last + 1})
				}
				out = append(out, editor.Replacement{Start: start, End: endOff})
				blocks = append(blocks, mdTableBlock(b, i, last, pal))
			}
			i = last
			continue
		}
		if carets[i] {
			continue
		}
		if strings.HasPrefix(trimmed, "![") && !strings.HasPrefix(line, "    ") && !strings.HasPrefix(line, "\t") {
			if dest := images.destination(trimmed); dest != "" {
				out = append(out, editor.Replacement{Start: start, End: start + len(line)})
				blocks = append(blocks, images.block(i, trimmed, dest, open))
				continue
			}
		}
		if m := reMDHeading.FindStringIndex(line); m != nil {
			out = append(out, editor.Replacement{Start: start, End: start + m[1]})
		}
		if m := reMDQuote.FindStringIndex(line); m != nil {
			out = append(out, editor.Replacement{Start: start, End: start + m[1], Text: "│ "})
		}
		if m := reMDTask.FindStringSubmatchIndex(line); m != nil {
			out = append(out, mdTaskCheckbox(st, start+m[2], start+m[3], pal))
		} else if m := reMDBullet.FindStringSubmatchIndex(line); m != nil {
			out = append(out, editor.Replacement{Start: start + m[2], End: start + m[3], Text: "•"})
		}
		for _, m := range reMDEmphasis.FindAllStringSubmatchIndex(line, -1) {
			if line[m[2]:m[3]] == line[m[6]:m[7]] {
				out = append(out,
					editor.Replacement{Start: start + m[2], End: start + m[3]},
					editor.Replacement{Start: start + m[6], End: start + m[7]},
				)
			}
		}
		for _, m := range reMDLink.FindAllStringSubmatchIndex(line, -1) {
			out = append(out,
				editor.Replacement{Start: start + m[2], End: start + m[3]},
				editor.Replacement{Start: start + m[4], End: start + m[5]},
			)
		}
	}
	return out, blocks
}

func mdTaskCheckbox(st *editor.State, start, end int, pal theme.Palette) editor.Replacement {
	seg := st.Buffer.Slice(start, end)
	done := strings.Contains(seg, "x") || strings.Contains(seg, "X")
	mark := "☐"
	if done {
		mark = "☑"
	}
	return editor.Replacement{
		Start:       start,
		End:         end,
		Label:       "Task",
		Interactive: true,
		Content: func(c *ui.Context, e ui.Element, r editor.Replacement) {
			e.Children(func() {
				btn := ui.ButtonBase(c).Fill().Center().KeepFocus().Cursor(ui.CursorPointer)
				btn.Children(func() {
					col := pal.TextMuted
					if done {
						col = pal.Accent
					}
					ui.Text(c, mark).TextColor(col)
				})
				if btn.Clicked() {
					rep := "x"
					if done {
						rep = " "
					}
					st.Buffer.Edit(editor.Edit{Start: r.End - 2, End: r.End - 1, Text: rep})
				}
			})
		},
	}
}

func mdTableBlock(b *editor.Buffer, first, last int, pal theme.Palette) editor.Block {
	var rows [][]string
	for i := first; i <= last; i++ {
		if i == first+1 {
			continue
		}
		cells := strings.Split(strings.Trim(strings.TrimSpace(b.Line(i)), "|"), "|")
		for j := range cells {
			cells[j] = strings.TrimSpace(cells[j])
		}
		rows = append(rows, cells)
	}
	h := float32(len(rows))*32 + 12
	return editor.Block{
		Line:   first,
		Height: h,
		Label:  "Markdown Table",
		Content: func(c *ui.Context, e ui.Element, _ editor.Block) {
			e.Padding(6, 0).Children(func() {
				ui.Column(c).FillWidth().Border(1, pal.Border).Radius(8).Background(pal.PaperBg).Children(func() {
					for ri, row := range rows {
						r := ui.Row(c.Key(ri)).Padding(6, 12).FillWidth()
						if ri == 0 {
							r.Background(pal.HeaderBg).BorderWidth(0, 0, 1, 0).BorderColor(pal.Border)
						} else if ri < len(rows)-1 {
							r.BorderWidth(0, 0, 1, 0).BorderColor(pal.GridLine)
						}
						r.Children(func() {
							for ci, cell := range row {
								txt := ui.Text(c.Key(ci), cell).Grow(1).Width(0).FontSize(13.5).TextColor(pal.Text)
								if ri == 0 {
									txt.Bold()
								}
							}
						})
					}
				})
			})
		},
	}
}

func buildMarkdownLineStyles(st *editor.State) []editor.LineStyle {
	b := st.Buffer
	var out []editor.LineStyle
	fenced := false
	for i := 0; i < b.LineCount(); i++ {
		line := b.Line(i)
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			fenced = !fenced
		}
		if !fenced {
			if m := reMDHeading.FindString(line); m != "" {
				lvl := len(m) - 1
				sz := headingSizes[lvl-1]
				out = append(out, editor.LineStyle{Line: i, Font: ui.Font{Size: sz, Weight: 700}, LineHeight: 1.5})
			}
		}
	}

	return out
}

func typoraEditorTheme(base *ui.Theme, pal theme.Palette) *editor.Theme {
	et := editor.DefaultTheme(base)
	et.Background = pal.PaperBg
	et.Text = pal.Text
	et.ActiveLine = ui.Transparent
	// Typora headings and prose use calm dark ink rather than code-editor bright blue.
	et.Tokens[editor.TokenHeading] = editor.TokenStyle{Color: pal.Text, Bold: true}
	et.Tokens[editor.TokenKeyword] = editor.TokenStyle{Color: pal.Text, Bold: true}
	et.Tokens[editor.TokenString] = editor.TokenStyle{Color: pal.Text}
	et.Tokens[editor.TokenComment] = editor.TokenStyle{Color: pal.TextMuted}
	return et
}
