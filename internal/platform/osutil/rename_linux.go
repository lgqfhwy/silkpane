package osutil

import "golang.org/x/sys/unix"

// RenameExclusive atomically moves a path without replacing an existing item.
func RenameExclusive(from, to string) error {
	return unix.Renameat2(unix.AT_FDCWD, from, unix.AT_FDCWD, to, unix.RENAME_NOREPLACE)
}
