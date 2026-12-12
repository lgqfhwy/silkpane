// Package theme defines Silkpane's Paper palette.
package theme

import (
	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/silkpane/internal/core/highlight"
)

// Palette holds the colors used by the workspace and document views.
type Palette struct {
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

var defaultPalette = Palette{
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
}

// Default returns a copy of the Paper palette.
func Default() Palette {
	return defaultPalette
}

// ColorFor returns the syntax highlighting color for k.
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

// ToUITheme applies the palette to MyGo's light widget defaults.
func (p Palette) ToUITheme() *ui.Theme {
	t := ui.LightTheme()
	t.Background = p.PaperBg
	t.Surface = p.SidebarBg
	t.Border = p.Border
	t.Text = p.Text
	t.TextMuted = p.TextMuted
	t.Accent = p.Accent
	return t
}
