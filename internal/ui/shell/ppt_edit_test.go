package shell

import (
	"bytes"
	"image"
	"image/png"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/my_office/internal/engine/ppt"
	"github.com/lgqfhwy/my_office/internal/theme"
)

func TestPowerPointEditingAcrossThemes(t *testing.T) {
	for _, preset := range []theme.Preset{theme.Paper, theme.Newsprint, theme.Minimal, theme.Night} {
		t.Run(theme.Get(preset).Name, func(t *testing.T) {
			a := NewApp()
			a.NewSample(KindPPT)
			a.SetThemePreset(preset)
			d := a.activeDoc()
			tt := ui.NewTester(a.View, 1240, 800)
			click := func(label string) {
				t.Helper()
				if err := tt.Click(label); err != nil {
					t.Fatalf("%s: %v; %v", label, err, tt.Texts())
				}
				tt.Frame()
			}
			key := func(mod ui.Modifiers, k ui.Key) { tt.Key(mod, k); tt.Frame() }
			selected := func() *ppt.Shape {
				t.Helper()
				sh := d.Deck.Slides[d.SlideIdx].FindShape(d.SelShapeID)
				if sh == nil {
					t.Fatal("missing selection")
				}
				return sh
			}
			click("+ Slide")
			click("+ Text")
			if selected().Kind != ppt.ShapeText {
				t.Fatal("text insertion")
			}
			click("B")
			click("I")
			click("C")
			click("A+")
			click("Text ▾")
			click("Blue")
			sh := selected()
			if !sh.Bold || !sh.Italic || sh.Align != ppt.AlignCenter || sh.FontSize != 19 || sh.Paragraphs[0].Runs[0].RGB != swatches[4] {
				t.Fatalf("inspector style %+v", sh)
			}
			click("+ Shape ▾")
			click("Right Arrow")
			sh = selected()
			if sh.PresetGeom != "rightArrow" {
				t.Fatal("shape picker")
			}
			click("Fill ▾")
			click("Sage")
			click("Border ▾")
			click("None")
			if sh.HasStroke || sh.FillRGB != swatches[5] {
				t.Fatal("swatches not applied")
			}
			oldX, oldY := sh.X, sh.Y
			key(0, ui.KeyRight)
			key(ui.Shift, ui.KeyUp)
			if sh.X != oldX+1 || sh.Y != oldY-10 {
				t.Fatal("nudge")
			}
			key(ui.Cmd, ui.KeyZ)
			if selected().Y != oldY {
				t.Fatal("undo nudge")
			}
			key(ui.Cmd|ui.Shift, ui.KeyZ)
			if selected().Y != oldY-10 {
				t.Fatal("redo nudge")
			}
			key(ui.Cmd, ui.KeyC)
			key(ui.Cmd, ui.KeyD)
			key(ui.Cmd, ui.KeyV)
			count := len(d.Deck.Slides[d.SlideIdx].Shapes)
			key(0, ui.KeyBackspace)
			if len(d.Deck.Slides[d.SlideIdx].Shapes) != count-1 {
				t.Fatal("delete shortcut")
			}
			click("+ Table")
			sh = selected()
			click("+Row")
			click("+Col")
			click("-Row")
			click("-Col")
			if len(sh.Table.Rows) != 3 || len(sh.Table.ColWidths) != 3 {
				t.Fatal("table dimensions")
			}
			stage := func() (ui.Rect, float32) {
				t.Helper()
				r, ok := tt.Find("Slide canvas")
				if !ok {
					t.Fatal("canvas missing")
				}
				w, _ := d.Deck.StageSize()
				return r, r.W / w
			}
			point := func(x, y float32) (float32, float32) { r, scale := stage(); return r.X + x*scale, r.Y + y*scale }
			// Second column, second row. Hit-testing uses stage-local coordinates.
			x, y := point(sh.X+sh.W*.5, sh.Y+sh.H*.5)
			tt.ClickAt(x, y)
			tt.Frame()
			if d.SelTableRow != 1 || d.SelTableCol != 1 {
				t.Fatalf("selected cell %d,%d", d.SelTableRow, d.SelTableCol)
			}
			tt.ClickAt(x, y)
			tt.Frame()
			tt.Frame()
			if d.inline == nil {
				t.Fatal("double click did not open cell editor")
			}
			tt.Type("result")
			key(0, ui.KeyEnter)
			if d.inline != nil || sh.Table.Cell(1, 1).Text() != "result" {
				t.Fatalf("cell commit: %q", sh.Table.Cell(1, 1).Text())
			}
			click("Cell text")
			key(ui.Cmd, ui.KeyA)
			tt.Type("inspector")
			tt.Frame()
			if sh.Table.Cell(1, 1).Text() != "inspector" {
				t.Fatal("inspector input")
			}
			click("Bg ▾")
			click("Mist")
			if d.Deck.Slides[d.SlideIdx].BgRGB != swatches[1] {
				t.Fatal("background")
			}
			var img bytes.Buffer
			_ = png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 160, 100)))
			if err := d.insertImage("figure.png", img.Bytes()); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			sh = selected()
			oldX, oldY = sh.X, sh.Y
			x, y = point(sh.X+sh.W/2, sh.Y+sh.H/2)
			tt.Press(x, y)
			tt.Move(x+44, y+35)
			tt.Release(x+44, y+35)
			tt.Frame()
			if sh.X == oldX || sh.Y == oldY {
				t.Fatal("body drag did not move image")
			}
			ow, oh := sh.W, sh.H
			x, y = point(sh.X+sh.W, sh.Y+sh.H)
			tt.Move(x, y)
			tt.Frame()
			if tt.Cursor() != ui.CursorResizeNWSE {
				t.Fatalf("corner cursor: %v", tt.Cursor())
			}
			tt.Press(x, y)
			tt.Move(x+70, y+12)
			tt.Release(x+70, y+12)
			tt.Frame()
			if sh.W <= ow || math.Abs(float64(sh.W/sh.H-ow/oh)) > .001 {
				t.Fatalf("image corner drag %.2fx%.2f", sh.W, sh.H)
			}
			x, y = point(sh.X+sh.W, sh.Y+sh.H/2)
			tt.Move(x, y)
			tt.Frame()
			if tt.Cursor() != ui.CursorResizeEW {
				t.Fatalf("edge cursor: %v", tt.Cursor())
			}
			tt.Press(x, y)
			tt.Move(x+30, y)
			tt.Release(x+30, y)
			tt.Frame()
			if sh.H == oh || math.Abs(float64(sh.W/sh.H-ow/oh)) < .01 {
				t.Fatal("edge resize")
			}
			click("Slides")
			click("Duplicate slide")
			if d.SlideIdx != 3 || len(d.Deck.Slides) != 4 {
				t.Fatal("slide duplicate")
			}
			part := d.Deck.Slides[3].Part
			click("Move slide up")
			if d.SlideIdx != 2 || d.Deck.Slides[2].Part != part {
				t.Fatal("move up")
			}
			click("Move slide down")
			click("Delete slide")
			if len(d.Deck.Slides) != 3 {
				t.Fatal("slide delete")
			}
			click("Undo")
			if len(d.Deck.Slides) != 4 {
				t.Fatal("undo slide delete")
			}
			click("Redo")
			click("Slides")
			click("▶ Present")
			if !d.Presenting {
				t.Fatal("presenter")
			}
			key(0, ui.KeyLeft)
			index := d.SlideIdx
			key(ui.Cmd, ui.KeyD)
			key(0, ui.KeyEscape)
			if d.Presenting || index != 1 {
				t.Fatal("presenter navigation")
			}
		})
	}
}

func TestResizeAnchorsAndMinimum(t *testing.T) {
	for i, v := range handles {
		sh := &ppt.Shape{Kind: ppt.ShapeRect, X: 10, Y: 20, W: 100, H: 80}
		start := shapeRect(sh)
		ax, ay := handlePoint(start, (i+4)%8)
		resize(sh, start, i, float32(-v[0])*300, float32(-v[1])*300, false)
		bx, by := handlePoint(shapeRect(sh), (i+4)%8)
		if sh.W < 24 || sh.H < 16 || ax != bx || ay != by {
			t.Fatalf("handle %d lost fixed anchor/minimum", i)
		}
	}
	sh := &ppt.Shape{Kind: ppt.ShapeRect, W: 160, H: 80}
	resize(sh, shapeRect(sh), 4, 40, 5, true)
	if sh.W/sh.H != 2 {
		t.Fatal("shift aspect lock")
	}
}

func TestInlineTextCommitBlurAndCancel(t *testing.T) {
	a := NewApp()
	a.NewSample(KindPPT)
	d := a.activeDoc()
	tt := ui.NewTester(a.View, 1180, 780)
	if err := tt.Click("+ Text"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	sh := d.Deck.Slides[0].FindShape(d.SelShapeID)
	start := func() {
		t.Helper()
		tt.Advance(time.Second)
		canvas, ok := tt.Find("Slide canvas")
		if !ok {
			t.Fatal("missing canvas")
		}
		scale := canvas.W / 960
		x, y := canvas.X+(sh.X+sh.W/2)*scale, canvas.Y+(sh.Y+sh.H/2)*scale
		tt.ClickAt(x, y)
		tt.ClickAt(x, y)
		tt.Frame()
		if d.inline == nil {
			t.Fatal("missing inline text input")
		}
		tt.Key(ui.Cmd, ui.KeyA)
	}
	start()
	tt.Type("discarded")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if d.inline != nil || sh.Text != "New Text" {
		t.Fatal("escape committed edit")
	}
	start()
	tt.Type("accepted")
	// Editing shortcuts belong to the text field while it has focus.
	n := len(d.Deck.Slides[0].Shapes)
	tt.Key(ui.Cmd, ui.KeyD)
	tt.Key(0, ui.KeyLeft)
	if len(d.Deck.Slides[0].Shapes) != n || sh.X != 360 {
		t.Fatal("shape shortcut ran inside input")
	}
	if err := tt.Click("Slides"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if d.inline != nil || sh.Text != "accepted" {
		t.Fatalf("blur lost text: %q", sh.Text)
	}
	if err := tt.Click("Undo"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if d.Deck.Slides[0].FindShape(sh.ID).Text != "New Text" {
		t.Fatal("typing transaction was not undoable")
	}
}
