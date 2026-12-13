package shell

import (
	"path"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/video"

	"github.com/lgqfhwy/silkpane/internal/engine/ppt"
)

type clipResult struct {
	data []byte
	err  error
}

type slideClip struct {
	parent int
	part   string
	ready  chan clipResult
}

// Keep the shape's original poster and editing handles. Only the play button
// opens the video, so selection and moving a poster never start audio.
func (a *App) slideVideos(c *ui.Context, stage ui.Element, d *TabDoc, s *ppt.Slide, scale float32) {
	stage.Children(func() {
		for _, sh := range s.Shapes {
			if sh.VideoPart == "" {
				continue
			}
			x, y := (sh.X+sh.W/2)*scale, (sh.Y+sh.H/2)*scale
			b := ui.ButtonBase(c.Key(sh.ID)).Absolute().Left(x-18).Top(y-18).Size(36, 36).Radius(18).
				Label("Play " + path.Base(sh.VideoPart)).KeepFocus().Cursor(ui.CursorPointer).Background(ui.RGBA(14, 18, 23, .78))
			if b.Hovered() {
				b.Background(ui.RGB(38, 93, 220))
			}
			b.Draw(func(p *ui.Painter, r ui.Rect) {
				var triangle ui.Path
				triangle.MoveTo(r.X+14, r.Y+11).LineTo(r.X+25, r.Y+18).LineTo(r.X+14, r.Y+25)
				p.FillPath(triangle.Close(), ui.RGB(255, 255, 255))
			})
			if b.Clicked() {
				a.openSlideVideo(c, d, sh.VideoPart)
			}
		}
	})
}

func (a *App) openSlideVideo(c *ui.Context, d *TabDoc, part string) {
	// Reuse a single preview per deck so visiting several slides doesn't
	// retain the decompressed bytes of every clip.
	slot := len(a.tabs)
	for i, tab := range a.tabs {
		if v := tab.video; v != nil && v.clip != nil && v.clip.parent == d.ID {
			if v.clip.part == part && v.err == nil {
				if v.player != nil {
					v.player.Play()
				}
				a.activeIdx = i
				c.Invalidate()
				return
			}
			tab.Close()
			slot = i
			break
		}
	}
	// Read from an immutable snapshot off the UI thread. A buffered result
	// can be discarded safely if the preview closes before extraction ends.
	ready := make(chan clipResult, 1)
	pkg, svc := d.Deck.Pkg.Fork(), c.Services()
	go func() {
		data, err := pkg.ReadPartLimit(part, 64<<20)
		ready <- clipResult{data, err}
		svc.Invalidate()
	}()
	clip := &slideClip{parent: d.ID, part: part, ready: ready}
	tab := &TabDoc{ID: a.allocID(), Kind: KindVideo, Title: path.Base(part), video: &videoView{clip: clip}}
	if slot == len(a.tabs) {
		a.tabs = append(a.tabs, tab)
	} else {
		a.tabs[slot] = tab
	}
	a.activeIdx = slot
	c.Invalidate()
}

// OpenData binds the native player on the UI thread. The clip never needs
// a temporary file or an external URL.
func (v *videoView) openClip() {
	select {
	case result := <-v.clip.ready:
		v.clip.ready = nil
		v.err = result.err
		if v.err == nil {
			v.player, v.err = video.OpenData(result.data)
		}
	default:
	}
}
