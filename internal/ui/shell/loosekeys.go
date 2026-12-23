package shell

import (
	"fyne.io/fyne/v2"

	"github.com/obstinix/PyxForge/internal/ui/codeedit"
)

// Fyne takes keyboard focus from the editor at any click elsewhere, on a toolbar button or the
// status bar say, and keys then reach nothing though the text and its selection still show. Keys
// typed while nothing has focus go to the editor in view, which takes focus back with them.

// looseEditor is the editor those keys are for, or nil: a dialog, Settings or another region of the
// window takes them, or no file is open.
func (s *Shell) looseEditor() *codeedit.Editor {
	d := s.activeDoc()
	if d == nil || s.active != regionEditor || len(s.modals) > 0 || s.win.Canvas().Overlays().Top() != nil {
		return nil
	}
	s.win.Canvas().Focus(d.ed)
	return d.ed
}

func (s *Shell) looseKey(ev *fyne.KeyEvent) {
	if len(s.modals) > 0 {
		s.modalKey(ev)
		return
	}
	if ed := s.looseEditor(); ed != nil {
		ed.TypedKey(ev)
	}
}

func (s *Shell) looseRune(r rune) {
	if ed := s.looseEditor(); ed != nil {
		ed.TypedRune(r)
	}
}

// looseShortcuts does the same for the editing shortcuts, which the shell's own chords leave alone.
func (s *Shell) looseShortcuts() {
	for _, sc := range []fyne.Shortcut{&fyne.ShortcutCopy{}, &fyne.ShortcutCut{}, &fyne.ShortcutPaste{},
		&fyne.ShortcutSelectAll{}, &fyne.ShortcutUndo{}, &fyne.ShortcutRedo{}} {
		s.win.Canvas().AddShortcut(sc, func(sc fyne.Shortcut) {
			if ed := s.looseEditor(); ed != nil {
				ed.TypedShortcut(sc)
			}
		})
	}
}
