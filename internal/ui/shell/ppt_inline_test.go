package shell

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/silkpane/internal/engine/ppt"
)

func TestSlideEditAtPointAndFormat(t *testing.T) {
	deck, err := ppt.OpenPPTX("../../engine/ppt/testdata/quarterly.pptx")
	if err != nil {
		t.Fatal(err)
	}
	a := NewApp()
	a.openPPTTab("Quarterly", deck)
	d := a.activeDoc()
	d.Dirty = false
	tt := ui.NewTester(a.View, 1180, 780)
	canvas, ok := tt.Find("Slide canvas")
	if !ok {
		t.Fatal("canvas")
	}
	w, _ := deck.StageSize()
	scale := canvas.W / w
	sh := deck.Slides[0].Shapes[0]
	orig := shapeRect(sh)
	box := canvasRect(orig, canvas, scale)
	body, ins, anchor := sh.TextBox()
	lay := layoutSlideText(box, body, ins, anchor, scale)
	point := func(i, offset int) (float32, float32) {
		p := lay.paras[i]
		caret := p.layout.CaretAt(ui.TextCaretPosition{Index: offset})
		return box.X + p.x + caret.X, box.Y + p.y + caret.Y + caret.H/2
	}
	x, y := point(0, 2)
	tt.ClickAt(x, y)
	tt.ClickAt(x, y)
	tt.Type("123")
	e := d.inline
	if e == nil || e.text != "Sp123ring report\nSecond paragraph" || !d.isEdited() || d.Dirty || sh.EditableText() != body.String() {
		t.Fatalf("click and type: %v", e)
	}
	tt.Command("undo")
	if e.text != body.String() || d.isEdited() {
		t.Fatal("undo failed")
	}
	tt.Advance(time.Second)
	x, y = point(1, 0)
	x2, _ := point(1, 6)
	tt.Press(x, y)
	tt.Move(x2, y)
	tt.Release(x2, y)
	tt.Key(ui.Cmd, ui.KeyB)
	r := e.body[1].Runs
	if len(r) != 2 || r[0].Text != "Second" || !r[0].Bold || r[1].Bold || shapeRect(sh) != orig || !e.body[0].Runs[1].Italic {
		t.Fatalf("drag and format: %+v", r)
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Type("段内")
	tt.Key(0, ui.KeyEnter)
	tt.SetClipboard("新增\r\n中文")
	tt.Command("paste")
	want := "Spring report\nSecond\n段内\n新增\n中文 paragraph"
	if d.inline != e || e.text != want || len(e.body) != 4 {
		t.Fatalf("multiline edit: %q", e.text)
	}
	tt.ClickAt(canvas.X+canvas.W/2, canvas.Y+canvas.H-40)
	if d.inline != nil || sh.EditableText() != want || !d.Dirty {
		t.Fatal("outside click lost edit")
	}
	table := deck.Slides[0].Shapes[2]
	x, y = canvas.X+(table.X+22)*scale, canvas.Y+(table.Y+20)*scale
	tt.ClickAt(x, y)
	tt.ClickAt(x, y)
	tt.Command("selectAll")
	tt.SetClipboard("华北区\n复盘进度\n下月计划")
	tt.Command("paste")
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyBackspace)
	if d.inline == nil || d.inline.preview.H <= table.H {
		t.Fatal("cell did not grow")
	}
	path := filepath.Join(t.TempDir(), "check.pptx")
	if err := d.Save(path); err != nil {
		t.Fatal(err)
	}
	if d.inline == nil || d.isEdited() {
		t.Fatal("save lost the cell editor or left it dirty")
	}
	tt.Key(0, ui.KeyBackspace)
	if d.inline == nil || d.inline.text != "华北区\n复盘进度\n下月计" || !d.isEdited() {
		t.Fatal("backspace after save did not stay in the cell")
	}
	tt.Key(0, ui.KeyEscape)
	if d.isEdited() || table.Table.Cell(0, 0).Text() != "华北区\n复盘进度\n下月计划" {
		t.Fatal("escape discarded saved text")
	}
	saved, err := ppt.OpenPPTX(path)
	if err != nil {
		t.Fatal(err)
	}
	shapes := saved.Slides[0].Shapes
	if shapes[0].EditableText() != want || len(shapes[0].Paragraphs) != 4 || !shapes[0].Paragraphs[1].Runs[0].Bold || shapes[2].Table.Cell(0, 0).Text() != "华北区\n复盘进度\n下月计划" || shapes[2].Table.Cell(0, 1).Text() != "South" {
		t.Fatal("slide changed on round trip")
	}
}

func TestNewTextCompositionAndOverflow(t *testing.T) {
	a := NewApp()
	a.NewSample(KindPPT)
	d := a.activeDoc()
	tt := ui.NewTester(a.View, 1180, 780)
	chooseTitleAction(t, tt, "Insert")
	if err := tt.Click("+ Text"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	e := d.inline
	if e == nil || e.Selection().Range.End != len("New Text") {
		t.Fatal("placeholder not selected")
	}
	tt.Compose("pin", 3)
	tt.Compose("pin yin", 7)
	tt.Type("拼音")
	if e.text != "拼音" || e.mark != nil {
		t.Fatalf("composition: %q", e.text)
	}
	tt.Command("undo")
	if e.text != "New Text" {
		t.Fatal("composition should undo together")
	}
	tt.Command("redo")
	tt.Type("🙂")
	tt.Key(0, ui.KeyBackspace)
	if e.text != "拼音" {
		t.Fatalf("emoji deletion: %q", e.text)
	}
	tt.SetClipboard("\n一\n二\n三\n四\n五\n六\n末行")
	tt.Command("paste")
	oldH := e.shape.H
	last := e.caretRect(e.caret)
	if e.preview.H <= oldH || last.Y <= e.box.Y+oldH*e.scale {
		t.Fatal("test must reach below the original box")
	}
	tt.Key(ui.Cmd, ui.KeyEnter)
	canvas, _ := tt.Find("Slide canvas")
	x, y := canvas.X+last.X, canvas.Y+last.Y+last.H/2
	tt.ClickAt(x, y)
	tt.ClickAt(x, y)
	tt.Type("!")
	if d.inline == nil || d.inline.text != e.text+"!" {
		t.Fatal("last line not editable")
	}
	tt.Key(0, ui.KeyEscape)
	if e.shape.EditableText() != e.text || e.shape.H <= oldH {
		t.Fatal("cancel changed previous text or height")
	}
}
