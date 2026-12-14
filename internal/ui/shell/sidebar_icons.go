package shell

import "github.com/egoist/mygo/ui"

type sidebarGlyph uint8

const (
	iconOutline sidebarGlyph = iota
	iconTree
	iconSearch
	iconPlus
	iconMore
	iconList
	iconFolder
	iconPage
	iconBack
	iconChevron
	iconSidebar
	iconEllipsis
	iconPinOutline
	iconPencil
	iconBook
)

func sidebarIcon(c *ui.Context, icon sidebarGlyph, ink ui.Color) {
	w, h := float32(14), float32(14)
	switch icon {
	case iconChevron:
		w, h = 8, 4
	case iconSidebar:
		h = 12
	case iconOutline:
		h = 11
	case iconTree, iconPlus:
		w, h = 12, 12
	case iconList:
		w, h = 10, 12
	case iconMore:
		w, h = 3, 12
	case iconEllipsis:
		w, h = 12, 2
	case iconFolder:
		w, h = 13, 11
	case iconPage:
		w = 12
	}
	ui.Box(c).Size(w, h).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
		x, y := r.X, r.Y
		switch icon {
		case iconPencil:
			p.StrokePolyline([][2]float32{
				{x + 1, y + 13}, {x + 1.8, y + 9.5}, {x + 10.4, y + 0.9}, {x + 13.1, y + 3.6}, {x + 4.5, y + 12.2}, {x + 1, y + 13},
			}, 1.2, ink)
			p.Line(x+8.6, y+2.7, x+11.3, y+5.4, 1.2, ink)
		case iconBook:
			p.StrokePolyline([][2]float32{
				{x + 7, y + 12.5}, {x + 4.5, y + 11.5}, {x + 0.6, y + 11.5}, {x + 0.6, y + 1.5},
				{x + 4.5, y + 1.5}, {x + 7, y + 2.5}, {x + 9.5, y + 1.5}, {x + 13.4, y + 1.5},
				{x + 13.4, y + 11.5}, {x + 9.5, y + 11.5}, {x + 7, y + 12.5},
			}, 1.1, ink)
			p.Line(x+7, y+2.5, x+7, y+12.5, 1.1, ink)
		case iconOutline:
			for i := 0; i < 3; i++ {
				dy := y + float32(i)*4.5
				p.Fill(ui.Rect{X: x, Y: dy, W: 2, H: 2}, ink, 1)
				p.Fill(ui.Rect{X: x + 4, Y: dy + .5, W: 10, H: 1}, ink, 0)
			}
		case iconTree:
			p.Line(x+2, y+2, x+2, y+10, 1, ink)
			for i := 0; i < 3; i++ {
				left := x + 4
				if i == 0 {
					left = x
				}
				dy := y + float32(i)*4.5
				p.Fill(ui.Rect{X: left, Y: dy, W: 8, H: 3}, ink, .5)
				if i > 0 {
					p.Line(x+2, dy+1, x+4, dy+1, 1, ink)
				}
			}
		case iconSidebar:
			p.Stroke(r, ink, 2, 1)
			p.Line(x+5, y+1, x+5, y+11, 1, ink)
		case iconChevron:
			p.StrokePolyline([][2]float32{{x + .5, y + .5}, {x + 4, y + 3.5}, {x + 7.5, y + .5}}, 1, ink)
		case iconBack:
			p.StrokePolyline([][2]float32{{x + 7, y + 2}, {x + 2, y + 7}, {x + 7, y + 12}}, 1.2, ink)
			p.Line(x+2, y+7, x+13, y+7, 1.2, ink)
		case iconPinOutline:
			p.Fill(r, ink, 7)
			paper := p.Theme().Background
			p.StrokePolyline([][2]float32{{x + 7, y + 3}, {x + 3, y + 7}, {x + 7, y + 11}}, 1.6, paper)
			p.Line(x+3, y+7, x+11, y+7, 1.6, paper)
		case iconSearch:
			p.Stroke(ui.Rect{X: x + .5, Y: y + .5, W: 9.5, H: 9.5}, ink, 5, 1.2)
			p.StrokePolyline([][2]float32{{x + 8.5, y + 8.5}, {x + 13, y + 13}}, 1.2, ink)
		case iconPlus:
			p.Fill(ui.Rect{X: x, Y: y + 5.5, W: 12, H: 1}, ink, 0)
			p.Fill(ui.Rect{X: x + 5.5, Y: y, W: 1, H: 12}, ink, 0)
		case iconMore:
			for i := 0; i < 3; i++ {
				p.Fill(ui.Rect{X: x + .5, Y: y + float32(i)*4.5, W: 2, H: 2}, ink, 1)
			}
		case iconEllipsis:
			for i := 0; i < 3; i++ {
				p.Fill(ui.Rect{X: x + float32(i)*5, Y: y, W: 2, H: 2}, ink, 1)
			}
		case iconList:
			p.Stroke(r, ink, 0, 1)
			for _, dy := range []float32{4, 8} {
				p.Line(x+1, y+dy, x+9, y+dy, 1, ink)
			}
		case iconFolder:
			p.Fill(ui.Rect{X: x, Y: y, W: 6, H: 5}, ink, 1.5)
			p.Fill(ui.Rect{X: x, Y: y + 2, W: 13, H: 9}, ink, 1.5)
		case iconPage:
			p.StrokePolyline([][2]float32{{x + .5, y + .5}, {x + 7.5, y + .5}, {x + 11.5, y + 4.5}, {x + 11.5, y + 13.5}, {x + .5, y + 13.5}, {x + .5, y + .5}}, 1, ink)
			p.StrokePolyline([][2]float32{{x + 7.5, y + .5}, {x + 7.5, y + 4.5}, {x + 11.5, y + 4.5}}, 1, ink)
			for _, dy := range []float32{6.5, 8.5, 10.5} {
				p.Line(x+2.5, y+dy, x+9.5, y+dy, .8, ink)
			}
		}
	})
}
