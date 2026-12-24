package splash

import (
	"image"
	"runtime"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/obstinix/PyxForge/internal/crash"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// The start-up screen as a window of its own: a layered window, which shows a picture with
// see-through corners, on a thread of its own. The toolkit needs half a second to start the
// graphics driver, and the main window a while to be built; this screen is up before either and
// moves meanwhile.

var (
	user32, gdi32, kernel32 = windows.NewLazySystemDLL("user32.dll"), windows.NewLazySystemDLL("gdi32.dll"), windows.NewLazySystemDLL("kernel32.dll")

	procSetDpiContext   = user32.NewProc("SetProcessDpiAwarenessContext")
	procDpiForSystem    = user32.NewProc("GetDpiForSystem")
	procSystemMetrics   = user32.NewProc("GetSystemMetrics")
	procRegisterClass   = user32.NewProc("RegisterClassExW")
	procUnregisterClass = user32.NewProc("UnregisterClassW")
	procCreateWindow    = user32.NewProc("CreateWindowExW")
	procDestroyWindow   = user32.NewProc("DestroyWindow")
	procDefWindowProc   = user32.NewProc("DefWindowProcW")
	procUpdateLayered   = user32.NewProc("UpdateLayeredWindow")
	procSetWindowPos    = user32.NewProc("SetWindowPos")
	procSetForeground   = user32.NewProc("SetForegroundWindow")
	procPeekMessage     = user32.NewProc("PeekMessageW")
	procDispatchMessage = user32.NewProc("DispatchMessageW")
	procLoadCursor      = user32.NewProc("LoadCursorW")

	procCreateDC      = gdi32.NewProc("CreateCompatibleDC")
	procDeleteDC      = gdi32.NewProc("DeleteDC")
	procCreateDIB     = gdi32.NewProc("CreateDIBSection")
	procSelectObject  = gdi32.NewProc("SelectObject")
	procDeleteObject  = gdi32.NewProc("DeleteObject")
	procModuleHandle  = kernel32.NewProc("GetModuleHandleW")
	procCreateTimer   = kernel32.NewProc("CreateWaitableTimerExW")
	procSetTimer      = kernel32.NewProc("SetWaitableTimer")
	splashClassName   = windows.StringToUTF16Ptr("PyxForgeStart")
	splashWindowTitle = windows.StringToUTF16Ptr("PyxForge")
)

type wndClass struct {
	size, style        uint32
	proc               uintptr
	clsExtra, wndExtra int32
	instance, icon     uintptr
	cursor, background uintptr
	menuName, name     *uint16
	smallIcon          uintptr
}

type bitmapInfo struct {
	size            uint32
	w, h            int32
	planes, bits    uint16
	comp, sizeImage uint32
	xppm, yppm      int32
	used, important uint32
}

type point struct{ x, y int32 }

type winMsg struct {
	hwnd           uintptr
	message        uint32
	wParam, lParam uintptr
	time           uint32
	pt             point
}

const (
	frameEvery = time.Second / 60
	fadeOut    = 110 * time.Millisecond // how the screen leaves
	stillTime  = 350 * time.Millisecond // with motion reduced it stays long enough to be seen, and does not flash by
)

// own is the start-up screen on a thread of its own.
type own struct {
	prog    progress
	still   bool
	skipped atomic.Bool
	leave   atomic.Bool
}

// skipOwn ends the entrance of the screen that is up; the window procedure has no other way to it.
var skipOwn atomic.Pointer[own]

// ownWindow puts the screen up, or returns nil when the system does not let it.
func ownWindow(t theme.Tokens, o Options) screen {
	s := &own{still: o.ReduceMotion}
	s.prog.still, s.prog.label = o.ReduceMotion, "Starting"
	up := make(chan bool, 1)
	crash.Go("The start-up screen", func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		s.run(t, !o.Plain, up)
	})
	select {
	case ok := <-up:
		if !ok {
			return nil
		}
	case <-time.After(2 * time.Second): // never holds the start
	}
	return s
}

func (s *own) status(label string, done float64) { s.prog.set(label, done) }
func (s *own) free()                             {}
func (s *own) close()                            { s.leave.Store(true) }

// millis is how far the entrance is.
func (s *own) millis(began time.Time) float64 {
	if s.still || s.skipped.Load() {
		return introMillis
	}
	return min(float64(time.Since(began))/float64(time.Millisecond), introMillis)
}

func (s *own) run(t theme.Tokens, art bool, up chan<- bool) {
	// The process says that it knows of scaled screens before it has its first window, or Windows
	// would stretch what it draws. The toolkit says the same a moment later.
	perMonitorV2 := ^uintptr(3)
	if procSetDpiContext.Find() == nil {
		procSetDpiContext.Call(perMonitorV2)
	}
	scale := 1.0
	if procDpiForSystem.Find() == nil {
		if dpi, _, _ := procDpiForSystem.Call(); dpi > 0 {
			scale = float64(dpi) / 96
		}
	}
	pic := newPicture(t, scale, art, false)
	w := newLayered(pic.w, pic.h)
	up <- w != nil
	if w == nil {
		return
	}
	skipOwn.Store(s)
	defer func() { skipOwn.Store(nil); w.destroy() }()

	wait := newWaiter()
	defer wait.close()
	began := time.Now()
	drawn, last := -1.0, state{}
	var leaving time.Time
	for {
		at := time.Now()
		w.messages()
		ms := s.millis(began)
		st, _ := s.prog.now()
		alpha := uint8(255)
		if s.leave.Load() && ms >= introMillis && (!s.still || time.Since(began) >= stillTime) {
			if leaving.IsZero() {
				leaving = at
			}
			f := float64(at.Sub(leaving)) / float64(fadeOut)
			if f >= 1 || s.still {
				return
			}
			alpha = uint8(255 * (1 - f))
		}
		if ms != drawn || st != last || alpha != 255 {
			pic.frame(w.img, ms, st)
			w.show(alpha)
			drawn, last = ms, st
		}
		wait.until(at.Add(frameEvery))
	}
}

// waiter waits for the next frame in the system, not in Go: while the graphics driver is being
// loaded Go cannot start a thread, and a goroutine that sleeps meanwhile may be woken late by as
// much as five frames.
type waiter struct{ timer windows.Handle }

func newWaiter() waiter {
	const highResolution, allAccess = 0x2, 0x1F0003
	h, _, _ := procCreateTimer.Call(0, 0, highResolution, allAccess)
	return waiter{windows.Handle(h)}
}

func (w waiter) until(t time.Time) {
	left := time.Until(t)
	if left <= 0 {
		return
	}
	due := -int64(left / 100) // in tenths of a microsecond, from now
	if w.timer == 0 {
		time.Sleep(left)
		return
	}
	if r, _, _ := procSetTimer.Call(uintptr(w.timer), uintptr(unsafe.Pointer(&due)), 0, 0, 0, 0); r == 0 {
		time.Sleep(left)
		return
	}
	_, _ = windows.WaitForSingleObject(w.timer, 100)
}

func (w waiter) close() {
	if w.timer != 0 {
		_ = windows.CloseHandle(w.timer)
	}
}

// layered is a layered window and the picture it shows.
type layered struct {
	hwnd, dc, bitmap, old uintptr
	class                 uintptr
	pix                   []byte // the bitmap: blue, green, red, alpha
	img                   *image.RGBA
	x, y                  int32
	shown                 bool
}

var splashProc = windows.NewCallback(func(hwnd, msg, wParam, lParam uintptr) uintptr {
	const (
		keyDown, sysKeyDown             = 0x0100, 0x0104
		leftDown, rightDown, middleDown = 0x0201, 0x0204, 0x0207
	)
	switch msg {
	case keyDown, sysKeyDown, leftDown, rightDown, middleDown:
		if s := skipOwn.Load(); s != nil {
			s.skipped.Store(true)
		}
	}
	r, _, _ := procDefWindowProc.Call(hwnd, msg, wParam, lParam)
	return r
})

// newLayered makes the window in the middle of the screen, not yet shown, or returns nil.
func newLayered(w, h int) *layered {
	inst, _, _ := procModuleHandle.Call(0)
	const arrow = 32512
	cursor, _, _ := procLoadCursor.Call(0, arrow)
	wc := wndClass{proc: splashProc, instance: inst, cursor: cursor, name: splashClassName}
	wc.size = uint32(unsafe.Sizeof(wc))
	class, _, _ := procRegisterClass.Call(uintptr(unsafe.Pointer(&wc)))
	if class == 0 {
		return nil
	}
	l := &layered{class: class}
	sw, _, _ := procSystemMetrics.Call(0)
	sh, _, _ := procSystemMetrics.Call(1)
	l.x, l.y = (int32(sw)-int32(w))/2, (int32(sh)-int32(h))/2
	const (
		exLayered, exTool, exTopmost = 0x00080000, 0x00000080, 0x00000008
		popup                        = 0x80000000
	)
	l.hwnd, _, _ = procCreateWindow.Call(exLayered|exTool|exTopmost, uintptr(unsafe.Pointer(splashClassName)),
		uintptr(unsafe.Pointer(splashWindowTitle)), popup, uintptr(l.x), uintptr(l.y), uintptr(w), uintptr(h), 0, 0, inst, 0)
	if l.hwnd == 0 {
		l.destroy()
		return nil
	}
	l.dc, _, _ = procCreateDC.Call(0)
	bi := bitmapInfo{w: int32(w), h: -int32(h), planes: 1, bits: 32}
	bi.size = uint32(unsafe.Sizeof(bi))
	var bits unsafe.Pointer
	l.bitmap, _, _ = procCreateDIB.Call(l.dc, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if l.bitmap == 0 || bits == nil {
		l.destroy()
		return nil
	}
	l.old, _, _ = procSelectObject.Call(l.dc, l.bitmap)
	l.pix = unsafe.Slice((*byte)(bits), 4*w*h)
	l.img = image.NewRGBA(image.Rect(0, 0, w, h))
	return l
}

// show puts the picture on the screen. The first time it also brings the window up, in front and
// with the keyboard: a key ends the entrance.
func (l *layered) show(alpha uint8) {
	for i, src := 0, l.img.Pix; i < len(src); i += 4 {
		p, q := src[i:i+4:i+4], l.pix[i:i+4:i+4]
		q[0], q[1], q[2], q[3] = p[2], p[1], p[0], p[3]
	}
	at, from := point{l.x, l.y}, point{}
	size := point{int32(l.img.Rect.Dx()), int32(l.img.Rect.Dy())}
	blend := [4]byte{0, 0, alpha, 1} // over what is behind it, by the picture's own alpha
	const byAlpha = 2
	procUpdateLayered.Call(l.hwnd, 0, uintptr(unsafe.Pointer(&at)), uintptr(unsafe.Pointer(&size)), l.dc,
		uintptr(unsafe.Pointer(&from)), 0, uintptr(unsafe.Pointer(&blend)), byAlpha)
	if !l.shown {
		l.shown = true
		// Not ShowWindow: the first one a program calls obeys the shortcut it was started from
		// (minimized, maximized), and that is meant for the main window.
		const noSize, noMove, showWindow = 0x1, 0x2, 0x40
		procSetWindowPos.Call(l.hwnd, 0, 0, 0, 0, 0, noSize|noMove|showWindow)
		procSetForeground.Call(l.hwnd)
	}
}

// messages answers what the system has to say to the window.
func (l *layered) messages() {
	var m winMsg
	for {
		const remove = 1
		if r, _, _ := procPeekMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, remove); r == 0 {
			return
		}
		procDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func (l *layered) destroy() {
	if l.dc != 0 {
		if l.old != 0 {
			procSelectObject.Call(l.dc, l.old)
		}
		procDeleteDC.Call(l.dc)
	}
	if l.bitmap != 0 {
		procDeleteObject.Call(l.bitmap)
	}
	if l.hwnd != 0 {
		procDestroyWindow.Call(l.hwnd)
	}
	inst, _, _ := procModuleHandle.Call(0)
	procUnregisterClass.Call(uintptr(unsafe.Pointer(splashClassName)), inst)
}
