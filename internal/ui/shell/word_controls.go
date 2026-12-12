package shell

import (
	"fmt"
	"os"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"

	"github.com/lgqfhwy/my_office/internal/engine/word"
	"github.com/lgqfhwy/my_office/internal/theme"
)

func (d *TabDoc) wordChanged() { d.Dirty = true; d.WordDoc.Text = d.WordRT.Text() }
func (d *TabDoc) InsertWordImage(name string, data []byte) error {
	if d.WordRT == nil {
		return fmt.Errorf("no Word editor")
	}
	att, err := word.NewImageAttachment(name, data)
	if err != nil {
		return err
	}
	d.WordRT.InsertAttachment(att)
	d.wordChanged()
	return nil
}

func (a *App) InsertWordImage(name string, data []byte) error {
	d := a.activeDoc()
	if d == nil || d.Kind != KindWord {
		return fmt.Errorf("no active Word document")
	}
	return d.InsertWordImage(name, data)
}

func (a *App) pickWordImage(d *TabDoc) {
	win := a.Win
	if win == nil {
		return
	}
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: win, Title: "Insert Image", Filters: []mygo.FileFilter{{Name: "Images", Extensions: []string{"png", "jpg", "jpeg"}}}})
		if err == nil && len(paths) == 0 {
			return
		}
		var data []byte
		if err == nil {
			data, err = os.ReadFile(paths[0])
		}
		win.Update(func() {
			if a.activeDoc() != d {
				return
			}
			if err == nil {
				err = d.InsertWordImage(paths[0], data)
			}
			if err != nil {
				a.statusNote = err.Error()
			}
		})
	}()
}

func (a *App) wordToolbar(c *ui.Context, d *TabDoc, pal theme.Palette) {
	rt := d.WordRT
	f := rt.Formatting()
	button := func(label, tip string, on bool, run func()) {
		b := stripButton(c, label).KeepFocus().Tooltip(tip)
		if on {
			b.Background(pal.AccentSoft)
		}
		if b.Clicked() {
			v := rt.Version()
			run()
			if rt.Version() != v {
				d.wordChanged()
			}
		}
	}
	divider := func() { ui.Box(c).Width(1).Height(15).Shrink(0).Background(pal.Border).Margin(0, 2) }
	strip(c, pal, pal.HeaderBg, func() {
		mode := 0
		if d.WordPageMode {
			mode = 1
		}
		if ui.Segmented(c.Key("word-view"), &mode, "Flow", "A4 Page").Shrink(0).Changed() {
			d.WordPageMode = mode == 1
		}
		divider()
		button("↶", "Undo", false, rt.Undo)
		button("↷", "Redo", false, rt.Redo)
		divider()
		for h := 1; h <= 3; h++ {
			button(fmt.Sprint("H", h), fmt.Sprint("Heading ", h), f.Paragraph.Heading == h, func() { rt.SetHeading(h) })
		}
		button("Body", "Body text", f.Paragraph.Heading == 0 && !f.Paragraph.Quote && !f.Paragraph.CodeBlock && f.Paragraph.List == richtext.NoList, func() {
			rt.FormatParagraphs(func(s *richtext.ParagraphStyle) {
				s.Heading, s.Quote, s.QuoteDepth, s.CodeBlock, s.List, s.Checked = 0, false, 0, false, richtext.NoList, false
			})
		})
		divider()
		button("B", "Bold", f.Bold == richtext.FormatOn, rt.ToggleBold)
		button("I", "Italic", f.Italic == richtext.FormatOn, rt.ToggleItalic)
		button("U", "Underline", f.Underline == richtext.FormatOn, rt.ToggleUnderline)
		button("S", "Strikethrough", f.Strikethrough == richtext.FormatOn, rt.ToggleStrikethrough)
		button("</>", "Inline code", f.Code == richtext.FormatOn, func() {
			on := f.Code != richtext.FormatOn
			rt.Format(func(a *richtext.Attributes) {
				a.Code = on
				if !on {
					a.Font = ""
				}
			})
		})
		for i, label := range []string{"A−", "A+"} {
			button(label, []string{"Decrease size", "Increase size"}[i], false, func() {
				rt.Format(func(a *richtext.Attributes) {
					if a.Size == 0 {
						a.Size = 16
					}
					a.Size = max(6, min(200, a.Size+float32(4*i-2)))
				})
			})
		}
		wordColors(c, d, "Color ▾", []string{"Ink", "Slate", "Blue", "Sage", "Rose", "Default"}, [][3]uint8{{31, 35, 40}, {71, 85, 105}, {44, 91, 161}, {59, 111, 86}, {156, 70, 83}}, false)
		wordColors(c, d, "Highlight ▾", []string{"Butter", "Mint", "Sky", "Blush", "None"}, [][3]uint8{{255, 239, 171}, {207, 239, 218}, {209, 231, 250}, {248, 214, 223}}, true)
		divider()
		for i, label := range []string{"L", "C", "R"} {
			align := []ui.Align{ui.Start, ui.Center, ui.End}[i]
			button(label, "Align "+[]string{"left", "center", "right"}[i], f.Paragraph.Align == align, func() { rt.SetAlign(align) })
		}
		button("⇤", "Decrease indent", false, func() { rt.Indent(-1) })
		button("⇥", "Increase indent", false, func() { rt.Indent(1) })
		for i, label := range []string{"•", "1.", "☑"} {
			kind := []richtext.ListKind{richtext.Bullets, richtext.Numbers, richtext.Tasks}[i]
			button(label, []string{"Bullets", "Numbered list", "Checklist"}[i], kind == f.Paragraph.List, func() { rt.ToggleList(kind) })
		}
		button("❝", "Quote", f.Paragraph.Quote, rt.ToggleQuote)
		button("{ }", "Code block", f.Paragraph.CodeBlock, rt.ToggleCodeBlock)
		divider()
		button("+ Image", "Insert PNG or JPEG", false, func() { a.pickWordImage(d) })
		choices := []string{"2×2", "3×3", "4×3"}
		_, caret := rt.Selection()
		if rt.Text().ParagraphStyleAt(caret).Row != richtext.NoRow {
			choices = append(choices, "+ Row", "− Row", "+ Col", "− Col")
		}
		picker(c, d, "+ Table ▾", choices, func(i int) {
			if i < 3 {
				cols, rows := []int{2, 3, 4}[i], []int{2, 3, 3}[i]
				insertWordTable(rt, rows, cols)
			} else {
				editWordTable(rt, choices[i])
			}
			d.wordChanged()
		}, nil)
		wordLink(c, d)
		button("Copy MD", "Copy as Markdown", false, func() { c.WriteClipboard(rt.Text().Markdown()); c.Toast("Copied as Markdown") })
	})
}

func wordColors(c *ui.Context, d *TabDoc, label string, names []string, colors [][3]uint8, highlight bool) {
	picker(c, d, label, names, func(i int) {
		var col ui.Color
		if i < len(colors) {
			v := colors[i]
			col = ui.RGB(v[0], v[1], v[2])
		}
		v := d.WordRT.Version()
		d.WordRT.Format(func(a *richtext.Attributes) {
			if highlight {
				a.Background = col
			} else {
				a.Color = col
			}
		})
		if v != d.WordRT.Version() {
			d.wordChanged()
		}
	}, colors)
}

func wordLink(c *ui.Context, d *TabDoc) {
	const label = "+ Link"
	b := stripButton(c, label).KeepFocus()
	if b.Clicked() {
		if d.picker == label {
			d.picker = ""
		} else {
			d.picker = label
			d.wordURL = d.WordRT.Formatting().Link
		}
	}
	open := d.picker == label
	if !open {
		return
	}
	ui.Popover(c, b, &open, func() {
		ui.Column(c).Padding(6).Gap(5).Children(func() {
			ui.TextInput(c.Key("word-url"), &d.wordURL).Label("Link URL").Placeholder("https://…").Width(210).AutoFocus()
			ui.Row(c).Gap(4).Children(func() {
				for _, s := range []string{"Apply", "Remove Link"} {
					if stripButton(c, s).KeepFocus().Clicked() {
						url := strings.TrimSpace(d.wordURL)
						if s == "Remove Link" {
							url = ""
						}
						d.wordFocus = true
						d.WordRT.SetLink(url)
						d.wordChanged()
						open = false
					}
				}
			})
		})
	})
	if !open {
		d.picker = ""
	}
}
