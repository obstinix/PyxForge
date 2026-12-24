package shell

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/obstinix/PyxForge/internal/ui/kit"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// sameFile reports whether two paths name the same file: spelled alike (ignoring case), or,
// for files that exist, the same file on disk, so that one path spelled two ways (a Windows
// 8.3 short name and its long name, as Git and a temporary folder can give) still matches.
func sameFile(a, b string) bool {
	if strings.EqualFold(filepath.Clean(a), filepath.Clean(b)) {
		return true
	}
	fa, err := os.Stat(a)
	if err != nil {
		return false
	}
	fb, err := os.Stat(b)
	return err == nil && os.SameFile(fa, fb)
}

// confirmUnsaved asks Save / Don't Save / Cancel.
func (s *Shell) confirmUnsaved(question string, save, discard func()) {
	var d dialog.Dialog
	saveBtn := newDialogButton(s, "Save", func() { d.Hide(); save() })
	saveBtn.Variant = kit.ButtonCTA
	discardBtn := newDialogButton(s, "Don't Save", func() { d.Hide(); discard() })
	cancelBtn := newDialogButton(s, "Cancel", func() { d.Hide() })
	frame := newPyxDialog(question, widget.NewLabel("Your changes will be lost if you don't save them."), s.win)
	frame.SetButtons([]fyne.CanvasObject{discardBtn, cancelBtn, saveBtn})
	d = frame
	s.present(d, func() { d.Hide(); save() }) // Enter saves, as the highlighted button says
	s.lastDialog = d
}

// confirmQuit runs before the window closes: unsaved documents are offered for saving, then
// every process the shell started is stopped so none outlives the window.
func (s *Shell) confirmQuit() {
	quit := func() {
		s.Shutdown()
		s.win.Close()
	}
	if s.nat != nil {
		s.nativeQuit(quit)
		return
	}
	quit()
}

// Shutdown saves the workspace layout and ends every process the shell started. The window's
// close path runs it, and so does the app when it is told to stop by a signal (Ctrl+C in the
// terminal that started it, SIGTERM), which would otherwise leave QEMU running.
func (s *Shell) Shutdown() {
	current := s.group.currentShell()
	if current == nil {
		return
	}
	current.shutdown()
}

func (s *Shell) shutdown() {
	if s.closed.Swap(true) {
		return
	}
	s.saveState()
	s.stopAll()
	s.group.clear(s)
}

func (s *Shell) stopAll() {
	if s.gitp != nil && s.gitp.fetchTimer != nil {
		s.gitp.fetchTimer.Stop()
	}
	if s.gitp != nil && s.gitp.netStop != nil {
		s.gitp.netStop()
	}
	if s.cloneStop != nil {
		s.cloneStop()
	}
	s.stopToolchainInstalls()
	s.buildp.shutdown()
	s.mach.shutdown()
	s.host.stopDebugging()
	s.explorer.Close()
	s.stopEditor()
	s.term.stop()
}

// StopAll ends every process the current shell started without closing the window.
func (s *Shell) StopAll() {
	if current := s.group.currentShell(); current != nil {
		current.stopAll()
	}
}

// stopEditor ends the editor's language servers.
func (s *Shell) stopEditor() {
	if s.nat != nil {
		s.nat.stop()
	}
}

// runChord runs the command bound to a shortcut, and reports whether there is one. While a dialog
// is open none runs: they act on the window it covers.
func (s *Shell) runChord(sc fyne.Shortcut) bool {
	run, ok := s.chordRuns[sc.ShortcutName()]
	if !ok || len(s.modals) > 0 {
		return false
	}
	s.closeMenu()
	run()
	return true
}
