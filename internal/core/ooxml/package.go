// Package ooxml implements a lossless round-trip OPC (Open Packaging Conventions)
// ZIP container for .docx, .xlsx, and .pptx files using only the Go standard library.
//
// Untouched parts (embedded media, SmartArt, comments, custom XML, macros, themes)
// are copied raw from the source ZIP without decompression or recompression.
package ooxml

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"sort"

	"github.com/lgqfhwy/silkpane/internal/platform/osutil"
)

// Package represents an open OOXML OPC container with copy-on-write part overlays.
type Package struct {
	files    map[string]*zip.File // immutable directory shared by forks
	overlays map[string][]byte    // modified or added parts
	deleted  map[string]bool      // removed parts
	order    []*zip.File          // deterministic part order from original archive
}

// NewPackage creates an empty in-memory OOXML package.
func NewPackage() *Package {
	return &Package{
		overlays: make(map[string][]byte),
		deleted:  make(map[string]bool),
	}
}

// Open opens an OOXML file (.docx / .pptx / .xlsx) for lossless round-trip editing.
func Open(path string) (*Package, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return OpenBytes(b)
}

// OpenBytes opens an OOXML archive from an in-memory byte slice.
func OpenBytes(data []byte) (*Package, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("ooxml: invalid zip container: %w", err)
	}
	// Keep every entry in archive order for lossless copies. As before,
	// a lookup of a duplicate name returns the first entry.
	files := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		if files[f.Name] == nil {
			files[f.Name] = f
		}
	}
	return &Package{
		files:    files,
		overlays: make(map[string][]byte),
		deleted:  make(map[string]bool),
		order:    zr.File,
	}, nil
}

// ReadPart reads a named OPC part (e.g. "word/document.xml"), checking modified overlays first.
func (p *Package) ReadPart(name string) ([]byte, error) {
	return p.ReadPartLimit(name, ^uint64(0))
}

// ReadPartLimit rejects large parts before allocating their uncompressed data.
// archive/zip also checks the stream against its stated uncompressed length.
func (p *Package) ReadPartLimit(name string, limit uint64) ([]byte, error) {
	if p.deleted[name] {
		return nil, os.ErrNotExist
	}
	if b, ok := p.overlays[name]; ok {
		if uint64(len(b)) > limit {
			return nil, fmt.Errorf("part exceeds %d bytes", limit)
		}
		return b, nil
	}
	f := p.files[name]
	if f == nil {
		return nil, os.ErrNotExist
	}
	if f.UncompressedSize64 > limit {
		return nil, fmt.Errorf("part exceeds %d bytes", limit)
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(rc)
}

// HasPart reports whether a part exists in the package.
func (p *Package) HasPart(name string) bool {
	if p.deleted[name] {
		return false
	}
	if _, ok := p.overlays[name]; ok {
		return true
	}
	return p.files[name] != nil
}

// ListParts returns all live part names in the package.
func (p *Package) ListParts() []string {
	out := make([]string, 0, len(p.order)+len(p.overlays))
	for _, f := range p.order {
		name := f.Name
		if !p.deleted[name] {
			out = append(out, name)
		}
	}
	extra := make([]string, 0, len(p.overlays))
	for name := range p.overlays {
		if p.files[name] == nil && !p.deleted[name] {
			extra = append(extra, name)
		}
	}
	sort.Strings(extra)
	return append(out, extra...)
}

// SetPart stages a modified or new OPC part in the overlay layer.
func (p *Package) SetPart(name string, data []byte) {
	delete(p.deleted, name)
	cp := make([]byte, len(data))
	copy(cp, data)
	p.overlays[name] = cp
}

// DeletePart marks a part for removal on save.
func (p *Package) DeletePart(name string) {
	delete(p.overlays, name)
	p.deleted[name] = true
}

// Bytes serializes the package into a ZIP byte buffer, copying untouched parts raw
// via zip.Writer.Copy so unmodified media and unknown XML stay byte-for-byte intact.
func (p *Package) Bytes() ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	for _, f := range p.order {
		if p.deleted[f.Name] {
			continue
		}
		if data, modified := p.overlays[f.Name]; modified {
			w, err := zw.Create(f.Name)
			if err != nil {
				return nil, err
			}
			if _, err := w.Write(data); err != nil {
				return nil, err
			}
		} else {
			// Zero-recompression lossless copy of untouched OPC parts!
			if err := zw.Copy(f); err != nil {
				return nil, err
			}
		}
	}

	extra := make([]string, 0, len(p.overlays))
	for name := range p.overlays {
		if p.files[name] == nil && !p.deleted[name] {
			extra = append(extra, name)
		}
	}
	sort.Strings(extra)
	for _, name := range extra {
		w, err := zw.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(p.overlays[name]); err != nil {
			return nil, err
		}
	}

	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Save writes the package atomically to path.
func (p *Package) Save(path string) error {
	b, err := p.Bytes()
	if err != nil {
		return err
	}
	return osutil.WriteFileAtomic(path, b, 0o644)
}

// Fork creates an independent staging area sharing the immutable original ZIP and part data.
func (p *Package) Fork() *Package {
	q := NewPackage()
	q.files, q.order = p.files, p.order
	for k, v := range p.overlays {
		q.overlays[k] = v
	}
	for k, v := range p.deleted {
		q.deleted[k] = v
	}
	return q
}
