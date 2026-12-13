package shell

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/silkpane/internal/engine/ppt"
	"github.com/lgqfhwy/silkpane/internal/theme"
)

// renderPPTView draws a Keynote/Figma-inspired vector slide stage with full DrawingML
// backgrounds, images, tables, rich typography, smart alignment guides, and Presenter Mode.
func (a *App) renderPPTView(c *ui.Context, doc *TabDoc, pal theme.Palette) {
	deck := doc.Deck
	if deck == nil || len(deck.Slides) == 0 {
		return
	}
	if doc.SlideIdx >= len(deck.Slides) {
		doc.SlideIdx = len(deck.Slides) - 1
	}
	if doc.SlideIdx < 0 {
		doc.SlideIdx = 0
	}
	stageBaseW, stageBaseH := deck.StageSize()
	if doc.SlideImages == nil {
		doc.SlideImages = map[string]*ui.Bitmap{}
	}
	if !doc.Presenting && doc.inline == nil && !a.palette.Open && !c.FocusTakesText() && c.Shortcut(0, ui.KeyEscape) {
		if doc.inspector {
			doc.inspector = false
		} else if doc.ShowSlides {
			doc.ShowSlides = false
		} else {
			doc.SelShapeID = 0
			doc.tools = false
		}
	}
	if !a.filterFocused && !a.palette.Open && doc.picker == "" && !c.FocusTakesText() && doc.inline == nil {
		a.pptKeys(c, doc)
	}
	slide := deck.Slides[doc.SlideIdx]
	// Fullscreen minimal Presenter Mode (sharp corners, borderless pure slide canvas)
	if doc.Presenting {
		ui.Column(c).Grow(1).FillWidth().Background(ui.RGB(14, 15, 18)).Center().Children(func() {
			winW, winH := c.Size()
			scale := min((winW-48)/stageBaseW, (winH-72)/stageBaseH)
			if scale < 0.2 {
				scale = 0.2
			}
			stageW := stageBaseW * scale
			stageH := stageBaseH * scale
			stage := ui.Box(c.Key("ppt-present")).Width(stageW).Height(stageH).Draw(func(p *ui.Painter, r ui.Rect) {
				drawSlideStage(p, r, slide, doc.SlideImages, scale, 0, nil, pal, true)
			})
			a.slideVideos(c, stage, doc, slide, scale)
			if doc.hintUntil.IsZero() {
				doc.hintUntil = c.Now().Add(2400 * time.Millisecond)
			}
			bar := ui.Row(c).FillWidth().Justify(ui.Center).Height(42).Gap(16).AlignItems(ui.Center)
			bar.Children(func() {
				if !bar.Hovered() {
					left := doc.hintUntil.Sub(c.Now())
					if left <= 0 {
						return
					}
					if left > 300*time.Millisecond {
						c.After(left - 300*time.Millisecond)
					} else {
						bar.Opacity(float32(left) / float32(300*time.Millisecond))
						c.Invalidate()
					}
				}
				ui.Textf(c, "Slide %d / %d  ·  ← / → navigate  ·  Esc exit", doc.SlideIdx+1, len(deck.Slides)).
					FontSize(12).TextColor(ui.RGB(160, 168, 180))
				if ui.Button(c.Key("exit-present"), "Exit").Padding(3, 10).Clicked() {
					doc.Presenting = false
				}
			})
		})
		return
	}

	doc.hintUntil = time.Time{}
	ui.Column(c).Grow(1).FillWidth().Background(ui.RGB(232, 233, 235)).Children(func() {
		if doc.tools {
			a.pptToolbar(c, doc, pal)
		}
		body := ui.Row(c).Grow(1).Height(0).FillWidth()
		body.Children(func() {
			narrow := a.paneWidth < 940 || a.showSidebar
			if !narrow && !doc.hideSlides {
				a.renderSlideStrip(c, doc, pal, false)
			}
			stage := ui.Column(c.Key("viewport")).Grow(1).Width(0).FillHeight().Center().Clip()
			stage.Children(func() {
				r := stage.Bounds()
				if r.W == 0 || r.H == 0 {
					c.Invalidate()
					return
				}
				margin := min(float32(26), r.W*.04, r.H*.055)
				scale := max(.02, min((r.W-2*margin)/stageBaseW, (r.H-2*margin-32)/stageBaseH))
				slide = deck.Slides[doc.SlideIdx]
				a.pptCanvas(c, doc, slide, pal, scale, stageBaseW*scale, stageBaseH*scale)
				ui.Row(c.Key("slide-nav")).Height(32).Gap(6).AlignItems(ui.Center).Children(func() {
					if quiet(c, pal, "Previous slide", "‹", false).Clicked() {
						doc.selectSlide(doc.SlideIdx - 1)
					}
					ui.Textf(c, "%d / %d", doc.SlideIdx+1, len(deck.Slides)).FontSize(12).TextColor(pal.TextMuted)
					if quiet(c, pal, "Next slide", "›", false).Clicked() {
						doc.selectSlide(doc.SlideIdx + 1)
					}
					if sh := deck.Slides[doc.SlideIdx].FindShape(doc.SelShapeID); sh != nil {
						if doc.inline != nil && quiet(c, pal, "Finish editing", "Done", false).Clicked() {
							doc.finishInline(true)
						}
						if quiet(c, pal, "Object properties", "Format", doc.inspector).Clicked() {
							doc.inspector = !doc.inspector
						}
					}
				})
				if sh := deck.Slides[doc.SlideIdx].FindShape(doc.SelShapeID); sh != nil && doc.gesture == nil {
					if doc.inspector {
						panel := ui.Column(c.Key("properties")).Absolute().Right(10).Top(10).Width(min(238, r.W-20)).Radius(9).Shadow(0, 3, 16, 0, ui.RGBA(0, 0, 0, .09)).Background(pal.PaperBg).Border(1, pal.Border)
						panel.Children(func() {
							ui.Row(c).FillWidth().AlignItems(ui.Center).Padding(5, 8).Children(func() {
								ui.Text(c, "Format").FontSize(12).Bold().Grow(1)
								if quiet(c, pal, "Close properties", "×", false).Clicked() {
									doc.inspector = false
								}
							})
							a.pptInspector(c, doc, sh, pal)
						})
					}
				}
			})
			if doc.ShowSlides && narrow {
				a.renderSlideStrip(c, doc, pal, true)
			}
		})
	})
}

func getSlideBitmap(cache map[string]*ui.Bitmap, key string, data []byte) *ui.Bitmap {
	if len(data) == 0 {
		return nil
	}
	if cache != nil && key != "" {
		if bmp, ok := cache[key]; ok {
			return bmp
		}
	}
	bmp, err := ui.DecodeBitmap(data)
	if err != nil {
		if cache != nil && key != "" {
			cache[key] = nil
		}
		return nil
	}
	if cache != nil && key != "" {
		cache[key] = bmp
	}
	return bmp
}

func rgbaColor(rgb [3]uint8, alpha uint8) ui.Color {
	if alpha == 0 || alpha == 255 {
		return ui.RGB(rgb[0], rgb[1], rgb[2])
	}
	return ui.RGBA(rgb[0], rgb[1], rgb[2], float32(alpha)/255.0)
}

func drawBitmapWithCrop(p *ui.Painter, bmp *ui.Bitmap, dst ui.Rect, srcCrop [4]float32, flipH, flipV bool) {
	if bmp == nil || dst.W <= 0 || dst.H <= 0 {
		return
	}
	bw, bh := bmp.Size()
	if bw <= 0 || bh <= 0 {
		return
	}
	l, t, r, b := srcCrop[0], srcCrop[1], srcCrop[2], srcCrop[3]
	sx := float32(bw) * l
	sy := float32(bh) * t
	sw := float32(bw) * (1 - l - r)
	sh := float32(bh) * (1 - t - b)
	if sw < 1 {
		sw = float32(bw)
	}
	if sh < 1 {
		sh = float32(bh)
	}
	p.ImageRegion(bmp, ui.Rect{X: sx, Y: sy, W: sw, H: sh}, dst, ui.ImageOptions{
		FlipX: flipH,
		FlipY: flipV,
	})
}

func drawSlideStage(p *ui.Painter, r ui.Rect, slide *ppt.Slide, imgCache map[string]*ui.Bitmap, scale float32, selID int, guides []ppt.Guide, pal theme.Palette, borderless bool) {
	const corner float32 = 0
	bg := ui.RGB(slide.BgRGB[0], slide.BgRGB[1], slide.BgRGB[2])
	p.Clip(r, corner, func() {
		p.Fill(r, bg, corner)
		if len(slide.BgImageData) > 0 {
			if bmp := getSlideBitmap(imgCache, slide.BgImagePart, slide.BgImageData); bmp != nil {
				drawBitmapWithCrop(p, bmp, r, slide.BgSrcRect, false, false)
			}
		}

		for _, sh := range slide.Shapes {
			sr := ui.Rect{
				X: r.X + sh.X*scale,
				Y: r.Y + sh.Y*scale,
				W: sh.W * scale,
				H: sh.H * scale,
			}
			drawOne := func() {
				switch sh.Kind {
				case ppt.ShapeImage:
					drawImageShape(p, sr, sh, imgCache, scale)
				case ppt.ShapeTable:
					drawTableShape(p, sr, sh.Table, scale)
				case ppt.ShapeLine:
					drawLineShape(p, sr, sh, scale)
				case ppt.ShapePreset:
					drawPresetVectorShape(p, sr, sh, scale)
					drawShapeText(p, sr, sh, scale)
				default:
					drawBasicShape(p, sr, sh, scale)
					drawShapeText(p, sr, sh, scale)
				}

			}

			if math.Abs(float64(sh.Rotation)) > 0.01 {
				cx := sr.X + sr.W/2
				cy := sr.Y + sr.H/2
				p.Transform(ui.Rotation(sh.Rotation), cx, cy, drawOne)
			} else {
				drawOne()
			}
		}

		if sh := slide.FindShape(selID); sh != nil {
			drawSelection(p, r, sh, scale, pal)
		}
		// Figma/Keynote Smart Alignment Guides
		for _, g := range guides {
			guideCol := ui.RGB(236, 72, 153)
			if g.Vertical {
				gx := r.X + g.Pos*scale
				p.Line(gx, r.Y, gx, r.Y+r.H, 1, guideCol)
			} else {
				gy := r.Y + g.Pos*scale
				p.Line(r.X, gy, r.X+r.W, gy, 1, guideCol)
			}
		}

		if !borderless {
			p.Stroke(r, pal.Border, corner, 1)
		}
	})
}

func drawImageShape(p *ui.Painter, sr ui.Rect, sh *ppt.Shape, imgCache map[string]*ui.Bitmap, scale float32) {
	bmp := getSlideBitmap(imgCache, sh.ImagePart, sh.ImageBytes)
	if bmp == nil {
		return
	}
	radius := float32(0)
	switch sh.PresetGeom {
	case "ellipse":
		radius = min(sr.W, sr.H) / 2
	case "roundRect":
		radius = min(12*scale, min(sr.W, sr.H)/4)
	}
	if radius > 0 {
		p.Clip(sr, radius, func() {
			drawBitmapWithCrop(p, bmp, sr, sh.SrcRect, sh.FlipH, sh.FlipV)
		})
	} else {
		drawBitmapWithCrop(p, bmp, sr, sh.SrcRect, sh.FlipH, sh.FlipV)
	}
	if sh.HasStroke {
		sw := max(0.75, sh.StrokeWidth*scale)
		p.Stroke(sr, rgbaColor(sh.StrokeRGB, sh.StrokeAlpha), radius, sw)
	}
}

func drawBasicShape(p *ui.Painter, sr ui.Rect, sh *ppt.Shape, scale float32) {
	radius := float32(0)
	if sh.Kind == ppt.ShapeRoundRect {
		radius = min(12*scale, min(sr.W, sr.H)/3)
	} else if sh.Kind == ppt.ShapeEllipse {
		radius = min(sr.W, sr.H) / 2
	}
	if sh.HasFill {
		p.Fill(sr, rgbaColor(sh.FillRGB, sh.FillAlpha), radius)
	}
	if sh.HasStroke {
		sw := sh.StrokeWidth * scale
		if sw <= 0 {
			sw = max(1, 1.2*scale)
		}
		sc := rgbaColor(sh.StrokeRGB, sh.StrokeAlpha)
		if sh.Dashed {
			p.StrokeDashed(sr, sc, radius, sw)
		} else {
			p.Stroke(sr, sc, radius, sw)
		}
	}
}

func drawLineShape(p *ui.Painter, sr ui.Rect, sh *ppt.Shape, scale float32) {
	if !sh.HasStroke {
		return
	}
	sc := rgbaColor(sh.StrokeRGB, sh.StrokeAlpha)
	sw := sh.StrokeWidth * scale
	if sw <= 0 {
		sw = max(1.2, sh.H*scale)
	}
	x0, y0, x1, y1 := sr.X, sr.Y, sr.X+sr.W, sr.Y+sr.H
	if sr.H <= 4*scale && !sh.FlipV {
		y0 = sr.Y + sr.H/2
		y1 = y0
	} else {
		if sh.FlipH {
			x0, x1 = x1, x0
		}
		if sh.FlipV {
			y0, y1 = y1, y0
		}
	}
	p.Line(x0, y0, x1, y1, sw, sc)
	if sh.TailArrow {
		drawLineArrowHead(p, x0, y0, x1, y1, sw, sc)
	}
	if sh.HeadArrow {
		drawLineArrowHead(p, x1, y1, x0, y0, sw, sc)
	}
}

func drawLineArrowHead(p *ui.Painter, x0, y0, x1, y1, sw float32, c ui.Color) {
	dx, dy := float64(x1-x0), float64(y1-y0)
	dist := math.Hypot(dx, dy)
	if dist < 1 {
		return
	}
	ux, uy := float32(dx/dist), float32(dy/dist)
	px, py := -uy, ux
	headLen := max(6, sw*4)
	headHalf := max(3.5, sw*2.4)
	var path ui.Path
	path.MoveTo(x1, y1)
	path.LineTo(x1-ux*headLen+px*headHalf, y1-uy*headLen+py*headHalf)
	path.LineTo(x1-ux*headLen-px*headHalf, y1-uy*headLen-py*headHalf)
	path.Close()
	p.FillPath(&path, c)
}

func drawPresetVectorShape(p *ui.Painter, sr ui.Rect, sh *ppt.Shape, scale float32) {
	path := buildPresetPath(sh.PresetGeom, sr)
	if path == nil {
		drawBasicShape(p, sr, sh, scale)
		return
	}
	if sh.HasFill {
		p.FillPath(path, rgbaColor(sh.FillRGB, sh.FillAlpha))
	}
	if sh.HasStroke {
		sw := sh.StrokeWidth * scale
		if sw <= 0 {
			sw = max(1, scale)
		}
		p.StrokePath(path, sw, rgbaColor(sh.StrokeRGB, sh.StrokeAlpha))
	}
}

// buildPresetPath constructs ECMA-376 DrawingML preset vector geometries (arrows, triangles, diamonds, etc.).
func buildPresetPath(prst string, r ui.Rect) *ui.Path {
	x, y, w, h := r.X, r.Y, r.W, r.H
	if w <= 0 || h <= 0 {
		return nil
	}
	var path ui.Path
	switch prst {
	case "downArrow":
		// ECMA-376 default adj1=50000 (shaft width 50%), adj2=50000 (head height 50% of short side).
		ss := min(w, h)
		headH := min(h, ss*0.55)
		shaftHalf := w * 0.22
		cx := x + w/2
		neckY := y + h - headH
		path.MoveTo(cx-shaftHalf, y)
		path.LineTo(cx+shaftHalf, y)
		path.LineTo(cx+shaftHalf, neckY)
		path.LineTo(x+w, neckY)
		path.LineTo(cx, y+h)
		path.LineTo(x, neckY)
		path.LineTo(cx-shaftHalf, neckY)
		path.Close()
		return &path
	case "upArrow":
		ss := min(w, h)
		headH := min(h, ss*0.55)
		shaftHalf := w * 0.22
		cx := x + w/2
		neckY := y + headH
		path.MoveTo(cx, y)
		path.LineTo(x+w, neckY)
		path.LineTo(cx+shaftHalf, neckY)
		path.LineTo(cx+shaftHalf, y+h)
		path.LineTo(cx-shaftHalf, y+h)
		path.LineTo(cx-shaftHalf, neckY)
		path.LineTo(x, neckY)
		path.Close()
		return &path
	case "rightArrow":
		ss := min(w, h)
		headW := min(w, ss*0.55)
		shaftHalf := h * 0.22
		cy := y + h/2
		neckX := x + w - headW
		path.MoveTo(x, cy-shaftHalf)
		path.LineTo(neckX, cy-shaftHalf)
		path.LineTo(neckX, y)
		path.LineTo(x+w, cy)
		path.LineTo(neckX, y+h)
		path.LineTo(neckX, cy+shaftHalf)
		path.LineTo(x, cy+shaftHalf)
		path.Close()
		return &path
	case "leftArrow":
		ss := min(w, h)
		headW := min(w, ss*0.55)
		shaftHalf := h * 0.22
		cy := y + h/2
		neckX := x + headW
		path.MoveTo(x, cy)
		path.LineTo(neckX, y)
		path.LineTo(neckX, cy-shaftHalf)
		path.LineTo(x+w, cy-shaftHalf)
		path.LineTo(x+w, cy+shaftHalf)
		path.LineTo(neckX, cy+shaftHalf)
		path.LineTo(neckX, y+h)
		path.Close()
		return &path
	case "triangle":
		path.MoveTo(x+w/2, y)
		path.LineTo(x+w, y+h)
		path.LineTo(x, y+h)
		path.Close()
		return &path
	case "rtTriangle":
		path.MoveTo(x, y)
		path.LineTo(x+w, y+h)
		path.LineTo(x, y+h)
		path.Close()
		return &path
	case "diamond":
		path.MoveTo(x+w/2, y)
		path.LineTo(x+w, y+h/2)
		path.LineTo(x+w/2, y+h)
		path.LineTo(x, y+h/2)
		path.Close()
		return &path
	case "chevron":
		dx := min(w*0.3, h*0.5)
		path.MoveTo(x, y)
		path.LineTo(x+w-dx, y)
		path.LineTo(x+w, y+h/2)
		path.LineTo(x+w-dx, y+h)
		path.LineTo(x, y+h)
		path.LineTo(x+dx, y+h/2)
		path.Close()
		return &path
	case "homePlate":
		dx := min(w*0.3, h*0.5)
		path.MoveTo(x, y)
		path.LineTo(x+w-dx, y)
		path.LineTo(x+w, y+h/2)
		path.LineTo(x+w-dx, y+h)
		path.LineTo(x, y+h)
		path.Close()
		return &path
	default:
		return nil
	}
}

// --- OOXML Table Rendering ---

func drawTableShape(p *ui.Painter, sr ui.Rect, tbl *ppt.Table, scale float32) {
	if tbl == nil || len(tbl.Rows) == 0 {
		return
	}
	colX, rowY := tableGrid(sr, tbl, scale)
	numCols := len(colX) - 1
	if numCols <= 0 {
		return
	}

	// Pass 1: Fills & Text
	for rIdx, row := range tbl.Rows {
		for cIdx, cell := range row.Cells {
			if cIdx >= numCols || cell.HMerge || cell.VMerge {
				continue
			}
			cEnd := min(numCols, cIdx+max(1, cell.GridSpan))
			rEnd := min(len(tbl.Rows), rIdx+max(1, cell.RowSpan))
			cr := ui.Rect{
				X: colX[cIdx],
				Y: rowY[rIdx],
				W: colX[cEnd] - colX[cIdx],
				H: rowY[rEnd] - rowY[rIdx],
			}
			if cell.HasFill {
				p.Fill(cr, rgbaColor(cell.FillRGB, cell.FillAlpha), 0)
			}
			if len(cell.Paragraphs) > 0 {
				drawRichTextBox(p, cr, cell.Paragraphs, cell.Insets, cell.Anchor, scale)
			}
		}
	}

	// Pass 2: Borders (drawn after fills so borders never get covered by adjacent cell fills)
	for rIdx, row := range tbl.Rows {
		for cIdx, cell := range row.Cells {
			if cIdx >= numCols || cell.HMerge || cell.VMerge {
				continue
			}
			cEnd := min(numCols, cIdx+max(1, cell.GridSpan))
			rEnd := min(len(tbl.Rows), rIdx+max(1, cell.RowSpan))
			x0, y0, x1, y1 := colX[cIdx], rowY[rIdx], colX[cEnd], rowY[rEnd]
			if cell.BorderT.Visible {
				p.Line(x0, y0, x1, y0, max(0.75, cell.BorderT.Width*scale), rgbaColor(cell.BorderT.RGB, cell.BorderT.Alpha))
			}
			if cell.BorderB.Visible {
				p.Line(x0, y1, x1, y1, max(0.75, cell.BorderB.Width*scale), rgbaColor(cell.BorderB.RGB, cell.BorderB.Alpha))
			}
			if cell.BorderL.Visible {
				p.Line(x0, y0, x0, y1, max(0.75, cell.BorderL.Width*scale), rgbaColor(cell.BorderL.RGB, cell.BorderL.Alpha))
			}
			if cell.BorderR.Visible {
				p.Line(x1, y0, x1, y1, max(0.75, cell.BorderR.Width*scale), rgbaColor(cell.BorderR.RGB, cell.BorderR.Alpha))
			}
		}
	}
}

func tableGrid(sr ui.Rect, tbl *ppt.Table, scale float32) ([]float32, []float32) {
	numCols := len(tbl.ColWidths)
	for _, row := range tbl.Rows {
		if len(row.Cells) > numCols {
			numCols = len(row.Cells)
		}
	}
	if numCols == 0 {
		return nil, nil
	}

	// Compute column widths scaled to sr.W.
	colW := make([]float32, numCols)
	var sumColW float32
	for c := 0; c < numCols; c++ {
		if c < len(tbl.ColWidths) && tbl.ColWidths[c] > 0 {
			colW[c] = tbl.ColWidths[c] * scale
		} else {
			colW[c] = sr.W / float32(numCols)
		}
		sumColW += colW[c]
	}
	if sumColW > 0 && math.Abs(float64(sumColW-sr.W)) > 1 {
		ratio := sr.W / sumColW
		for c := range colW {
			colW[c] *= ratio
		}
	}

	// Compute row heights scaled to sr.H.
	rowH := make([]float32, len(tbl.Rows))
	var sumRowH float32
	for rIdx, row := range tbl.Rows {
		if row.Height > 0 {
			rowH[rIdx] = row.Height * scale
		} else {
			rowH[rIdx] = sr.H / float32(len(tbl.Rows))
		}
		sumRowH += rowH[rIdx]
	}
	if sumRowH > 0 && math.Abs(float64(sumRowH-sr.H)) > 1 {
		ratio := sr.H / sumRowH
		for rIdx := range rowH {
			rowH[rIdx] *= ratio
		}
	}

	// Prefix sums for cell geometry.
	colX := make([]float32, numCols+1)
	colX[0] = sr.X
	for c := 0; c < numCols; c++ {
		colX[c+1] = colX[c] + colW[c]
	}
	rowY := make([]float32, len(tbl.Rows)+1)
	rowY[0] = sr.Y
	for rIdx := range tbl.Rows {
		rowY[rIdx+1] = rowY[rIdx] + rowH[rIdx]
	}

	return colX, rowY
}

// --- Rich DrawingML Text Rendering ---

func drawShapeText(p *ui.Painter, sr ui.Rect, sh *ppt.Shape, scale float32) {
	if len(sh.Paragraphs) == 0 && sh.Text == "" {
		return
	}
	body, insets, anchor := sh.TextBox()
	drawRichTextBox(p, sr, body, insets, anchor, scale)
}

func mapPPTFontFamily(name string) string {
	switch strings.TrimSpace(name) {
	case "", "Aptos", "Calibri":
		return ""
	case "Heiti SC", "STHeiti", "华文黑体":
		return "Heiti SC, PingFang SC, sans-serif"
	case "PingFang SC":
		return "PingFang SC, Heiti SC, sans-serif"
	case "Arial":
		return "Arial, Helvetica Neue, sans-serif"
	default:
		return name
	}
}

// slideTextLayout is shared by display, hit testing, selection, caret and
// native input methods. All geometry is relative to the unrotated text box.
type slideTextLayout struct {
	paras  []slideParagraph
	height float32
}

type slideParagraph struct {
	layout                           *ui.TextLayout
	defColor                         ui.Color
	x, y, spaceBef, spaceAft, height float32
	start, end, prefix               int // UTF-16, excluding the display-only bullet
}

func drawRichTextBox(p *ui.Painter, box ui.Rect, paragraphs []ppt.TextParagraph, insets ppt.TextInsets, anchor ppt.VAnchor, scale float32) {
	l := layoutSlideText(box, paragraphs, insets, anchor, scale)
	for _, sp := range l.paras {
		if sp.layout != nil {
			p.TextLayout(sp.layout, box.X+sp.x, box.Y+sp.y, sp.defColor)
		}
	}
}

func layoutSlideText(box ui.Rect, paragraphs []ppt.TextParagraph, insets ppt.TextInsets, anchor ppt.VAnchor, scale float32) slideTextLayout {
	padL := insets.Left * scale
	padR := insets.Right * scale
	padT := insets.Top * scale
	padB := insets.Bottom * scale

	availW := box.W - padL - padR
	if availW < 4 {
		availW = max(4, box.W)
		padL = 0
	}
	availH := box.H - padT - padB

	shaped := make([]slideParagraph, 0, len(paragraphs))
	offset := 0
	var totalH float32
	for i, para := range paragraphs {
		sp := slideParagraph{x: padL, start: offset}
		var spans []ui.Span
		var baseFont ui.Font
		baseSet := false
		defCol := ui.RGB(28, 30, 36)

		if para.Bullet != "" && len(para.Runs) > 0 {
			sp.prefix = ui.UTF16Len(para.Bullet) + 1
			r0 := para.Runs[0]
			fs := max(6, r0.FontSize*scale)
			spans = append(spans, ui.Span{
				Text:  para.Bullet + " ",
				Font:  mapPPTFontFamily(r0.FontFamily),
				Size:  fs,
				Color: rgbaColor(r0.RGB, r0.Alpha),
			})
		}

		allEmpty := true
		var emptySize float32 = 14 * scale
		for _, r := range para.Runs {
			offset += ui.UTF16Len(r.Text)
			fs := r.FontSize * scale
			if fs <= 0 {
				fs = 18 * scale
			}
			emptySize = fs
			fam := mapPPTFontFamily(r.FontFamily)
			weight := 400
			if r.Bold {
				weight = 700
			}
			col := rgbaColor(r.RGB, r.Alpha)
			if !baseSet {
				baseFont = ui.Font{
					Family: fam,
					Size:   fs,
					Weight: weight,
					Italic: r.Italic,
				}
				defCol = col
				baseSet = true
			}
			if r.Text != "" {
				allEmpty = false
				spans = append(spans, ui.Span{
					Text:      r.Text,
					Font:      fam,
					Size:      fs,
					Weight:    weight,
					Italic:    r.Italic,
					Underline: r.Underline,
					Color:     col,
				})
			}
		}

		// Apply DrawingML line spacing: PowerPoint's 100% single spacing uses WinAscent+WinDescent
		// plus default Office leading (~1.22x em-square minimum for CJK/Heiti fonts whose macOS
		// CoreText LineGap is 0). spcPct multiplies that Office single-line advance.
		if baseFont.Size > 0 {
			m := baseFont.Metrics()
			natural := m.Ascent + m.Descent + m.LineGap
			officeSingle := max(natural, baseFont.Size*1.22)
			mult := para.LineHeight
			if mult <= 0 {
				mult = 1.0
			}
			baseFont.LineHeight = (officeSingle * mult) / baseFont.Size
		}

		bef := para.SpaceBef * scale
		if i == 0 {
			bef = 0
		}
		aft := para.SpaceAft * scale
		if i == len(paragraphs)-1 {
			aft = 0
		}

		sp.end = offset
		offset++
		sp.spaceBef, sp.spaceAft = bef, aft
		if allEmpty && sp.prefix == 0 {
			lh := emptySize * 1.22
			if para.LineHeight > 0 {
				lh *= para.LineHeight
			}
			switch para.Align {
			case ppt.AlignCenter:
				sp.x += availW / 2
			case ppt.AlignRight:
				sp.x += availW
			}
			sp.height = lh
			shaped = append(shaped, sp)
			totalH += bef + lh + aft
			continue
		}
		ts := ui.TextShape{Width: availW}
		switch para.Align {
		case ppt.AlignCenter:
			ts.Align = ui.Center
		case ppt.AlignRight:
			ts.Align = ui.End
		case ppt.AlignJustify:
			ts.Align = ui.Start
			ts.Justify = true
		default:
			ts.Align = ui.Start
		}
		lay := ui.ShapeRichTextWith(spans, baseFont, ts)
		_, lh := lay.Size()
		sp.layout, sp.defColor, sp.height = lay, defCol, lh
		shaped = append(shaped, sp)
		totalH += bef + lh + aft
	}

	curY := padT
	switch anchor {
	case ppt.AnchorMiddle:
		if availH > totalH {
			curY = padT + (availH-totalH)/2
		}
	case ppt.AnchorBottom:
		if availH > totalH {
			curY = padT + (availH - totalH)
		}
	}

	for i, sp := range shaped {
		curY += sp.spaceBef
		shaped[i].y = curY
		curY += sp.height + sp.spaceAft
	}
	return slideTextLayout{paras: shaped, height: padT + totalH + padB}
}

func (a *App) renderSlideStrip(c *ui.Context, doc *TabDoc, pal theme.Palette, overlay bool) {
	w, h := doc.Deck.StageSize()
	panel := ui.Column(c.Key("slide-strip")).Width(178).FillHeight().Shrink(0).Background(pal.SidebarBg).BorderWidth(0, 1, 0, 0).BorderColor(pal.Border)
	if overlay {
		panel.Absolute().Top(0).Left(0).Bottom(0).Shadow(3, 0, 14, 0, ui.RGBA(0, 0, 0, .08))
	}
	if a.showSidebar && a.outlineOpen && !overlay {
		panel.FillWidth().Grow(1).Height(0)
	}
	panel.Children(func() {
		ui.Scroll(c.Key("slides")).Grow(1).Height(0).FillWidth().Padding(13, 12).Gap(14).Children(func() {
			scale := min(148/w, 116/h)
			if a.showSidebar && a.outlineOpen && !overlay {
				scale = min((a.sidebarWidth-40)/w, 170/h)
			}
			for i, sl := range doc.Deck.Slides {
				active := i == doc.SlideIdx
				b := ui.ButtonBase(c.Key(i)).Label(fmt.Sprintf("Slide %d", i+1)).Role(ui.RoleToggleButton).Checked(active).Column().AlignItems(ui.Center).Gap(5).FillWidth().Shrink(0)
				b.ContextMenu(func(m *ui.Menu) { doc.slideMenu(m, i) })
				b.Children(func() {
					ui.Box(c).Size(w*scale, h*scale).Draw(func(p *ui.Painter, r ui.Rect) {
						drawSlideStage(p, r, doc.previewSlide(sl), doc.SlideImages, scale, 0, nil, pal, true)
						if active {
							p.Stroke(r, ui.RGB(193, 77, 44), 0, 2)
						} else {
							p.Stroke(r, pal.Border, 0, 1)
						}
					})
					ui.Textf(c, "%d", i+1).FontSize(11).TextColor(pal.TextMuted)
				})
				if b.Clicked() {
					doc.selectSlide(i)
					if overlay {
						doc.ShowSlides = false
					}
				}
			}
		})

	})
}

// SlideStageView renders only the active PPTX slide filling the full viewport (for 1:1 slide export & tests).
func (a *App) SlideStageView(c *ui.Context) {
	c.SetTheme(paperTheme)
	doc := a.activeDoc()
	if doc == nil || doc.Deck == nil || len(doc.Deck.Slides) == 0 {
		return
	}
	if doc.SlideImages == nil {
		doc.SlideImages = map[string]*ui.Bitmap{}
	}
	slide := doc.Deck.Slides[doc.SlideIdx]
	stageBaseW, stageBaseH := doc.Deck.StageSize()
	pal := theme.Default()
	winW, winH := c.Size()
	scale := min(winW/stageBaseW, winH/stageBaseH)
	ui.Box(c.Key("pure-slide-stage")).Width(stageBaseW * scale).Height(stageBaseH * scale).Draw(func(p *ui.Painter, r ui.Rect) {
		drawSlideStage(p, r, slide, doc.SlideImages, scale, 0, nil, pal, true)
	})
}
