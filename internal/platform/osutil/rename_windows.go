package osutil

import "golang.org/x/sys/windows"

// RenameExclusive atomically moves a path without replacing an existing item.
func RenameExclusive(from, to string) error {
	src, err := windows.UTF16PtrFromString(from)
	if err != nil {
		return err
	}
	dst, err := windows.UTF16PtrFromString(to)
	if err != nil {
		return err
	}
	return windows.MoveFileEx(src, dst, 0)
}
