package shell

import (
	"slices"

	"fyne.io/fyne/v2/container"
)

// previewFile shows a file clicked once in the explorer. It takes the tab of the file looked at
// before it, so that browsing a folder leaves one tab and not one for each file; editing the
// file, a double click, pinning its tab or stopping in it while debugging keeps the tab.
func (s *Shell) previewFile(p string) {
	g := s.editors
	before, last := slices.Clone(g.Items), g.Preview()
	s.openFile(p, false)
	it := s.editors.Selected()
	if s.editors != g || it == nil || slices.Contains(before, it) || s.tabFile(it) == "" {
		return // it was open already, or did not open
	}
	g.SetPreview(it)
	if last == nil || !s.onlyLookedAt(last) {
		return
	}
	g.MoveTab(it, slices.Index(g.Items, last))
	if d := s.docOf(last); d != nil {
		s.nat.remove(d)
	} else {
		s.removeTab(last)
	}
}

// onlyLookedAt reports whether a preview's tab can go without losing anything.
func (s *Shell) onlyLookedAt(it *container.TabItem) bool {
	if g := s.groupOf(it); g == nil || g.Pinned(it) {
		return false
	}
	d := s.docOf(it)
	return d == nil || !d.ed.Buf.Modified() && d.stopLine == 0
}

// keepTab makes a preview's tab one that stays.
func (s *Shell) keepTab(it *container.TabItem) {
	if g := s.groupOf(it); it != nil && g != nil && g.Preview() == it {
		g.SetPreview(nil)
	}
}
