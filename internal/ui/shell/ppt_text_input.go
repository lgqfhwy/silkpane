package shell

import (
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/silkpane/internal/engine/ppt"
)

func (e *pptInline) erase(backward bool) {
	r := e.Selection().Range
	if r.Start == r.End {
		if backward {
			r.Start = e.next(r.Start, -1)
		} else {
			r.End = e.next(r.End, 1)
		}
	}
	if r.Start != r.End {
		e.ReplaceText(&r, "")
	}
}

func (e *pptInline) command(cmd string, s ui.Services) bool {
	switch cmd {
	case "selectAll":
		e.SetTextSelection(ui.TextInputRange{End: ui.UTF16Len(e.text)})
	case "cut", "copy":
		if e.anchor != e.caret.Index {
			text, _ := e.TextForRange(e.Selection().Range)
			s.WriteClipboard(text)
			if cmd == "cut" {
				e.erase(false)
			}
		}
	case "paste", "pasteAndMatchStyle":
		if text := s.ReadClipboard(); text != "" {
			e.ReplaceText(nil, text)
		}
	case "delete":
		e.erase(false)
	case "undo", "redo":
		e.travel(cmd == "redo")
	case "bold", "italic", "underline":
		style := e.style()
		e.format(func(r *ppt.TextRun) {
			switch cmd {
			case "bold":
				r.Bold = !style.Bold
			case "italic":
				r.Italic = !style.Italic
			case "underline":
				r.Underline = !style.Underline
			}
		})
	default:
		return false
	}
	return true
}

func (e *pptInline) selectWord() {
	at := ui.UTF16ByteOffset(e.text, e.caret.Index)
	a, b := at, at
	word := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) || r == '_' }
	for a > 0 {
		r, n := utf8.DecodeLastRuneInString(e.text[:a])
		if !word(r) {
			break
		}
		a -= n
	}
	for b < len(e.text) {
		r, n := utf8.DecodeRuneInString(e.text[b:])
		if !word(r) {
			break
		}
		b += n
	}
	e.SetTextSelection(ui.TextInputRange{Start: ui.UTF16Len(e.text[:a]), End: ui.UTF16Len(e.text[:b])})
}

var slideTextShortcuts = map[ui.Key]string{
	ui.KeyA: "selectAll", ui.KeyC: "copy", ui.KeyV: "paste", ui.KeyX: "cut",
	ui.KeyZ: "undo", ui.KeyY: "redo",
	ui.KeyB: "bold", ui.KeyI: "italic", ui.KeyU: "underline",
}

func (e *pptInline) input(d *TabDoc, s ui.Services, ev ui.InputEvent) bool {
	if d.inline != e {
		return false
	}
	switch ev.Kind {
	case ui.InputPointerDown:
		if ev.Button != 0 || !e.inside(ev.X, ev.Y) {
			return false
		}
		e.move(e.at(e.local(ev.X, ev.Y)), ev.Mods&ui.Shift != 0)
		e.drag = true
		if ev.Clicks == 2 {
			e.selectWord()
		} else if ev.Clicks >= 3 {
			p := e.paragraph(e.caret.Index)
			e.SetTextSelection(ui.TextInputRange{Start: p.start, End: p.end})
		}
	case ui.InputPointerMove:
		if !e.drag {
			return false
		}
		e.move(e.at(e.local(ev.X, ev.Y)), true)
	case ui.InputPointerUp:
		e.drag = false
	case ui.InputCommand:
		return e.command(ev.Text, s)
	case ui.InputText:
		e.ReplaceText(nil, ev.Text)
	case ui.InputKeyDown:
		switch ev.Key {
		case ui.KeyEscape:
			d.finishInline(false)
		case ui.KeyEnter:
			if ev.Mods&ui.Cmd != 0 {
				d.finishInline(true)
			} else {
				e.replace(nil, "\n", ev.Mods&ui.Shift != 0)
			}
		case ui.KeyBackspace, ui.KeyDelete:
			e.erase(ev.Key == ui.KeyBackspace)
		case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd:
			e.navigation(ev.Key, ev.Mods)
		default:
			if ev.Mods == ui.Cmd|ui.Shift && ev.Key == ui.KeyZ {
				e.travel(true)
				return true
			}
			if ev.Mods != ui.Cmd {
				return false
			}
			return e.command(slideTextShortcuts[ev.Key], s)
		}
	default:
		return false
	}
	return true
}
