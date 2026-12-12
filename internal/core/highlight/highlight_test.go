package highlight_test

import (
	"testing"

	"github.com/egoist/mygo/ui/editor"
	"github.com/lgqfhwy/my_office/internal/core/highlight"
)

func TestDetectEditorRegistry(t *testing.T) {
	for _, l := range editor.Languages() {
		for _, ext := range l.Extensions {
			if highlight.Detect("sample"+ext) == highlight.LangPlain {
				t.Errorf("missing %s extension %q", l.Name, ext)
			}
		}
		for _, name := range l.Filenames {
			if highlight.Detect("dir/"+name) == highlight.LangPlain {
				t.Errorf("missing %s filename %q", l.Name, name)
			}
		}
	}
	if highlight.Detect("notes.txt") != highlight.LangPlain || highlight.Detect("dir\\Makefile") != highlight.LangCode {
		t.Fatal("incorrect plain text or basename detection")
	}
}

func TestLargeCodeTokens(t *testing.T) {
	for _, tc := range []struct {
		name, line, token string
		kind              highlight.Kind
	}{
		{"file.RS", "pub async fn load() {", "fn", highlight.Keyword},
		{"file.RS", "impl Module {", "impl", highlight.Keyword},
		{"file.py", "double = lambda n: n * 2", "lambda", highlight.Keyword},
		{"file.sql", "cReAtE TABLE items", "cReAtE", highlight.Keyword},
		{"file.sql", "SELECT * FROM a JOIN b", "JOIN", highlight.Keyword},
		{"file.sql", "SELECT 1 -- comment", "-- comment", highlight.Comment},
		{"Dockerfile", "FROM alpine", "FROM", highlight.Keyword},
		{"file.tf", "resource \"worker\" {", "\"worker\"", highlight.String},
		{"file.kt", "private fun load()", "fun", highlight.Keyword},
		{"file.yaml", "ready: true", "true", highlight.Literal},
		{"Makefile", "COUNT = 123", "123", highlight.Number},
	} {
		var scratch [32]highlight.Span
		allocs := testing.AllocsPerRun(100, func() {
			spans := highlight.HighlightLine(highlight.Detect(tc.name), tc.line, scratch[:0])
			end, found := 0, false
			for _, sp := range spans {
				if sp.Start != end || sp.End <= sp.Start || sp.End > len(tc.line) {
					t.Fatalf("invalid span in %s: %+v", tc.name, sp)
				}
				end = sp.End
				if sp.Kind == tc.kind && tc.line[sp.Start:sp.End] == tc.token {
					found = true
				}
			}
			if !found || end != len(tc.line) {
				t.Fatalf("%s: missing %q or truncated spans %v", tc.name, tc.token, spans)
			}
		})
		if allocs != 0 {
			t.Errorf("%s: %g allocations per highlighted line", tc.name, allocs)
		}
	}
}
