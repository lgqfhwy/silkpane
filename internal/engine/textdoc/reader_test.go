package textdoc

import "testing"

func TestJSONLiteralKeys(t *testing.T) {
	src := `[{"a.b":"literal","a":{"b":"nested"}}]`
	tree := BuildJSONTree(src, 10)
	if value, ok := QueryJSON(src, tree.Children[0].Children[0].Path); !ok || value != "literal" {
		t.Fatal(value, ok)
	}
	if h, r, ok := JSONArrayToTable(src); !ok || h[1] != "a.b" || r[0][1] != "literal" {
		t.Fatal(h, r, ok)
	}
	if _, _, ok := JSONArrayToTable(`[{"a":1},2]`); ok {
		t.Fatal("mixed data silently lost a row")
	}
}
