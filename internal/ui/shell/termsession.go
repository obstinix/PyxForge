package shell

import (
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/pty"
	"github.com/obstinix/PyxForge/internal/term"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/termview"
	"github.com/obstinix/PyxForge/internal/vt"
)

// sessionKind is what a session runs.
type sessionKind int

const (
	kindShell sessionKind = iota
	kindRun
	kindDebug
	kindSerial // the machine's serial port (QEMU -serial stdio)
	kindGDB    // the debugger's console
)

func (k sessionKind) icon() icons.Name {
	switch k {
	case kindRun:
		return icons.Play
	case kindDebug:
		return icons.Bug
	case kindSerial:
		return icons.Server
	case kindGDB:
		return icons.Binary
	}
	return icons.Terminal
}

func (k sessionKind) label() string {
	return [...]string{"Shell", "Run", "Debug", "QEMU serial", "GDB"}[k]
}

// termSession is one shell, a program Run Current File started, or the machine's serial port
// or GDB console.
type termSession struct {
	name   string
	kind   sessionKind
	t      *term.Session // a program on a pseudo-terminal; nil for serial and GDB
	screen *vt.Screen    // what it shows: t.Screen, or the serial or GDB console's own
	done   bool          // the program exited
	status int           // its exit status, once done
	start  time.Time
	end    time.Time
	argv   []string // the program, for a session that runs one instead of the shell
	dir    string   // and its folder

	// Serial and GDB sessions are read only until Send input is on; send then takes what
	// is typed.
	send      func([]byte)
	sendInput bool

	shell      *pty.Shell // the shell, when not the one Settings chose
	blocks     bool       // the shell loaded PyxForge's integration: its commands are blocks
	redraw     atomic.Bool
	lastDraw   atomic.Int64     // when it was last redrawn, in Unix nanoseconds
	plainShell bool             // a shell that cannot be integrated (cmd.exe) while blocks are on
	named      bool             // the user named it: its pill shows that name
	onEnd      func(status int) // runs when its program exits (the setup wizard's installs)

	// A debugged program's session runs GDB, which PyxForge speaks to over pipes, on the
	// program's terminal (hostdebug.go).
	pipes  bool
	result string // how the debugged program ended, said in place of GDB's own exit
	failed bool   // that was not a clean exit
	again  func() // debugs it once more, for Restart
}

// ending says how a session's program ended, and whether that was a failure.
func (ts *termSession) ending() (string, bool) {
	if ts.result != "" {
		return ts.result, ts.failed
	}
	return exitDescription(ts.who(), ts.status), ts.status != 0
}

// Screen is what the session shows.
func (ts *termSession) Screen() *vt.Screen {
	if ts.t != nil {
		return ts.t.Screen
	}
	return ts.screen
}

func (ts *termSession) running() bool { return !ts.done }

// write types into the session's program, when it takes input.
func (ts *termSession) write(b []byte) {
	switch {
	case ts.t != nil && !ts.done:
		_ = ts.t.Write(b)
	case ts.send != nil && ts.sendInput:
		ts.send(b)
	}
}

// sessionState says how a session is: running, or how it ended and after how long.
func sessionState(ts *termSession) string {
	if !ts.done {
		return "running"
	}
	s := fmt.Sprintf("exit %d", ts.status)
	if !ts.start.IsZero() && !ts.end.IsZero() {
		s += " · " + termview.FormatDuration(ts.end.Sub(ts.start))
	}
	return s
}

// exitStrip is the line above an ended session's output: how it ended, and Restart. The note
// wraps between the icon and the button, so a long status never pushes Restart out of a narrow
// panel (PXF-DEF-006).
func exitStrip(text string, failed bool, restart func()) fyne.CanvasObject {
	role := kit.Secondary
	if failed {
		role = kit.Warning
	}
	note := widget.NewLabel(text)
	note.Wrapping = fyne.TextWrapWord
	return container.NewBorder(nil, kit.NewRule(false), kit.NewIcon(icons.Terminal, role),
		container.NewVBox(kit.NewButton("Restart", restart)), note)
}

// exitDescription says how a session's shell or program (who) ended, naming the Windows
// statuses people meet.
func exitDescription(who string, status int) string {
	switch {
	case status == 0:
		return who + " exited"
	case status == -1:
		return who + " ended; its exit status is not known"
	case uint32(status) == 0xC000013A:
		return who + " was ended by Ctrl+C, Ctrl+Break or its console closing (status 0xC000013A)"
	case uint32(status) == 0xC0000005:
		return who + " crashed: access violation (status 0xC0000005)"
	case uint32(status) == 0xC00000FD:
		return who + " crashed: stack overflow (status 0xC00000FD)"
	case status < 0:
		return fmt.Sprintf("%s ended with status %d (0x%08X)", who, status, uint32(status))
	}
	return fmt.Sprintf("%s exited with status %d", who, status)
}

// who names what a session runs, for its exit: "The shell", or the program's file.
func (ts *termSession) who() string {
	switch ts.kind {
	case kindSerial:
		return "QEMU"
	case kindGDB:
		return "GDB"
	}
	if file, ok := strings.CutPrefix(ts.name, "Debug "); ok && ts.argv != nil {
		return "The debugger for " + file
	}
	if ts.argv != nil {
		return strings.TrimPrefix(ts.name, "Run ")
	}
	return "The shell"
}
