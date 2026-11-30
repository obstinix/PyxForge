package buildinfo

import (
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// appmodelErrorNoPackage is APPMODEL_ERROR_NO_PACKAGE: the process has no package identity.
const appmodelErrorNoPackage = 15700

// packaged asks Windows whether this process runs with a package identity (an MSIX install,
// such as the Microsoft Store's). Without a package, GetCurrentPackageFullName says so; with one,
// it asks for a larger buffer.
var packaged = sync.OnceValue(func() bool {
	proc := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetCurrentPackageFullName")
	if proc.Find() != nil {
		return false // no package support in this Windows
	}
	var n uint32
	r, _, _ := proc.Call(uintptr(unsafe.Pointer(&n)), 0)
	return r != appmodelErrorNoPackage
})
