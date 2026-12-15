//go:build !darwin || ios || !silkpane_native_pdf

package shell

import "github.com/lgqfhwy/silkpane/internal/engine/pdfview"

const nativePDFOnly = false

type fallbackPDFHandle = *pdfview.Document
