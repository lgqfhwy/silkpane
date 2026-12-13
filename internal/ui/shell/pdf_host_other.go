//go:build !darwin || ios

package shell

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type nativePDFDoc struct {
	pageCount       int
	locked          bool
	savedPage       int
	savedScale      float64
	savedAutoScales bool
	searchApplied   string
	searching       bool
	matchIdx        int
}

func openNativePDFDoc(string) (*nativePDFDoc, error) { return nil, nil }
func (*nativePDFDoc) Unlock(string) bool             { return false }
func (*nativePDFDoc) Close()                         {}
func (*nativePDFDoc) matchCount() int                { return 0 }

type pdfHost struct{}

func (*pdfHost) NativeView() uintptr                    { return 0 }
func (*pdfHost) attach(int, *nativePDFDoc, func()) bool { return false }
func (*pdfHost) detach()                                {}
func (*pdfHost) zoomOp(int)                             {}
func (*pdfHost) startSearch(*nativePDFDoc, string)      {}
func (*pdfHost) stepMatch(*nativePDFDoc, int)           {}
func (*pdfHost) clearSearch(*nativePDFDoc)              {}
func (*pdfHost) restoreSurfaceFocus(*mygo.Window)       {}
func (*pdfHost) focusPDF(*mygo.Window)                  {}

const supportsNativePDFHost = false

func (*App) renderNativePDFView(*ui.Context) {}

func (*pdfHost) goPage(int) {}
