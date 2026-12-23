package shell

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

// IsShellChord reports whether a shortcut is one of the shell's Ctrl+Shift chords.
func IsShellChord(s fyne.Shortcut) bool {
	c, ok := s.(*desktop.CustomShortcut)
	return ok && c.Modifier == ShellModifier
}

func isPlainCtrl(c *desktop.CustomShortcut) bool {
	return c.Modifier == fyne.KeyModifierShortcutDefault
}

// showDockTab opens the bottom panel on one of its tabs.
func (s *Shell) showDockTab(i int) {
	s.dock.SelectIndex(i)
	s.FocusPanel()
}

// ribbonEntries are every entry the ribbon shows, for tests: none of them dead.
func (s *Shell) ribbonEntries() []ribbonEntry {
	order, groups, foot := s.ribbonGroups()
	var out []ribbonEntry
	for _, g := range order {
		for _, e := range groups[g] {
			if e.label != "" {
				out = append(out, e)
			}
		}
	}
	for _, e := range foot {
		if e.label != "" {
			out = append(out, e)
		}
	}
	return out
}

// areaCentre is the middle of an area on the canvas, for tests.
func (s *Shell) areaCentre(a areaID) fyne.Position {
	box := s.areas[a].box
	p := fyne.CurrentApp().Driver().AbsolutePositionForObject(box)
	return p.AddXY(box.Size().Width/2, box.Size().Height/2)
}
