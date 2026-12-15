//go:build darwin

package pdfview

import (
	"errors"
	"fmt"
	"image"
	"math"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

type cgRect struct{ x, y, w, h float64 }

const (
	cgPDFMediaBox                = 0
	cgImageAlphaPremultipliedLst = 1
	cgBitmapByteOrder32Big       = 4 << 12
)

var (
	cgOnce sync.Once
	cgErr  error
	cgAPI  struct {
		cfRelease                     func(obj uintptr)
		cfURLCreateFromFileSystemRep  func(alloc uintptr, buf *byte, bufLen int, isDir bool) uintptr
		cgColorSpaceCreateDeviceRGB   func() uintptr
		cgColorSpaceRelease           func(space uintptr)
		cgPDFDocumentCreateWithURL    func(url uintptr) uintptr
		cgPDFDocumentRelease          func(doc uintptr)
		cgPDFDocumentGetNumberOfPages func(doc uintptr) uintptr
		cgPDFDocumentGetPage          func(doc uintptr, pageNumber uintptr) uintptr
		cgPDFDocumentIsEncrypted      func(doc uintptr) bool
		cgPDFDocumentIsUnlocked       func(doc uintptr) bool
		cgPDFDocumentUnlockPassword   func(doc uintptr, password *byte) bool
		cgPDFPageGetRotationAngle     func(uintptr) int32
		cgContextRotateCTM            func(uintptr, float64)
		cgPDFPageGetBoxRect           func(page uintptr, box int32) cgRect
		cgBitmapContextCreate         func(data unsafe.Pointer, w, h, bitsPerComponent, bytesPerRow int, space uintptr, info uint32) uintptr
		cgContextRelease              func(ctx uintptr)
		cgContextSetRGBFillColor      func(ctx uintptr, r, g, b, a float64)
		cgContextFillRect             func(ctx uintptr, rect cgRect)
		cgContextScaleCTM             func(ctx uintptr, sx, sy float64)
		cgContextTranslateCTM         func(ctx uintptr, tx, ty float64)
		cgContextSetInterpolationQual func(ctx uintptr, quality int32)
		cgContextDrawPDFPage          func(ctx uintptr, page uintptr)
	}
)

func initDarwinPDF() error {
	cgOnce.Do(func() {
		cf, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			cgErr = fmt.Errorf("pdfview: dlopen CoreFoundation: %w", err)
			return
		}
		cg, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			cgErr = fmt.Errorf("pdfview: dlopen CoreGraphics: %w", err)
			return
		}
		bind := func(lib uintptr, fn any, name string) {
			if cgErr != nil {
				return
			}
			sym, err := purego.Dlsym(lib, name)
			if err != nil || sym == 0 {
				cgErr = fmt.Errorf("pdfview: missing symbol %s", name)
				return
			}
			purego.RegisterFunc(fn, sym)
		}
		bind(cf, &cgAPI.cfRelease, "CFRelease")
		bind(cf, &cgAPI.cfURLCreateFromFileSystemRep, "CFURLCreateFromFileSystemRepresentation")
		bind(cg, &cgAPI.cgColorSpaceCreateDeviceRGB, "CGColorSpaceCreateDeviceRGB")
		bind(cg, &cgAPI.cgColorSpaceRelease, "CGColorSpaceRelease")
		bind(cg, &cgAPI.cgPDFDocumentCreateWithURL, "CGPDFDocumentCreateWithURL")
		bind(cg, &cgAPI.cgPDFDocumentRelease, "CGPDFDocumentRelease")
		bind(cg, &cgAPI.cgPDFDocumentGetNumberOfPages, "CGPDFDocumentGetNumberOfPages")
		bind(cg, &cgAPI.cgPDFDocumentGetPage, "CGPDFDocumentGetPage")
		bind(cg, &cgAPI.cgPDFDocumentIsEncrypted, "CGPDFDocumentIsEncrypted")
		bind(cg, &cgAPI.cgPDFDocumentIsUnlocked, "CGPDFDocumentIsUnlocked")
		bind(cg, &cgAPI.cgPDFDocumentUnlockPassword, "CGPDFDocumentUnlockWithPassword")
		bind(cg, &cgAPI.cgPDFPageGetRotationAngle, "CGPDFPageGetRotationAngle")
		bind(cg, &cgAPI.cgContextRotateCTM, "CGContextRotateCTM")
		bind(cg, &cgAPI.cgPDFPageGetBoxRect, "CGPDFPageGetBoxRect")
		bind(cg, &cgAPI.cgBitmapContextCreate, "CGBitmapContextCreate")
		bind(cg, &cgAPI.cgContextRelease, "CGContextRelease")
		bind(cg, &cgAPI.cgContextSetRGBFillColor, "CGContextSetRGBFillColor")
		bind(cg, &cgAPI.cgContextFillRect, "CGContextFillRect")
		bind(cg, &cgAPI.cgContextScaleCTM, "CGContextScaleCTM")
		bind(cg, &cgAPI.cgContextTranslateCTM, "CGContextTranslateCTM")
		bind(cg, &cgAPI.cgContextSetInterpolationQual, "CGContextSetInterpolationQuality")
		bind(cg, &cgAPI.cgContextDrawPDFPage, "CGContextDrawPDFPage")
	})
	return cgErr
}

type darwinPDFBackend struct {
	mu    sync.Mutex
	doc   uintptr
	pages int
	sizes []PageSize
}

func openPlatformBackend(path string) (Backend, error) {
	if err := initDarwinPDF(); err != nil {
		return nil, err
	}
	if path == "" {
		return nil, errors.New("pdfview: empty file path")
	}
	b := []byte(path)
	url := cgAPI.cfURLCreateFromFileSystemRep(0, &b[0], len(b), false)
	if url == 0 {
		return nil, fmt.Errorf("pdfview: failed to create CFURL for %s", path)
	}
	defer cgAPI.cfRelease(url)

	doc := cgAPI.cgPDFDocumentCreateWithURL(url)
	if doc == 0 {
		return nil, fmt.Errorf("pdfview: CoreGraphics could not open %s", path)
	}
	n := int(cgAPI.cgPDFDocumentGetNumberOfPages(doc))
	sizes := make([]PageSize, n)
	for i := 0; i < n; i++ {
		page := cgAPI.cgPDFDocumentGetPage(doc, uintptr(i+1))
		if page != 0 {
			box := cgAPI.cgPDFPageGetBoxRect(page, cgPDFMediaBox)
			if box.w > 0 && box.h > 0 {
				if cgAPI.cgPDFPageGetRotationAngle(page)%180 != 0 {
					box.w, box.h = box.h, box.w
				}
				sizes[i] = PageSize{Width: box.w, Height: box.h}
				continue
			}
		}
		sizes[i] = PageSize{Width: 595, Height: 842}
	}
	return &darwinPDFBackend{
		doc:   doc,
		pages: n,
		sizes: sizes,
	}, nil
}

func (b *darwinPDFBackend) BackendName() string { return "macOS CoreGraphics (0 MB)" }

func (b *darwinPDFBackend) PageCount() int { return b.pages }

func (b *darwinPDFBackend) PageSize(pageIdx int) PageSize {
	if pageIdx < 0 || pageIdx >= len(b.sizes) {
		return PageSize{Width: 595, Height: 842}
	}
	return b.sizes[pageIdx]
}

func (b *darwinPDFBackend) IsLocked() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.doc == 0 {
		return false
	}
	return cgAPI.cgPDFDocumentIsEncrypted(b.doc) && !cgAPI.cgPDFDocumentIsUnlocked(b.doc)
}

func (b *darwinPDFBackend) Unlock(password string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.doc == 0 {
		return false
	}
	cstr := append([]byte(password), 0)
	return cgAPI.cgPDFDocumentUnlockPassword(b.doc, &cstr[0])
}

func (b *darwinPDFBackend) RenderPage(pageIdx int, scale float64) (*image.RGBA, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.doc == 0 || pageIdx < 0 || pageIdx >= b.pages {
		return nil, fmt.Errorf("pdfview: page %d out of range", pageIdx)
	}
	page := cgAPI.cgPDFDocumentGetPage(b.doc, uintptr(pageIdx+1))
	if page == 0 {
		return nil, fmt.Errorf("pdfview: nil page %d", pageIdx)
	}
	box := cgAPI.cgPDFPageGetBoxRect(page, cgPDFMediaBox)
	if box.w <= 0 || box.h <= 0 {
		box = cgRect{w: 595, h: 842}
	}
	// Cap the raster buffer after accounting for the page's intrinsic rotation.
	size := b.sizes[pageIdx]
	scale = min(scale, 4096/max(size.Width, size.Height))
	w := max(1, int(size.Width*scale+0.5))
	h := max(1, int(size.Height*scale+0.5))

	img := image.NewRGBA(image.Rect(0, 0, w, h))
	cs := cgAPI.cgColorSpaceCreateDeviceRGB()
	if cs == 0 {
		return nil, errors.New("pdfview: CGColorSpaceCreateDeviceRGB failed")
	}
	defer cgAPI.cgColorSpaceRelease(cs)

	// Premultiplied RGBA 32-bit big-endian matches Go's image.RGBA byte layout [R, G, B, A].
	bitmapInfo := uint32(cgImageAlphaPremultipliedLst | cgBitmapByteOrder32Big)
	ctx := cgAPI.cgBitmapContextCreate(unsafe.Pointer(&img.Pix[0]), w, h, 8, img.Stride, cs, bitmapInfo)
	if ctx == 0 {
		return nil, errors.New("pdfview: CGBitmapContextCreate failed")
	}
	defer cgAPI.cgContextRelease(ctx)

	// Fill crisp white page background.
	cgAPI.cgContextSetRGBFillColor(ctx, 1, 1, 1, 1)
	cgAPI.cgContextFillRect(ctx, cgRect{0, 0, float64(w), float64(h)})

	// High interpolation quality (kCGInterpolationHigh = 3).
	cgAPI.cgContextSetInterpolationQual(ctx, 3)

	// Scale PDF points into pixel coordinates and normalize page origin.
	cgAPI.cgContextScaleCTM(ctx, scale, scale)
	rotation := (cgAPI.cgPDFPageGetRotationAngle(page)%360 + 360) % 360
	switch rotation {
	case 90:
		cgAPI.cgContextTranslateCTM(ctx, 0, box.w)
	case 180:
		cgAPI.cgContextTranslateCTM(ctx, box.w, box.h)
	case 270:
		cgAPI.cgContextTranslateCTM(ctx, box.h, 0)
	}
	if rotation != 0 {
		cgAPI.cgContextRotateCTM(ctx, -float64(rotation)*math.Pi/180)
	}
	if box.x != 0 || box.y != 0 {
		cgAPI.cgContextTranslateCTM(ctx, -box.x, -box.y)
	}
	cgAPI.cgContextDrawPDFPage(ctx, page)
	return img, nil
}

func (b *darwinPDFBackend) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.doc != 0 {
		cgAPI.cgPDFDocumentRelease(b.doc)
		b.doc = 0
	}
	return nil
}
