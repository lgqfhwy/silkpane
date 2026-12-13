package markdown

import (
	"strings"
	"testing"
)

func TestPreviewOutlineAndExport(t *testing.T) {
	src := "# First **brief**\n\nA [link](https://example.org) with `code`.\n\nSection\n---\n\n~~~sh\n# not a heading\n~~~\n\n3. Alpha\n4. Beta\n\n| Name | Amount |\n| --- | --- |\n| A | 25 |\n\n> Quote"
	heads := ExtractOutline(src)
	if len(heads) != 2 || heads[0].Text != "First brief" || heads[1] != (Heading{Level: 2, Text: "Section", Line: 4}) {
		t.Fatalf("outline: %+v", heads)
	}
	blocks := ToExportBlocks(src)
	if len(blocks) != 8 || blocks[0].Heading != 1 || !blocks[0].Bold || blocks[1].Text != "A link with code." || !blocks[3].Code || blocks[3].Text != "# not a heading" || blocks[4].List != "3." || blocks[5].Text != "Beta" || len(blocks[6].Table) != 2 || blocks[6].Table[1][1] != "25" || !blocks[7].Quote {
		t.Fatalf("export: %+v", blocks)
	}
	page, err := ToHTML("Preview", src)
	if err != nil || !strings.Contains(page, "<table>") {
		t.Fatalf("HTML: %v, %s", err, page)
	}
}
