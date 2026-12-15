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
	if !nd.fitWidth {
		t.Fatalf("expected fitWidth=true by default")
	}
	nd.Close()

	// The page shortcut appears on hover. Zoom controls live in More.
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
	defer doc.Close()
	tt.Move(500, 16)
	if !tt.HasText("1 / 1") || tt.HasText("Zoom In") {
		t.Fatal("expected just the page counter in the title bar")
	}
	checkDocumentMenus(t, tt)
	if nativePDFOnly {
		return // The native view needs an AppKit window for zoom tests.
	}
	z0 := doc.PDFZoom
	chooseTitleAction(t, tt, "Zoom In")
	if doc.PDFZoom <= z0 {
		t.Fatalf("expected zoom increase: %v -> %v", z0, doc.PDFZoom)
	}
	chooseTitleAction(t, tt, "Zoom Out")
	if doc.PDFZoom >= z0*1.25 {
		t.Fatalf("expected zoom decrease, got %v", doc.PDFZoom)
	}
	chooseTitleAction(t, tt, "Actual Size")
	if doc.PDFZoom != 1.0 {
		t.Fatalf("expected actual size 1.0, got %v", doc.PDFZoom)
	}
}
