package shell

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lgqfhwy/silkpane/internal/engine/excel"
)

// Delay delivery independently of the worker to exercise interleavings
// deterministically, without depending on native window scheduling.
type uiPosts chan func()

func (q uiPosts) post(fn func()) { q <- fn }
func (q uiPosts) next(t *testing.T) {
	t.Helper()
	select {
	case fn := <-q:
		fn()
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for file operation")
	}
}

func TestOfficeOpenQueue(t *testing.T) {
	a := NewApp()
	q := make(uiPosts, 4)
	dir := t.TempDir()
	p1 := workspaceFixture(t, dir, "one.csv", "one,1\n")
	p2 := workspaceFixture(t, dir, "two.csv", "two,2\n")
	p3 := workspaceFixture(t, dir, "three.csv", "three,3\n")
	a.enqueueOffice(p1, false, q.post)
	a.enqueueOffice(p1, false, q.post)
	a.enqueueOffice(p2, false, q.post)
	q.next(t)
	q.next(t)
	if len(a.opening) != 0 || len(a.tabs) != 2 || a.tabs[0].Path != p1 || a.activeDoc().Path != p2 {
		t.Fatal("lost or reordered explicit opens")
	}
	a.enqueueOffice(p3, true, q.post)
	a.enqueueOffice(filepath.Join(dir, "missing.csv"), true, q.post)
	a.enqueueOffice(p3, true, q.post)
	q.next(t)
	if a.failure != "" || len(a.opening) != 0 || len(a.tabs) != 2 || a.activeDoc().Path != p3 {
		t.Fatal("obsolete preview was not retired", a.failure)
	}
	a.enqueueOffice(p2, true, q.post)
	a.NewBlank(KindMarkdown)
	current := a.activeDoc()
	q.next(t)
	if a.activeDoc() != current || len(a.tabs) != 4 {
		t.Fatal("late preview replaced unrelated tab")
	}
	a.enqueueOffice(filepath.Join(dir, "missing.csv"), false, q.post)
	q.next(t)
	if a.failure == "" || a.activeDoc() != current || len(a.tabs) != 4 {
		t.Fatal("error lost the active document")
	}
}

func TestWorkbookWriteDuringEditAndClose(t *testing.T) {
	a := NewApp()
	q := make(uiPosts, 4)
	a.NewBlank(KindExcel)
	d := a.activeDoc()
	d.Path = filepath.Join(t.TempDir(), "race.xlsx")
	change := func(text string) {
		d.Workbook.SetRaw(0, 0, 0, text)
		d.xlChanged()
	}
	check := func(value string) {
		t.Helper()
		wb, err := excel.OpenXLSX(d.Path)
		if err != nil {
			t.Fatal(err)
		}
		if got := wb.GetValue(0, 0, 0).Str; got != value {
			t.Fatalf("saved %q, expected %q", got, value)
		}
	}
	change("before")
	a.saveWorkbook(d, q.post)
	change("after")
	q.next(t)
	check("before")
	if !d.Dirty || !d.Workbook.Dirty || len(a.writes) != 0 {
		t.Fatal("an old save marked newer edits clean")
	}
	a.saveWorkbook(d, q.post)
	running := a.writes[d.Path]
	change("intermediate")
	a.saveWorkbook(d, q.post)
	change("final")
	a.saveWorkbook(d, q.post)
	if a.writes[d.Path] != running || running.next == nil || running.next.revision != d.xl.revision {
		t.Fatal("repeated saves did not coalesce")
	}
	q.next(t)
	if !d.Dirty {
		t.Fatal("stale callback cleared edits")
	}
	if !a.CanClose(false) || d.Dirty || d.Workbook.Dirty {
		t.Fatal("close did not wait for last save")
	}
	q.next(t)
	check("final")
	change("before close")
	a.saveWorkbook(d, q.post)
	change("at close")
	a.saveWorkbook(d, q.post)
	if !a.CanClose(false) || len(a.writes) > 0 {
		t.Fatal("close lost a queued save")
	}
	q.next(t)
	check("at close")
	change("failure")
	d.Path = filepath.Join(t.TempDir(), "not-a-directory", "save.xlsx")
	if err := os.WriteFile(filepath.Dir(d.Path), []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	a.saveWorkbook(d, q.post)
	q.next(t)
	if a.failedDoc != d || !d.Dirty || a.CanClose(false) {
		t.Fatal("failed save did not preserve dirty state and close prompt")
	}
}

func TestWorkbookSnapshotPreservesMetadataAndTiles(t *testing.T) {
	w := excel.NewWorkbook()
	w.SetRaw(0, 0, 0, "12")
	w.SetRaw(0, 0, 1, "=A1*2")
	w.MergeCells(0, 1, 0, 1, 1)
	w.Sheets[0].SetColWidth(0, 150)
	path := filepath.Join(t.TempDir(), "source.xlsx")
	if err := w.SaveXLSX(path); err != nil {
		t.Fatal(err)
	}
	w, err := excel.OpenXLSX(path)
	if err != nil {
		t.Fatal(err)
	}
	w.SetRaw(0, 0, 0, "15")
	cp := w.SaveSnapshot()
	w.SetRaw(0, 0, 0, "99")
	w.SetRaw(0, 0, 1, "new")
	w.UnmergeCells(0, 1, 0, 1, 1)
	w.Sheets[0].SetColWidth(0, 250)
	if err := cp.SaveXLSX(path); err != nil {
		t.Fatal(err)
	}
	read, err := excel.OpenXLSX(path)
	if err != nil {
		t.Fatal(err)
	}
	if read.GetValue(0, 0, 1).Num != 30 || read.GetFormula(0, 0, 1) != "=A1*2" || len(read.Sheets[0].Merges) != 1 || read.Sheets[0].ColWidth(0) != 150 {
		t.Fatal("new edits leaked into save snapshot")
	}
}

func TestLatePreviewLeavesResumedEditingInFront(t *testing.T) {
	a := NewApp()
	q := make(uiPosts, 1)
	p := workspaceFixture(t, t.TempDir(), "preview.csv", "one,1\n")
	a.NewBlank(KindMarkdown)
	d := a.activeDoc()
	d.setMarkdownReading(false)
	d.Editor.Insert("edit before")
	a.enqueueOffice(p, true, q.post)
	d.Editor.Insert(" and after")
	q.next(t)
	if a.activeDoc() != d || len(a.tabs) != 2 || d.Editor.Buffer.String() != "edit before and after" {
		t.Fatal("a late preview interrupted editing")
	}
}

func TestBackgroundProgressPreservesDocumentArea(t *testing.T) {
	a := NewApp()
	a.NewBlank(KindExcel)
	d := a.activeDoc()
	d.Path = filepath.Join(t.TempDir(), "first.csv")
	q := make(uiPosts, 1)
	tt := ui.NewTester(a.View, 800, 600)
	r, ok := tt.Find("Document area")
	if !ok {
		t.Fatal("missing document pane")
	}
	d.Workbook.SetRaw(0, 0, 0, "test")
	d.xlChanged()
	a.saveWorkbook(d, q.post)
	tt.Frame()
	if now, _ := tt.Find("Document area"); now != r || !tt.HasText("Saving first.csv…") {
		t.Fatalf("saving shifted the document: %v -> %v", r, now)
	}
	q.next(t)
	tt.Frame()
	if tt.HasText("Saving first.csv…") || d.Dirty {
		t.Fatal("save completion not reflected")
	}
	a.enqueueOffice(workspaceFixture(t, t.TempDir(), "next.csv", "second\n"), false, q.post)
	tt.Frame()
	if now, _ := tt.Find("Document area"); now != r || !tt.HasText("Opening next.csv…") {
		t.Fatalf("opening shifted the document: %v -> %v", r, now)
	}
	q.next(t)
	tt.Frame()
	if tt.HasText("Opening next.csv…") || a.activeDoc() == d {
		t.Fatal("open completion not reflected")
	}
}
