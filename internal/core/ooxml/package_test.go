package ooxml

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"os"
	"slices"
	"testing"
)

func archiveForTest(t testing.TB, names []string) *Package {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for i, name := range names {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = fmt.Fprintf(w, "payload-%d", i); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	p, err := OpenBytes(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPartLookupAndFork(t *testing.T) {
	names := []string{"a", "b", "a", "unknown.bin"}
	p := archiveForTest(t, names)
	check := func(p *Package, name, want string) {
		t.Helper()
		if !p.HasPart(name) {
			t.Fatalf("missing %s", name)
		}
		b, err := p.ReadPartLimit(name, uint64(len(want)))
		if err != nil || string(b) != want {
			t.Fatalf("%s: %q, %v", name, b, err)
		}
		if _, err := p.ReadPartLimit(name, uint64(len(want)-1)); err == nil {
			t.Fatal("read past size limit", name)
		}
	}
	check(p, "a", "payload-0")
	q := p.Fork()
	q.DeletePart("b")
	q.SetPart("a", []byte("new"))
	q.SetPart("extra", []byte("staged"))
	check(q, "a", "new")
	check(q, "unknown.bin", "payload-3")
	check(p, "a", "payload-0")
	check(p, "b", "payload-1")
	if p.HasPart("extra") || q.HasPart("b") {
		t.Fatal("fork overlays leaked")
	}
	if _, err := q.ReadPart("b"); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	raw, err := q.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	saved, err := OpenBytes(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(saved.ListParts(), []string{"a", "a", "unknown.bin", "extra"}) {
		t.Fatal(saved.ListParts())
	}
	check(saved, "a", "new")
	check(saved, "unknown.bin", "payload-3")
	check(saved, "extra", "staged")
}

func BenchmarkReadPart(b *testing.B) {
	names := make([]string, 800)
	for i := range names {
		names[i] = fmt.Sprintf("ppt/slides/slide%d.xml", i)
	}
	p := archiveForTest(b, names)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := p.ReadPart(names[799]); err != nil {
			b.Fatal(err)
		}
	}
}
