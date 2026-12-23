package trash

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// shFileOpStruct is SHFILEOPSTRUCTW.
type shFileOpStruct struct {
	hwnd          uintptr
	function      uint32
	from          *uint16
	to            *uint16
	flags         uint16
	aborted       int32
	nameMappings  uintptr
	progressTitle *uint16
}

// ErrNoBin means the file's drive has no Recycle Bin, where Windows deletes for good without a
// word instead of recycling.
var ErrNoBin = errors.New("its drive has no Recycle Bin, so it would be gone for good; delete it from your file manager")

// recyclable is abs under the name of the drive it is really on, or ErrNoBin when that is not
// a drive of this computer: a network share, a WSL folder or a removable drive has no bin. A
// letter made with subst, or a junction, is followed to where it leads.
func recyclable(abs string) (string, error) {
	dir, err := windows.UTF16PtrFromString(filepath.Dir(abs))
	if err != nil {
		return "", err
	}
	h, err := windows.CreateFile(dir, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return "", err
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, windows.MAX_LONG_PATH)
	if _, err := windows.GetFinalPathNameByHandle(h, &buf[0], uint32(len(buf)), 0); err != nil {
		return "", ErrNoBin // a drive that cannot name itself is not one to delete from unseen
	}
	real := strings.TrimPrefix(windows.UTF16ToString(buf), `\\?\`)
	vol := filepath.VolumeName(real)
	if len(vol) != 2 || vol[1] != ':' { // UNC\server\share, or a volume without a letter
		return "", ErrNoBin
	}
	root, err := windows.UTF16PtrFromString(vol + `\`)
	if err != nil {
		return "", err
	}
	if windows.GetDriveType(root) != windows.DRIVE_FIXED {
		return "", ErrNoBin
	}
	return filepath.Join(real, filepath.Base(abs)), nil
}

// move sends abs to the Recycle Bin, silently, as Explorer's Delete does. Where Windows would
// delete it for good, it is refused (recyclable), or, for what is too large for the bin or when
// the user has turned the bin off, Windows asks first.
func move(abs string) error {
	abs, err := recyclable(abs)
	if err != nil {
		return err
	}
	const (
		foDelete         = 3
		fofSilent        = 0x4
		fofNoConfirm     = 0x10
		fofAllowUndo     = 0x40
		fofNoErrorUI     = 0x400
		fofNoConfirmMkdr = 0x200
		fofWarnForGood   = 0x4000 // FOF_WANTNUKEWARNING, which FOF_NOCONFIRMATION does not silence
	)
	from, err := windows.UTF16FromString(abs)
	if err != nil {
		return err
	}
	from = append(from, 0) // the list of paths ends with an empty one
	op := shFileOpStruct{function: foDelete, from: &from[0], flags: fofAllowUndo | fofNoConfirm | fofSilent | fofNoErrorUI | fofNoConfirmMkdr | fofWarnForGood}
	r, _, _ := windows.NewLazySystemDLL("shell32.dll").NewProc("SHFileOperationW").Call(uintptr(unsafe.Pointer(&op)))
	switch {
	case r != 0:
		return fmt.Errorf("could not move it to the Recycle Bin (code %#x); is it open in another program?", r)
	case op.aborted != 0:
		return errors.New("moving it to the Recycle Bin was cancelled")
	}
	return nil
}

func isCrossDevice(err error) bool { return errors.Is(err, windows.ERROR_NOT_SAME_DEVICE) }
