package shell

import (
	"path/filepath"
	"slices"
)

// Only the UI thread changes this queue. Decode one Office file at a time
// so dropping a folder's worth of spreadsheets does not multiply peak RAM.
type officeOpen struct {
	path    string
	replace bool
	origin  openOrigin
}

// Keep a value, not a reference to a possibly closed document. If the
// user resumed editing while a file loaded, leave their tab in front.
type openOrigin struct {
	id      int
	version uint64
	editing bool
}

func (a *App) openOrigin() openOrigin {
	d := a.activeDoc()
	if d == nil {
		return openOrigin{}
	}
	state := openOrigin{id: d.ID, editing: d.isEdited() || d.EditingCell || d.inline != nil || d.Presenting}
	switch {
	case d.Editor != nil:
		state.version = d.Editor.Buffer.Version()
	case d.WordRT != nil:
		state.version = d.WordRT.Version()
	case d.Workbook != nil:
		state.version = d.xl.revision
	}
	return state
}

func (a *App) enqueueOffice(path string, replace bool, post func(func())) {
	for _, job := range a.opening {
		if job.path == path {
			job.replace = job.replace && replace
			job.origin = a.openOrigin()
			a.requested = job
			return
		}
	}
	job := &officeOpen{path, replace, a.openOrigin()}
	a.requested = job
	a.opening = append(a.opening, job)
	if len(a.opening) == 1 {
		a.readNextOffice(post)
	}
}

func (a *App) readNextOffice(post func(func())) {
	for len(a.opening) > 0 {
		job := a.opening[0]
		if job.replace && job != a.requested {
			a.opening = slices.Delete(a.opening, 0, 1)
			continue
		}
		id, path := a.allocID(), job.path
		go func() {
			d, err := OpenDocument(id, path, nil)
			post(func() {
				a.opening = slices.Delete(a.opening, 0, 1)
				// A later sidebar click supersedes a preview. Explicit multi-file
				// opens still get a tab, without stealing focus from newer work.
				wanted := a.requested == job
				if wanted {
					a.requested = nil
				}
				if wanted || !job.replace {
					focus := wanted && a.openOrigin() == job.origin && a.closeDoc == nil
					a.finishOpen(path, d, err, job.replace && focus, focus)
				} else if d != nil {
					d.Close()
				}
				a.readNextOffice(post)
			})
		}()
		return
	}
}

// Regular saves take a copy-on-write snapshot on the UI thread. A pending
// write owns no UI state and signals completion before posting to the UI,
// so a close or a conflicting save can safely join it.
type workbookWrite struct {
	doc      *TabDoc
	path     string
	revision uint64
	done     chan error
	frozen   *TabDoc
	next     *workbookWrite
}

func (a *App) saveWorkbook(d *TabDoc, post func(func())) {
	d.finishCell(true)
	if a.writes == nil {
		a.writes = make(map[string]*workbookWrite)
	}
	running := a.writes[d.Path]
	if running != nil && running.doc != d {
		a.finishWrite(d.Path)
		running = nil
	}
	job := &workbookWrite{doc: d, path: d.Path, revision: d.xl.revision, done: make(chan error, 1)}
	job.frozen = &TabDoc{Kind: KindExcel, Workbook: d.Workbook.SaveSnapshot(), SheetIdx: d.SheetIdx}
	if running != nil {
		// At most one active and one queued snapshot per path. Newer saves
		// supersede the queued snapshot without waiting for disk on the UI.
		running.next = job
		return
	}
	a.startWrite(job, post)
}

func (a *App) startWrite(job *workbookWrite, post func(func())) {
	a.writes[job.path] = job
	go func() {
		job.done <- job.frozen.Save(job.path)
		post(func() {
			if a.writes[job.path] != job {
				return
			}
			a.completeWrite(job, <-job.done)
			if job.next != nil {
				a.startWrite(job.next, post)
			}
		})
	}()
}

// Close, Save As and synchronous callers must observe the last requested
// write. Do not depend on UI callbacks while joining the worker.
func (a *App) finishWrite(path string) {
	if job := a.writes[path]; job != nil {
		a.completeWrite(job, <-job.done)
		if next := job.next; next != nil {
			a.completeWrite(next, next.frozen.Save(path))
		}
	}
}

func (a *App) completeWrite(job *workbookWrite, err error) {
	path := job.path
	delete(a.writes, path)
	d := job.doc
	if err != nil {
		a.saveError(d, err)
		return
	}
	if a.failedDoc == d {
		a.failedDoc = nil
		a.failure = ""
	}
	if d.Path == path && job.revision == d.xl.revision {
		d.Dirty = false
		d.Workbook.Dirty = false
		d.Workbook.Path = path
		a.statusNote = "Saved " + filepath.Base(path)
	}
}
