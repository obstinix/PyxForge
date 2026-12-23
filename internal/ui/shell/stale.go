package shell

import "fyne.io/fyne/v2/container"

// A theme change redraws what is in the window. A panel or an editor tab out of sight is not
// in it, and kept the colours it was last drawn in until something else redrew it. Those are
// noted when the appearance changes and redrawn when they come into view, so trying theme
// after theme costs no more than what is on the screen.

// markStale notes every panel and editor tab that is out of sight.
func (s *Shell) markStale() {
	s.stale = map[*container.TabItem]bool{}
	for id, p := range s.panels {
		if !s.panelShown(id) {
			s.stale[p.item] = true
		}
	}
	for _, g := range s.groups {
		for _, it := range g.Items {
			if it != g.Selected() {
				s.stale[it] = true
			}
		}
	}
}

// freshen redraws the noted ones that are in view now.
func (s *Shell) freshen() {
	if len(s.stale) == 0 {
		return
	}
	redraw := func(it *container.TabItem) {
		if s.stale[it] {
			delete(s.stale, it)
			it.Content.Refresh()
		}
	}
	for id, p := range s.panels {
		if s.panelShown(id) {
			redraw(p.item)
		}
	}
	for _, g := range s.groups {
		if it := g.Selected(); it != nil {
			redraw(it)
		}
	}
}
