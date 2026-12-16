//go:build darwin && !ios && silkpane_pdfkit_test

package shell

import (
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/egoist/mygo/ui"
)

// AppKit requires the process main thread. Opt in with the silkpane_pdfkit_test
// tag on a Mac with a window server. No window is ordered onto the screen.
var windowTest = make(chan func())

func TestMain(m *testing.M) {
	runtime.LockOSThread()
	done := make(chan int)
	go func() { done <- m.Run() }()
	for {
		select {
		case run := <-windowTest:
			run()
		case code := <-done:
			os.Exit(code)
		}
	}
}

func TestPDFKitWindow(t *testing.T) {
	t.Run("fit-width", func(t *testing.T) { testPDFKitWindow(t, "fit-width.pdf", 640, 840) })
	t.Run("top-edge", func(t *testing.T) { testPDFKitWindow(t, "top-edge.pdf", 612, 800) })
	t.Run("bottom-edge", func(t *testing.T) { testPDFKitWindow(t, "bottom-edge.pdf", 612, 800) })
}

func testPDFKitWindow(t *testing.T, name string, widest, firstHeight float64) {
	path, err := filepath.Abs("../../../testdata/pdf/" + name)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	windowTest <- func() {
		defer close(done)
		if err := initPDFKit(); err != nil {
			t.Error(err)
			return
		}
		withPDFPool(func() {
			sel := objc.RegisterName
			objc.ID(objc.GetClass("NSApplication")).Send(sel("sharedApplication"))
			win := objc.ID(objc.GetClass("NSWindow")).Send(pdfSels[sAlloc]).Send(sel("initWithContentRect:styleMask:backing:defer:"), pdfRect{W: 1180, H: 710}, uintptr(0), uintptr(2), false)
			defer win.Send(pdfSels[sRelease])
			d, err := openNativePDFDoc(path)
			if err != nil {
				t.Error(err)
				return
			}
			defer d.Close()
			h := new(pdfHost)
			if !h.ensure(nil) {
				t.Error("could not create PDFView")
				return
			}
			win.Send(sel("setContentView:"), h.view)
			if !h.attach(1, d, nil) {
				t.Error("attach failed")
				return
			}
			defer h.detach()
			scroll, clip, _ := h.findScrollViews()
			settle := func() {
				until := objc.ID(objc.GetClass("NSDate")).Send(sel("dateWithTimeIntervalSinceNow:"), 0.055)
				objc.ID(objc.GetClass("NSRunLoop")).Send(sel("currentRunLoop")).Send(sel("runUntilDate:"), until)
			}
			margins := pdfMsgRect(h.view, sel("pageBreakMargins"))
			if margins.X != 0 || margins.Y != 0 || margins.H != 0 || margins.W <= 0 {
				t.Errorf("page margins %+v", margins)
			}
			resize := func(w float64) {
				win.Send(sel("setContentSize:"), pdfPoint{X: w, Y: 710})
				h.view.Send(sel("layoutSubtreeIfNeeded"))
				settle()
				if h.needsFit || !h.restoreAt.IsZero() {
					h.fitToWidth()
				}
				settle()
				if h.needsFit {
					h.fitToWidth()
				}
				b := pdfMsgRect(clip, pdfSels[sBounds])
				frame := pdfMsgRect(clip, pdfSels[sFrame])
				scale := pdfMsgFloat(h.view, pdfSels[sScaleFactor])
				if frame.H < 709.5 || !d.fitWidth || math.Abs(b.X*scale) > .5 || math.Abs(widest*scale-frame.W) > .5 || math.Abs(b.W-widest)*scale > .5 {
					t.Errorf("width %g, clip %+v, bounds %+v, scale %g", w, frame, b, scale)
				}
			}
			first := d.doc.Send(pdfSels[sPageAtIndex], uintptr(0))
			last := d.doc.Send(pdfSels[sPageAtIndex], uintptr(d.pageCount-1))
			checkBottom := func() {
				settle()
				bottom := objc.Send[pdfPoint](h.view, sel("convertPoint:fromPage:"), pdfPoint{}, last).Y
				if objc.Send[bool](h.view, pdfSels[sIsFlipped]) {
					bottom = pdfMsgRect(h.view, pdfSels[sBounds]).H - bottom
				}
				if math.Abs(bottom) > .5 {
					t.Errorf("scale %g, last page ends %g points from the bottom", pdfMsgFloat(h.view, pdfSels[sScaleFactor]), bottom)
				}
			}
			scrollTo := func(top float64) {
				d.scrollTop = top
				h.restorePosition()
			}
			for _, style := range []int{1, 0} {
				scroll.Send(sel("setScrollerStyle:"), style)
				settle()
				for _, width := range []float64{1180, 910, 721, 450} {
					resize(width)
					// Transform the actual top edge of page 1 into PDFView points.
					top := objc.Send[pdfPoint](h.view, sel("convertPoint:fromPage:"), pdfPoint{Y: firstHeight}, first).Y
					if !objc.Send[bool](h.view, pdfSels[sIsFlipped]) {
						top = pdfMsgRect(h.view, pdfSels[sBounds]).H - top
					}
					if math.Abs(top) > .5 {
						t.Errorf("width %g, first page starts %g points from the top", width, top)
					}
					if name == "bottom-edge.pdf" {
						scrollTo(1e6)
						checkBottom()
						scrollTo(0)
					}
				}
			}
			if name == "bottom-edge.pdf" {
				resize(1180)
				scrollTo(1e6)
				checkBottom()
				h.detach()
				h.attach(1, d, nil)
				resize(1180)
				checkBottom()
				// A narrower fit shows more of the page vertically.
				resize(910)
				checkBottom()
				h.zoomOp(ui.Key0)
				scrollTo(1e6)
				checkBottom()
				h.zoomOp(ui.KeyEqual)
				scrollTo(1e6)
				checkBottom()
			}
			if name != "fit-width.pdf" {
				return
			}
			d.scrollTop = 940
			h.restorePosition()
			resize(980)
			h.updatePosition(true)
			if math.Abs(d.scrollTop-940) > 1 {
				t.Errorf("lost reading position on resize: %g", d.scrollTop)
			}
			h.detach()
			h.attach(1, d, nil)
			resize(980)
			h.updatePosition(true)
			if math.Abs(d.scrollTop-940) > 1 {
				t.Errorf("lost position on reattach: %g", d.scrollTop)
			}
			prev := d.savedScale
			h.zoomOp(ui.KeyEqual)
			if d.fitWidth || d.savedScale <= prev {
				t.Error("zoom in did not leave fit mode")
			}
			prev = d.savedScale
			h.zoomOp(ui.KeyMinus)
			if d.savedScale >= prev {
				t.Error("zoom out did not decrease scale")
			}
			h.zoomOp(ui.Key0)
			if d.fitWidth || d.savedScale != 1 {
				t.Error("actual size did not leave fit mode")
			}
			h.zoomOp(ui.Key9)
			resize(910)
			h.view.Send(pdfSels[sSetScaleFactor], float64(1.35))
			settle()
			if d.fitWidth || d.savedScale != 1.35 {
				t.Error("native scale change did not leave fit mode")
			}
			h.zoomOp(ui.Key9)
			h.goPage(1)
			settle()
			h.updatePosition(true)
			if !d.fitWidth || d.scrollTop < 800 {
				t.Errorf("page jump: %g", d.scrollTop)
			}
			h.startSearch(d, "Edge check")
			for until := time.Now().Add(3 * time.Second); d.searching && time.Now().Before(until); {
				settle()
			}
			if d.searching || d.matchCount() != 3 {
				t.Errorf("native search found %d matches", d.matchCount())
			}
			h.stepMatch(d, 1)
			h.clearSearch(d)
			if !d.fitWidth || d.matchCount() != 0 {
				t.Error("search affected fit mode or left matches")
			}
		})
	}
	<-done
}
