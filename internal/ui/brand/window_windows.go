package brand

import (
	_ "embed"
	"encoding/binary"
	"unsafe"

	"golang.org/x/sys/windows"
)

//go:embed icon.ico
var iconICO []byte

// frame is the icon drawn for a size: the picture in the .ico file that is exactly as large, or the
// next larger one.
func frame(ico []byte, side int) []byte {
	var best []byte
	bestSide := 0
	n := int(binary.LittleEndian.Uint16(ico[4:]))
	for i := range n {
		e := ico[6+16*i:][:16]
		s := int(e[0])
		if s == 0 {
			s = 256
		}
		if larger := s >= side && (bestSide < side || s < bestSide); !larger && best != nil {
			continue
		}
		at, size := binary.LittleEndian.Uint32(e[12:]), binary.LittleEndian.Uint32(e[8:])
		best, bestSide = ico[at:][:size], s
	}
	return best
}

// SetWindowIcon gives a window the icon at the sizes its title bar and the taskbar show it at, each
// drawn for its own pixels. The toolkit hands Windows one large picture, which it shrinks.
func SetWindowIcon(hwnd uintptr) {
	user32 := windows.NewLazySystemDLL("user32.dll")
	metric, dpiFor := user32.NewProc("GetSystemMetricsForDpi"), user32.NewProc("GetDpiForWindow")
	if metric.Find() != nil || dpiFor.Find() != nil { // before Windows 10 1607
		return
	}
	dpi, _, _ := dpiFor.Call(hwnd)
	const (
		setIcon      = 0x0080 // WM_SETICON
		iconVersion  = 0x00030000
		small, large = 0, 1
	)
	for which, side := range map[uintptr]uintptr{small: 49, large: 11} { // SM_CXSMICON, SM_CXICON
		w, _, _ := metric.Call(side, dpi)
		if w == 0 {
			continue
		}
		png := frame(iconICO, int(w))
		icon, _, _ := user32.NewProc("CreateIconFromResourceEx").Call(uintptr(unsafe.Pointer(&png[0])), uintptr(len(png)), 1, iconVersion, w, w, 0)
		if icon != 0 {
			user32.NewProc("SendMessageW").Call(hwnd, setIcon, which, icon)
		}
	}
}
