//go:build darwin && !ios

package shell

import (
	"errors"
	"math"
	"runtime"
	"strings"
	"structs"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/native"
	"github.com/egoist/mygo/ui"
)

const (
	pdfDisplaySinglePageContinuous = 1
	pdfCaseInsensitiveSearch       = uintptr(1)
	pdfUTF8StringEncoding          = uintptr(4)

	pdfAreaInteractive = uintptr((1 << 1) | (1 << 3) | (1 << 4) | (1 << 5)) // Text | Link | Control | TextField

	nsEventTypeLeftMouseDown    = 1
	nsEventTypeLeftMouseUp      = 2
	nsEventTypeLeftMouseDragged = 6
	nsEventTypeKeyDown          = 10
	nsEventTypeKeyUp            = 11
	nsEventTypeOtherMouseDown   = 25
	nsEventTypeOtherMouseUp     = 26
	nsEventTypeOtherMouseDrag   = 27

	nsEventMaskPan = uint64(
		(1 << nsEventTypeLeftMouseDown) |
			(1 << nsEventTypeLeftMouseUp) |
			(1 << nsEventTypeLeftMouseDragged) |
			(1 << nsEventTypeOtherMouseDown) |
			(1 << nsEventTypeOtherMouseUp) |
			(1 << nsEventTypeOtherMouseDrag) |
			(1 << nsEventTypeKeyDown) |
			(1 << nsEventTypeKeyUp),
	)

	nsModShift      = uintptr(1 << 17)
	nsModCmd        = uintptr(1 << 20)
	nsModCmdCtrlOpt = nsModCmd | (1 << 18) | (1 << 19)
	vkK             = uint16(0x28)
	vkSpace         = uint16(49)
)

type pdfPoint struct {
	_    structs.HostLayout
	X, Y float64
}

type pdfRect struct {
	_          structs.HostLayout
	X, Y, W, H float64
}

type pdfSelID int

const (
	sAlloc pdfSelID = iota
	sInit
	sRetain
	sRelease
	sAutorelease
	sDrain
	sString
	sInitWithBytes
	sFileURLWithPath
	sInitWithURL
	sIsLocked
	sUnlockWithPassword
	sPageCount
	sPageAtIndex
	sIndexForPage
	sBeginFindString
	sCancelFindString
	sSetDocument
	sSetDisplayMode
	sSetDisplaysPageBreaks
	sSetAutoScales
	sSetScaleFactor
	sScaleFactor
	sSetAcceptsDraggedFiles
	sZoomIn
	sZoomOut
	sCurrentPage
	sGoToPage
	sSetHighlightedSelections
	sSetCurrentSelection
	sGoToSelection
	sDefaultCenter
	sMainQueue
	sAddObserver
	sRemoveObserver
	sObject
	sUserInfo
	sObjectForKey
	sArrayWithCapacity
	sAddObject
	sContentView
	sSubviews
	sCount
	sObjectAtIndex
	sIsKindOfClass
	sIsDescendantOf
	sAcceptsFirstResponder
	sMakeFirstResponder
	sFirstResponder
	sWindow
	sDocumentView
	sEnclosingScrollView
	sBounds
	sFrame
	sIsFlipped
	sConstrainBoundsRect
	sScrollToPoint
	sReflectScrolledClipView
	sHitTest
	sAreaOfInterestForMouse
	sAddLocalMonitor
	sRemoveMonitor
	sType
	sLocationInWindow
	sClickCount
	sKeyCode
	sModifierFlags
	sOpenHandCursor
	sClosedHandCursor
	sArrowCursor
	sSetCursor
	sIsHiddenOrHasHiddenAncestor
	sAppearanceNamed
	sSetAppearance
	sCountTotal
)

const pdfSelList = "alloc|init|retain|release|autorelease|drain|string|initWithBytes:length:encoding:|fileURLWithPath:|initWithURL:|isLocked|unlockWithPassword:|pageCount|pageAtIndex:|indexForPage:|beginFindString:withOptions:|cancelFindString|setDocument:|setDisplayMode:|setDisplaysPageBreaks:|setAutoScales:|setScaleFactor:|scaleFactor|setAcceptsDraggedFiles:|zoomIn:|zoomOut:|currentPage|goToPage:|setHighlightedSelections:|setCurrentSelection:|goToSelection:|defaultCenter|mainQueue|addObserverForName:object:queue:usingBlock:|removeObserver:|object|userInfo|objectForKey:|arrayWithCapacity:|addObject:|contentView|subviews|count|objectAtIndex:|isKindOfClass:|isDescendantOf:|acceptsFirstResponder|makeFirstResponder:|firstResponder|window|documentView|enclosingScrollView|bounds|frame|isFlipped|constrainBoundsRect:|scrollToPoint:|reflectScrolledClipView:|hitTest:|areaOfInterestForMouse:|addLocalMonitorForEventsMatchingMask:handler:|removeMonitor:|type|locationInWindow|clickCount|keyCode|modifierFlags|openHandCursor|closedHandCursor|arrowCursor|set|isHiddenOrHasHiddenAncestor|appearanceNamed:|setAppearance:"

var (
	pdfKitOnce sync.Once
	pdfKitErr  error
	pdfSels    [sCountTotal]objc.SEL

	pdfMsgFloat func(objc.ID, objc.SEL) float64
	pdfMsgPoint func(objc.ID, objc.SEL) pdfPoint
	pdfMsgRect  func(objc.ID, objc.SEL) pdfRect
	pdfMsgCRect func(objc.ID, objc.SEL, pdfRect) pdfRect

	pdfNotif struct {
		pageChanged       objc.ID
		scaleChanged      objc.ID
		didFindMatch      objc.ID
		didEndFind        objc.ID
		foundSelectionKey objc.ID
	}
)

func initPDFKit() error {
	pdfKitOnce.Do(func() {
		lib, err := purego.Dlopen("/System/Library/Frameworks/PDFKit.framework/PDFKit", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			pdfKitErr = err
			return
		}
		libObjc, err := purego.Dlopen("/usr/lib/libobjc.A.dylib", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			pdfKitErr = err
			return
		}
		msgSend, err := purego.Dlsym(libObjc, "objc_msgSend")
		if err != nil || msgSend == 0 {
			pdfKitErr = errors.New("pdfkit: missing objc_msgSend")
			return
		}
		rectSend := msgSend
		if runtime.GOARCH == "amd64" {
			if stret, err := purego.Dlsym(libObjc, "objc_msgSend_stret"); err == nil && stret != 0 {
				rectSend = stret
			}
		}
		purego.RegisterFunc(&pdfMsgFloat, msgSend)
		purego.RegisterFunc(&pdfMsgPoint, msgSend)
		purego.RegisterFunc(&pdfMsgRect, rectSend)
		purego.RegisterFunc(&pdfMsgCRect, rectSend)

		loadConst := func(name string) objc.ID {
			sym, err := purego.Dlsym(lib, name)
			if err != nil || sym == 0 {
				return 0
			}
			return **(**objc.ID)(unsafe.Pointer(&sym))
		}
		pdfNotif.pageChanged = loadConst("PDFViewPageChangedNotification")
		pdfNotif.scaleChanged = loadConst("PDFViewScaleChangedNotification")
		pdfNotif.didFindMatch = loadConst("PDFDocumentDidFindMatchNotification")
		pdfNotif.didEndFind = loadConst("PDFDocumentDidEndFindNotification")
		pdfNotif.foundSelectionKey = loadConst("PDFDocumentFoundSelectionKey")
		for i, name := range strings.Split(pdfSelList, "|") {
			pdfSels[i] = objc.RegisterName(name)
		}
	})
	return pdfKitErr
}

func withPDFPool(fn func()) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(pdfSels[sAlloc]).Send(pdfSels[sInit])
	defer pool.Send(pdfSels[sDrain])
	fn()
}

func pdfNSString(s string) objc.ID {
	if len(s) == 0 {
		return objc.ID(objc.GetClass("NSString")).Send(pdfSels[sString])
	}
	p := unsafe.StringData(s)
	str := objc.ID(objc.GetClass("NSString")).Send(pdfSels[sAlloc]).
		Send(pdfSels[sInitWithBytes], p, uintptr(len(s)), pdfUTF8StringEncoding)
	runtime.KeepAlive(s)
	return str.Send(pdfSels[sAutorelease])
}

func pdfSetCursor(sel pdfSelID) {
	if c := objc.ID(objc.GetClass("NSCursor")).Send(pdfSels[sel]); c != 0 {
		c.Send(pdfSels[sSetCursor])
	}
}

// nativePDFDoc owns a single macOS PDFDocument and its per-tab view/search state.
type nativePDFDoc struct {
	doc                   objc.ID
	path                  string
	pageCount             int
	locked                bool
	savedPage             int
	scrollTop, scrollLeft float64
	savedScale            float64
	fitWidth              bool

	searchApplied string
	searchGen     uint64
	searching     bool
	matches       []objc.ID
	matchIdx      int
}

func openNativePDFDoc(path string) (*nativePDFDoc, error) {
	if err := initPDFKit(); err != nil {
		return nil, err
	}
	var res *nativePDFDoc
	var openErr error
	withPDFPool(func() {
		url := objc.ID(objc.GetClass("NSURL")).Send(pdfSels[sFileURLWithPath], pdfNSString(path))
		if url == 0 {
			openErr = errors.New("pdfkit: invalid URL")
			return
		}
		doc := objc.ID(objc.GetClass("PDFDocument")).Send(pdfSels[sAlloc]).Send(pdfSels[sInitWithURL], url)
		if doc == 0 {
			openErr = errors.New("pdfkit: could not open document")
			return
		}
		res = &nativePDFDoc{
			doc:        doc,
			path:       path,
			locked:     objc.Send[bool](doc, pdfSels[sIsLocked]),
			pageCount:  objc.Send[int](doc, pdfSels[sPageCount]),
			savedScale: 1.0,
			fitWidth:   true,
		}
	})
	return res, openErr
}

func (d *nativePDFDoc) Unlock(password string) bool {
	if d == nil || d.doc == 0 {
		return false
	}
	var ok bool
	withPDFPool(func() {
		ok = objc.Send[bool](d.doc, pdfSels[sUnlockWithPassword], pdfNSString(password))
		if ok {
			d.locked = objc.Send[bool](d.doc, pdfSels[sIsLocked])
			d.pageCount = objc.Send[int](d.doc, pdfSels[sPageCount])
		}
	})
	return ok
}

func (d *nativePDFDoc) clearMatches() {
	if d == nil {
		return
	}
	for _, sel := range d.matches {
		if sel != 0 {
			sel.Send(pdfSels[sRelease])
		}
	}
	d.matches = nil
	d.matchIdx = 0
	d.searching = false
}

func (d *nativePDFDoc) Close() {
	if d == nil || d.doc == 0 {
		return
	}
	withPDFPool(func() {
		d.doc.Send(pdfSels[sCancelFindString])
		d.clearMatches()
		d.doc.Send(pdfSels[sRelease])
		d.doc = 0
	})
}

func (d *nativePDFDoc) matchCount() int { return len(d.matches) }

// pdfHost owns the single window-level PDFView embedded directly via ui.NativeView.
type pdfHost struct {
	restoreAt          time.Time
	view               objc.ID
	active             *nativePDFDoc
	docID              int
	onUpdate           func()
	openPalette        func()
	attaching          bool
	adjusting          bool
	pageGap            float64
	pageObs            objc.ID
	scaleObs           objc.ID
	clipObs, boundsObs objc.ID
	needsFit           bool
	findMatchObs       objc.ID
	findEndObs         objc.ID
	eventMonitor       objc.ID

	dragging        bool
	dragMoved       bool
	spacePan        bool
	dragFlipped     bool
	dragScrollView  objc.ID
	dragClipView    objc.ID
	dragStartMouse  pdfPoint
	dragStartOrigin pdfPoint
	dragScaleX      float64
	dragScaleY      float64
}

func (h *pdfHost) NativeView() uintptr {
	if h == nil {
		return 0
	}
	return uintptr(h.view)
}

func addPDFObs(center, queue, name, obj objc.ID, fn func(objc.ID)) objc.ID {
	if name == 0 {
		return 0
	}
	blk := objc.NewBlock(func(_ objc.Block, note objc.ID) { fn(note) })
	tok := center.Send(pdfSels[sAddObserver], name, obj, queue, blk)
	blk.Release()
	return tok
}

func (h *pdfHost) ensure(onUpdate func()) bool {
	if h == nil {
		return false
	}
	h.onUpdate = onUpdate
	if h.view != 0 {
		return true
	}
	if err := initPDFKit(); err != nil {
		return false
	}
	withPDFPool(func() {
		v := objc.ID(objc.GetClass("PDFView")).Send(pdfSels[sAlloc]).Send(pdfSels[sInit])
		if v == 0 {
			return
		}
		v.Send(pdfSels[sSetDisplayMode], int(pdfDisplaySinglePageContinuous))
		v.Send(pdfSels[sSetDisplaysPageBreaks], true)
		v.Send(pdfSels[sSetAutoScales], false)
		// NSEdgeInsets is ordered top, left, bottom, right. Put the entire
		// page break below each sheet so the first sheet starts flush.
		margins := pdfMsgRect(v, objc.RegisterName("pageBreakMargins"))
		// PDFKit rounds the document height separately from page origins.
		// Fractional breaks can leave a visible strip above the first page.
		h.pageGap = math.Round(margins.X + margins.W)
		v.Send(objc.RegisterName("setPageBreakMargins:"), pdfRect{W: h.pageGap})
		v.Send(pdfSels[sSetAcceptsDraggedFiles], false)
		if aqua := objc.ID(objc.GetClass("NSAppearance")).Send(pdfSels[sAppearanceNamed], pdfNSString("NSAppearanceNameAqua")); aqua != 0 {
			v.Send(pdfSels[sSetAppearance], aqua)
		}
		h.view = v

		center := objc.ID(objc.GetClass("NSNotificationCenter")).Send(pdfSels[sDefaultCenter])
		queue := objc.ID(objc.GetClass("NSOperationQueue")).Send(pdfSels[sMainQueue])
		onViewChange := func(objc.ID) {
			if !h.attaching && h.active != nil && h.syncFromView() {
				h.notifyUI()
			}
		}
		h.pageObs = addPDFObs(center, queue, pdfNotif.pageChanged, v, onViewChange)
		h.scaleObs = addPDFObs(center, queue, pdfNotif.scaleChanged, v, onViewChange)
		// The clip, unlike the outer PDFView, excludes a non-overlay scrollbar.
		if scroll, clip, _ := h.findScrollViews(); clip != 0 {
			scroll.Send(objc.RegisterName("setAutohidesScrollers:"), true)
			clip.Send(objc.RegisterName("setPostsFrameChangedNotifications:"), true)
			clip.Send(objc.RegisterName("setPostsBoundsChangedNotifications:"), true)
			// PDFKit may reset its scroll origin between resizing and layout.
			// Keep the last user scroll position until the new scale is applied.
			h.boundsObs = addPDFObs(center, queue, pdfNSString("NSViewBoundsDidChangeNotification"), clip, func(objc.ID) {
				if h.active != nil && !h.adjusting {
					h.updatePosition(h.active.fitWidth && !h.attaching && !h.needsFit)
				}
			})
			h.clipObs = addPDFObs(center, queue, pdfNSString("NSViewFrameDidChangeNotification"), clip, func(objc.ID) {
				if h.active != nil && h.active.fitWidth && !h.attaching {
					h.needsFit = true
					h.notifyUI()
				}
			})
		}
		monBlk := objc.NewBlock(func(_ objc.Block, ev objc.ID) objc.ID {
			return h.handlePanEvent(ev)
		})
		h.eventMonitor = objc.ID(objc.GetClass("NSEvent")).Send(pdfSels[sAddLocalMonitor], nsEventMaskPan, monBlk)
		monBlk.Release()
	})
	return h.view != 0
}

func (h *pdfHost) findScrollViews() (scrollView, clipView, docView objc.ID) {
	if h.view == 0 {
		return 0, 0, 0
	}
	docView = h.view.Send(pdfSels[sDocumentView])
	if docView != 0 {
		scrollView = docView.Send(pdfSels[sEnclosingScrollView])
	}
	if scrollView == 0 {
		svCls := objc.GetClass("NSScrollView")
		subs := h.view.Send(pdfSels[sSubviews])
		if subs != 0 && svCls != 0 {
			n := objc.Send[int](subs, pdfSels[sCount])
			for i := 0; i < n; i++ {
				sub := subs.Send(pdfSels[sObjectAtIndex], uintptr(i))
				if sub != 0 && objc.Send[bool](sub, pdfSels[sIsKindOfClass], svCls) {
					scrollView = sub
					break
				}
			}
		}
	}
	if scrollView != 0 {
		clipView = scrollView.Send(pdfSels[sContentView])
		if docView == 0 {
			docView = scrollView.Send(pdfSels[sDocumentView])
		}
	}
	return scrollView, clipView, docView
}

func (h *pdfHost) resetPanState() {
	if h.dragging || h.spacePan {
		pdfSetCursor(sArrowCursor)
	}
	h.dragging = false
	h.dragMoved = false
	h.spacePan = false
	h.dragScrollView = 0
	h.dragClipView = 0
}

// handlePanEvent enables native Preview-style mouse panning on the embedded PDFView:
// - Dragging with left mouse button on non-text areas (margins, whitespace, images) pans directly.
// - Holding Space + left-drag (or middle-mouse drag) pans anywhere, even over dense text.
// - Dragging directly on text keeps native PDFView text selection & copy intact.
func (h *pdfHost) handlePanEvent(ev objc.ID) objc.ID {
	if ev == 0 || h.view == 0 || h.active == nil {
		return ev
	}
	evType := objc.Send[int](ev, pdfSels[sType])

	if h.dragging {
		switch evType {
		case nsEventTypeLeftMouseDragged, nsEventTypeOtherMouseDrag:
			cur := pdfMsgPoint(ev, pdfSels[sLocationInWindow])
			dx := cur.X - h.dragStartMouse.X
			dy := cur.Y - h.dragStartMouse.Y
			if dx*dx+dy*dy >= 4 {
				h.dragMoved = true
			}
			b := pdfMsgRect(h.dragClipView, pdfSels[sBounds])
			b.X = h.dragStartOrigin.X - dx*h.dragScaleX
			if h.dragFlipped {
				b.Y = h.dragStartOrigin.Y + dy*h.dragScaleY
			} else {
				b.Y = h.dragStartOrigin.Y - dy*h.dragScaleY
			}
			clamped := pdfMsgCRect(h.dragClipView, pdfSels[sConstrainBoundsRect], b)
			h.dragClipView.Send(pdfSels[sScrollToPoint], pdfPoint{X: clamped.X, Y: clamped.Y})
			h.dragScrollView.Send(pdfSels[sReflectScrolledClipView], h.dragClipView)
			pdfSetCursor(sClosedHandCursor)
			return 0
		case nsEventTypeLeftMouseUp, nsEventTypeOtherMouseUp:
			moved := h.dragMoved
			h.dragging = false
			h.dragMoved = false
			h.dragScrollView = 0
			h.dragClipView = 0
			if !moved && evType == nsEventTypeLeftMouseUp && !h.spacePan {
				h.view.Send(pdfSels[sSetCurrentSelection], objc.ID(0))
			}
			if h.spacePan {
				pdfSetCursor(sOpenHandCursor)
			} else {
				pdfSetCursor(sArrowCursor)
			}
			return 0
		}
	}

	win := h.view.Send(pdfSels[sWindow])
	if win == 0 || ev.Send(pdfSels[sWindow]) != win || objc.Send[bool](h.view, pdfSels[sIsHiddenOrHasHiddenAncestor]) {
		return ev
	}

	// PDFKit receives keys directly while it owns first responder. Keep
	// Cmd+K working there without a visible native menu accelerator.
	if evType == nsEventTypeKeyDown || evType == nsEventTypeKeyUp {
		key := uint16(objc.Send[int](ev, pdfSels[sKeyCode]))
		if key != vkSpace && key != vkK {
			return ev
		}
		if evType == nsEventTypeKeyUp {
			if key == vkSpace && h.spacePan {
				h.spacePan = false
				if !h.dragging {
					pdfSetCursor(sArrowCursor)
				}
				return 0
			}
			return ev
		}
		fr := win.Send(pdfSels[sFirstResponder])
		viewCls := objc.GetClass("NSView")
		if fr == 0 || viewCls == 0 || !objc.Send[bool](fr, pdfSels[sIsKindOfClass], viewCls) || !objc.Send[bool](fr, pdfSels[sIsDescendantOf], h.view) {
			return ev
		}
		mods := uintptr(objc.Send[int](ev, pdfSels[sModifierFlags]))
		if key == vkK {
			if mods&(nsModCmdCtrlOpt|nsModShift) == nsModCmd && h.openPalette != nil {
				h.openPalette()
				return 0
			}
			return ev
		}
		if mods&nsModCmdCtrlOpt != 0 {
			return ev
		}
		h.spacePan = true
		if !h.dragging {
			pdfSetCursor(sOpenHandCursor)
		}
		return 0
	}

	if evType != nsEventTypeLeftMouseDown && evType != nsEventTypeOtherMouseDown {
		return ev
	}
	if evType == nsEventTypeLeftMouseDown && objc.Send[int](ev, pdfSels[sClickCount]) > 1 {
		return ev
	}

	loc := pdfMsgPoint(ev, pdfSels[sLocationInWindow])
	content := win.Send(pdfSels[sContentView])
	if content == 0 {
		return ev
	}
	hit := content.Send(pdfSels[sHitTest], loc)
	if hit == 0 || !objc.Send[bool](hit, pdfSels[sIsDescendantOf], h.view) {
		return ev
	}
	if scrollerCls := objc.GetClass("NSScroller"); scrollerCls != 0 && objc.Send[bool](hit, pdfSels[sIsKindOfClass], scrollerCls) {
		return ev
	}

	if evType == nsEventTypeLeftMouseDown && !h.spacePan {
		area := uintptr(objc.Send[int](h.view, pdfSels[sAreaOfInterestForMouse], ev))
		if area&pdfAreaInteractive != 0 {
			return ev
		}
	}

	scrollView, clipView, docView := h.findScrollViews()
	if scrollView == 0 || clipView == 0 || docView == 0 {
		return ev
	}
	clipBounds := pdfMsgRect(clipView, pdfSels[sBounds])
	clipFrame := pdfMsgRect(clipView, pdfSels[sFrame])
	docFrame := pdfMsgRect(docView, pdfSels[sFrame])
	if docFrame.W <= clipBounds.W+1 && docFrame.H <= clipBounds.H+1 {
		return ev
	}
	if clipFrame.W <= 0 || clipFrame.H <= 0 {
		return ev
	}

	win.Send(pdfSels[sMakeFirstResponder], h.view)
	h.dragging = true
	h.dragMoved = false
	h.dragScrollView = scrollView
	h.dragClipView = clipView
	h.dragStartMouse = loc
	h.dragStartOrigin = pdfPoint{X: clipBounds.X, Y: clipBounds.Y}
	h.dragFlipped = objc.Send[bool](clipView, pdfSels[sIsFlipped])
	h.dragScaleX = clipBounds.W / clipFrame.W
	h.dragScaleY = clipBounds.H / clipFrame.H
	pdfSetCursor(sClosedHandCursor)
	return 0
}

func (h *pdfHost) notifyUI() {
	if h.onUpdate != nil {
		h.onUpdate()
	}
}

func (h *pdfHost) syncFromView() bool {
	if h.view == 0 || h.active == nil || h.active.doc == 0 {
		return false
	}
	changed := false
	scale := pdfMsgFloat(h.view, pdfSels[sScaleFactor])
	if scale > 0 && scale != h.active.savedScale {
		// Changes outside attach/fit include native trackpad magnification.
		if !h.attaching {
			h.active.fitWidth = false
		}
		h.active.savedScale = scale
		changed = true
	}
	pg := h.view.Send(pdfSels[sCurrentPage])
	if pg != 0 {
		idx := objc.Send[int](h.active.doc, pdfSels[sIndexForPage], pg)
		if idx >= 0 && idx < h.active.pageCount && idx != h.active.savedPage {
			h.active.savedPage = idx
			changed = true
		}
	}
	return changed
}

func (h *pdfHost) removeFindObservers() {
	if h.findMatchObs == 0 && h.findEndObs == 0 {
		return
	}
	center := objc.ID(objc.GetClass("NSNotificationCenter")).Send(pdfSels[sDefaultCenter])
	if h.findMatchObs != 0 {
		center.Send(pdfSels[sRemoveObserver], h.findMatchObs)
		h.findMatchObs = 0
	}
	if h.findEndObs != 0 {
		center.Send(pdfSels[sRemoveObserver], h.findEndObs)
		h.findEndObs = 0
	}
}

func (h *pdfHost) attach(docID int, nd *nativePDFDoc, onUpdate func()) bool {
	if !h.ensure(onUpdate) || nd == nil || nd.doc == 0 || nd.locked {
		return false
	}
	if h.active == nd && h.docID == docID {
		return true
	}
	withPDFPool(func() {
		h.attaching = true
		defer func() { h.attaching = false }()

		h.resetPanState()
		if h.active != nil {
			h.updatePosition(true)
			h.syncFromView()
			h.removeFindObservers()
			if h.active.doc != 0 {
				h.active.doc.Send(pdfSels[sCancelFindString])
			}
			h.active.searching = false
		}
		h.active = nd
		h.restoreAt = time.Now().Add(35 * time.Millisecond)
		h.docID = docID
		h.view.Send(pdfSels[sSetHighlightedSelections], objc.ID(0))
		h.view.Send(pdfSels[sSetCurrentSelection], objc.ID(0))
		h.view.Send(pdfSels[sSetDocument], nd.doc)
		h.needsFit = nd.fitWidth
		if !nd.fitWidth && nd.savedScale > 0 {
			h.view.Send(pdfSels[sSetScaleFactor], nd.savedScale)
		}
		if nd.savedPage > 0 && nd.savedPage < nd.pageCount {
			if pg := nd.doc.Send(pdfSels[sPageAtIndex], uintptr(nd.savedPage)); pg != 0 {
				h.view.Send(pdfSels[sGoToPage], pg)
			}
		}
		if len(nd.matches) > 0 {
			h.applyHighlightsLocked(nd)
		}
		h.syncFromView()
	})
	return true
}

func (h *pdfHost) detach() {
	if h == nil || h.view == 0 || h.active == nil {
		return
	}
	withPDFPool(func() {
		h.attaching = true
		defer func() { h.attaching = false }()
		h.resetPanState()
		h.updatePosition(true)
		h.syncFromView()
		h.removeFindObservers()
		if h.active.doc != 0 {
			h.active.doc.Send(pdfSels[sCancelFindString])
		}
		h.active.searching = false
		h.view.Send(pdfSels[sSetHighlightedSelections], objc.ID(0))
		h.view.Send(pdfSels[sSetCurrentSelection], objc.ID(0))
		h.view.Send(pdfSels[sSetDocument], objc.ID(0))
		h.active = nil
		h.docID = 0
	})
}

func (h *pdfHost) zoomOp(key ui.Key) {
	if h == nil || h.view == 0 || h.active == nil {
		return
	}
	withPDFPool(func() {
		if key == ui.Key9 && !h.active.fitWidth {
			h.updatePosition(true)
		}
		h.active.fitWidth = key == ui.Key9
		switch key {
		case ui.KeyEqual:
			h.view.Send(pdfSels[sZoomIn], objc.ID(0))
		case ui.KeyMinus:
			h.view.Send(pdfSels[sZoomOut], objc.ID(0))
		case ui.Key0:
			h.view.Send(pdfSels[sSetScaleFactor], float64(1))
		case ui.Key9:
			h.fitToWidth()
		}
		h.syncFromView()
	})
}

// In continuous mode PDFKit lays out the unscaled document at the width
// of the widest displayed page, including page rotations and crop boxes.
func (h *pdfHost) fitToWidth() {
	h.needsFit = false
	if h.active == nil || !h.active.fitWidth {
		return
	}
	_, clip, doc := h.findScrollViews()
	if clip == 0 || doc == 0 {
		return
	}
	width := pdfMsgRect(doc, pdfSels[sFrame]).W
	if width <= 0 {
		return
	}
	h.active.scrollLeft = 0
	h.attaching = true
	// A vertical scroller may appear or disappear as the scale changes.
	for range 3 {
		// Round inward by one float step. Otherwise a 433-point clip
		// can report 611.9999999999999 for a 612-point page and scroll horizontally.
		scale := math.Nextafter(pdfMsgRect(clip, pdfSels[sFrame]).W/width, 0)
		if scale <= 0 || scale == pdfMsgFloat(h.view, pdfSels[sScaleFactor]) {
			break
		}
		h.view.Send(pdfSels[sSetScaleFactor], scale)
	}
	h.restorePosition()
	h.attaching = false
}

func (h *pdfHost) startSearch(nd *nativePDFDoc, query string) {
	if h == nil || h.view == 0 || nd == nil || nd.doc == 0 || nd.locked || h.active != nd {
		return
	}
	withPDFPool(func() {
		h.removeFindObservers()
		nd.doc.Send(pdfSels[sCancelFindString])
		nd.clearMatches()
		nd.searchApplied = query
		nd.searchGen++
		gen := nd.searchGen
		h.view.Send(pdfSels[sSetHighlightedSelections], objc.ID(0))
		h.view.Send(pdfSels[sSetCurrentSelection], objc.ID(0))
		if query == "" {
			return
		}
		nd.searching = true
		center := objc.ID(objc.GetClass("NSNotificationCenter")).Send(pdfSels[sDefaultCenter])
		queue := objc.ID(objc.GetClass("NSOperationQueue")).Send(pdfSels[sMainQueue])
		if pdfNotif.foundSelectionKey != 0 {
			h.findMatchObs = addPDFObs(center, queue, pdfNotif.didFindMatch, nd.doc, func(note objc.ID) {
				if h.active != nd || nd.searchGen != gen || note == 0 || note.Send(pdfSels[sObject]) != nd.doc {
					return
				}
				info := note.Send(pdfSels[sUserInfo])
				if info == 0 {
					return
				}
				sel := info.Send(pdfSels[sObjectForKey], pdfNotif.foundSelectionKey)
				if sel == 0 {
					return
				}
				sel.Send(pdfSels[sRetain])
				nd.matches = append(nd.matches, sel)
				if len(nd.matches) == 1 {
					h.selectCurrentMatchLocked(nd)
					h.notifyUI()
				} else if len(nd.matches)%16 == 0 {
					h.notifyUI()
				}
			})
		}
		h.findEndObs = addPDFObs(center, queue, pdfNotif.didEndFind, nd.doc, func(note objc.ID) {
			if h.active != nd || nd.searchGen != gen || note == 0 || note.Send(pdfSels[sObject]) != nd.doc {
				return
			}
			nd.searching = false
			h.removeFindObservers()
			h.applyHighlightsLocked(nd)
			h.notifyUI()
		})
		nd.doc.Send(pdfSels[sBeginFindString], pdfNSString(query), pdfCaseInsensitiveSearch)
	})
}

func (h *pdfHost) stepMatch(nd *nativePDFDoc, delta int) {
	if h == nil || h.view == 0 || nd == nil || h.active != nd || len(nd.matches) == 0 {
		return
	}
	n := len(nd.matches)
	nd.matchIdx = ((nd.matchIdx+delta)%n + n) % n
	withPDFPool(func() {
		h.selectCurrentMatchLocked(nd)
		h.syncFromView()
	})
}

func (h *pdfHost) clearSearch(nd *nativePDFDoc) {
	if h == nil || nd == nil {
		return
	}
	withPDFPool(func() {
		if h.active == nd {
			h.removeFindObservers()
			if h.view != 0 {
				h.view.Send(pdfSels[sSetHighlightedSelections], objc.ID(0))
				h.view.Send(pdfSels[sSetCurrentSelection], objc.ID(0))
			}
		}
		if nd.doc != 0 {
			nd.doc.Send(pdfSels[sCancelFindString])
		}
		nd.clearMatches()
		nd.searchApplied = ""
		nd.searchGen++
	})
}

func (h *pdfHost) applyHighlightsLocked(nd *nativePDFDoc) {
	if h.view == 0 {
		return
	}
	if len(nd.matches) == 0 {
		h.view.Send(pdfSels[sSetHighlightedSelections], objc.ID(0))
		h.view.Send(pdfSels[sSetCurrentSelection], objc.ID(0))
		return
	}
	arr := objc.ID(objc.GetClass("NSMutableArray")).Send(pdfSels[sArrayWithCapacity], uintptr(len(nd.matches)))
	for _, sel := range nd.matches {
		arr.Send(pdfSels[sAddObject], sel)
	}
	h.view.Send(pdfSels[sSetHighlightedSelections], arr)
	h.selectCurrentMatchLocked(nd)
}

func (h *pdfHost) selectCurrentMatchLocked(nd *nativePDFDoc) {
	h.restoreAt = time.Time{}
	if h.view == 0 || len(nd.matches) == 0 {
		return
	}
	if nd.matchIdx < 0 || nd.matchIdx >= len(nd.matches) {
		nd.matchIdx = 0
	}
	sel := nd.matches[nd.matchIdx]
	h.view.Send(pdfSels[sSetCurrentSelection], sel)
	h.view.Send(pdfSels[sGoToSelection], sel)
}

func (h *pdfHost) restoreSurfaceFocus(win *mygo.Window) {
	if win == nil {
		return
	}
	if err := initPDFKit(); err != nil {
		return
	}
	nsWin := objc.ID(win.NativeHandle())
	if nsWin == 0 {
		return
	}
	withPDFPool(func() {
		h.resetPanState()
		content := nsWin.Send(pdfSels[sContentView])
		surfaceCls := objc.GetClass("MyGoSurfaceView")
		if content == 0 || surfaceCls == 0 {
			return
		}
		subs := content.Send(pdfSels[sSubviews])
		if subs == 0 {
			return
		}
		n := objc.Send[int](subs, pdfSels[sCount])
		for i := 0; i < n; i++ {
			v := subs.Send(pdfSels[sObjectAtIndex], uintptr(i))
			if v != 0 && objc.Send[bool](v, pdfSels[sIsKindOfClass], surfaceCls) && objc.Send[bool](v, pdfSels[sAcceptsFirstResponder]) {
				nsWin.Send(pdfSels[sMakeFirstResponder], v)
				return
			}
		}
	})
}

func (h *pdfHost) focusPDF(win *mygo.Window) {
	if win == nil || h == nil || h.view == 0 {
		return
	}
	nsWin := objc.ID(win.NativeHandle())
	if nsWin == 0 {
		return
	}
	withPDFPool(func() {
		nsWin.Send(pdfSels[sMakeFirstResponder], h.view)
	})
}

const supportsNativePDFHost = true

// PDFKit lays out the document view after it is attached to the window.
// Keep an offset from the top, independent of the NSView coordinate system.
func (h *pdfHost) updatePosition(save bool) {
	_, clip, doc := h.findScrollViews()
	if clip == 0 || doc == 0 {
		return
	}
	b := pdfMsgRect(clip, pdfSels[sBounds])
	travel := pdfMsgRect(doc, pdfSels[sFrame]).H - b.H
	flipped := objc.Send[bool](doc, pdfSels[sIsFlipped])
	top := b.Y
	if !flipped {
		top = travel - b.Y
	}
	// PDFKit includes a trailing page break. Stop at the last sheet,
	// keeping all calculations in document points at every zoom level.
	if end := max(0, travel-h.pageGap); travel > 0 && top > end+.01 {
		top = end
		y := end
		if !flipped {
			y = travel - end
		}
		// Scrolling can synchronously deliver another bounds change.
		h.adjusting = true
		clip.Send(pdfSels[sScrollToPoint], pdfPoint{X: b.X, Y: y})
		h.adjusting = false
	}
	if save && h.restoreAt.IsZero() {
		h.active.scrollTop = max(0, top)
		h.active.scrollLeft = max(0, b.X)
	}
}

func (h *pdfHost) restorePosition() {
	scroll, clip, doc := h.findScrollViews()
	if scroll == 0 || clip == 0 || doc == 0 {
		return
	}
	b := pdfMsgRect(clip, pdfSels[sBounds])
	f := pdfMsgRect(doc, pdfSels[sFrame])
	if b.H <= 0 || f.H <= 0 {
		return
	}
	b.X, b.Y = h.active.scrollLeft, h.active.scrollTop
	if !objc.Send[bool](doc, pdfSels[sIsFlipped]) {
		b.Y = f.H - b.H - b.Y
	}
	b = pdfMsgCRect(clip, pdfSels[sConstrainBoundsRect], b)
	clip.Send(pdfSels[sScrollToPoint], pdfPoint{X: b.X, Y: b.Y})
	scroll.Send(pdfSels[sReflectScrolledClipView], clip)
	h.restoreAt = time.Time{}
	h.syncFromView()
}

func (h *pdfHost) goPage(i int) {
	if h.active == nil || i < 0 || i >= h.active.pageCount {
		return
	}
	if pg := h.active.doc.Send(pdfSels[sPageAtIndex], uintptr(i)); pg != 0 {
		h.restoreAt = time.Time{}
		h.view.Send(pdfSels[sGoToPage], pg)
	}
}

func (a *App) renderNativePDFView(c *ui.Context) {
	ui.NativeView(c.Key("pdf-native"), &a.pdfHost).Grow(1).FillWidth()
	h := &a.pdfHost
	if h.openPalette == nil {
		h.openPalette = a.OpenPalette
	}
	if !h.restoreAt.IsZero() {
		if delay := time.Until(h.restoreAt); delay > 0 {
			c.After(delay)
			return
		}
		if h.active.fitWidth {
			withPDFPool(h.fitToWidth)
		} else {
			withPDFPool(h.restorePosition)
		}
		if !h.restoreAt.IsZero() {
			c.After(50 * time.Millisecond)
		}
	} else if h.needsFit {
		withPDFPool(h.fitToWidth)
	}
}
