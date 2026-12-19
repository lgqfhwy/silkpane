package shell

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/lgqfhwy/silkpane/internal/platform/osutil"
)

func childPath(dir, name string) (string, error) {
	if strings.TrimSpace(name) == "" || name == "." || !filepath.IsLocal(name) ||
		strings.ContainsAny(name, "/\\\x00\r\n") || (runtime.GOOS == "windows" && (strings.Contains(name, ":") || strings.HasSuffix(name, ".") || strings.HasSuffix(name, " "))) {
		return "", errors.New("Enter a single valid name")
	}
	return filepath.Join(dir, name), nil
}

func createFile(path string) error {
	kind := DetectKind(path)
	switch kind {
	case KindPDF, KindImage, KindVideo:
		return errors.New("Choose a text or Office file name for a new document")
	case KindWord, KindPPT, KindExcel:
		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".xlsm" {
			return errors.New("Use .xlsx to create a new workbook")
		}
		if ext != ".csv" && ext != ".tsv" {
			// The Office writers can overwrite an existing file. Only expose the
			// completed package, and never clobber an item created concurrently.
			tmp, err := os.MkdirTemp(filepath.Dir(path), ".silkpane-*")
			if err != nil {
				return err
			}
			defer os.RemoveAll(tmp)
			staged := filepath.Join(tmp, filepath.Base(path))
			doc := NewBlankTab(0, kind)
			defer doc.Close()
			if err := doc.Save(staged); err != nil {
				return err
			}
			return osutil.RenameExclusive(staged, path)
		}
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0666)
	if err != nil {
		return err
	}
	return f.Close()
}

// containsPath includes the directory itself and respects component boundaries.
func containsPath(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return dir != "" && path != "" && err == nil && filepath.IsLocal(rel)
}

func movedPath(path, from, to string) string {
	if rel, err := filepath.Rel(from, path); err == nil && filepath.IsLocal(rel) {
		return filepath.Join(to, rel)
	}
	return path
}

func (a *App) moveItem(from, to string) error {
	if from == to {
		return nil
	}
	for _, d := range a.tabs {
		if containsPath(to, d.Path) {
			return fmt.Errorf("%s is already open", filepath.Base(to))
		}
		if d.Path == from && (DetectKind(from) != DetectKind(to) || d.Kind == KindExcel && !strings.EqualFold(filepath.Ext(from), filepath.Ext(to))) {
			return errors.New("Close this file before changing its format")
		}
	}
	if err := osutil.RenameExclusive(from, to); err != nil {
		return err
	}
	for _, d := range a.tabs {
		if !containsPath(from, d.Path) {
			continue
		}
		d.Path = movedPath(d.Path, from, to)
		d.Title = filepath.Base(d.Path)
		if d.Kind == KindCode {
			d.detectLanguage()
		}
		if d.WordDoc != nil {
			d.WordDoc.Path = d.Path
		}
		if d.Workbook != nil {
			d.Workbook.Path = d.Path
		}
		if d.Deck != nil {
			d.Deck.Path = d.Path
		}
		if d.mdImages != nil {
			d.releaseImages()
		}
	}
	for path := range a.files.expanded {
		if containsPath(from, path) {
			delete(a.files.expanded, path)
			a.files.expanded[movedPath(path, from, to)] = true
		}
	}
	for i, path := range a.recentWorkspaces {
		a.recentWorkspaces[i] = movedPath(path, from, to)
	}
	a.showChange(to)
	return nil
}

func (a *App) showChange(path string) {
	a.files.root.Expanded = true
	for dir := filepath.Dir(path); dir != a.workspaceRoot && a.inWorkspace(dir); dir = filepath.Dir(dir) {
		a.files.expanded[dir] = true
	}
	a.explorer.reveal = path
	a.refreshFiles()
}

// Copy into a private staging directory so failed copies never leave a
// partial destination. Preserve symbolic links rather than traversing them.
func copyItem(src, dir string, duplicate bool) (string, error) {
	info, err := os.Lstat(src)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		real, err := filepath.EvalSymlinks(dir)
		if err != nil {
			return "", err
		}
		for p := real; ; p = filepath.Dir(p) {
			st, err := os.Stat(p)
			if err != nil {
				return "", err
			}
			if os.SameFile(info, st) {
				return "", errors.New("Cannot copy a folder into itself")
			}
			if filepath.Dir(p) == p {
				break
			}
		}
	}
	tmp, err := os.MkdirTemp(dir, ".silkpane-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	staged := filepath.Join(tmp, "item")
	if err := copyTree(src, staged); err != nil {
		return "", err
	}
	name := filepath.Base(src)
	stem, ext := splitName(name, info.IsDir())
	for n := 0; ; n++ {
		if n == 0 && duplicate {
			continue
		}
		candidate := name
		if n == 1 {
			candidate = stem + " (copy)" + ext
		}
		if n > 1 {
			candidate = fmt.Sprintf("%s (copy %d)%s", stem, n, ext)
		}
		dst := filepath.Join(dir, candidate)
		err := osutil.RenameExclusive(staged, dst)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		return dst, err
	}
}

func splitName(name string, folder bool) (string, string) {
	ext := filepath.Ext(name)
	if folder || ext == name {
		return name, ""
	}
	return strings.TrimSuffix(name, ext), ext
}

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := movedPath(path, src, dst)
		info, err := entry.Info()
		if err != nil {
			return err
		}
		switch {
		case entry.IsDir():
			return os.Mkdir(target, info.Mode().Perm()|0700)
		case entry.Type()&os.ModeSymlink != 0:
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		case info.Mode().IsRegular():
			in, err := os.Open(path)
			if err != nil {
				return err
			}
			defer in.Close()
			out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
			if err != nil {
				return err
			}
			_, err = io.Copy(out, in)
			return errors.Join(err, out.Close())
		default:
			return fmt.Errorf("Cannot copy special file %s", path)
		}
	})
}
