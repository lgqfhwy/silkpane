package shell

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"

	"github.com/lgqfhwy/my_office/internal/theme"
)

// renderWordView supports Typora-style Flow Mode (default) and A4 Paginated Print View.
func (a *App) renderWordView(c *ui.Context, doc *TabDoc, pal theme.Palette) {
	if doc.WordDoc == nil {
		return
	}
	if doc.WordRT == nil {
		doc.WordRT = richtext.NewDocument(doc.WordDoc.Text)
	}
	rt := doc.WordRT

	ui.Column(c).Grow(1).FillWidth().Background(pal.PaperBg).Children(func() {
		a.wordToolbar(c, doc, pal)

		if !doc.WordPageMode {
			// Typora-style Flow Mode: seamless borderless centered paper column (no form-field box!)
			ui.Row(c).Grow(1).FillWidth().Background(pal.PaperBg).Justify(ui.Center).Children(func() {
				ui.Column(c).Grow(1).MaxWidth(760).FillHeight().Padding(32, 40).Children(func() {
					editor := richtext.EditorBase(c.Key(doc.ID), rt, richtext.EditorOptions{
						Label:       "Word Document",
						Placeholder: "Start writing…",
						Font:        ui.Font{Size: 15.5},
					}).Grow(1).FillWidth()
					if doc.wordFocus {
						editor.Focus()
						doc.wordFocus = false
					}
					if editor.Changed() {
						doc.WordDoc.Text = rt.Text()
						doc.Dirty = true
					}

				})
			})
		} else {
			// A4 Paginated Print View on calm desk surface
			renderWordPaginatedView(c, doc, rt, pal)
		}
	})
}

func wordStatusText(doc *TabDoc) string {
	if doc.WordRT == nil {
		return "DOCX"
	}
	doc.updateWordCount()
	mode := "Flow"
	if doc.WordPageMode {
		mode = "A4 Page"
	}
	return fmt.Sprintf("%s · %s words · Lossless OOXML", mode, doc.statValues[0])
}
