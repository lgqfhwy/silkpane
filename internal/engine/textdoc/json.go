package textdoc

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/tidwall/gjson"
	"github.com/tidwall/pretty"
)

// JSONNode represents a node in the collapsible JSON Tree View.
type JSONNode struct {
	Raw       string
	Truncated bool
	Key       string
	Path      string
	Summary   string
	Value     string
	Type      gjson.Type
	Expanded  bool
	Children  []*JSONNode
}

// FormatJSON pretty-prints JSON with 2-space indentation using zero-reflection tidwall/pretty.
func FormatJSON(src string) string {
	if strings.TrimSpace(src) == "" {
		return src
	}
	return string(pretty.Pretty([]byte(src)))
}

// MinifyJSON compacts JSON into a single line using tidwall/pretty.
func MinifyJSON(src string) string {
	if strings.TrimSpace(src) == "" {
		return src
	}
	return string(pretty.Ugly([]byte(src)))
}

// QueryJSON evaluates a gjson path (e.g. "users.#.name" or "items.0.price").
func QueryJSON(src, path string) (string, bool) {
	if strings.TrimSpace(path) == "" {
		return "", false
	}
	res := gjson.Get(src, path)
	if !res.Exists() {
		return "", false
	}
	if res.IsArray() || res.IsObject() {
		return string(pretty.Pretty([]byte(res.Raw))), true
	}
	return res.String(), true
}

// ValidateJSON checks JSON syntax and returns exact 1-based line and column on error.
func ValidateJSON(src string) (ok bool, line, col int, msg string) {
	trimmed := strings.TrimSpace(src)
	if trimmed == "" {
		return true, 0, 0, ""
	}
	if gjson.Valid(trimmed) {
		return true, 0, 0, ""
	}
	var sink any
	err := json.Unmarshal([]byte(src), &sink)
	if err == nil {
		return true, 0, 0, ""
	}
	if se, ok := err.(*json.SyntaxError); ok {
		l, c := offsetToLineCol(src, int(se.Offset))
		return false, l, c, se.Error()
	}
	return false, 1, 1, err.Error()
}

func offsetToLineCol(s string, off int) (line, col int) {
	line, col = 1, 1
	if off > len(s) {
		off = len(s)
	}
	for i := 0; i < off-1; i++ {
		if s[i] == '\n' {
			line++
			col = 1
		} else {
			col++
		}
	}
	return line, col
}

// BuildJSONTree parses JSON via gjson into a bounded interactive tree model.
func BuildJSONTree(src string, maxNodes int) *JSONNode {
	if maxNodes <= 0 {
		maxNodes = 4000
	}
	res := gjson.Parse(src)
	count := 0
	return buildNode("$", "$", res, 0, &count, maxNodes)
}

func buildNode(key, path string, r gjson.Result, depth int, count *int, maxNodes int) *JSONNode {
	*count++
	node := &JSONNode{
		Key:      key,
		Raw:      r.Raw,
		Path:     path,
		Type:     r.Type,
		Expanded: depth < 2,
	}
	switch {
	case r.IsObject():
		var children []*JSONNode
		r.ForEach(func(k, v gjson.Result) bool {
			if *count >= maxNodes {
				node.Truncated = true
				return false
			}
			ks := k.String()
			component := gjson.Escape(ks)
			cp := path + "." + component
			if path == "$" {
				cp = component
			}
			children = append(children, buildNode(ks, cp, v, depth+1, count, maxNodes))
			return true
		})
		node.Children = children
		for _, child := range children {
			if child.Truncated {
				node.Truncated = true
			}
		}
		node.Summary = fmt.Sprintf("{%d keys}", len(children))
	case r.IsArray():
		var children []*JSONNode
		idx := 0
		r.ForEach(func(_, v gjson.Result) bool {
			if *count >= maxNodes {
				node.Truncated = true
				return false
			}
			ks := fmt.Sprintf("[%d]", idx)
			cp := fmt.Sprintf("%s.%d", path, idx)
			if path == "$" {
				cp = fmt.Sprintf("%d", idx)
			}
			children = append(children, buildNode(ks, cp, v, depth+1, count, maxNodes))
			idx++
			return true
		})
		node.Children = children
		for _, child := range children {
			if child.Truncated {
				node.Truncated = true
			}
		}
		node.Summary = fmt.Sprintf("[%d items]", len(children))
	case r.Type == gjson.String:
		node.Value = fmt.Sprintf("%q", r.String())
		node.Summary = node.Value
	default:
		node.Value = r.Raw
		node.Summary = r.Raw
	}
	return node
}

// JSONArrayToTable converts a top-level JSON array of objects into tabular headers + rows
// for 1-click opening inside the Excel Grid engine.
func JSONArrayToTable(src string) (headers []string, rows [][]string, ok bool) {
	root := gjson.Parse(src)
	if !root.IsArray() {
		return nil, nil, false
	}
	keySet := map[string]bool{}
	valid := true
	var objs []gjson.Result
	root.ForEach(func(_, item gjson.Result) bool {
		if !item.IsObject() {
			valid = false
			return false
		}
		objs = append(objs, item)
		item.ForEach(func(k, _ gjson.Result) bool {
			keySet[k.String()] = true
			return true
		})
		return true
	})
	if !valid || len(objs) == 0 || len(keySet) == 0 {
		return nil, nil, false
	}
	headers = make([]string, 0, len(keySet))
	for k := range keySet {
		headers = append(headers, k)
	}
	sort.Strings(headers)
	rows = make([][]string, 0, len(objs))
	for _, obj := range objs {
		row := make([]string, len(headers))
		obj.ForEach(func(k, v gjson.Result) bool {
			i := sort.SearchStrings(headers, k.String())
			row[i] = v.String()
			return true
		})
		rows = append(rows, row)
	}
	return headers, rows, true
}
