package shell

import (
	"os"
	"path/filepath"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/video"
)

// A document owns at most one inline player. Parsing a link never opens it.
type markdownVideo struct {
	index   int
	rel     string
	path    string
	visible bool
	player  *ui.VideoPlayer
	err     error
}

func (m *markdownImages) close() {
	m.stopVideo()
	m.cancel()
}

func (m *markdownImages) stopVideo() {
	if m.preview != nil && m.preview.player != nil {
		m.preview.player.Close()
	}
	m.preview = nil
}

func (m *markdownImages) videoPath(dest string) string {
	if dest == "" {
		return ""
	}
	rel, _ := m.relativePath(dest, videoExtensions)
	return rel
}

// The OS player opens a filename, so pass the resolved file and reject
// links into other directories or to non-video files before opening.
func (m *markdownImages) resolveVideo(rel string) (string, error) {
	root, err := filepath.EvalSymlinks(m.root)
	if err != nil {
		return "", err
	}
	path, err := filepath.EvalSymlinks(filepath.Join(root, rel))
	if err != nil {
		return "", err
	}
	target, err := filepath.Rel(root, path)
	if err != nil || !filepath.IsLocal(target) || !isVideoPath(path) {
		return "", os.ErrPermission
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return "", os.ErrNotExist
	}
	return path, nil
}

func (m *markdownImages) videoBlock(c *ui.Context, index int, rel string, open func(string)) {
	name := filepath.Base(rel)
	v := m.preview
	if v == nil || v.index != index || v.rel != rel {
		btn := ui.ButtonBase(c).Label("Play "+name).KeepFocus().AlignSelf(ui.Start).MaxWidthPercent(100).
			Padding(8, 12).Gap(8).AlignItems(ui.Center).Radius(8).Background(ui.RGB(240, 243, 248)).Cursor(ui.CursorPointer)
		btn.Children(func() {
			ui.Text(c, "▶").FontSize(12).TextColor(ui.RGB(37, 94, 211))
			ui.Text(c, name).SingleLine().TruncateMiddle().FontSize(14)
		})
		if btn.Clicked() {
			m.stopVideo()
			v = &markdownVideo{index: index, rel: rel, visible: true}
			m.preview = v
			v.path, v.err = m.resolveVideo(rel)
			if v.err == nil {
				v.player, v.err = video.Open(v.path)
			}
			c.Invalidate()
		}
		return
	}
	v.visible = true
	p := v.player
	if p != nil && p.Err() != nil {
		v.err = p.Err()
		p.Close()
		v.player, p = nil, nil
	}
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		if p != nil {
			ui.Video(c, p).FillWidth().Height(220).Fit(ui.Contain).Radius(8).Background(ui.RGB(18, 19, 21)).Label(name)
		}
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
			if p == nil {
				ui.Text(c, "Video unavailable").Grow(1).Width(0).FontSize(13).Tooltip(v.err.Error())
			} else {
				action := "Play"
				if p.Playing() {
					action = "Pause"
				}
				if videoButton(c, action, "").Clicked() {
					togglePlayback(p)
				}
				videoTimeline(c, p)
			}
			if v.path != "" && ui.Button(c, "Open in tab").KeepFocus().Clicked() {
				m.stopVideo()
				open(v.path)
			}
			if ui.Button(c, "Close").KeepFocus().Clicked() {
				m.stopVideo()
				c.Invalidate()
			}
		})
	})
}
