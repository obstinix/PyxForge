package shell

// ToggleExplorer shows or hides the explorer.
func (s *Shell) ToggleExplorer() {
	s.bench.explorerOn = !s.bench.explorerOn
	if !s.bench.explorerOn && s.active == regionExplorer {
		s.win.Canvas().Unfocus()
		s.activate(regionEditor)
	}
	s.relayout()
}

// ToggleDock shows or hides the bottom panel. Showing it makes it the active region.
func (s *Shell) ToggleDock() {
	s.bench.dockOn = !s.bench.dockOn
	if !s.bench.dockOn && s.bench.dockMax { // closed, it opens again at its own height
		s.bench.dockMax = false
		s.areas[areaBottom].syncTrail()
	}
	s.afterToggle(s.bench.dockOn, regionPanel)
}

// ToggleDockMax gives the bottom dock the editor's height, or gives it back.
func (s *Shell) ToggleDockMax() {
	s.bench.dockMax = !s.bench.dockMax
	if !s.bench.dockOn {
		s.bench.dockOn = true
	}
	s.areas[areaBottom].syncTrail()
	s.afterToggle(true, regionPanel)
}

// ToggleInspector shows or hides the inspector, docked or floating by window width. Showing it
// makes it the active region.
func (s *Shell) ToggleInspector() {
	s.inspectorAuto = false
	s.bench.inspectorOn = !s.bench.inspectorOn
	s.afterToggle(s.bench.inspectorOn, regionInspector)
}

func (s *Shell) afterToggle(shown bool, r region) {
	switch {
	case shown:
		s.activate(r)
	case s.active == r:
		s.win.Canvas().Unfocus()
		s.activate(regionEditor)
	}
	s.relayout()
}

func (s *Shell) relayout() {
	s.syncRail()
	if s.content != nil { // nil while the window is being built
		s.content.Refresh()
		s.freshen()
	}
}

// layoutOnly places the panels again without refreshing their content, for a sash drag.
func (s *Shell) layoutOnly() {
	s.content.Layout.Layout(s.content.Objects, s.content.Size())
}
