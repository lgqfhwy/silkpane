//go:build darwin && !ios

package shell

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/silkpane/internal/core/export"
)

func TestNativePDFDocOpenAndToolbar(t *testing.T) {
	pdfPath := filepath.Join(t.TempDir(), "native_test.pdf")
	err := export.ExportDocumentPDF(pdfPath, "Native PDF Test", []export.Block{
		{Heading: 1, Text: "Silkpane Native PDFKit", Bold: true},
		{Text: "Alpha beta gamma Silkpane search target one."},
	})
	if err != nil {
		t.Fatalf("ExportDocumentPDF: %v", err)
	}

	nd, err := openNativePDFDoc(pdfPath)
	if err != nil {
		t.Fatalf("openNativePDFDoc: %v", err)
	}
	if nd.locked {
		t.Fatalf("expected unlocked PDF")
	}
	if nd.pageCount != 1 {
		t.Fatalf("expected 1 page, got %d", nd.pageCount)
	}
	if !nd.savedAutoScales {
		t.Fatalf("expected savedAutoScales=true by default")
	}
	nd.Close()

	// Headless UI test verifying simplified PDF toolbar (Zoom In/Out only, no Dark Read or Fit Width button).
	app := NewApp()
	app.OpenPath(pdfPath)
	tt := ui.NewTester(app.View, 960, 640)
	if _, ok := tt.Find("Dark Read"); ok {
		t.Fatalf("Dark Read button should be removed")
	}
	if _, ok := tt.Find("Fit Width"); ok {
		t.Fatalf("Fit Width button should be removed")
	}
	doc := app.activeDoc()
	if doc == nil {
		t.Fatalf("expected active PDF doc")
	}
	z0 := doc.PDFZoom
	app.PDFZoomIn()
	if doc.PDFZoom <= z0 {
		t.Fatalf("expected zoom increase: %v -> %v", z0, doc.PDFZoom)
	}
	app.PDFZoomOut()
	if doc.PDFZoom >= z0*1.25 {
		t.Fatalf("expected zoom decrease, got %v", doc.PDFZoom)
	}
	app.PDFActualSize()
	if doc.PDFZoom != 1.0 {
		t.Fatalf("expected actual size 1.0, got %v", doc.PDFZoom)
	}
}
