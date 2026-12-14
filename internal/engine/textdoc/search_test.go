package textdoc

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func searchFixture(t testing.TB, text, encoding string) *LargeTextIndex {
	t.Helper()
	data, err := Encode([]byte(text), encoding)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "fixture.log")
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	idx, err := OpenLargeText(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { idx.Close() })
	return idx
}

func TestSearchContext(t *testing.T) {
	for _, enc := range []string{"UTF-8", "GB18030"} {
		idx := searchFixture(t, "first INFO\r\n第二行 info\nHELLO WORLD\n\n"+strings.Repeat("x", 70000)+"Info", enc)
		for _, tc := range []struct {
			query string
			limit int
			want  []int
		}{
			{"info", 2, []int{0, 1}}, {"infO", 3, []int{0, 1, 4}}, {"二行", 10, []int{1}}, {"hello world", 10, []int{2}},
			{"", 9, nil}, {"INFO", 0, nil}, {"absent", 3, nil},
		} {
			if hit := idx.Search(tc.query, tc.limit); !slices.Equal(hit, tc.want) {
				t.Errorf("%s: %s got %v", enc, tc.query, hit)
			}
		}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if idx.SearchContext(ctx, "INFO", 3) != nil {
			t.Fatal("canceled search returned hits")
		}
		if err := idx.Close(); err != nil {
			t.Fatal(err)
		}
		if idx.Search("INFO", 3) != nil {
			t.Fatal("read from a closed mapping")
		}
	}
}

func BenchmarkLargeTextMiss(b *testing.B) {
	idx := searchFixture(b, strings.Repeat("2026-12-09 21:30:00 INFO silkpane fast swar line scanner test payload\n", 100000), "UTF-8")
	b.SetBytes(idx.FileSize())
	b.ReportAllocs()
	for b.Loop() {
		idx.Search("absent", 201)
	}
}

func TestSearchChunkBoundaries(t *testing.T) {
	for _, enc := range []string{"UTF-8", "GB18030"} {
		s := "中文\n" + strings.Repeat("x", searchChunk-2) + "INFO\n" +
			strings.Repeat("x", searchChunk-1) + "中文 End\n" +
			strings.Repeat("x", 3*searchChunk) + "!"
		idx := searchFixture(t, s, enc)
		for i, q := range []string{"xINFO", "x中文 e", strings.Repeat("x", searchChunk+1) + "!"} {
			if got := idx.Search(q, 10); !slices.Equal(got, []int{i + 1}) {
				t.Fatalf("%s query %d got %v", enc, i, got)
			}
		}
	}
	match := lineMatcher{query: []byte("xkelvin")}
	raw := []byte(strings.Repeat("x", 32*searchChunk-2) + "KELVIN")
	if !match.contains(t.Context(), raw, false) || cap(match.folded) > 3*searchChunk {
		t.Fatalf("lost UTF-8 match or unbounded scratch space: %d", cap(match.folded))
	}
}
