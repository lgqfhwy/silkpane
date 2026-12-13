// Package pdfview implements a zero-CGO, 0-MB binary overhead PDF viewing engine
// backed by host OS native PDF engines (macOS CoreGraphics/PDFKit via purego,
// Windows WinRT Windows.Data.Pdf, Linux libpoppler-glib via purego) with an
// async LRU GPU bitmap cache.
package pdfview

import (
	"image"
	"sync"

	"github.com/egoist/mygo/ui"
)

// PageSize holds a PDF page's logical dimensions in PDF points (1/72 inch).
type PageSize struct {
	Width  float64
	Height float64
}

// Backend is the platform-native PDF renderer abstraction.
type Backend interface {
	PageCount() int
	PageSize(pageIdx int) PageSize
	RenderPage(pageIdx int, scale float64) (*image.RGBA, error)
	IsLocked() bool
	Unlock(password string) bool
	BackendName() string
	Close() error
}

type cacheKey struct {
	page     int
	scaleInt int // rounded scale*100
}

type cacheEntry struct {
	key    cacheKey
	bitmap *ui.Bitmap
	seq    uint64
}

// Document wraps a platform PDF Backend with an asynchronous LRU GPU bitmap cache.
type Document struct {
	Path      string
	backend   Backend
	mu        sync.Mutex
	cache     map[cacheKey]*cacheEntry
	inflight  map[cacheKey]bool
	seq       uint64
	maxCached int
	onReady   func()
}

// Open opens a PDF file using the host OS native PDF renderer (0 MB binary bloat).
func Open(path string, onReady func()) (*Document, error) {
	b, err := openPlatformBackend(path)
	if err != nil {
		return nil, err
	}
	return &Document{
		Path:      path,
		backend:   b,
		cache:     make(map[cacheKey]*cacheEntry),
		inflight:  make(map[cacheKey]bool),
		maxCached: 12,
		onReady:   onReady,
	}, nil
}

func (d *Document) PageCount() int {
	if d == nil || d.backend == nil {
		return 0
	}
	return d.backend.PageCount()
}

func (d *Document) PageSize(pageIdx int) PageSize {
	if d == nil || d.backend == nil {
		return PageSize{Width: 595, Height: 842}
	}
	return d.backend.PageSize(pageIdx)
}

func (d *Document) IsLocked() bool {
	return d != nil && d.backend != nil && d.backend.IsLocked()
}

func (d *Document) Unlock(password string) bool {
	if d == nil || d.backend == nil {
		return false
	}
	ok := d.backend.Unlock(password)
	if ok {
		d.ClearCache()
	}
	return ok
}

func (d *Document) BackendName() string {
	if d == nil || d.backend == nil {
		return "none"
	}
	return d.backend.BackendName()
}

// RenderSync renders a page synchronously into *image.RGBA (useful for tests & thumbnails).
func (d *Document) RenderSync(pageIdx int, scale float64) (*image.RGBA, error) {
	return d.backend.RenderPage(pageIdx, scale)
}

// GetPageBitmap returns a cached GPU *ui.Bitmap immediately if ready; otherwise schedules
// background rasterization without blocking the 120fps UI thread.
func (d *Document) GetPageBitmap(pageIdx int, scale float64) *ui.Bitmap {
	if d == nil || d.backend == nil || pageIdx < 0 || pageIdx >= d.PageCount() {
		return nil
	}
	if scale < 0.25 {
		scale = 0.25
	}
	if scale > 4.0 {
		scale = 4.0
	}
	key := cacheKey{page: pageIdx, scaleInt: int(scale*100 + 0.5)}

	d.mu.Lock()
	if ent, ok := d.cache[key]; ok {
		d.seq++
		ent.seq = d.seq
		bm := ent.bitmap
		d.mu.Unlock()
		return bm
	}
	// Return any stale-scale bitmap of the same page for smooth zoom transition while re-rendering.
	var fallback *ui.Bitmap
	for k, ent := range d.cache {
		if k.page == pageIdx {
			fallback = ent.bitmap
			break
		}
	}
	if !d.inflight[key] {
		d.inflight[key] = true
		go d.renderAsync(key, scale)
	}
	d.mu.Unlock()
	return fallback
}

func (d *Document) renderAsync(key cacheKey, scale float64) {
	img, err := d.backend.RenderPage(key.page, scale)
	d.mu.Lock()
	delete(d.inflight, key)
	if err == nil && img != nil {
		d.seq++
		d.cache[key] = &cacheEntry{
			key:    key,
			bitmap: ui.NewBitmap(img),
			seq:    d.seq,
		}
		d.evictLocked()
	}
	cb := d.onReady
	d.mu.Unlock()
	if cb != nil {
		cb()
	}
}

func (d *Document) evictLocked() {
	for len(d.cache) > d.maxCached {
		var oldestKey cacheKey
		var oldestSeq uint64 = ^uint64(0)
		for k, e := range d.cache {
			if e.seq < oldestSeq {
				oldestSeq = e.seq
				oldestKey = k
			}
		}
		delete(d.cache, oldestKey)
	}
}

func (d *Document) ClearCache() {
	d.mu.Lock()
	d.cache = make(map[cacheKey]*cacheEntry)
	d.mu.Unlock()
}

func (d *Document) Close() error {
	if d == nil || d.backend == nil {
		return nil
	}
	d.ClearCache()
	return d.backend.Close()
}
