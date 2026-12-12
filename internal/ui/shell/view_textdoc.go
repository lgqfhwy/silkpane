package shell

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/lgqfhwy/my_office/internal/core/highlight"
	"github.com/lgqfhwy/my_office/internal/engine/excel"
	"github.com/lgqfhwy/my_office/internal/engine/textdoc"
	"github.com/lgqfhwy/my_office/internal/theme"
)

// --- TXT / LOG View (Normal Editor + 120fps mmap SWAR Virtual Canvas for GB-scale files) ---

func (a *App) renderTXTView(c *ui.Context, doc *TabDoc, pal theme.Palette) {
	if doc.LargeText != nil {
		a.renderLargeTextCanvas(c, doc, pal)
		return
	}
	if doc.Editor == nil {
		return
	}
	doc.Editor.SoftWrap = doc.SoftWrap
	if doc.Editor.Buffer.Version() > 0 && doc.Editor.Buffer.Modified() {
		doc.Dirty = true
	}
	centeredEditor(c.Key(pageScrollKey{"txt-scroll", doc.ID}), doc, pal)
}

type pageScrollKey struct {
	view string
	tab  int
}

func centeredEditor(c *ui.Context, doc *TabDoc, pal theme.Palette) {
	doc.Editor.FitContent = true
	scroll := ui.Scroll(c).TrackScroll(&doc.pageScroll).Height(0).Grow(1).FillWidth().AlignItems(ui.Center).Background(pal.PaperBg)
	scroll.Children(func() {
		ui.Column(c).FillWidth().MaxWidth(860).Shrink(0).Padding(24, 36, 100, 36).Children(func() {
			// Keep the blank page below short documents clickable for editing.
			editor.View(c, doc.Editor).FillWidth().MinHeight(max(0, scroll.Bounds().H-24-100)).
				AutoFocus(ui.FocusOptions{PreventScroll: true})
		})
	})
}

func (a *App) renderLargeTextCanvas(c *ui.Context, doc *TabDoc, pal theme.Palette) {
	const rowH float32 = 22
	const gutterW float32 = 72
	idx := doc.LargeText
	totalH := float32(idx.LineCount())*rowH + 40
	lang := highlight.Detect(doc.Path)

	ui.Column(c).Grow(1).FillWidth().Background(pal.PaperBg).Children(func() {
		// Minimal find strip for GB-scale logs
		ui.Row(c).FillWidth().Padding(6, 16).Gap(8).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(pal.Border).Children(func() {
			label := "Large file"
			if doc.Kind == KindCode {
				label = doc.CodeLang + " · Read-Only"
			}
			ui.Textf(c, "%s · %d lines · %.2f MiB · %s", label,
				idx.LineCount(), float64(idx.FileSize())/(1024*1024), idx.Encoding()).FontSize(12).TextColor(pal.TextMuted)
			ui.Box(c).Grow(1)
			inp := ui.TextInput(c.Key("ltxt-find"), &doc.FindQuery).Label("Search lines").Placeholder("Search lines…").Width(200)
			if c.Shortcut(ui.Cmd, ui.KeyF) {
				inp.Focus()
			}
			if inp.Submitted() {
				doc.FindHits = idx.Search(doc.FindQuery, 200)
				if len(doc.FindHits) > 0 {
					doc.LargeScroll.Y = float32(doc.FindHits[0]) * rowH
				}
			}
			if len(doc.FindHits) > 0 {
				ui.Textf(c, "%d hits", len(doc.FindHits)).FontSize(12).TextColor(pal.Accent)
			}
		})

		ui.Scroll(c.Key("ltxt-scroll")).TrackScroll(&doc.LargeScroll).Grow(1).FillWidth().Children(func() {
			ui.Box(c).FillWidth().Height(totalH).Draw(func(p *ui.Painter, r ui.Rect) {
				vis := p.Visible()
				first := max(0, int((vis.Y-r.Y)/rowH)-1)
				last := min(idx.LineCount(), int((vis.Y+vis.H-r.Y)/rowH)+2)
				var scratch [64]highlight.Span
				spans := scratch[:0]
				for i := first; i < last; i++ {
					y := r.Y + float32(i)*rowH
					p.Text(r.X+12, y+4, fmt.Sprintf("%6d", i+1), 12, pal.TextMuted)
					line := idx.PreviewLine(i, 300)
					spans = highlight.HighlightLine(lang, line, spans)
					x := r.X + gutterW
					for _, sp := range spans {
						seg := line[sp.Start:sp.End]
						if seg == "" {
							continue
						}
						p.Text(x, y+4, seg, 13, pal.ColorFor(sp.Kind))
						x += float32(utf8.RuneCountInString(seg)) * 7.6
					}
				}
			})
		})
	})
}

// --- JSON / JSONL View (Raw Editor + Collapsible Tree + Live gjson Query + 1-Click Excel) ---

func (a *App) renderJSONView(c *ui.Context, doc *TabDoc, pal theme.Palette) {
	if doc.Editor == nil {
		return
	}
	ui.Column(c).Grow(1).FillWidth().Background(pal.PaperBg).Children(func() {
		// Ultra-slim contextual JSON bar
		ui.Row(c).FillWidth().Padding(6, 16).Gap(8).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(pal.Border).Children(func() {
			ui.Segmented(c.Key("json-mode"), &doc.JSONViewMode, "Source", "Tree")
			if ui.Button(c.Key("json-fmt"), "Format").Padding(3, 10).Clicked() {
				formatted := textdoc.FormatJSON(doc.Editor.Buffer.String())
				doc.Editor.Buffer.Edit(editor.Edit{Start: 0, End: doc.Editor.Buffer.Len(), Text: formatted})
				doc.Dirty = true
			}
			if ui.Button(c.Key("json-min"), "Minify").Padding(3, 10).Clicked() {
				mini := textdoc.MinifyJSON(doc.Editor.Buffer.String())
				doc.Editor.Buffer.Edit(editor.Edit{Start: 0, End: doc.Editor.Buffer.Len(), Text: mini})
				doc.Dirty = true
			}
			if ui.Button(c.Key("json-xlsx"), "Open as Sheet").Padding(3, 10).Clicked() {
				if hdrs, rows, ok := textdoc.JSONArrayToTable(doc.Editor.Buffer.String()); ok {
					wb := excel.FromTable(strings.TrimSuffix(doc.Title, ".json"), hdrs, rows)
					a.openWorkbookTab(strings.TrimSuffix(doc.Title, ".json")+".xlsx", wb)
				} else {
					c.Toast("Top-level JSON must be an array of objects to open as Excel")
				}
			}
			ui.Box(c).Grow(1)
			qInput := ui.TextInput(c.Key("json-query"), &doc.JSONQuery).Placeholder("gjson path (e.g. 0.format)").Width(210)
			if qInput.Changed() || qInput.Submitted() {
				if out, ok := textdoc.QueryJSON(doc.Editor.Buffer.String(), doc.JSONQuery); ok {
					doc.JSONQueryOut = out
				} else if doc.JSONQuery != "" {
					doc.JSONQueryOut = "(no match)"
				} else {
					doc.JSONQueryOut = ""
				}
			}
		})

		if !doc.JSONValid && doc.JSONErrMsg != "" {
			ui.Row(c).FillWidth().Padding(6, 16).Background(pal.Danger.Alpha(0.10)).Children(func() {
				ui.Text(c, doc.JSONErrMsg).FontSize(12).TextColor(pal.Danger)
			})
		}

		if doc.JSONQueryOut != "" {
			ui.Row(c).FillWidth().Padding(8, 16).Background(pal.CodeBg).BorderWidth(0, 0, 1, 0).BorderColor(pal.Border).Children(func() {
				ui.Text(c, "Query → "+strings.TrimSpace(doc.JSONQueryOut)).FontSize(12.5).Font("monospace").TextColor(pal.Accent)
			})
		}

		if doc.JSONViewMode == 0 {
			ui.Column(c).Grow(1).FillWidth().Padding(14, 24).Children(func() {
				editor.View(c.Key(doc.ID), doc.Editor).Grow(1).FillWidth().AutoFocus()
			})
		} else {
			ui.Scroll(c.Key("json-tree-scroll")).Grow(1).FillWidth().Padding(14, 20).Children(func() {
				if doc.JSONTree != nil {
					ui.Tree(c, func() {
						renderJSONTreeNode(c, doc.JSONTree)
					}).FillWidth()
				}
			})
		}
	})
}

func renderJSONTreeNode(c *ui.Context, n *textdoc.JSONNode) {
	label := n.Key + ": " + n.Summary
	var children func()
	if len(n.Children) > 0 {
		children = func() {
			for i, ch := range n.Children {
				renderJSONTreeNode(c.Key(i), ch)
			}
		}
	}
	ui.TreeItem(c, label, &n.Expanded, children)
}

// --- HTML View (Zero-Browser Pure Go Native GPU Preview + Source + 1-Click to Markdown) ---

func (a *App) renderHTMLView(c *ui.Context, doc *TabDoc, pal theme.Palette) {
	if doc.Editor == nil {
		return
	}
	ui.Column(c).Grow(1).FillWidth().Background(pal.PaperBg).Children(func() {
		ui.Row(c).FillWidth().Padding(6, 16).Gap(8).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(pal.Border).Children(func() {
			ui.Segmented(c.Key("html-mode"), &doc.HTMLViewMode, "Preview", "Source", "Split")
			if ui.Button(c.Key("html-md"), "Convert to Markdown").Padding(3, 10).Clicked() {
				md := textdoc.HTMLToMarkdown(doc.Editor.Buffer.String())
				a.openTextTab(strings.TrimSuffix(doc.Title, ".html")+".md", KindMarkdown, md)
			}
			ui.Box(c).Grow(1)
			ui.Text(c, "Zero-Browser Pure Go HTML5").FontSize(11.5).TextColor(pal.TextMuted)
		})

		switch doc.HTMLViewMode {
		case 0:
			renderHTMLPreviewPane(c, doc, pal)
		case 1:
			ui.Column(c).Grow(1).FillWidth().Padding(14, 24).Children(func() {
				editor.View(c.Key(doc.ID), doc.Editor).Grow(1).FillWidth().AutoFocus()
			})
		case 2:
			ui.Row(c).Grow(1).FillWidth().Children(func() {
				ui.Column(c).Grow(1).Width(0).FillHeight().Padding(14, 20).BorderWidth(0, 1, 0, 0).BorderColor(pal.Border).Children(func() {
					editor.View(c.Key(doc.ID), doc.Editor).Grow(1).FillWidth()
				})
				ui.Column(c).Grow(1).Width(0).FillHeight().Children(func() {
					renderHTMLPreviewPane(c, doc, pal)
				})
			})
		}
	})
}

func renderHTMLPreviewPane(c *ui.Context, doc *TabDoc, pal theme.Palette) {
	ui.Scroll(c.Key("html-prev-scroll")).Grow(1).FillWidth().Children(func() {
		ui.Row(c).FillWidth().Justify(ui.Center).Padding(28, 36).Children(func() {
			ui.Column(c).Grow(1).MaxWidth(760).Gap(14).Children(func() {
				for i, b := range doc.HTMLBlocks {
					switch b.Kind {
					case "heading":
						sizes := []float32{16, 28, 22, 18, 16, 15, 14}
						sz := sizes[min(len(sizes)-1, max(1, b.Level))]
						ui.Text(c.Key(i), b.Text).FontSize(sz).Bold().TextColor(pal.Text)
					case "paragraph":
						ui.Text(c.Key(i), b.Text).FontSize(15.5).TextColor(pal.Text)
					case "code":
						ui.Box(c.Key(i)).FillWidth().Padding(12, 16).Background(pal.CodeBg).Radius(8).Children(func() {
							ui.Text(c, b.Text).Font("monospace").FontSize(13).TextColor(pal.Text)
						})
					case "quote":
						ui.Row(c.Key(i)).FillWidth().Padding(6, 14).BorderWidth(0, 0, 0, 3).BorderColor(pal.Accent).Children(func() {
							ui.Text(c, b.Text).FontSize(15).Italic().TextColor(pal.TextMuted)
						})
					case "list":
						ui.Column(c.Key(i)).Gap(6).PaddingLeft(12).Children(func() {
							for idx, it := range b.Items {
								prefix := "• "
								if b.Ordered {
									prefix = fmt.Sprintf("%d. ", idx+1)
								}
								ui.Text(c.Key(idx), prefix+it).FontSize(15).TextColor(pal.Text)
							}
						})
					case "table":
						ui.Column(c.Key(i)).FillWidth().Border(1, pal.Border).Radius(8).Children(func() {
							for ri, row := range b.Table {
								r := ui.Row(c.Key(ri)).FillWidth().Padding(8, 12)
								if ri == 0 {
									r.Background(pal.HeaderBg).BorderWidth(0, 0, 1, 0).BorderColor(pal.Border)
								} else if ri < len(b.Table)-1 {
									r.BorderWidth(0, 0, 1, 0).BorderColor(pal.GridLine)
								}
								r.Children(func() {
									for ci, cell := range row {
										t := ui.Text(c.Key(ci), cell).Grow(1).Width(0).FontSize(13.5).TextColor(pal.Text)
										if ri == 0 {
											t.Bold()
										}
									}
								})
							}
						})
					case "hr":
						ui.Box(c.Key(i)).FillWidth().Height(1).Background(pal.Border)
					}
				}
			})
		})
	})
}
