package shell

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/lgqfhwy/silkpane/internal/theme"
)

func (d *TabDoc) configureCode() {
	if d.Kind != KindHTML {
		d.Kind = KindCode
	}
	if lang := d.Editor.Buffer.Language(); lang != nil {
		d.CodeLang = lang.Name
	}
	d.SoftWrap = false
	st := d.Editor
	st.Label = "Source code"

	st.SoftWrap = d.SoftWrap
	st.LineNumbers = editor.LineNumbersOn
	st.Indent = editor.IndentDetect
	st.Bindings = []editor.Binding{{Mods: ui.Cmd, Key: ui.KeyG, Command: editor.GoToLine}}
}

// DisplayBadge identifies code tabs by their language, including shebang-only scripts.
func (d *TabDoc) DisplayBadge() string {
	if d.Kind == KindExcel && d.delimited() {
		return strings.ToUpper(strings.TrimPrefix(filepath.Ext(d.filename()), "."))
	}
	if d.Kind != KindCode {
		return d.Kind.Badge()
	}
	switch d.CodeLang {
	case "Python":
		return "PY"
	case "JavaScript":
		return "JS"
	case "TypeScript":
		return "TS"
	case "Rust":
		return "RS"
	case "Shell":
		return "SH"
	case "Ruby":
		return "RB"
	case "Kotlin":
		return "KT"
	case "Makefile":
		return "MAKE"
	case "Dockerfile":
		return "DOCKER"
	case "Protobuf":
		return "PROTO"
	case "Markdown":
		return "MD"
	}
	if d.CodeLang != "" && len(d.CodeLang) <= 7 {
		return strings.ToUpper(d.CodeLang)
	}
	return "CODE"
}

func (a *App) renderCodeView(c *ui.Context, doc *TabDoc, pal theme.Palette) {
	if doc.LargeText != nil {
		a.renderLargeTextCanvas(c, doc, pal)
		return
	}
	st := doc.Editor
	if ver := st.Buffer.Version(); doc.codeDirtyV != ver {
		doc.Dirty = st.Buffer.Modified()
		doc.codeDirtyV = ver
	}
	st.Theme = syntaxTheme(c, pal)
	st.Font = ui.Font{Size: 14}
	st.LineHeight = 1.6

	ui.Column(c).FillWidth().Grow(1).Height(0).Padding(10, 12, 0, 0).Children(func() {
		view := editor.View(c.Key(doc.ID), st).Grow(1).Height(0).FillWidth().AutoFocus()
		ui.Row(c.Key("position")).FillWidth().Height(24).Shrink(0).AlignItems(ui.Center).Justify(ui.End).Children(func() {
			pos := st.CursorPos()
			snap := st.Buffer.Snapshot()
			start := snap.LineStart(pos.Line)
			col := 1
			snap.Chunks(start, start+pos.Col, func(chunk string) bool { col += utf8.RuneCountInString(chunk); return true })
			if quiet(c, pal, "Go to Line ("+ui.ShortcutText(ui.Cmd, ui.KeyG)+")", fmt.Sprintf("Ln %d, Col %d", pos.Line+1, col), false).Clicked() {
				st.Run(editor.GoToLine)
			}
		})
		if doc.focusEditor {
			view.Focus()
			doc.focusEditor = false
		}
	})
}

func syntaxTheme(c *ui.Context, p theme.Palette) *editor.Theme {
	t := editor.DefaultTheme(c.Theme())
	t.Background = p.PaperBg
	t.Text = p.Text
	t.ActiveLine = p.HeaderBg
	t.IndentGuide = p.GridLine
	t.LineNumber = ui.RGB(116, 124, 136)
	t.Tokens[editor.TokenKeyword].Color = ui.RGB(126, 66, 142)
	t.Tokens[editor.TokenString].Color = ui.RGB(36, 104, 85)
	t.Tokens[editor.TokenFunction].Color = ui.RGB(43, 84, 151)
	t.Tokens[editor.TokenComment].Color = ui.RGB(103, 115, 128)
	t.Tokens[editor.TokenOperator].Color = p.TextMuted
	t.Tokens[editor.TokenNumber].Color = ui.RGB(156, 78, 33)
	return t
}
