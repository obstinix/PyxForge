package shell

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// The ribbon (owner review F7): the far-left column, drawn by the Settings window's own
// navigation list, so it has the same rows, type, hover and selected state. Each entry opens a
// working panel, or runs what it names (the Graph, today's dev log, Settings); an entry whose
// panel is not registered is left out, never shown dead. It shows icons with their names as
// tooltips, or, expanded, icons and names under group headings.

// prefRibbonLabels shows the ribbon's names beside its icons.
const prefRibbonLabels = "workbench.ribbonLabels"

// ribbonEntry is one ribbon row: a panel to show, or else an action to run.
type ribbonEntry struct {
	id, label string
	icon      icons.Name
	panel     string // the panel it shows; "" when run is set
	run       func()
}

// ribbonGroups are the ribbon's groups, in order, and the entries pinned at its foot.
func (s *Shell) ribbonGroups() ([]string, map[string][]ribbonEntry, []ribbonEntry) {
	p := func(id string) ribbonEntry {
		if pn := s.panels[id]; pn != nil {
			return ribbonEntry{id: id, label: pn.title(), icon: pn.icon, panel: id}
		}
		return ribbonEntry{id: id} // not registered: left out
	}
	act := func(id, label string, icon icons.Name, run func()) ribbonEntry {
		return ribbonEntry{id: id, label: label, icon: icon, run: run}
	}
	order := []string{"Workspace", "Build & Run", "Debug", "Views"}
	groups := map[string][]ribbonEntry{
		"Workspace":   {p("explorer"), p("search"), p("git"), p("outline"), p("bookmarks"), p("backlinks")},
		"Build & Run": {p("build"), p("problems"), p("machine")},
		"Debug": {p("debugger"), p("variables"), p("registers"), p("memory"), p("disasm"), p("map"), p("stack"), p("breakpoints"),
			p("watch")},
		"Views": {act("graph", "Graph", icons.Network, s.openGraph), p("localGraph"),
			act("devLog", "Dev Log", icons.BookOpen, s.openDevLog)},
	}
	foot := []ribbonEntry{act("settings", "Settings", icons.Settings, s.OpenSettings), p("layouts")}
	return order, groups, foot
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

// buildRibbon builds the ribbon from the registered panels.
func (s *Shell) buildRibbon() fyne.CanvasObject {
	toggle := kit.NewIconButton(icons.PanelLeft, "Show Names in the Ribbon", func() { s.setRibbonLabels(s.ribbonTop.Compact) })
	toggle.Side = 32
	s.ribbonToggle = toggle
	s.ribbonTopBox, s.ribbonFootBox = container.NewStack(), container.NewStack()
	pad := layout.NewCustomPaddedLayout(theme.Space1, theme.Space1, theme.Space1, theme.Space1)
	s.ribbon = kit.NewPane(kit.Raised, container.NewBorder(nil,
		container.New(pad, container.NewVBox(s.ribbonFootBox, container.NewCenter(toggle))), nil, nil,
		container.NewVScroll(container.New(pad, s.ribbonTopBox))))
	s.setRibbonLabels(s.app.Preferences().Bool(prefRibbonLabels))
	return s.ribbon
}

// ribbonLists builds the ribbon's two lists: with names, the groups under headings; icons
// only, no headings, so every entry fits a window 900 px high.
func (s *Shell) ribbonLists(labels bool) (*kit.NavList, *kit.NavList) {
	order, groups, foot := s.ribbonGroups()
	s.ribbonRun = map[string]ribbonEntry{}
	var top []kit.NavItem
	for _, g := range order {
		var items []kit.NavItem
		for _, e := range groups[g] {
			if e.label == "" {
				continue
			}
			s.ribbonRun[e.id] = e
			items = append(items, kit.NavItem{ID: e.id, Label: e.label, Icon: e.icon})
		}
		if len(items) > 0 && labels {
			top = append(top, kit.NavItem{Label: g, Heading: true})
		}
		top = append(top, items...)
	}
	var bottom []kit.NavItem
	for _, e := range foot {
		if e.label != "" {
			s.ribbonRun[e.id] = e
			bottom = append(bottom, kit.NavItem{ID: e.id, Label: e.label, Icon: e.icon})
		}
	}
	a, b := kit.NewNavList(top, s.ribbonPick), kit.NewNavList(bottom, s.ribbonPick)
	for _, l := range []*kit.NavList{a, b} {
		l.IconSize, l.Compact = theme.IconSizeLarge, !labels // 1.5 px strokes at 20 px
		l.Mark("")
	}
	return a, b
}

// setRibbonLabels shows the ribbon as icons with tooltips, or as icons with names.
func (s *Shell) setRibbonLabels(on bool) {
	s.ribbonTop, s.ribbonFoot = s.ribbonLists(on)
	s.ribbonTopBox.Objects = []fyne.CanvasObject{s.ribbonTop}
	s.ribbonFootBox.Objects = []fyne.CanvasObject{s.ribbonFoot}
	s.ribbonTopBox.Refresh()
	s.ribbonFootBox.Refresh()
	s.app.Preferences().SetBool(prefRibbonLabels, on)
	s.ribbonToggle.Label = "Show Names in the Ribbon"
	if on {
		s.ribbonToggle.Label = "Hide Names in the Ribbon"
	}
	s.ribbonToggle.Refresh()
	s.ribbonMark()
	if s.bench != nil {
		s.bench.railW = 0
		if on {
			s.bench.railW = s.ribbonTop.MinSize().Width + 2*theme.Space1
		}
		s.relayout()
	}
}

// ribbonPick runs a ribbon entry. A panel already in view is put away again, as a second click
// on the same icon does in other editors: the left sidebar hides, a right-sidebar section closes
// (the sidebar with it when no other is open), the bottom dock closes. A panel brought into view
// is marked in the ribbon, and a section is scrolled to and lit, wherever it is.
func (s *Shell) ribbonPick(id string) {
	e, ok := s.ribbonRun[id]
	if !ok {
		return
	}
	if e.run != nil {
		e.run()
		s.ribbonMark()
		return
	}
	p := s.panels[e.panel]
	if p == nil {
		return
	}
	if s.panelShown(e.panel) {
		switch p.where.id {
		case areaLeft:
			s.ToggleExplorer()
		case areaRight:
			p.open = false
			p.where.sync()
			if !slices.ContainsFunc(p.where.panels, func(q *panel) bool { return q.open }) {
				s.ToggleInspector()
			}
		case areaBottom:
			s.ToggleDock()
		}
		s.ribbonLast = ""
		s.ribbonMark()
		return
	}
	s.ribbonLast = e.panel
	s.showPanel(e.panel)
	if p.where != nil && p.where.id == areaRight {
		p.where.reveal(p)
	}
	s.ribbonMark()
}

// ribbonMark marks the entry of the panel last brought into view from the ribbon while it is in
// view, wherever it is; otherwise the left sidebar's panel.
func (s *Shell) ribbonMark() {
	if s.ribbonTop == nil {
		return
	}
	id := ""
	switch {
	case s.ribbonLast != "" && s.bench != nil && s.panelShown(s.ribbonLast):
		id = s.ribbonLast
	case s.bench != nil && s.bench.explorerOn:
		if a := s.areas[areaLeft]; a != nil && a.active != nil {
			id = a.active.id
		}
	}
	s.ribbonTop.Mark(id)
	s.ribbonFoot.Mark(id)
}
