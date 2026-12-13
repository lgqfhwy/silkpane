package shell

import (
	"context"
	"math"
	"path/filepath"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/silkpane/internal/theme"
)

type pictureResult struct {
	src ui.ImageSource
	err error
}

type pictureView struct {
	src                             ui.ImageSource
	ready                           chan pictureResult
	cancel                          context.CancelFunc
	neighbor                        chan string
	message                         string
	fit, grid                       bool
	zoom, dx, dy, px, py            float32
	dragging                        bool
	w, h, areaW, areaH, screenScale float32
	reveal                          time.Time
}

// Keep zoom and pan when switching tabs, but only keep full-resolution
// pixels for the visible tab. A closed tab never receives a late result.
func (v *pictureView) release() {
	if v.cancel != nil {
		v.cancel()
	}
	v.src, v.ready, v.cancel, v.neighbor = nil, nil, nil, nil
	v.dragging = false
	v.message = ""
}

func (v *pictureView) receive(c *ui.Context, doc *TabDoc) {
	if v.src != nil || v.message != "" {
		return
	}
	if v.ready == nil {
		req := pictureRequest{path: doc.Path}
		if doc.Editor != nil {
			source := doc.Editor.Buffer.String()
			req.source = &source
		}
		ctx, cancel := context.WithCancel(context.Background())
		v.cancel = cancel
		v.ready = make(chan pictureResult, 1)
		ready, svc := v.ready, c.Services()
		go func() {
			b, err := req.decode(ctx)
			if ctx.Err() == nil {
				ready <- pictureResult{b, err}
				svc.Invalidate()
			}
		}()
	}
	select {
	case res := <-v.ready:
		v.cancel()
		v.cancel, v.ready = nil, nil
		if res.err != nil {
			v.message = res.err.Error()
			return
		}
		v.src = res.src
		v.w, v.h = ui.ImageSize(res.src)
	default:
	}
}

func (v *pictureView) maxZoom() float32 {
	// MyGo rasterizes SVGs at the displayed size, up to 4096 device pixels.
	if _, ok := v.src.(*ui.SVG); ok {
		return min(16, 4095/max(v.w, v.h)) / v.screenScale
	}
	return 16 / v.screenScale
}

func (v *pictureView) fitWindow() {
	v.fit = true
	v.layout(v.areaW, v.areaH, v.screenScale)
	v.reveal = time.Now().Add(1200 * time.Millisecond)
}

func (v *pictureView) zoomKey(key ui.Key) {
	if v.src == nil || v.screenScale == 0 {
		return
	}
	x, y := v.areaW/2, v.areaH/2
	switch key {
	case ui.KeyEqual:
		v.at(x, y, v.zoom*1.25)
	case ui.KeyMinus:
		v.at(x, y, v.zoom/1.25)
	case ui.Key0:
		v.at(x, y, 1/v.screenScale)
	case ui.Key9:
		v.fitWindow()
	}
}

func (v *pictureView) clamp() {
	halfX := max(0, (v.w*v.zoom-v.areaW)/2)
	halfY := max(0, (v.h*v.zoom-v.areaH)/2)
	v.dx = min(halfX, max(-halfX, v.dx))
	v.dy = min(halfY, max(-halfY, v.dy))
}

func (v *pictureView) layout(w, h, scale float32) {
	v.areaW, v.areaH = w, h
	v.screenScale = max(scale, 1)
	if v.fit || v.zoom <= 0 {
		v.zoom = min(1, max(1, w-48)/v.w, max(1, h-48)/v.h)
		v.dx, v.dy = 0, 0
	}
	v.zoom = min(v.zoom, v.maxZoom())
	v.clamp()
}

func (v *pictureView) at(x, y, z float32) {
	if v.zoom <= 0 || !(z > 0) {
		return
	}
	z = max(.01/v.screenScale, min(z, v.maxZoom()))
	r := z / v.zoom
	v.fit = false
	v.dx = (x-v.areaW/2)*(1-r) + v.dx*r
	v.dy = (y-v.areaH/2)*(1-r) + v.dy*r
	v.zoom = z
	v.clamp()
	v.reveal = time.Now().Add(1200 * time.Millisecond)
}

func (v *pictureView) input(e ui.InputEvent) bool {
	switch e.Kind {
	case ui.InputZoom:
		v.at(e.X, e.Y, v.zoom*e.Scale)
	case ui.InputPointerDown:
		if e.Button != 0 {
			return false
		}
		if e.Clicks == 2 {
			if v.fit {
				v.at(e.X, e.Y, 1/v.screenScale)
			} else {
				v.fitWindow()
			}
		} else {
			v.dragging = true
			v.px = e.X
			v.py = e.Y
		}
	case ui.InputPointerMove:
		if !v.dragging {
			return false
		}
		v.dx += e.X - v.px
		v.dy += e.Y - v.py
		v.px, v.py = e.X, e.Y
		v.clamp()
	case ui.InputPointerUp:
		v.dragging = false
	case ui.InputScroll:
		if e.Precise && e.Mods&ui.Cmd == 0 {
			v.dx -= e.DX
			v.dy -= e.DY
			v.clamp()
		} else if e.DY != 0 {
			v.at(e.X, e.Y, v.zoom*float32(math.Exp(float64(-e.DY)*.005)))
		}
	default:
		return false
	}
	return true
}

func (v *pictureView) paint(p *ui.Painter, r ui.Rect) {
	v.layout(r.W, r.H, p.Scale())
	w, h := v.w*v.zoom, v.h*v.zoom
	dst := ui.Rect{X: r.X + (r.W-w)/2 + v.dx, Y: r.Y + (r.H-h)/2 + v.dy, W: w, H: h}
	if v.grid {
		// Only draw cells intersecting the viewport.
		for y := max(0, int((r.Y-dst.Y)/12)); float32(y)*12 < h && dst.Y+float32(y)*12 < r.Y+r.H; y++ {
			for x := max(0, int((r.X-dst.X)/12)); float32(x)*12 < w && dst.X+float32(x)*12 < r.X+r.W; x++ {
				color := ui.RGB(255, 255, 255)
				if (x+y)%2 == 0 {
					color = ui.RGB(226, 228, 230)
				}
				a, b := float32(x)*12, float32(y)*12
				p.Fill(ui.Rect{X: dst.X + a, Y: dst.Y + b, W: min(12, w-a), H: min(12, h-b)}, color, 0)
			}
		}
	}
	p.Image(v.src, dst, ui.FillBox)
}

func (order workspaceOrder) neighborImage(path string, step int) string {
	files, err := order.readDirectory(filepath.Dir(path), 0)
	if err != nil {
		return ""
	}
	i := slices.IndexFunc(files, func(f *fsEntry) bool { return f.Path == path })
	if i < 0 {
		return ""
	}
	for i += step; i >= 0 && i < len(files); i += step {
		if !files[i].IsDir && slices.Contains(pictureExtensions, pictureExt(files[i].Name)) {
			return files[i].Path
		}
	}
	return ""
}

func (a *App) renderPicture(c *ui.Context, d *TabDoc, p theme.Palette) {
	v := d.picture
	if v == nil {
		return
	}
	if !a.palette.Open && !a.filterFocused && !a.titleMenuOpen && !a.moreOpen && a.closeDoc == nil {
		for _, key := range []ui.Key{ui.KeyEqual, ui.KeyMinus, ui.Key0, ui.Key9} {
			if c.Shortcut(ui.Cmd, key) {
				v.zoomKey(key)
			}
		}
		if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyEqual) {
			v.zoomKey(ui.KeyEqual)
		}
		step := 0
		if c.Shortcut(0, ui.KeyLeft) {
			step = -1
		}
		if c.Shortcut(0, ui.KeyRight) {
			step = 1
		}
		if step != 0 && v.neighbor == nil {
			v.neighbor = make(chan string, 1)
			order, path, dest, svc := a.files.order, d.Path, v.neighbor, c.Services()
			go func() {
				dest <- order.neighborImage(path, step)
				svc.Invalidate()
			}()
		}
		select {
		case path := <-v.neighbor:
			v.neighbor = nil
			if path != "" {
				a.openPath(path, !dirty(d))
				c.Invalidate()
				return
			}
		default:
		}
	}
	v.receive(c, d)
	bg := ui.RGB(244, 245, 246)
	if v.src == nil {
		msg := "Opening image…"
		if v.message != "" {
			msg = v.message
		}
		ui.Column(c).Fill().Background(bg).Padding(24).Center().Children(func() {
			ui.Text(c, msg).TextColor(p.TextMuted).FontSize(13)
		})
		return
	}
	if v.zoom == 0 {
		w, h := c.Size()
		v.layout(w, h, 1)
	}
	canvas := ui.Box(c.Key(d.ID)).Fill().Clip().Background(bg).Label("Image preview").Focusable().HandleInput(v.input).Draw(v.paint)
	canvas.ContextMenu(func(m *ui.Menu) {
		if m.Item("Fit to window").Shortcut(ui.Cmd, ui.Key9).Chosen() {
			v.fitWindow()
		}
		if m.Item("Actual pixels").Shortcut(ui.Cmd, ui.Key0).Chosen() {
			v.zoomKey(ui.Key0)
		}
		if pictureExt(d.Path) == "svg" {
			a.svgMenu(m, d)
		}
		if m.Item("Transparency grid").Checked(v.grid).Chosen() {
			v.grid = !v.grid
		}
	})
	_, y, hover := canvas.PointerPosition()
	if left := time.Until(v.reveal); left > 0 || hover && y > v.areaH-64 {
		if left > 0 {
			c.After(left)
		}
		ui.Row(c.Key("image-info")).Absolute().Bottom(14).Right(18).PassThrough().Padding(5, 10).Radius(6).Background(ui.RGBA(26, 31, 37, .76)).Children(func() {
			ui.Textf(c, "%.0f × %.0f    ·    %.0f%%", v.w, v.h, v.zoom*v.screenScale*100).FontSize(12).TextColor(ui.RGB(255, 255, 255))
		})
	}
}
