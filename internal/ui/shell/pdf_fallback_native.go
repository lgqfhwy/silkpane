//go:build darwin && !ios && silkpane_native_pdf

package shell

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/lgqfhwy/silkpane/internal/theme"
)

func openFallbackPDF(_ *TabDoc, path string, _ func()) error {
	return fmt.Errorf("pdfkit: could not open %s", path)
}

func closeFallbackPDF(*TabDoc)                            {}
func fallbackPDFStatus(*TabDoc) (int, string)             { return 0, "" }
func fallbackPDFUnlocked(*TabDoc) bool                    { return false }
func fallbackPDFLocked(*TabDoc) bool                      { return false }
func fallbackPDFUnlock(*TabDoc, string) bool              { return false }
func fallbackPDFHasDoc(*TabDoc) bool                      { return false }
func fallbackPDFPageCount(*TabDoc) int                    { return 0 }
func (*App) renderPDFBitmapCanvas(*ui.Context, *TabDoc, theme.Palette) {}
