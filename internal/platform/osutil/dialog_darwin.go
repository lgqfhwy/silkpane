//go:build darwin && !ios

package osutil

import (
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego/objc"
)

// SupportsUnifiedOpen reports whether the current OS native picker can choose
// both files and directories in a single dialog.
const SupportsUnifiedOpen = true

const (
	nsModalResponseOK    = 1
	nsUTF8StringEncoding = uintptr(4)
)

var (
	selAlloc         = objc.RegisterName("alloc")
	selInit          = objc.RegisterName("init")
	selRetain        = objc.RegisterName("retain")
	selRelease       = objc.RegisterName("release")
	selAutorelease   = objc.RegisterName("autorelease")
	selDrain         = objc.RegisterName("drain")
	selSharedApp     = objc.RegisterName("sharedApplication")
	selKeyWindow     = objc.RegisterName("keyWindow")
	selMainWindow    = objc.RegisterName("mainWindow")
	selIsVisible     = objc.RegisterName("isVisible")
	selActivate      = objc.RegisterName("activateIgnoringOtherApps:")
	selOpenPanel     = objc.RegisterName("openPanel")
	selSetTitle      = objc.RegisterName("setTitle:")
	selChooseFiles   = objc.RegisterName("setCanChooseFiles:")
	selChooseDirs    = objc.RegisterName("setCanChooseDirectories:")
	selMultiSelect   = objc.RegisterName("setAllowsMultipleSelection:")
	selBeginSheet    = objc.RegisterName("beginSheetModalForWindow:completionHandler:")
	selRunModal      = objc.RegisterName("runModal")
	selURLs          = objc.RegisterName("URLs")
	selCount         = objc.RegisterName("count")
	selObjectAtIndex = objc.RegisterName("objectAtIndex:")
	selPath          = objc.RegisterName("path")
	selString        = objc.RegisterName("string")
	selInitWithBytes = objc.RegisterName("initWithBytes:length:encoding:")
	selUTF8String    = objc.RegisterName("UTF8String")
	selLengthOfBytes = objc.RegisterName("lengthOfBytesUsingEncoding:")
)

// ShowUnifiedOpenPanel presents a native macOS NSOpenPanel that lets the user
// choose files, folders, or both in a single dialog. Must be called on the
// AppKit main thread (for example inside Window.Update).
func ShowUnifiedOpenPanel(title string, onDone func(paths []string)) bool {
	withAutoreleasePool(func() {
		panel := objc.ID(objc.GetClass("NSOpenPanel")).Send(selOpenPanel)
		if panel == 0 {
			return
		}
		if title != "" {
			panel.Send(selSetTitle, makeNSString(title))
		}
		panel.Send(selChooseFiles, true)
		panel.Send(selChooseDirs, true)
		panel.Send(selMultiSelect, true)

		nsApp := objc.ID(objc.GetClass("NSApplication")).Send(selSharedApp)
		win := nsApp.Send(selKeyWindow)
		if win == 0 {
			win = nsApp.Send(selMainWindow)
		}
		if win != 0 && objc.Send[bool](win, selIsVisible) {
			panel.Send(selRetain)
			blk := objc.NewBlock(func(_ objc.Block, resp int) {
				var paths []string
				withAutoreleasePool(func() {
					if resp == nsModalResponseOK {
						paths = panelPaths(panel)
					}
					panel.Send(selRelease)
				})
				if len(paths) > 0 && onDone != nil {
					onDone(paths)
				}
			})
			panel.Send(selBeginSheet, win, blk)
			blk.Release()
			return
		}

		nsApp.Send(selActivate, true)
		if objc.Send[int](panel, selRunModal) == nsModalResponseOK {
			if paths := panelPaths(panel); len(paths) > 0 && onDone != nil {
				onDone(paths)
			}
		}
	})
	return true
}

func withAutoreleasePool(fn func()) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(selAlloc).Send(selInit)
	defer pool.Send(selDrain)
	fn()
}

func makeNSString(s string) objc.ID {
	if len(s) == 0 {
		return objc.ID(objc.GetClass("NSString")).Send(selString)
	}
	p := unsafe.StringData(s)
	str := objc.ID(objc.GetClass("NSString")).Send(selAlloc).
		Send(selInitWithBytes, p, uintptr(len(s)), nsUTF8StringEncoding)
	runtime.KeepAlive(s)
	return str.Send(selAutorelease)
}

func readNSString(str objc.ID) string {
	if str == 0 {
		return ""
	}
	p := objc.Send[*byte](str, selUTF8String)
	if p == nil {
		return ""
	}
	n := objc.Send[int](str, selLengthOfBytes, nsUTF8StringEncoding)
	if n <= 0 {
		return ""
	}
	return string(unsafe.Slice(p, n))
}

func panelPaths(panel objc.ID) []string {
	urls := panel.Send(selURLs)
	if urls == 0 {
		return nil
	}
	n := objc.Send[int](urls, selCount)
	if n <= 0 {
		return nil
	}
	paths := make([]string, 0, n)
	for i := 0; i < n; i++ {
		u := urls.Send(selObjectAtIndex, uintptr(i))
		if p := readNSString(u.Send(selPath)); p != "" {
			paths = append(paths, p)
		}
	}
	return paths
}
