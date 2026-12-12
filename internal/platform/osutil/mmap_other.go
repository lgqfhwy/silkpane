//go:build !darwin && !linux && !freebsd && !netbsd && !openbsd

package osutil

import "os"

// MappedFile holds a read-only file buffer on platforms without POSIX mmap.
type MappedFile struct {
	data []byte
}

func OpenMapped(path string) (*MappedFile, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return &MappedFile{data: b}, nil
}

func (m *MappedFile) Bytes() []byte {
	if m == nil {
		return nil
	}
	return m.data
}

func (m *MappedFile) Close() error {
	if m != nil {
		m.data = nil
	}
	return nil
}
