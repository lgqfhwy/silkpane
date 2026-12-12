//go:build !darwin || ios

package osutil

// SupportsUnifiedOpen reports whether the current OS native picker can choose
// both files and directories in a single dialog.
const SupportsUnifiedOpen = false

// ShowUnifiedOpenPanel is unavailable on Windows and Linux because their native
// file dialogs cannot select both files and folders in one picker.
func ShowUnifiedOpenPanel(title string, onDone func(paths []string)) bool {
	return false
}
