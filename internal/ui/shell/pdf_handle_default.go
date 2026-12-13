//go:build !darwin || ios || !silkpane_native_pdf

package shell

import "github.com/lgqfhwy/silkpane/internal/engine/pdfview"

type fallbackPDFHandle = *pdfview.Document
