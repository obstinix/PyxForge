package qemu

import (
	"errors"
	"time"

	"golang.org/x/sys/windows"
)

// openElsewhere reports whether a program has the file open. QEMU takes no lock on its images on
// Windows, so two machines booted through one overlay, from two PyxForge windows, would both
// write to it and ruin it. A virus scanner has a file open for a moment only: it is waited for.
func openElsewhere(path string) bool {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return false
	}
	for end := time.Now().Add(time.Second); ; time.Sleep(50 * time.Millisecond) {
		h, err := windows.CreateFile(name, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, 0, 0)
		if err == nil {
			windows.CloseHandle(h)
			return false
		}
		if !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
			return false
		}
		if time.Now().After(end) {
			return true
		}
	}
}
