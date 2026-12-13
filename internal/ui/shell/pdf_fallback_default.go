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
	const pageGap float32 = 20

	pageY := make([]float32, nPages)
	pageW := make([]float32, nPages)
	pageH := make([]float32, nPages)
	curY := float32(28)
	maxPageW := float32(0)
	for i := 0; i < nPages; i++ {
		sz := pd.PageSize(i)
		w := float32(sz.Width * doc.PDFZoom)
		h := float32(sz.Height * doc.PDFZoom)
		pageY[i] = curY
		pageW[i] = w
		pageH[i] = h
		if w > maxPageW {
			maxPageW = w
		}
		curY += h + pageGap
	}
	doc.pageOffsets = pageY
	totalH := curY + 28

	ui.ScrollBoth(c.Key("pdf-scroll")).TrackScroll(&doc.PDFScroll).Grow(1).FillWidth().Children(func() {
		ui.Box(c.Key("pdf-canvas")).FillWidth().MinWidth(maxPageW + 48).Height(totalH).Draw(func(p *ui.Painter, r ui.Rect) {
			vis := p.Visible()
			renderScale := doc.PDFZoom * float64(max(1, p.Scale()))
			for i := 0; i < nPages; i++ {
				py := r.Y + pageY[i]
				ph := pageH[i]
				pw := pageW[i]
				if py+ph < vis.Y-200 || py > vis.Y+vis.H+200 {
					continue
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
