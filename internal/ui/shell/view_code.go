package shell

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/lgqfhwy/my_office/internal/theme"
)

func (d *TabDoc) configureCode(lang *editor.Language, readOnly bool) {
	d.Kind = KindCode
	d.CodeLang = lang.Name
	d.CodeReadOnly = readOnly
	d.SoftWrap = false
	st := d.Editor
	st.Label = "Source code"
	st.ReadOnly = readOnly
	st.SoftWrap = d.SoftWrap
	st.LineNumbers = editor.LineNumbersOn
	st.Indent = editor.IndentDetect
	st.Bindings = []editor.Binding{{Mods: ui.Cmd, Key: ui.KeyG, Command: editor.GoToLine}}
}

// DisplayBadge identifies code tabs by their language, including shebang-only scripts.
func (d *TabDoc) DisplayBadge() string {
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
	focusEditor := false
	width, _ := c.Size()
	if a.showSidebar {
		width -= a.sidebarWidth
	}
	ui.Row(c).FillWidth().Height(32).Padding(0, 8).Gap(2).AlignItems(ui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(pal.Border).Children(func() {
		ui.Text(c, doc.CodeLang).FontSize(11).Bold().TextColor(pal.Accent).SingleLine()
		button := func(key, label, tip string, pressed *bool) bool {
			b := ui.ButtonBase(c.Key(key)).Label(label).Tooltip(tip).Padding(3, 6).Radius(4)
			if pressed != nil {
				b.Role(ui.RoleToggleButton).Checked(*pressed)
			}
			if (pressed != nil && *pressed) || b.Hovered() {
				b.Background(pal.Surface)
			}
			b.Children(func() {
				ui.Text(c, label).FontSize(11.5).TextColor(pal.TextMuted).SingleLine()
			})
			return b.Clicked()
		}
		mode, tip := "Read-Only", "Enable editing"
		if !doc.CodeReadOnly {
			mode, tip = "Editing", "Switch to read-only"
		}
		editing := !doc.CodeReadOnly
		if button("mode", mode, tip, &editing) {
			doc.CodeReadOnly = !doc.CodeReadOnly
			st.ReadOnly = doc.CodeReadOnly
			focusEditor = true
		}
		if button("wrap", "Soft Wrap", "Wrap long lines", &doc.SoftWrap) {
			doc.SoftWrap = !doc.SoftWrap
			st.SoftWrap = doc.SoftWrap
		}
		find := "Find (" + ui.ShortcutText(ui.Cmd, ui.KeyF) + ")"
		goTo := "Go to Line (" + ui.ShortcutText(ui.Cmd, ui.KeyG) + ")"
		findLabel, goToLabel := find, goTo
		if width < 670 {
			findLabel, goToLabel = "Find", "Go to Line"
		}
		if button("find", findLabel, find, nil) {
			st.Run(editor.Find)
		}
		if button("goto", goToLabel, goTo, nil) {
			st.Run(editor.GoToLine)
		}
		if button("copy", "Copy", "Copy the selection or current line", nil) {
			st.Run(editor.Copy)
		}
		ui.Box(c).Grow(1)
		pos := st.CursorPos()
		snap := st.Buffer.Snapshot()
		start := snap.LineStart(pos.Line)
		col := 1
		snap.Chunks(start, start+pos.Col, func(chunk string) bool {
			col += utf8.RuneCountInString(chunk)
			return true
		})
		location := fmt.Sprintf("Ln %d, Col %d", pos.Line+1, col)
		detail := location + " · Auto indent · " + doc.Encoding
		label := detail
		if width < 590 {
			label = location
		}
		ui.Text(c, label).FontSize(11).TextColor(pal.TextMuted).Tooltip(detail).SingleLine()
	})
	view := editor.View(c.Key(doc.ID), doc.Editor).Grow(1).FillWidth().AutoFocus()
	if focusEditor {
		view.Focus()
	}
}
