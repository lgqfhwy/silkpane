package osutil

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
)

// WriteFileAtomic writes data to a temporary file in the same directory,
// fsyncs it, and atomically renames it over target so crashes never corrupt files.
func WriteFileAtomic(target string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".myoffice-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, target); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// WALPath returns a deterministic crash-recovery shadow path in the user cache dir.
func WALPath(docPath string) (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(docPath))
	dir := filepath.Join(base, "MyOffice", "wal")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, hex.EncodeToString(sum[:12])+".wal"), nil
}

// SaveWAL writes a crash-recovery shadow copy for docPath.
func SaveWAL(docPath string, data []byte) error {
	p, err := WALPath(docPath)
	if err != nil {
		return err
	}
	return WriteFileAtomic(p, data, 0o600)
}

// ClearWAL removes the crash-recovery shadow copy after a clean save.
func ClearWAL(docPath string) {
	if p, err := WALPath(docPath); err == nil {
		_ = os.Remove(p)
	}
}
