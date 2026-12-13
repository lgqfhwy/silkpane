package ppt

import (
	"math"
	"slices"
	"strings"
)

// TextBody keeps DrawingML paragraphs and soft breaks distinct. Its editing
// methods return new values, so a draft can share unmodified runs with undo
// snapshots. Offsets are UTF-8 byte boundaries in String, excluding bullets.
type TextBody []TextParagraph

func (b TextBody) String() string { return paragraphText(b) }

func (b TextBody) Equal(other TextBody) bool {
	return slices.EqualFunc(b, other, func(p, q TextParagraph) bool {
		return p.Align == q.Align && p.Bullet == q.Bullet && p.LineHeight == q.LineHeight &&
			p.SpaceBef == q.SpaceBef && p.SpaceAft == q.SpaceAft && slices.Equal(p.Runs, q.Runs)
	})
}

// TextBox supplies the same text and insets for legacy flat shapes and
// imported rich text, without modifying the shape just to measure it.
func (sh *Shape) TextBox() (TextBody, TextInsets, VAnchor) {
	cp := *sh
	materializeText(&cp)
	if !cp.HasInsets {
		cp.Insets = TextInsets{7.2, 3.6, 7.2, 3.6}
	}
	return cp.Paragraphs, cp.Insets, cp.Anchor
}

func (sh *Shape) SetTextBody(body TextBody) {
	sh.owner.changed()
	materializeText(sh)
	sh.Paragraphs = body
	syncFlatTextFromParagraphs(sh)
}

func (b TextBody) position(offset int) (int, int) {
	for i, p := range b {
		n := 0
		for _, r := range p.Runs {
			n += len(r.Text)
		}
		if offset <= n || i == len(b)-1 {
			return i, min(n, max(0, offset))
		}
		offset -= n + 1
	}
	return 0, 0
}

// StyleAt returns the typing style. At a boundary a selection uses the
// following run, while an insertion continues the preceding one.
func (b TextBody) StyleAt(offset int, forward bool) TextRun {
	if len(b) != 0 {
		i, at := b.position(offset)
		for j, run := range b[i].Runs {
			at -= len(run.Text)
			if at < 0 || at == 0 && !forward || j == len(b[i].Runs)-1 {
				run.Text = ""
				return run
			}
		}
	}
	return TextRun{FontSize: 18, Alpha: 255}
}

func appendTextRun(runs []TextRun, r TextRun) []TextRun {
	if r.Text == "" {
		return runs
	}
	if n := len(runs); n > 0 && runs[n-1].Text != "\n" && r.Text != "\n" {
		prev := runs[n-1]
		prev.Text = r.Text
		if prev == r {
			runs[n-1].Text += r.Text
			return runs
		}
	}
	return append(runs, r)
}

func appendRunSlice(out, runs []TextRun, start, end int, format func(*TextRun)) []TextRun {
	for _, r := range runs {
		n := len(r.Text)
		if end <= 0 {
			break
		}
		if start < n {
			r.Text = r.Text[max(0, start):min(n, end)]
			if format != nil {
				format(&r)
			}
			out = appendTextRun(out, r)
		}
		start, end = start-n, end-n
	}
	return out
}

// Replace inserts paragraphs for newlines, or one DrawingML line break
// for Shift+Return. Unselected runs keep their original attributes.
func (b TextBody) Replace(start, end int, text string, style TextRun, softBreak bool) TextBody {
	if len(b) == 0 {
		b = TextBody{{}}
	}
	a, x := b.position(start)
	z, y := b.position(end)
	out := slices.Clone(b[:a])
	p := b[a]
	p.Runs = appendRunSlice(nil, p.Runs, 0, x, nil)
	empty := style
	empty.Text = ""
	finish := func() {
		if len(p.Runs) == 0 {
			p.Runs = []TextRun{empty}
		}
		out = append(out, p)
		p.Runs = nil
	}
	if softBreak {
		style.Text = "\n"
		p.Runs = appendTextRun(p.Runs, style)
	} else {
		for i, line := range strings.Split(text, "\n") {
			if i > 0 {
				finish()
			}
			style.Text = line
			p.Runs = appendTextRun(p.Runs, style)
		}
	}
	p.Runs = appendRunSlice(p.Runs, b[z].Runs, y, math.MaxInt, nil)
	finish()
	return append(out, b[z+1:]...)
}

func (b TextBody) Format(start, end int, fn func(*TextRun)) TextBody {
	out := slices.Clone(b)
	for i, p := range b {
		n := 0
		for _, r := range p.Runs {
			n += len(r.Text)
		}
		if n == 0 && start <= 0 && end >= 0 {
			out[i].Runs = slices.Clone(p.Runs)
			if len(out[i].Runs) == 0 {
				out[i].Runs = []TextRun{b.StyleAt(0, true)}
			}
			for j := range out[i].Runs {
				fn(&out[i].Runs[j])
			}
		} else if end > 0 && start < n {
			runs := appendRunSlice(nil, p.Runs, 0, start, nil)
			runs = appendRunSlice(runs, p.Runs, start, end, fn)
			out[i].Runs = appendRunSlice(runs, p.Runs, end, n, nil)
		}
		start, end = start-n-1, end-n-1
	}
	return out
}

func (b TextBody) AlignRange(start, end int, align TextAlign) TextBody {
	out := slices.Clone(b)
	a, _ := b.position(start)
	z, at := b.position(end)
	if z > a && at == 0 {
		z--
	}
	for i := a; i <= z && i < len(out); i++ {
		out[i].Align = align
	}
	return out
}
