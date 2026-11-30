package shell

import (
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2/test"

	"github.com/obstinix/PyxForge/internal/ui/notifications"
)

// TestNotificationRouting (owner review, 2026-11-30): routine information and success show in
// the status bar, not as toasts; a warning or an error is a toast; every one counts on the bell
// until the history is opened; a file that is gone is reported in words, not as a system error.
func TestNotificationRouting(t *testing.T) {
	s, root := newTestShell(t)
	before := s.notes.Count()
	s.Notify(notifications.Info, "Copied", "boot.asm")
	s.Notify(notifications.Success, "Layout saved", "Debug")
	if s.notes.Count() != before {
		t.Errorf("routine notifications made %d toasts", s.notes.Count()-before)
	}
	if !s.statusNote.Visible() || s.statusNote.text.Text != "Layout saved" {
		t.Errorf("the status bar shows %q (visible %v)", s.statusNote.text.Text, s.statusNote.Visible())
	}
	s.Notify(notifications.Error, "Build failed", "boot.asm:12: error")
	if s.notes.Count() != before+1 {
		t.Error("an error made no toast")
	}
	if s.statusBell.text.Text != "3" {
		t.Errorf("the bell shows %q, want 3 unread", s.statusBell.text.Text)
	}
	test.Tap(s.statusBell)
	if s.notes.Unread() != 0 || s.statusBell.text.Text != "" {
		t.Error("opening the history left the count")
	}
	if len(s.notes.History()) != 3 {
		t.Errorf("history has %d entries", len(s.notes.History()))
	}

	s.openFile(filepath.Join(root, "gone.asm"), true)
	if h := s.notes.History(); h[0].Level != notifications.Warning || h[0].Title != "gone.asm is not there" {
		t.Errorf("a missing file was reported as %+v", h[0])
	}
}
