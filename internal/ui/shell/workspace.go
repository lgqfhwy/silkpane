package shell

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/egoist/mygo"
)

type fsEntry struct {
	Path, Name       string
	IsDir            bool
	Depth            int
	Expanded, Loaded bool
	Children         []*fsEntry
	modified         int64
}

type dirRead struct {
	dir  *fsEntry
	done chan dirResult
}
type dirResult struct {
	entries []*fsEntry
	err     error
}

// Only the UI thread mutates the tree. Workers return independent listings;
// switching folders or refreshing retires all outstanding results with the old tree.
type workspaceTree struct {
	root           *fsEntry
	pending        []dirRead
	expanded       map[string]bool
	rows           []*fsEntry
	search         chan dirResult
	cancelIndex    context.CancelFunc
	index, matches []*fsEntry
	query          string
	options        searchOptions
	pattern        *regexp.Regexp
	asciiQuery     string
	order          workspaceOrder
	err            error
}

func (a *App) setWorkspace(path string) {
	if a.files.cancelIndex != nil {
		a.files.cancelIndex()
	}
	if i := slices.Index(a.recentWorkspaces, path); i >= 0 {
		a.recentWorkspaces = slices.Delete(a.recentWorkspaces, i, i+1)
	}
	a.recentWorkspaces = append([]string{path}, a.recentWorkspaces[:min(5, len(a.recentWorkspaces))]...)
	a.workspaceRoot = path
	a.files = workspaceTree{order: a.files.order, root: &fsEntry{Path: path, Name: filepath.Base(path), IsDir: true, Expanded: true}, expanded: make(map[string]bool)}
	a.fileFilter = ""
}

// OpenFolder opens dir in the Files sidebar. The first frame starts the root listing.
func (a *App) OpenFolder(dir string) {
	path, err := filepath.Abs(dir)
	if err == nil {
		var st os.FileInfo
		st, err = os.Stat(path)
		if err == nil && !st.IsDir() {
			err = fmt.Errorf("%s is not a folder", path)
		}
	}
	if err != nil {
		a.fail(err.Error())
		a.refreshWindow()
		return
	}
	a.setWorkspace(path)
	a.outlineOpen = false
	a.folderMenuOpen = false
	a.showSidebar = true
	a.searchOpen = false
	a.statusNote = ""
	a.refreshWindow()
}

// OpenFolderDialog lets the user choose the workspace in the native folder picker.
func (a *App) OpenFolderDialog() {
	win := a.Win
	if win == nil {
		return
	}
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: win, Title: "Open Folder", Directory: true})
		if err == nil && len(paths) > 0 {
			win.Update(func() { a.OpenFolder(paths[0]) })
		}
	}()
}

type workspaceOrder struct {
	mixed, byDate bool
}

func (o workspaceOrder) sort(entries []*fsEntry) {
	sort.Slice(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		if !o.mixed && a.IsDir != b.IsDir {
			return a.IsDir
		}
		if o.byDate && a.modified != b.modified {
			return a.modified < b.modified
		}
		x, y := strings.ToLower(a.Name), strings.ToLower(b.Name)
		if x == y {
			return a.Path < b.Path
		}
		return x < y
	})
}

func (o workspaceOrder) readDirectory(path string, depth int) ([]*fsEntry, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	out := make([]*fsEntry, 0, len(entries))
	for _, e := range entries {
		if e.Name() == ".git" || e.Name() == ".DS_Store" {
			continue
		}
		entry := &fsEntry{Path: filepath.Join(path, e.Name()), Name: e.Name(), IsDir: e.IsDir(), Depth: depth}
		if o.byDate {
			if st, err := e.Info(); err == nil {
				entry.modified = st.ModTime().UnixNano()
			}
		}
		out = append(out, entry)
	}
	o.sort(out)
	return out, nil
}

func (w *workspaceTree) load(dir *fsEntry, wake func()) {
	for _, job := range w.pending {
		if job.dir == dir {
			return
		}
	}
	done := make(chan dirResult, 1)
	w.pending = append(w.pending, dirRead{dir, done})
	order := w.order
	go func(path string, depth int) {
		entries, err := order.readDirectory(path, depth)
		done <- dirResult{entries, err}
		wake()
	}(dir.Path, dir.Depth+1)
}

func (w *workspaceTree) visible(wake func()) []*fsEntry {
	pending := w.pending[:0]
	for _, job := range w.pending {
		select {
		case r := <-job.done:
			job.dir.Children, job.dir.Loaded = r.entries, true
			if r.err != nil {
				w.err = r.err
			}
			for _, e := range r.entries {
				e.Expanded = e.IsDir && w.expanded[e.Path]
			}
			w.rows = nil
		default:
			pending = append(pending, job)
		}
	}
	w.pending = pending
	if w.rows == nil && w.root != nil {
		w.rows = []*fsEntry{w.root}
		var visit func(*fsEntry)
		visit = func(dir *fsEntry) {
			if !dir.Loaded {
				w.load(dir, wake)
				return
			}
			for _, e := range dir.Children {
				w.rows = append(w.rows, e)
				if e.Expanded {
					visit(e)
				}
			}
		}
		if w.root.Expanded {
			visit(w.root)
		}
		if w.index == nil {
			w.matches = nil
		}
	}
	return w.rows
}

func (w *workspaceTree) toggle(e *fsEntry) {
	e.Expanded = !e.Expanded
	if e.Expanded {
		w.expanded[e.Path] = true
	} else {
		delete(w.expanded, e.Path)
	}
	w.rows = nil
}

// File List and search share a complete index. Tree expansion stays lazy
// and independent of the index. ReadDir does not follow directory symlinks.
func (o workspaceOrder) indexFiles(ctx context.Context, root string) dirResult {
	result := dirResult{entries: make([]*fsEntry, 0)}
	dirs := []string{root}
	for len(dirs) > 0 && ctx.Err() == nil {
		dir := dirs[len(dirs)-1]
		dirs = dirs[:len(dirs)-1]
		entries, err := o.readDirectory(dir, 0)
		if err != nil && result.err == nil {
			result.err = err
		}
		start := len(dirs)
		for _, e := range entries {
			if e.IsDir {
				dirs = append(dirs, e.Path)
			} else {
				result.entries = append(result.entries, e)
			}
		}
		// Pop siblings in their display order, keeping each folder’s files together.
		slices.Reverse(dirs[start:])
	}
	if o.mixed && ctx.Err() == nil {
		o.sort(result.entries)
	}
	return result
}

type searchOptions struct {
	caseSensitive, wholeWord, regex bool
}

// The tree and out-of-workspace tabs share one compiled pattern per query.
func (w *workspaceTree) setFilter(query string, options searchOptions) {
	if w.query == query && w.options == options {
		return
	}
	w.query, w.options, w.matches, w.pattern = query, options, nil, nil
	w.asciiQuery = ""
	if query == "" {
		return
	}
	if !options.regex {
		if !options.wholeWord && asciiName(query) {
			w.asciiQuery = strings.ToLower(query)
		}
		query = regexp.QuoteMeta(query)
	} else if options.wholeWord {
		// Validate before wrapping: the boundary's closing bracket could
		// otherwise turn an unterminated character class into a valid one.
		if _, err := regexp.Compile(query); err != nil {
			return
		}
	}
	if options.wholeWord {
		const boundary = `[^\pL\pM\pN_]`
		query = "(?:^|" + boundary + ")(?:" + query + ")(?:" + boundary + "|$)"
	}
	if !options.caseSensitive {
		query = "(?i)" + query
	}
	w.pattern, _ = regexp.Compile(query)
}

func asciiName(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 128 {
			return false
		}
	}
	return true
}

func (w *workspaceTree) matchesName(name string) bool {
	// Preserve regexp Unicode folding (including Kelvin sign and long s).
	if w.asciiQuery != "" {
		if w.options.caseSensitive {
			return strings.Contains(name, w.query)
		}
		if asciiName(name) {
			return strings.Contains(strings.ToLower(name), w.asciiQuery)
		}
	}
	return w.query == "" || w.pattern != nil && w.pattern.MatchString(name)
}

func (w *workspaceTree) filtered(wake func()) []*fsEntry {
	if w.index == nil && w.search == nil {
		ctx, cancel := context.WithCancel(context.Background())
		w.cancelIndex = cancel
		done := make(chan dirResult, 1)
		w.search = done
		order := w.order
		go func(root string) {
			result := order.indexFiles(ctx, root)
			if ctx.Err() == nil {
				done <- result
				wake()
			}
		}(w.root.Path)
	}
	select {
	case result := <-w.search:
		w.index = result.entries
		if result.err != nil {
			w.err = result.err
		}
		w.search = nil
		w.cancelIndex()
		w.cancelIndex = nil
		w.matches = nil
	default:
	}
	if w.query == "" {
		return w.index
	}
	if w.matches == nil {
		w.matches = []*fsEntry{}
		candidates := w.index
		if candidates == nil {
			candidates = w.rows
		}
		for _, e := range candidates {
			if !e.IsDir && w.matchesName(e.Name) {
				w.matches = append(w.matches, e)
			}
		}
	}
	return w.matches
}

func (a *App) refreshFiles() {
	if a.workspaceRoot == "" {
		return
	}
	rootExpanded := a.files.root.Expanded
	expanded, filter := a.files.expanded, a.fileFilter
	a.setWorkspace(a.workspaceRoot)
	a.files.root.Expanded = rootExpanded
	a.files.expanded, a.fileFilter = expanded, filter
}

func (a *App) newWorkspaceFile() {
	if a.workspaceRoot == "" {
		a.openTextTab("Untitled.md", KindMarkdown, "")
		return
	}
	for n := 1; ; n++ {
		name := "Untitled.md"
		if n > 1 {
			name = fmt.Sprintf("Untitled %d.md", n)
		}
		path := filepath.Join(a.workspaceRoot, name)
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0666)
		if os.IsExist(err) {
			continue
		}
		if err == nil {
			err = f.Close()
		}
		if err != nil {
			a.fail(err.Error())
			return
		}
		a.fileFilter = ""
		a.refreshFiles()
		a.openPath(path, true)
		// This path was just created by New File. Existing empty files still open for reading.
		if d := a.activeDoc(); d != nil && d.Path == path && d.Kind == KindMarkdown {
			d.setMarkdownReading(false)
		}
		return
	}
}

func (a *App) inWorkspace(path string) bool {
	if path == "" || a.workspaceRoot == "" {
		return false
	}
	rel, err := filepath.Rel(a.workspaceRoot, path)
	return err == nil && filepath.IsLocal(rel)
}
