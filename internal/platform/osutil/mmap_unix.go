//go:build darwin || linux || freebsd || netbsd || openbsd

package osutil

import (
	"os"
	"syscall"
)

// MappedFile holds a read-only memory-mapped file region with zero CGO.
type MappedFile struct {
	data   []byte
	mapped bool
}

// OpenMapped maps path into virtual memory for O(1) zero-copy random access.
// Empty files return an empty MappedFile without calling mmap.
func OpenMapped(path string) (*MappedFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	size := info.Size()
	if size == 0 {
		return &MappedFile{}, nil
	}
	data, err := syscall.Mmap(int(f.Fd()), 0, int(size), syscall.PROT_READ, syscall.MAP_SHARED)
	if err != nil {
		// Graceful fallback to normal read if filesystem does not support mmap.
		b, rerr := os.ReadFile(path)
		if rerr != nil {
			return nil, err
		}
		return &MappedFile{data: b}, nil
	}
	return &MappedFile{data: data, mapped: true}, nil
}

// Bytes returns the backing read-only byte slice.
func (m *MappedFile) Bytes() []byte {
	if m == nil {
		return nil
	}
	return m.data
}

// Close unmaps the memory region.
func (m *MappedFile) Close() error {
	if m == nil || !m.mapped || len(m.data) == 0 {
		return nil
	}
	err := syscall.Munmap(m.data)
	m.data = nil
	m.mapped = false
	return err
}
