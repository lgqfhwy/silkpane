package ppt

import "testing"

func TestTextBodyRangeEdits(t *testing.T) {
	original := TextBody{
		{Align: AlignRight, Bullet: "•", SpaceAft: 4, Runs: []TextRun{{Text: "标题", FontSize: 26, Bold: true}, {Text: "ABC", FontSize: 19, Italic: true}}},
		{Align: AlignCenter, Runs: []TextRun{{Text: "正文", FontSize: 16}}},
	}
	at := len("标题")
	before, after := original.StyleAt(at, false), original.StyleAt(at, true)
	if !before.Bold || before.Italic || after.Bold || !after.Italic {
		t.Fatal("lost style boundary")
	}
	insert := original.Replace(at, at, "新\n\n行", before, false)
	if insert.String() != "标题新\n\n行ABC\n正文" || len(insert) != 4 || insert[1].Bullet != "•" || insert[2].SpaceAft != 4 || !insert[2].Runs[1].Italic || insert[3].Align != AlignCenter {
		t.Fatalf("split paragraph: %+v", []TextParagraph(insert))
	}
	joined := original.Replace(at, len("标题ABC\n正"), "🙂", before, false)
	if joined.String() != "标题🙂文" || len(joined) != 1 || joined[0].Runs[1].FontSize != 16 {
		t.Fatal("cross-paragraph replace", joined)
	}
	sized := original.Format(len("标"), len("标题AB"), func(r *TextRun) { r.FontSize++ })
	r := sized[0].Runs
	if len(r) != 4 || r[0].FontSize != 26 || r[1].FontSize != 27 || r[2].FontSize != 20 || r[3].FontSize != 19 || !r[2].Italic {
		t.Fatalf("mixed sizes: %+v", r)
	}
	aligned := original.AlignRange(1, len("标题ABC\n"), AlignLeft)
	if aligned[0].Align != AlignLeft || aligned[1].Align != AlignCenter {
		t.Fatal("next paragraph affected")
	}
	if original.String() != "标题ABC\n正文" || len(original[0].Runs) != 2 || original[0].Align != AlignRight || original[0].Runs[0].FontSize != 26 {
		t.Fatal("mutated original")
	}
}

func TestTextBodySoftBreakRoundTrip(t *testing.T) {
	d, err := OpenPPTX("testdata/quarterly.pptx")
	if err != nil {
		t.Fatal(err)
	}
	sh := d.Slides[0].Shapes[0]
	body, _, _ := sh.TextBox()
	b := body.Format(8, 11, func(r *TextRun) { r.Underline = true })
	b = b.Replace(9, 9, "\n", b.StyleAt(9, false), true)
	b = b.Replace(10, 10, "示例", b.StyleAt(10, false), false)
	sh.SetTextBody(b)
	saved := saveOpen(t, d).Slides[0].Shapes[0]
	got := saved.Paragraphs
	if len(got) != 2 || saved.EditableText() != "Spring re\n示例port\nSecond paragraph" || got[0].Align != AlignRight || got[0].Runs[0] != body[0].Runs[0] {
		t.Fatalf("after reopen: %+v", got)
	}
	run := got[0].Runs
	if len(run) < 5 || run[3].Text != "\n" || run[1].Underline || !run[2].Underline || !run[4].Underline || !run[4].Italic || run[len(run)-1].Underline {
		t.Fatalf("break or style lost: %+v", run)
	}
}

func TestTableHeaderMixedColorRoundTrip(t *testing.T) {
	d, err := OpenPPTX("testdata/quarterly.pptx")
	if err != nil {
		t.Fatal(err)
	}
	sh := d.Slides[0].Shapes[2]
	TableSetCellText(sh.Table, 0, 0, "华北区\n复盘进度\n下月计划")
	cell := sh.Table.Cell(0, 0)
	highlight := [3]uint8{255, 196, 32}
	white := [3]uint8{255, 255, 255}
	cell.Paragraphs = TextBody(cell.Paragraphs).Format(len("华北"), len("华北区"), func(r *TextRun) { r.RGB = highlight })
	got := saveOpen(t, d).Slides[0].Shapes[2].Table.Cell(0, 0).Paragraphs
	if len(got) != 3 || len(got[0].Runs) != 2 || got[0].Runs[0].RGB != white || got[0].Runs[1].RGB != highlight || got[1].Runs[0].RGB != white {
		t.Fatalf("inherited and explicit colors: %+v", got)
	}
}
