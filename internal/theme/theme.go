// Package theme defines MyOffice's four Typora-inspired minimalist themes:
// Paper (default), Newsprint, Minimal, and Night.
package theme

import (
	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/my_office/internal/core/highlight"
)

// Preset identifies a minimalist visual theme.
type Preset int

const (
	Paper Preset = iota
	Newsprint
	Minimal
	Night
)

// Palette holds semantic UI & typography colors tuned for calm, long-form reading and writing.
type Palette struct {
	Name       string
	Dark       bool
	PaperBg    ui.Color // Main canvas paper surface
	DeskBg     ui.Color // Subtle backdrop behind A4/Slide/PDF pages
	SidebarBg  ui.Color // Translucent/soft sidebar surface
	Surface    ui.Color // Elevated pill / card surface
	Border     ui.Color // Hairline divider
	Text       ui.Color // Primary ink
	TextMuted  ui.Color // Secondary / Focus-mode dimmed ink
	Accent     ui.Color // Crisp focus & selection accent
	AccentSoft ui.Color // Soft tint for selected cells / active tab
	GridLine   ui.Color // Ultra-light Excel gridline
	HeaderBg   ui.Color // Excel column/row header fill
	CodeBg     ui.Color // Code block background
	Danger     ui.Color
	Success    ui.Color

	FileSelection ui.Color // Active file row background
	FileMarker    ui.Color // Active file's leading edge

	// Syntax highlight colors
	SynKeyword ui.Color
	SynString  ui.Color
	SynNumber  ui.Color
	SynComment ui.Color
	SynKey     ui.Color
	SynTag     ui.Color
	SynPunct   ui.Color
	SynLiteral ui.Color
}

var presets = []Palette{
	Paper: {
		Name:       "Paper",
		Dark:       false,
		PaperBg:    ui.RGB(255, 255, 255),
		DeskBg:     ui.RGB(244, 245, 247),
		SidebarBg:  ui.RGB(250, 250, 250),
		Surface:    ui.RGB(243, 244, 246),
		Border:     ui.RGB(230, 230, 230),
		Text:       ui.RGB(31, 35, 40),
		TextMuted:  ui.RGB(87, 96, 106), // WCAG AA >= 5.5:1 on white & toolbar
		Accent:     ui.RGB(37, 99, 235),
		AccentSoft: ui.RGBA(37, 99, 235, 0.10),
		GridLine:   ui.RGB(234, 236, 240),
		HeaderBg:   ui.RGB(249, 250, 251),
		CodeBg:     ui.RGB(246, 248, 250),
		Danger:     ui.RGB(220, 38, 38),
		Success:    ui.RGB(22, 163, 74),

		FileSelection: ui.RGB(238, 238, 238),
		FileMarker:    ui.RGB(119, 119, 119),
		SynKeyword:    ui.RGB(147, 51, 234),
		SynString:     ui.RGB(21, 128, 61),
		SynNumber:     ui.RGB(194, 65, 12),
		SynComment:    ui.RGB(148, 163, 184),
		SynKey:        ui.RGB(29, 78, 216),
		SynTag:        ui.RGB(3, 105, 161),
		SynPunct:      ui.RGB(100, 116, 139),
		SynLiteral:    ui.RGB(180, 83, 9),
	},
	Newsprint: {
		Name:       "Newsprint",
		Dark:       false,
		PaperBg:    ui.RGB(248, 245, 238),
		DeskBg:     ui.RGB(238, 233, 223),
		SidebarBg:  ui.RGB(243, 242, 238),
		Surface:    ui.RGB(236, 231, 220),
		Border:     ui.RGB(220, 213, 200),
		Text:       ui.RGB(44, 40, 36),
		TextMuted:  ui.RGB(94, 86, 77), // WCAG AA >= 5.2:1 on warm newsprint
		Accent:     ui.RGB(154, 107, 47),
		AccentSoft: ui.RGBA(154, 107, 47, 0.12),
		GridLine:   ui.RGB(225, 219, 208),
		HeaderBg:   ui.RGB(241, 236, 225),
		CodeBg:     ui.RGB(240, 235, 225),
		Danger:     ui.RGB(185, 28, 28),
		Success:    ui.RGB(21, 128, 61),

		FileSelection: ui.RGB(231, 227, 218),
		FileMarker:    ui.RGB(115, 102, 84),
		SynKeyword:    ui.RGB(126, 34, 206),
		SynString:     ui.RGB(63, 98, 18),
		SynNumber:     ui.RGB(180, 83, 9),
		SynComment:    ui.RGB(140, 132, 122),
		SynKey:        ui.RGB(133, 77, 14),
		SynTag:        ui.RGB(15, 118, 110),
		SynPunct:      ui.RGB(120, 113, 108),
		SynLiteral:    ui.RGB(154, 52, 18),
	},
	Minimal: {
		Name:       "Minimal",
		Dark:       false,
		PaperBg:    ui.RGB(250, 250, 250),
		DeskBg:     ui.RGB(240, 240, 242),
		SidebarBg:  ui.RGB(245, 245, 247),
		Surface:    ui.RGB(238, 239, 242),
		Border:     ui.RGB(226, 226, 230),
		Text:       ui.RGB(17, 24, 39),
		TextMuted:  ui.RGB(82, 82, 91), // WCAG AA >= 6.0:1 on minimal paper
		Accent:     ui.RGB(39, 39, 42),
		AccentSoft: ui.RGBA(39, 39, 42, 0.08),
		GridLine:   ui.RGB(231, 231, 235),
		HeaderBg:   ui.RGB(244, 244, 246),
		CodeBg:     ui.RGB(243, 243, 245),
		Danger:     ui.RGB(220, 38, 38),
		Success:    ui.RGB(22, 163, 74),

		FileSelection: ui.RGB(231, 231, 233),
		FileMarker:    ui.RGB(105, 105, 110),
		SynKeyword:    ui.RGB(63, 63, 70),
		SynString:     ui.RGB(22, 101, 52),
		SynNumber:     ui.RGB(154, 52, 18),
		SynComment:    ui.RGB(161, 161, 170),
		SynKey:        ui.RGB(24, 24, 27),
		SynTag:        ui.RGB(30, 64, 175),
		SynPunct:      ui.RGB(113, 113, 122),
		SynLiteral:    ui.RGB(113, 63, 18),
	},
	Night: {
		Name:       "Night",
		Dark:       true,
		PaperBg:    ui.RGB(28, 30, 34),
		DeskBg:     ui.RGB(21, 23, 26),
		SidebarBg:  ui.RGB(23, 25, 29),
		Surface:    ui.RGB(37, 40, 46),
		Border:     ui.RGB(50, 54, 62),
		Text:       ui.RGB(226, 229, 235),
		TextMuted:  ui.RGB(134, 142, 156),
		Accent:     ui.RGB(96, 165, 250),
		AccentSoft: ui.RGBA(96, 165, 250, 0.16),
		GridLine:   ui.RGB(42, 46, 54),
		HeaderBg:   ui.RGB(32, 35, 41),
		CodeBg:     ui.RGB(34, 37, 43),
		Danger:     ui.RGB(248, 113, 113),
		Success:    ui.RGB(74, 222, 128),

		FileSelection: ui.RGB(45, 48, 54),
		FileMarker:    ui.RGB(155, 161, 170),
		SynKeyword:    ui.RGB(192, 132, 252),
		SynString:     ui.RGB(134, 239, 172),
		SynNumber:     ui.RGB(251, 146, 60),
		SynComment:    ui.RGB(100, 116, 139),
		SynKey:        ui.RGB(147, 197, 253),
		SynTag:        ui.RGB(56, 189, 248),
		SynPunct:      ui.RGB(148, 163, 184),
		SynLiteral:    ui.RGB(253, 186, 116),
	},
}

// Get returns the Palette for a preset.
func Get(p Preset) Palette {
	if int(p) < 0 || int(p) >= len(presets) {
		return presets[Paper]
	}
	return presets[p]
}

// ColorFor maps a syntax token Kind to a theme-matched color.
func (p Palette) ColorFor(k highlight.Kind) ui.Color {
	switch k {
	case highlight.Keyword:
		return p.SynKeyword
	case highlight.String:
		return p.SynString
	case highlight.Number:
		return p.SynNumber
	case highlight.Comment:
		return p.SynComment
	case highlight.Key:
		return p.SynKey
	case highlight.Tag:
		return p.SynTag
	case highlight.Punct:
		return p.SynPunct
	case highlight.Literal:
		return p.SynLiteral
	default:
		return p.Text
	}
}

// ToUITheme builds a MyGo *ui.Theme synchronized with our Typora Palette.
func (p Palette) ToUITheme() *ui.Theme {
	base := ui.LightTheme()
	if p.Dark {
		base = ui.DarkTheme()
	}
	t := *base
	t.Background = p.PaperBg
	t.Surface = p.SidebarBg
	t.Border = p.Border
	t.Text = p.Text
	t.TextMuted = p.TextMuted
	t.Accent = p.Accent
	return &t
}
