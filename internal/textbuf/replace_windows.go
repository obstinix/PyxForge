package textbuf

import (
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

var replaceFileW = windows.NewLazySystemDLL("kernel32.dll").NewProc("ReplaceFileW")

// ReplaceFile's flags: go on when an attribute or an access rule cannot be carried over.
const ignoreMergeErrors, ignoreACLErrors = 0x2, 0x4

// replaceFile puts tmp in path's place. An existing file is replaced with ReplaceFile, which
// keeps what a rename would lose: its permissions, alternate streams, attributes and creation
// time. Some file systems (network shares) do not have it; a rename does for those.
func replaceFile(tmp, path string, exists bool) error {
	if exists {
		to, err1 := windows.UTF16PtrFromString(path)
		from, err2 := windows.UTF16PtrFromString(tmp)
		if err1 == nil && err2 == nil {
			ok, _, _ := replaceFileW.Call(uintptr(unsafe.Pointer(to)), uintptr(unsafe.Pointer(from)), 0,
				ignoreMergeErrors|ignoreACLErrors, 0, 0)
			if ok != 0 {
				return nil
			}
		}
	}
	return os.Rename(tmp, path)
}
