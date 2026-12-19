package osutil

import "golang.org/x/sys/unix"

// RenameExclusive atomically moves a path without replacing an existing item.
func RenameExclusive(from, to string) error {
	return unix.RenamexNp(from, to, unix.RENAME_EXCL)
}
