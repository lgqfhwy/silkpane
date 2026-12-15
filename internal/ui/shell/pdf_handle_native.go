//go:build darwin && !ios && silkpane_native_pdf

package shell

const nativePDFOnly = true

type fallbackPDFHandle struct{}
