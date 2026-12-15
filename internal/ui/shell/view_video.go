package shell

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/video"
)

// .ts and .mts belong to the code editor. Codec support is decided by the OS.
var videoExtensions = []string{"mp4", "m4v", "mov", "webm", "mkv", "avi", "3gp", "3g2", "mpg", "mpeg", "m2ts", "wmv", "ogv", "flv"}

func isVideoPath(path string) bool {
	return slices.Contains(videoExtensions, pictureExt(path))
}

type videoView struct {
	player *ui.VideoPlayer
	err    error
	clip   *slideClip
	reveal time.Time
	x, y   float32
}

func (v *videoView) close() {
	if v.player != nil {
		v.player.Close()
		v.player = nil
	}
	v.clip = nil
}

// CloseVideos also stops audible players if the desktop keeps the app alive.
func (a *App) CloseVideos() {
	for _, d := range a.tabs {
		if d.mdImages != nil {
			d.mdImages.stopVideo()
		}
		if d.video != nil {
			d.video.close()
		}
	}
}

// ExitVideoFullScreen restores the workspace when the OS exits fullscreen.
func (a *App) ExitVideoFullScreen() {
	if d := a.displayed; d != nil && d.Kind == KindVideo {
		d.Presenting = false
		a.refreshWindow()
	}
	a.videoOwnsScreen = false
}

func (a *App) toggleVideoScreen(d *TabDoc) {
	d.Presenting = !d.Presenting
	if a.Win != nil {
		if d.Presenting {
			a.videoOwnsScreen = !a.Win.IsFullScreen()
			if a.videoOwnsScreen {
				a.Win.SetFullScreen(true)
			}
		} else if a.videoOwnsScreen {
			a.Win.SetFullScreen(false)
			a.videoOwnsScreen = false
		}
	}
	a.refreshWindow()
}

func videoClock(d time.Duration) string {
	s := int(max(0, d) / time.Second)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

func togglePlayback(p *ui.VideoPlayer) {
	if p.Playing() {
		p.Pause()
	} else {
		p.Play()
	}
}

func (a *App) renderVideo(c *ui.Context, d *TabDoc) {
	v := d.video
	if v == nil {
		return
	}
	if v.player == nil && v.err == nil {
		if v.clip != nil {
			v.openClip()
		} else {
			v.player, v.err = video.Open(d.Path)
		}
		v.reveal = c.Now().Add(2400 * time.Millisecond)
	}
	p := v.player
	if p != nil {
		if err := p.Err(); err != nil {
			v.err = err
			p.Close()
			v.player, p = nil, nil
		}
	}
	keys := !a.palette.Open && !a.filterFocused && !a.moreOpen && !a.titleMenuOpen && a.closeDoc == nil && !c.FocusTakesText()
	if keys && d.Presenting && c.Shortcut(0, ui.KeyEscape) {
		a.toggleVideoScreen(d)
	} else if keys && v.clip != nil && c.Shortcut(0, ui.KeyEscape) {
		a.CloseActiveTab()
		return
	}
	canvas := ui.Box(c.Key(d.ID)).Fill().Clip().Center().Background(ui.RGB(18, 19, 21))
	canvas.Children(func() {
		if v.err != nil {
			a.videoError(c, d)
			return
		}
		if p == nil {
			ui.Spinner(c)
			return
		}
		picture := ui.Video(c.Key("video"), p).Fill().Fit(ui.Contain).Label("Video")
		if picture.DoubleClicked() || keys && c.Shortcut(0, ui.KeyF) {
			a.toggleVideoScreen(d)
			c.Invalidate()
		}
		if !p.Ready() || p.Buffering() {
			ui.Spinner(c).Absolute()
		}
		if keys {
			step := 5 * time.Second
			switch {
			case c.Shortcut(0, ui.KeySpace):
				togglePlayback(p)
			case c.Shortcut(0, ui.KeyLeft):
				p.Seek(max(0, p.Position()-step))
			case c.Shortcut(0, ui.KeyRight):
				if p.Duration() > 0 {
					p.Seek(min(p.Duration(), p.Position()+step))
				}
			}
		}
		x, y, over := canvas.PointerPosition()
		if over && (v.x != x || v.y != y) {
			v.x, v.y = x, y
			v.reveal = c.Now().Add(2200 * time.Millisecond)
		}
		remaining := v.reveal.Sub(c.Now())
		if remaining > 0 {
			c.After(remaining)
		}
		if remaining > 0 || !p.Playing() || c.Preferences().NoHover || over && y > canvas.Bounds().H-86 || canvas.FocusWithin() {
			a.videoControls(c, d, p)
		}
	})
}

func (d *TabDoc) localVideo() bool {
	return d.Kind == KindVideo && d.video != nil && d.video.clip == nil && isVideoPath(d.Path)
}

func (a *App) videoError(c *ui.Context, d *TabDoc) {
	ui.Column(c).MaxWidthPercent(90).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Text(c, "Video unavailable").FontSize(17).FontWeight(600).TextColor(ui.RGB(250, 250, 250))
		ui.Text(c, d.video.err.Error()).FontSize(13).TextColor(ui.RGB(193, 197, 203))
		if d.localVideo() {
			if ui.Button(c, "Open in default player").Clicked() {
				a.externalVideo(d)
			}
		} else if ui.Button(c, "Close preview").Clicked() {
			a.CloseActiveTab()
		}
	})
}

func (a *App) externalVideo(d *TabDoc) {
	if d.video.player != nil {
		d.video.player.Pause()
	}
	if err := mygo.Shell.OpenPath(d.Path); err != nil {
		a.fail(err.Error())
	}
}

func videoTimeline(c *ui.Context, p *ui.VideoPlayer) {
	seconds, duration := p.Position().Seconds(), p.Duration().Seconds()
	slider := ui.Slider(c.Key("seek"), &seconds, 0, max(.001, duration)).
		KeepFocus().Label("Position").Grow(1).Width(0).Disabled(duration <= 0)
	if slider.Changed() && duration > 0 {
		p.Seek(time.Duration(seconds * float64(time.Second)))
	}
}

func (a *App) videoControls(c *ui.Context, d *TabDoc, p *ui.VideoPlayer) {
	width := min(710, max(0, a.paneWidth-36))
	ui.Row(c.Key("playback")).Absolute().Left((a.paneWidth-width)/2).Bottom(18).Width(width).Height(48).
		PaddingX(10).AlignItems(ui.Center).Gap(6).Radius(14).Background(ui.RGBA(250, 251, 252, .96)).
		Shadow(0, 3, 14, 0, ui.RGBA(0, 0, 0, .22)).Children(func() {
		action := "Play"
		if d.video.clip != nil && videoButton(c, "Back to slide", "Back").Clicked() {
			a.CloseActiveTab()
			return
		}
		if p.Playing() {
			action = "Pause"
		}
		if videoButton(c, action, "").Clicked() {
			togglePlayback(p)
		}
		ink := ui.RGB(48, 52, 58)
		ui.Text(c, videoClock(p.Position())).SingleLine().FontSize(12).TextColor(ink).FontFeatures("tnum")
		videoTimeline(c, p)
		ui.Text(c, videoClock(p.Duration())).SingleLine().FontSize(12).TextColor(ink).FontFeatures("tnum")
		action = "Mute"
		if p.Muted() {
			action = "Unmute"
		}
		if videoButton(c, action, "").Clicked() {
			if p.Muted() && p.Volume() == 0 {
				p.SetVolume(1)
			}
			p.SetMuted(!p.Muted())
		}
		if width > 500 {
			volume := p.Volume()
			if p.Muted() {
				volume = 0
			}
			if ui.Slider(c.Key("volume"), &volume, 0, 1).KeepFocus().Width(72).Label("Volume").Changed() {
				p.SetVolume(volume).SetMuted(volume == 0)
			}
		}
		if videoButton(c, "Playback speed", fmt.Sprintf("%g×", p.Rate())).Clicked() {
			rate := p.Rate() + .25
			if rate > 2 {
				rate = .5
			}
			p.SetRate(rate)
		}
		action = "Full screen"
		if d.Presenting {
			action = "Exit full screen"
		}
		if videoButton(c, action, "").Clicked() {
			a.toggleVideoScreen(d)
			c.Invalidate()
		}
	})
}

func videoButton(c *ui.Context, label, text string) ui.Element {
	b := ui.ButtonBase(c.Key(label)).Label(label).Tooltip(label).KeepFocus().Size(30, 30).Shrink(0).Center().Radius(7).Cursor(ui.CursorPointer)
	if b.Hovered() || b.Focused() {
		b.Background(ui.RGB(223, 227, 232))
	}
	ink := ui.RGB(34, 38, 43)
	if text != "" {
		b.Width(44).Children(func() { ui.Text(c, text).FontSize(12).FontWeight(600).TextColor(ink) })
		return b
	}
	return b.Draw(func(p *ui.Painter, r ui.Rect) {
		x, y := r.X+15, r.Y+15
		var path ui.Path
		switch label {
		case "Play":
			path.MoveTo(x-5, y-7).LineTo(x+7, y).LineTo(x-5, y+7)
			p.FillPath(path.Close(), ink)
		case "Pause":
			for _, dx := range []float32{-5, 1} {
				p.Fill(ui.Rect{X: x + dx, Y: y - 7, W: 4, H: 14}, ink, 1)
			}
		case "Mute", "Unmute":
			path.MoveTo(x-8, y-3).LineTo(x-5, y-3).LineTo(x, y-7).LineTo(x, y+7).LineTo(x-5, y+3).LineTo(x-8, y+3)
			p.FillPath(path.Close(), ink)
			var sound ui.Path
			if label == "Mute" {
				sound.MoveTo(x+3, y-3).QuadTo(x+6, y, x+3, y+3)
				sound.MoveTo(x+6, y-5).QuadTo(x+11, y, x+6, y+5)
			} else {
				sound.MoveTo(x+3, y-2.5).LineTo(x+8, y+2.5)
				sound.MoveTo(x+3, y+2.5).LineTo(x+8, y-2.5)
			}
			p.StrokePath(&sound, 1.6, ink)
		default:
			outer, inner := float32(7), float32(2)
			if label == "Exit full screen" {
				outer, inner = inner, outer
			}
			for _, i := range []float32{-1, 1} {
				for _, j := range []float32{-1, 1} {
					p.Line(x+i*outer, y+j*outer, x+i*outer, y+j*inner, 1.7, ink)
					p.Line(x+i*outer, y+j*outer, x+i*inner, y+j*outer, 1.7, ink)
				}
			}
		}
	})
}
