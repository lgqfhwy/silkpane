//go:build !darwin || ios || !silkpane_native_pdf

package shell

import (
	"fmt"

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
		doc.pdfLayout = pdfPageLayout{}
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
	pages := &doc.pdfLayout
	pages.update(nPages, doc.PDFZoom, func(i int) (float64, float64) {
		sz := pd.PageSize(i)
		return sz.Width, sz.Height
	})

	ui.ScrollBoth(c.Key("pdf-scroll")).TrackScroll(&doc.PDFScroll).Grow(1).FillWidth().Children(func() {
		ui.Box(c.Key("pdf-canvas")).FillWidth().MinWidth(pages.width + 48).Height(pages.height).Draw(func(p *ui.Painter, r ui.Rect) {
			vis := p.Visible()
			renderScale := doc.PDFZoom * float64(max(1, p.Scale()))
			for i := pages.first(vis.Y - 200 - r.Y); i < nPages; i++ {
				py := r.Y + pages.tops[i]
				ph := pages.heights[i]
				pw := pages.widths[i]
				if py > vis.Y+vis.H+200 {
					break
				}
				if py <= vis.Y+vis.H/3 && py+ph >= vis.Y {
					doc.PDFCurPage = i
				}
				px := r.X + max(24, (r.W-pw)/2)
				pr := ui.Rect{X: px, Y: py, W: pw, H: ph}
				p.Shadow(pr, 3, 0, 4, 16, 0, ui.RGBA(0, 0, 0, 0.12))

				bm := pd.GetPageBitmap(i, renderScale)
				if bm != nil {
					p.Image(bm, pr, ui.FillBox)
				} else {
					p.Fill(pr, ui.RGB(255, 255, 255), 3)
					p.Text(px+24, py+24, fmt.Sprintf("Rendering page %d…", i+1), 13, pal.TextMuted)
				}
				p.Stroke(pr, pal.Border, 3, 1)
			}
		})
	})
}
