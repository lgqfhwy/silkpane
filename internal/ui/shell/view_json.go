package shell

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/lgqfhwy/silkpane/internal/engine/excel"
	"github.com/lgqfhwy/silkpane/internal/engine/textdoc"
	"github.com/lgqfhwy/silkpane/internal/theme"
	"github.com/tidwall/gjson"
	"github.com/tidwall/pretty"
)

func (d *TabDoc) jsonLines() bool {
	ext := strings.ToLower(filepath.Ext(d.filename()))
	return ext == ".jsonl" || ext == ".ndjson"
}

// Queries and the tree share a normalized copy. Edits always target the original buffer.
func (d *TabDoc) rebuildJSON(src string) {
	d.JSONValid, d.JSONErrMsg, d.jsonTruncated, d.JSONTree = true, "", false, nil
	d.jsonData = ""
	d.jsonTabular = false
	d.jsonRows = nil
	d.jsonPath = ""
	d.JSONQueryOut = ""
	invalid := func(line, col int, msg string) {
		d.JSONValid = false
		d.jsonLine = line
		d.jsonCol = col
		d.JSONErrMsg = fmt.Sprintf("Line %d, column %d   ·   %s", line, col, msg)
	}
	if strings.TrimSpace(src) == "" {
		return
	}
	if d.jsonLines() {
		var b strings.Builder
		b.WriteByte('[')
		line := 0
		for record := range strings.SplitSeq(src, "\n") {
			line++
			if strings.TrimSpace(record) == "" {
				continue
			}
			if ok, _, col, msg := textdoc.ValidateJSON(record); !ok {
				invalid(line, col, msg)
				return
			}
			if b.Len() > 1 {
				b.WriteByte(',')
			}
			b.WriteString(record)
		}
		b.WriteByte(']')
		d.jsonData = b.String()
	} else {
		if strings.EqualFold(filepath.Ext(d.filename()), ".jsonc") {
			src = string(pretty.Spec([]byte(src)))
		}
		if ok, line, col, msg := textdoc.ValidateJSON(src); !ok {
			invalid(line, col, msg)
			return
		}
		d.jsonData = src
	}
	if !d.structureReady && d.Path != "" && (d.jsonLines() || (!strings.Contains(strings.TrimSpace(src), "\n") && len(src) > 120)) {
		d.JSONViewMode = 1
	}
	if root := gjson.Parse(d.jsonData); root.IsArray() {
		fields := false
		root.ForEach(func(_, v gjson.Result) bool {
			d.jsonTabular = v.IsObject()
			if d.jsonTabular && !fields {
				v.ForEach(func(_, _ gjson.Result) bool { fields = true; return false })
			}
			return d.jsonTabular
		})
		d.jsonTabular = d.jsonTabular && fields
	}
	d.updateQuery()
	d.jsonLimit = 3000
	if d.JSONViewMode == 1 {
		d.loadTree()
	}
}

func (d *TabDoc) loadTree() {
	if d.jsonData == "" {
		return
	}
	d.jsonRows = nil
	d.JSONTree = textdoc.BuildJSONTree(d.jsonData, d.jsonLimit)
	d.jsonTruncated = d.JSONTree.Truncated
}

func (d *TabDoc) updateQuery() {
	d.JSONQueryOut = ""
	if d.JSONQuery != "" {
		if s, ok := textdoc.QueryJSON(d.jsonData, d.JSONQuery); ok {
			d.JSONQueryOut = s
		} else {
			d.JSONQueryOut = "No match"
		}
	}
}

func (d *TabDoc) tableReady() bool {
	return d.jsonTabular
}

func (a *App) jsonSheet(d *TabDoc) {
	if cols, rows, ok := textdoc.JSONArrayToTable(d.jsonData); ok {
		name := strings.TrimSuffix(d.Title, filepath.Ext(d.Title))
		a.openWorkbookTab(name+".xlsx", excel.FromTable(name, cols, rows))
	} else {
		a.fail("A table needs an array of records with named fields.")
	}
}

func (a *App) renderJSONView(c *ui.Context, d *TabDoc, p theme.Palette) {
	st := d.Editor
	if st == nil {
		return
	}
	openFind := (d.JSONViewMode == 1 || d.findOpen) && !a.palette.Open && !a.filterFocused && c.Shortcut(ui.Cmd, ui.KeyF)
	if openFind {
		d.JSONViewMode = 0
		d.focusEditor = false
		d.findOpen = false
		st.Run(editor.Find)
	}
	if d.JSONViewMode == 1 && d.JSONTree == nil {
		d.loadTree()
	}
	if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyP) {
		d.findOpen = true
		d.findFocus = true
	}
	ui.Column(c).Grow(1).FillWidth().Children(func() {
		defer d.jsonPathPanel(c, p)
		if d.tools {
			ui.Row(c).FillWidth().Padding(4, 12).Gap(5).Wrap().Children(func() {
				if quiet(c, p, "Query path", "Query path", d.findOpen).Clicked() {
					d.findOpen = !d.findOpen
					d.findFocus = d.findOpen
				}
				if d.JSONValid && !d.jsonLines() && !strings.EqualFold(filepath.Ext(d.filename()), ".jsonc") {
					for _, label := range []string{"Format", "Minify"} {
						if quiet(c, p, label, label, false).Clicked() {
							fn := textdoc.FormatJSON
							if label == "Minify" {
								fn = textdoc.MinifyJSON
							}
							formatted := fn(st.Buffer.String())
							st.Buffer.Edit(editor.Edit{Start: 0, End: st.Buffer.Len(), Text: formatted})
							d.JSONViewMode = 0
							d.focusEditor = true
						}
					}
				}
				if d.tableReady() && a.compact && quiet(c, p, "Convert array", "Open as Sheet", false).Clicked() {
					a.jsonSheet(d)
				}
			})
		}
		if !d.JSONValid {
			b := ui.ButtonBase(c.Key("json-error")).Label("Go to error").FillWidth().Padding(7, 16).Background(p.Danger.Alpha(.06))
			b.Children(func() { ui.Text(c, d.JSONErrMsg).FontSize(12).TextColor(p.Danger) })
			if b.Clicked() {
				d.JSONViewMode = 0
				st.GoTo(editor.Pos{Line: max(0, d.jsonLine-1), Col: max(0, d.jsonCol-1)})
				d.focusEditor = true
			}
		}
		if d.JSONViewMode == 0 || !d.JSONValid {
			st.Theme = syntaxTheme(c, p)
			st.Font = ui.Font{Size: 14}
			st.LineHeight = 1.6
			ui.Column(c).Grow(1).FillWidth().Padding(14, 18, 0, 0).Children(func() {
				v := editor.View(c.Key(d.ID), st).Grow(1).FillWidth()
				if d.focusEditor {
					v.Focus()
					d.focusEditor = false
				}
			})
			return
		}
		if d.jsonTruncated {
			if quiet(c, p, "More nodes", fmt.Sprintf("Showing first %d nodes  ·  Load more", d.jsonLimit), false).Clicked() {
				d.jsonLimit += 3000
				d.loadTree()
			}
		}
		if d.JSONTree == nil {
			ui.Text(c, "No records yet").Margin(20).TextColor(p.TextMuted)
		} else {
			if d.jsonRows == nil {
				d.collectRows(d.JSONTree, 0)
			}
			rows := d.jsonRows
			ui.List(c.Key(pageScrollKey{"json", d.ID}), nil, len(rows)).Grow(1).FillWidth().Rows(func(r ui.ListRow) {
				row := rows[r.Index]
				d.jsonRow(r.Context, row.node, p, row.depth)
			})
		}
		if d.jsonPath != "" {
			if quiet(c, p, "Copy selected path", d.jsonPath, false).Clicked() {
				c.WriteClipboard(d.jsonPath)
				c.Toast("Path copied")
			}
		}
	})
}

func (d *TabDoc) jsonPathPanel(c *ui.Context, p theme.Palette) {
	if d.findOpen {
		findCard(ui.Column(c.Key("json-path")).Absolute().Top(10).Right(12), p).Children(func() {
			ui.Row(c).FillWidth().Gap(3).AlignItems(ui.Center).Children(func() {
				q := ui.TextInput(c.Key("path"), &d.JSONQuery).Label("JSON path").Placeholder("Path, e.g. users.0.name").Grow(1).Width(0)
				if d.findFocus {
					q.Focus()
					d.findFocus = false
				}
				if q.Changed() || q.Submitted() {
					d.updateQuery()
				}
				if quiet(c, p, "Close query", "×", false).Clicked() || c.Shortcut(0, ui.KeyEscape) {
					d.findOpen = false
				}
			})
			if d.JSONQueryOut != "" {
				ui.Scroll(c.Key("query-result")).FillWidth().MaxHeight(112).Padding(6, 8).Background(p.CodeBg).Children(func() {
					ui.Text(c, d.JSONQueryOut).Selectable().Font("monospace").FontSize(13).TextColor(p.Text)
				})
			}
		})
	}
}

type treeRow struct {
	node  *textdoc.JSONNode
	depth int
}

func (d *TabDoc) collectRows(n *textdoc.JSONNode, level int) {
	d.jsonRows = append(d.jsonRows, treeRow{n, level})
	if n.Expanded {
		for _, ch := range n.Children {
			d.collectRows(ch, level+1)
		}
	}
}

func (d *TabDoc) jsonRow(c *ui.Context, n *textdoc.JSONNode, p theme.Palette, level int) {
	b := ui.ButtonBase(c).Height(31).Role(ui.RoleTreeItem).Label(n.Key+"  "+n.Summary).FillWidth().Row().AlignItems(ui.Center).Padding(6, 8, 6, 18+float32(min(9, level))*19).Gap(9).Radius(5)
	if b.Hovered() || n.Path == d.jsonPath {
		b.Background(p.HeaderBg)
	}
	b.Children(func() {
		marker := ""
		if len(n.Children) > 0 {
			marker = "›"
			if n.Expanded {
				marker = "⌄"
			}
		}
		ui.Text(c, marker).Width(10).TextColor(p.TextMuted)
		ui.Text(c, n.Key).MaxWidthPercent(45).FontSize(14).FontWeight(500).TextColor(p.Text).SingleLine()
		color := p.TextMuted
		switch n.Type {
		case gjson.String:
			color = p.SynString
		case gjson.Number:
			color = p.SynNumber
		case gjson.True, gjson.False:
			color = p.SynKeyword
		}
		ui.Text(c, n.Summary).TextColor(color).FontSize(13).SingleLine().Grow(1).Width(0)
	})
	b.ContextMenu(func(m *ui.Menu) {
		if m.Item("Copy path").Chosen() {
			c.WriteClipboard(n.Path)
		}
		if m.Item("Copy value").Chosen() {
			c.WriteClipboard(n.Raw)
		}
	})
	if b.Clicked() {
		d.jsonPath = n.Path
		if len(n.Children) > 0 {
			n.Expanded = !n.Expanded
			d.jsonRows = nil
		}
	}
}
