//go:build !darwin || ios || !silkpane_native_pdf

package shell

import (
	"fmt"
	"sort"

	"github.com/egoist/mygo/ui"

	"github.com/lgqfhwy/silkpane/internal/engine/pdfview"
	"github.com/lgqfhwy/silkpane/internal/theme"
)

func openFallbackPDF(doc *TabDoc, path string, onPDFReady func()) error {
	pd, err := pdfview.Open(path, onPDFReady)
	if err != nil {
		return err
	}
	doc.PDFDoc = pd
	return nil
}

func closeFallbackPDF(doc *TabDoc) {
	if doc.PDFDoc != nil {
		_ = doc.PDFDoc.Close()
		doc.PDFDoc = nil
	}
}

func fallbackPDFStatus(doc *TabDoc) (int, string) {
	if doc.PDFDoc == nil {
		return 0, ""
	}
	return doc.PDFDoc.PageCount(), doc.PDFDoc.BackendName()
}

func fallbackPDFUnlocked(doc *TabDoc) bool {
	return doc.PDFDoc != nil && !doc.PDFDoc.IsLocked()
}

func fallbackPDFLocked(doc *TabDoc) bool {
	return doc.PDFDoc != nil && doc.PDFDoc.IsLocked()
}

func fallbackPDFUnlock(doc *TabDoc, pass string) bool {
	return doc.PDFDoc != nil && doc.PDFDoc.Unlock(pass)
}

func fallbackPDFHasDoc(doc *TabDoc) bool {
	return doc.PDFDoc != nil
}

func fallbackPDFPageCount(doc *TabDoc) int {
	if doc.PDFDoc == nil {
		return 0
	}
	return doc.PDFDoc.PageCount()
}

func (a *App) renderPDFBitmapCanvas(c *ui.Context, doc *TabDoc, pal theme.Palette) {
	pd := doc.PDFDoc
	if pd == nil {
		return
	}
	nPages := pd.PageCount()
	if nPages == 0 || a.paneWidth <= 0 {
		return
	}
	if len(doc.pageOffsets) != nPages {
		doc.pageOffsets = make([]float32, nPages)
		doc.pdfWidest = 0
		for i := range nPages {
			doc.pdfWidest = max(doc.pdfWidest, pd.PageSize(i).Width)
		}
		doc.pdfLayoutZoom = 0
	}
	if doc.pdfWidest <= 0 {
		return
	}
	if !doc.pdfManual {
		doc.PDFZoom = float64(a.paneWidth) / doc.pdfWidest
		doc.PDFScroll.X = 0
	}
	zoom := doc.PDFZoom
	if prev := doc.pdfLayoutZoom; prev != zoom {
		// Anchor the top visible point in page coordinates. The vertical gaps
		// stay constant in screen points when the page scale changes.
		const gap = 20
		var y float32
		top := doc.PDFScroll.Y
		for i, old := range doc.pageOffsets {
			sz := pd.PageSize(i)
			if prev > 0 && top >= old && (i+1 == nPages || top < doc.pageOffsets[i+1]) {
				offset := top - old
				within := min(offset, float32(sz.Height*prev))
				doc.PDFScroll.Y = y + within*float32(zoom/prev) + (offset - within)
			}
			doc.pageOffsets[i] = y
			y += float32(sz.Height * zoom)
			if i+1 < nPages {
				y += gap
			}
		}
		doc.pdfHeight = y
		doc.pdfLayoutZoom = zoom
	}
	width := max(a.paneWidth, float32(doc.pdfWidest*zoom))
	ui.ScrollBoth(c.Key(pageScrollKey{"pdf-scroll", doc.ID})).TrackScroll(&doc.PDFScroll).Grow(1).FillWidth().Children(func() {
		ui.Box(c.Key("pdf-canvas")).Width(width).Height(doc.pdfHeight).Draw(func(p *ui.Painter, r ui.Rect) {
			vis := p.Visible()
			renderScale := zoom * float64(max(1, p.Scale()))
			first := sort.Search(nPages, func(i int) bool { return r.Y+doc.pageOffsets[i] > vis.Y-200 })
			for i := max(0, first-1); i < nPages; i++ {
				py := r.Y + doc.pageOffsets[i]
				if py > vis.Y+vis.H+200 {
					break
				}
				sz := pd.PageSize(i)
				ph, pw := float32(sz.Height*zoom), float32(sz.Width*zoom)
				if py+ph < vis.Y-200 {
					continue
				}
				if py <= vis.Y+vis.H/3 && py+ph >= vis.Y {
					doc.PDFCurPage = i
				}
				px := r.X + (r.W-pw)/2
				pr := ui.Rect{X: px, Y: py, W: pw, H: ph}

				bm := pd.GetPageBitmap(i, renderScale)
				if bm != nil {
					p.Image(bm, pr, ui.FillBox)
				} else {
					p.Fill(pr, ui.RGB(255, 255, 255), 0)
					p.Text(px+24, py+24, fmt.Sprintf("Rendering page %d…", i+1), 13, pal.TextMuted)
				}
			}
		})
	})
}
