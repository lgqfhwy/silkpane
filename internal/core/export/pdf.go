// Package export provides fast pure-Go vector PDF export using github.com/signintech/gopdf,
// automatically discovering host OS TrueType fonts (including CJK) so zero font weight
// is bundled into the Silkpane binary.
package export

import (
	"fmt"
	"iter"
	"os"
	"runtime"
	"slices"
	"strings"

	"github.com/signintech/gopdf"
)

// Block represents a document layout block for clean vector PDF generation.
type Block struct {
	Heading int // 0 = body, 1..6 = heading level
	Text    string
	Bold    bool
	Code    bool
	Quote   bool
	List    string // bullet or number prefix
	Table   [][]string
}

// SlidePage represents a 16:9 presentation slide for PDF export.
type SlidePage struct {
	BgRGB [3]uint8
	Items []SlideItem
}

// SlideItem is a positioned vector shape or text box on a slide.
type SlideItem struct {
	Kind      string // "text", "rect", "ellipse", "line"
	X, Y      float64
	W, H      float64
	Text      string
	FontSize  float64
	Bold      bool
	FillRGB   [3]uint8
	HasFill   bool
	StrokeRGB [3]uint8
	HasStroke bool
	TextRGB   [3]uint8
}

// ExportDocumentPDF renders structured text/table blocks into an A4 vector PDF.
func ExportDocumentPDF(outPath string, title string, blocks []Block) error {
	return exportBlocks(outPath, title, slices.Values(blocks), 6)
}

// ExportCodePDF lays out source lines in order, including blank lines and indentation.
func ExportCodePDF(outPath string, count int, line func(int) string) error {
	return exportBlocks(outPath, "", func(yield func(Block) bool) {
		for i := range count {
			if !yield(Block{Text: strings.ReplaceAll(line(i), "\t", "    "), Code: true}) {
				return
			}
		}
	}, 0)
}

func newPDF(pageSize gopdf.Rect, title string) *gopdf.GoPdf {
	pdf := &gopdf.GoPdf{}
	pdf.Start(gopdf.Config{PageSize: pageSize})
	pdf.SetInfo(gopdf.PdfInfo{Title: title, Creator: "Silkpane", Producer: "Silkpane"})
	return pdf
}

func exportBlocks(outPath, title string, blocks iter.Seq[Block], paragraphGap float64) error {
	pdf := newPDF(*gopdf.PageSizeA4, title)
	fontName, err := loadSystemFont(pdf)
	if err != nil {
		return err
	}

	const (
		marginX = 52.0
		marginY = 56.0
		pageW   = 595.28
		pageH   = 841.89
		maxW    = pageW - 2*marginX
	)

	addPage := func() float64 {
		pdf.AddPage()
		return marginY
	}
	y := addPage()

	for b := range blocks {
		if len(b.Table) > 0 {
			y, err = drawPDFTable(pdf, fontName, b.Table, marginX, y, maxW, marginY, pageH-marginY, addPage)
			if err != nil {
				return err
			}
			y += 10
			continue
		}

		size := 11.0
		lineH := 17.5
		if b.Heading > 0 {
			sizes := []float64{11, 22, 17, 14, 12.5, 11.5, 11}
			if b.Heading < len(sizes) {
				size = sizes[b.Heading]
			}
			lineH = size * 1.45
			y += 8
		} else if b.Code {
			size = 9.5
			lineH = 14.5
		}

		if err := pdf.SetFont(fontName, "", size); err != nil {
			return err
		}

		text := b.Text
		if b.List != "" {
			text = b.List + " " + text
		}
		if b.Quote {
			pdf.SetTextColor(95, 102, 112)
		} else {
			pdf.SetTextColor(28, 30, 34)
		}

		x := marginX
		avail := maxW
		if b.Quote {
			x += 14
			avail -= 14
		}

		lines, err := pdf.SplitTextWithWordWrap(text, avail)
		if err != nil || len(lines) == 0 {
			lines = strings.Split(text, "\n")
		}

		startY := y
		for _, line := range lines {
			if y+lineH > pageH-marginY {
				y = addPage()
				startY = y
			}
			pdf.SetXY(x, y)
			if line != "" {
				_ = pdf.Cell(nil, line)
			}
			y += lineH
		}
		if b.Quote && y > startY {
			pdf.SetStrokeColor(180, 188, 198)
			pdf.SetLineWidth(2)
			pdf.Line(marginX+4, startY+2, marginX+4, y-4)
		}
		y += paragraphGap
	}

	return pdf.WritePdf(outPath)
}

func drawPDFTable(pdf *gopdf.GoPdf, fontName string, rows [][]string, x, y, maxW, topY, bottomY float64, addPage func() float64) (float64, error) {
	cols := 0
	for _, r := range rows {
		cols = max(cols, len(r))
	}
	if cols == 0 {
		return y, nil
	}
	colW := maxW / float64(cols)
	fontSize := min(9.5, colW/4)
	padX := min(5., colW/8)
	if err := pdf.SetFont(fontName, "", fontSize); err != nil {
		return y, err
	}
	const lineH = 13.
	const padY = 4.5
	for ri, row := range rows {
		lines := make([][]string, cols)
		count := 1
		for ci, value := range row {
			if value == "" {
				continue
			}
			wrapped, err := pdf.SplitTextWithWordWrap(value, colW-2*padX)
			if err != nil {
				return y, err
			}
			lines[ci] = wrapped
			count = max(count, len(wrapped))
		}
		// Keep short rows together. A single tall row can continue on more sheets.
		if y+float64(count)*lineH+2*padY > bottomY && y > topY {
			y = addPage()
		}
		for first := 0; first < count; {
			fit := int((bottomY - y - 2*padY) / lineH)
			if fit < 1 {
				y = addPage()
				continue
			}
			last := min(count, first+fit)
			h := float64(last-first)*lineH + 2*padY
			for ci, cell := range lines {
				cx := x + float64(ci)*colW
				if ri == 0 {
					pdf.SetFillColor(244, 246, 248)
					pdf.RectFromUpperLeftWithStyle(cx, y, colW, h, "F")
				}
				pdf.SetStrokeColor(215, 220, 226)
				pdf.SetLineWidth(.5)
				pdf.RectFromUpperLeftWithStyle(cx, y, colW, h, "D")
				pdf.SetTextColor(28, 30, 34)
				for i := first; i < min(last, len(cell)); i++ {
					pdf.SetXY(cx+padX, y+padY+float64(i-first)*lineH)
					if err := pdf.Cell(nil, cell[i]); err != nil {
						return y, err
					}
				}
			}
			first = last
			y += h
		}
	}
	return y, nil
}

// ExportSlidesPDF renders 16:9 widescreen slides into a landscape vector PDF.
func ExportSlidesPDF(outPath string, slides []SlidePage) error {
	pdf := newPDF(gopdf.Rect{W: 960, H: 540}, "")
	fontName, err := loadSystemFont(pdf)
	if err != nil {
		return err
	}

	for _, s := range slides {
		pdf.AddPage()
		pdf.SetFillColor(s.BgRGB[0], s.BgRGB[1], s.BgRGB[2])
		pdf.RectFromUpperLeftWithStyle(0, 0, 960, 540, "F")
		for _, item := range s.Items {
			switch item.Kind {
			case "rect":
				if item.HasFill {
					pdf.SetFillColor(item.FillRGB[0], item.FillRGB[1], item.FillRGB[2])
					pdf.RectFromUpperLeftWithStyle(item.X, item.Y, item.W, item.H, "F")
				}
				if item.HasStroke {
					pdf.SetStrokeColor(item.StrokeRGB[0], item.StrokeRGB[1], item.StrokeRGB[2])
					pdf.SetLineWidth(1.5)
					pdf.RectFromUpperLeftWithStyle(item.X, item.Y, item.W, item.H, "D")
				}
			case "ellipse":
				if item.HasFill {
					pdf.SetFillColor(item.FillRGB[0], item.FillRGB[1], item.FillRGB[2])
					pdf.Oval(item.X, item.Y, item.X+item.W, item.Y+item.H)
				}
			case "line":
				pdf.SetStrokeColor(item.StrokeRGB[0], item.StrokeRGB[1], item.StrokeRGB[2])
				pdf.SetLineWidth(2)
				pdf.Line(item.X, item.Y, item.X+item.W, item.Y+item.H)
			}
			if item.Text != "" {
				fs := item.FontSize
				if fs <= 0 {
					fs = 20
				}
				_ = pdf.SetFont(fontName, "", fs)
				pdf.SetTextColor(item.TextRGB[0], item.TextRGB[1], item.TextRGB[2])
				avail := item.W - 12
				if avail < 40 {
					avail = 40
				}
				lines, err := pdf.SplitTextWithWordWrap(item.Text, avail)
				if err != nil || len(lines) == 0 {
					lines = strings.Split(item.Text, "\n")
				}
				ty := item.Y + 8
				for _, line := range lines {
					pdf.SetXY(item.X+6, ty)
					_ = pdf.Cell(nil, line)
					ty += fs * 1.35
				}
			}
		}
	}
	return pdf.WritePdf(outPath)
}

func loadSystemFont(pdf *gopdf.GoPdf) (string, error) {
	candidates := systemFontCandidates()
	for _, path := range candidates {
		if _, err := os.Stat(path); err != nil {
			continue
		}
		if err := pdf.AddTTFFont("body", path); err == nil {
			return "body", nil
		}
	}
	return "", fmt.Errorf("export: no usable TrueType font found on host OS (%s)", runtime.GOOS)
}

func systemFontCandidates() []string {
	switch runtime.GOOS {
	case "darwin":
		return []string{
			"/System/Library/Fonts/Supplemental/Arial Unicode.ttf",
			"/Library/Fonts/Arial Unicode.ttf",
			"/System/Library/Fonts/STHeiti Light.ttc",
			"/System/Library/Fonts/Supplemental/Songti.ttc",
			"/System/Library/Fonts/Supplemental/Arial.ttf",
			"/System/Library/Fonts/Helvetica.ttc",
		}
	case "windows":
		return []string{
			`C:\Windows\Fonts\msyh.ttc`,
			`C:\Windows\Fonts\simhei.ttf`,
			`C:\Windows\Fonts\arial.ttf`,
			`C:\Windows\Fonts\segoeui.ttf`,
		}
	default:
		return []string{
			"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/truetype/noto/NotoSans-Regular.ttf",
			"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
			"/usr/share/fonts/TTF/DejaVuSans.ttf",
		}
	}
}
