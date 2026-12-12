//go:build linux

package pdfview

import (
	"fmt"
	"image"
	"net/url"
	"path/filepath"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

var (
	popOnce sync.Once
	popErr  error
	popAPI  struct {
		docNewFromFile  func(uri *byte, password *byte, gerr uintptr) uintptr
		docGetNPages    func(doc uintptr) int32
		docGetPage      func(doc uintptr, idx int32) uintptr
		pageGetSize     func(page uintptr, w *float64, h *float64)
		pageRender      func(page uintptr, cairoCtx uintptr)
		gObjectUnref    func(obj uintptr)
		cairoImgCreate  func(data unsafe.Pointer, format int32, w, h, stride int32) uintptr
		cairoCreate     func(surface uintptr) uintptr
		cairoScale      func(cr uintptr, sx, sy float64)
		cairoSetRGB     func(cr uintptr, r, g, b float64)
		cairoPaint      func(cr uintptr)
		cairoDestroy    func(cr uintptr)
		cairoSurfFlush  func(surface uintptr)
		cairoSurfDestr  func(surface uintptr)
	}
)

func initLinuxPoppler() error {
	popOnce.Do(func() {
		pop, err := purego.Dlopen("libpoppler-glib.so.8", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			popErr = fmt.Errorf("pdfview: libpoppler-glib.so.8 not found on host (%w); install poppler-glib", err)
			return
		}
		cairo, err := purego.Dlopen("libcairo.so.2", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			popErr = fmt.Errorf("pdfview: libcairo.so.2 not found: %w", err)
			return
		}
		gobj, err := purego.Dlopen("libgobject-2.0.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			popErr = fmt.Errorf("pdfview: libgobject-2.0.so.0 not found: %w", err)
			return
		}
		bind := func(lib uintptr, fn any, name string) {
			if popErr != nil {
				return
			}
			sym, err := purego.Dlsym(lib, name)
			if err != nil || sym == 0 {
				popErr = fmt.Errorf("pdfview: missing symbol %s", name)
				return
			}
			purego.RegisterFunc(fn, sym)
		}
		bind(pop, &popAPI.docNewFromFile, "poppler_document_new_from_file")
		bind(pop, &popAPI.docGetNPages, "poppler_document_get_n_pages")
		bind(pop, &popAPI.docGetPage, "poppler_document_get_page")
		bind(pop, &popAPI.pageGetSize, "poppler_page_get_size")
		bind(pop, &popAPI.pageRender, "poppler_page_render")
		bind(gobj, &popAPI.gObjectUnref, "g_object_unref")
		bind(cairo, &popAPI.cairoImgCreate, "cairo_image_surface_create_for_data")
		bind(cairo, &popAPI.cairoCreate, "cairo_create")
		bind(cairo, &popAPI.cairoScale, "cairo_scale")
		bind(cairo, &popAPI.cairoSetRGB, "cairo_set_source_rgb")
		bind(cairo, &popAPI.cairoPaint, "cairo_paint")
		bind(cairo, &popAPI.cairoDestroy, "cairo_destroy")
		bind(cairo, &popAPI.cairoSurfFlush, "cairo_surface_flush")
		bind(cairo, &popAPI.cairoSurfDestr, "cairo_surface_destroy")
	})
	return popErr
}

type linuxPDFBackend struct {
	mu    sync.Mutex
	doc   uintptr
	pages int
	sizes []PageSize
}

func openPlatformBackend(path string) (Backend, error) {
	if err := initLinuxPoppler(); err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	uri := "file://" + (&url.URL{Path: abs}).EscapedPath()
	uriBytes := append([]byte(uri), 0)
	doc := popAPI.docNewFromFile(&uriBytes[0], nil, 0)
	if doc == 0 {
		return nil, fmt.Errorf("pdfview: poppler failed to open %s", path)
	}
	n := int(popAPI.docGetNPages(doc))
	sizes := make([]PageSize, n)
	for i := 0; i < n; i++ {
		pg := popAPI.docGetPage(doc, int32(i))
		if pg != 0 {
			var w, h float64
			popAPI.pageGetSize(pg, &w, &h)
			popAPI.gObjectUnref(pg)
			if w > 0 && h > 0 {
				sizes[i] = PageSize{Width: w, Height: h}
				continue
			}
		}
		sizes[i] = PageSize{Width: 595, Height: 842}
	}
	return &linuxPDFBackend{doc: doc, pages: n, sizes: sizes}, nil
}

func (b *linuxPDFBackend) BackendName() string { return "Linux Poppler (0 MB)" }
func (b *linuxPDFBackend) PageCount() int      { return b.pages }
func (b *linuxPDFBackend) IsLocked() bool      { return false }
func (b *linuxPDFBackend) Unlock(string) bool  { return false }

func (b *linuxPDFBackend) PageSize(pageIdx int) PageSize {
	if pageIdx < 0 || pageIdx >= len(b.sizes) {
		return PageSize{Width: 595, Height: 842}
	}
	return b.sizes[pageIdx]
}

func (b *linuxPDFBackend) RenderPage(pageIdx int, scale float64) (*image.RGBA, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.doc == 0 || pageIdx < 0 || pageIdx >= b.pages {
		return nil, fmt.Errorf("pdfview: page %d out of range", pageIdx)
	}
	pg := popAPI.docGetPage(b.doc, int32(pageIdx))
	if pg == 0 {
		return nil, fmt.Errorf("pdfview: nil page %d", pageIdx)
	}
	defer popAPI.gObjectUnref(pg)

	sz := b.PageSize(pageIdx)
	w := max(1, int(sz.Width*scale+0.5))
	h := max(1, int(sz.Height*scale+0.5))
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	// CAIRO_FORMAT_ARGB32 = 0 (BGRA on little-endian); convert to RGBA after flush.
	surf := popAPI.cairoImgCreate(unsafe.Pointer(&img.Pix[0]), 0, int32(w), int32(h), int32(img.Stride))
	cr := popAPI.cairoCreate(surf)
	popAPI.cairoSetRGB(cr, 1, 1, 1)
	popAPI.cairoPaint(cr)
	popAPI.cairoScale(cr, scale, scale)
	popAPI.pageRender(pg, cr)
	popAPI.cairoSurfFlush(surf)
	popAPI.cairoDestroy(cr)
	popAPI.cairoSurfDestr(surf)

	// Swap B and R channels from Cairo BGRA to Go RGBA.
	for i := 0; i+3 < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+2] = img.Pix[i+2], img.Pix[i]
		img.Pix[i+3] = 255
	}
	return img, nil
}

func (b *linuxPDFBackend) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.doc != 0 {
		popAPI.gObjectUnref(b.doc)
		b.doc = 0
	}
	return nil
}
