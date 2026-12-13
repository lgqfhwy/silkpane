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

// DisplayBadge identifies code tabs by their language, including shebang-only scripts.
func (d *TabDoc) DisplayBadge() string {
	if d.Kind == KindExcel && d.delimited() {
		return strings.ToUpper(strings.TrimPrefix(filepath.Ext(d.filename()), "."))
	}
	if d.Kind != KindCode {
		return d.Kind.Badge()
	}
	switch d.CodeLang {
	case plainText:
		return "TXT"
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
	if st.Theme == nil {
		st.Theme = syntaxTheme(c, pal)
	}

	ui.Column(c).FillWidth().Grow(1).Height(0).Padding(10, 12, 0, 0).Children(func() {
		view := editor.View(c.Key(doc.ID), st).Grow(1).Height(0).FillWidth().AutoFocus()
		ui.Row(c.Key("position")).FillWidth().Height(24).Shrink(0).AlignItems(ui.Center).Justify(ui.End).Children(func() {
			if quiet(c, pal, "Go to Line ("+ui.ShortcutText(ui.Cmd, ui.KeyG)+")", doc.codePosition(), false).Clicked() {
				st.Run(editor.GoToLine)
			}
		})
		if doc.focusEditor {
			view.Focus()
			doc.focusEditor = false
		}
	})
}

// Counting Unicode columns can touch an entire minified line. Reuse the
// label until either the cursor moves or refreshEditor sees a new revision.
func (d *TabDoc) codePosition() string {
	offset := d.Editor.Cursor()
	if d.positionLabel == "" || offset != d.positionOffset {
		snap := d.Editor.Buffer.Snapshot()
		pos := snap.Pos(offset)
		col := 1
		snap.Chunks(offset-pos.Col, offset, func(chunk string) bool {
			col += utf8.RuneCountInString(chunk)
			return true
		})
		d.positionOffset = offset
		d.positionLabel = fmt.Sprintf("Ln %d, Col %d", pos.Line+1, col)
	}
	return d.positionLabel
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
