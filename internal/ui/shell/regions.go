package shell

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/obstinix/PyxForge/internal/ui/graphview"
	"github.com/obstinix/PyxForge/internal/ui/hexview"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/mdview"
)

// region is one keyboard-navigable part of the workbench. Exactly one is active: the one that
// holds keyboard focus or was last used. Its active tab is the only tab drawn in the accent
// ; every other tab bar stays in the text colour.
type region int

const (
	regionEditor region = iota
	regionExplorer
	regionPanel
	regionInspector
)

// activate makes r the active region and moves the accent to its tab bar. Each bar draws the
// accent from its own state (kit.Tabs), so this repaints two tab rows and nothing else.
func (s *Shell) activate(r region) {
	s.active = r
	for reg, bar := range s.regionBars {
		bar.SetAccent(reg == r)
	}
	if s.term != nil {
		s.term.markPanes()
	}
}

// regionTabs registers a region's tab bar, so its active tab takes the accent only while the
// region is active.
func (s *Shell) regionTabs(r region, tabs *kit.Tabs) fyne.CanvasObject {
	s.regionBars[r] = tabs
	tabs.SetAccent(r == s.active)
	return tabs
}

// regionArea sits under a region's content and activates the region when the user clicks
// anywhere in it that is not itself interactive (placeholder text, empty panel space).
type regionArea struct {
	widget.BaseWidget
	onTap func()
}

func newRegionArea(content fyne.CanvasObject, onTap func()) fyne.CanvasObject {
	a := &regionArea{onTap: onTap}
	a.ExtendBaseWidget(a)
	return container.NewStack(a, content)
}

func (a *regionArea) Tapped(*fyne.PointEvent) { a.onTap() }

func (a *regionArea) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewWithoutLayout())
}

// FocusExplorer shows the explorer and gives its tree keyboard focus.
func (s *Shell) FocusExplorer() {
	if !s.bench.explorerOn {
		s.bench.explorerOn = true
		s.relayout()
	}
	s.explorer.Focus(s.win.Canvas())
	s.activate(regionExplorer)
}

// FocusEditor makes the editor the active region and gives its document keyboard focus.
func (s *Shell) FocusEditor() {
	s.focusTab(s.editors.Selected())
	s.activate(regionEditor)
}

// focusTab gives the keyboard to what a tab shows, a document or a page, or to nothing.
func (s *Shell) focusTab(it *container.TabItem) {
	if f := s.keysOf(it); f != nil {
		s.win.Canvas().Focus(f)
	} else {
		s.win.Canvas().Unfocus()
	}
}

// keysInFront takes the keyboard from a tab that another one has covered. What was typed went on into a
// document nobody saw, with a hex view, the graph or a preview in front.
func (s *Shell) keysInFront() {
	has := s.win.Canvas().Focused()
	if has == nil {
		return
	}
	for _, it := range s.allTabs() {
		if g := s.groupOf(it); g.Selected() != it && s.keysOf(it) == has {
			s.focusTab(g.Selected())
			return
		}
	}
}

// keysOf is what takes the keys in a tab, or nil.
func (s *Shell) keysOf(it *container.TabItem) fyne.Focusable {
	if d := s.docOf(it); d != nil {
		return d.ed
	}
	return pageIn(it)
}

// pageIn is what takes the keys in a tab that is no document: a page to read, a file's bytes or the graph.
func pageIn(it *container.TabItem) fyne.Focusable {
	var find func(o fyne.CanvasObject) fyne.Focusable
	find = func(o fyne.CanvasObject) fyne.Focusable {
		switch x := o.(type) {
		case *mdview.View:
			return x
		case *hexview.View:
			return x
		case *graphview.View:
			return x
		case *fyne.Container:
			for _, ch := range x.Objects {
				if p := find(ch); p != nil {
					return p
				}
			}
		}
		return nil
	}
	if it == nil {
		return nil
	}
	return find(it.Content)
}

// focusWelcome gives the Welcome page's first row keyboard focus, when that page is shown: the
// arrows go on from there.
func (s *Shell) focusWelcome() {
	if s.welcome != nil && s.editors.Selected() == s.welcome {
		s.win.Canvas().Focus(s.welcomeFirst)
	}
}

// FocusPanel shows the bottom panel and makes it the active region. On the Log tab, the log
// list takes keyboard focus; on the Terminal tab, the terminal does, starting it if needed.
func (s *Shell) FocusPanel() {
	if !s.bench.dockOn {
		s.bench.dockOn = true
		s.relayout()
	}
	switch s.dock.Selected() {
	case s.logTab:
		s.win.Canvas().Focus(s.logList)
	case s.term.tab:
		s.term.start()
		s.term.focus()
	default:
		s.win.Canvas().Unfocus()
	}
	s.activate(regionPanel)
}

// FocusInspector shows the inspector and makes it the active region.
func (s *Shell) FocusInspector() {
	if !s.bench.inspectorOn {
		s.inspectorAuto = false
		s.bench.inspectorOn = true
		s.relayout()
	}
	s.win.Canvas().Unfocus()
	s.activate(regionInspector)
}

// cycleTab moves to the next (step 1) or previous (step -1) tab of the active region, wrapping.
// The explorer has no tabs, so there it cycles the editor's.
func (s *Shell) cycleTab(step int) {
	next := func(i, n int) int { return ((i+step)%n + n) % n }
	switch s.active {
	case regionPanel:
		s.dock.SelectIndex(next(s.dock.SelectedIndex(), len(s.dock.Items)))
	case regionInspector: // the right sidebar's sections: open the next one alone
		a := s.areas[areaRight]
		if ps := a.panels; len(ps) > 0 {
			cur := slices.Index(ps, a.active)
			if cur < 0 {
				cur = -step // the first (or, going back, the last) is next
			}
			for _, p := range ps {
				p.open = false
			}
			a.show(ps[next(cur, len(ps))])
		}
	default:
		if n := len(s.editors.Items); n > 0 {
			s.editors.SelectIndex(next(s.editors.SelectedIndex(), n))
		}
	}
}

// logList is Fyne's list with a focus callback, for the same reason as the explorer's tree.
type logList struct {
	widget.List
	onFocus func(bool)
}

func (l *logList) FocusGained() {
	l.List.FocusGained()
	l.onFocus(true)
}

func (l *logList) FocusLost() {
	l.List.FocusLost()
	l.onFocus(false)
}
