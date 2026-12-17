//go:build !darwin && !linux

package pdfview

import (
	"fmt"
	"image"
)

type fallbackPDFBackend struct {
	path string
}

func openPlatformBackend(path string) (Backend, error) {
	return nil, fmt.Errorf("PDF viewing is unavailable on Windows in this preview (%s)", path)
}

func (b *fallbackPDFBackend) BackendName() string                     { return "OS PDF Backend" }
func (b *fallbackPDFBackend) PageCount() int                          { return 0 }
func (b *fallbackPDFBackend) PageSize(int) PageSize                   { return PageSize{595, 842} }
func (b *fallbackPDFBackend) RenderPage(int, float64) (*image.RGBA, error) { return nil, nil }
func (b *fallbackPDFBackend) IsLocked() bool                          { return false }
func (b *fallbackPDFBackend) Unlock(string) bool                      { return false }
func (b *fallbackPDFBackend) Close() error                            { return nil }
