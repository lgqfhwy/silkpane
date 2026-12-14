package shell

import (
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

		preview := markdownLivePreview(st, pal, a.markdownImages(doc), a.OpenPath)
		st.SetReplacements(preview.replacements)
		st.SetBlocks(preview.blocks)
		st.SetLineStyles(preview.styles)
		st.LineBackgrounds = preview.backgrounds
		st.TextBackgrounds = preview.inlineCode
		if doc.FocusMode {
			start, end := st.CursorPos().Line, st.CursorPos().Line
			for start > 0 && strings.TrimSpace(st.Buffer.Line(start-1)) != "" {
				start--
			}
			for end+1 < st.Buffer.LineCount() && strings.TrimSpace(st.Buffer.Line(end+1)) != "" {
				end++
			}
			st.LineBackgrounds = append(st.LineBackgrounds, editor.LineBackground{First: start, Last: end, Color: pal.Accent.Alpha(.055)})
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
		st.TextBackgrounds = nil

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

func mdTaskCheckbox(st *editor.State, start, end int, done bool, pal theme.Palette) editor.Replacement {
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
