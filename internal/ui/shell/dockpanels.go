package shell

import (
	"cmp"
	"image/color"
	"math"
	"slices"
	"strings"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
	"github.com/obstinix/PyxForge/internal/ui/theme"
	"github.com/obstinix/PyxForge/internal/workspace"
)

// The workbench's panels. Every panel is registered once, with
// a title, an icon, a ribbon group and the area it starts in, and can sit in any of three
// areas:
//
//   - the left sidebar, which shows one panel at a time under a header naming it (the ribbon,
//     or the header's own menu, picks which);
//   - the right sidebar, where its panels are stacked as sections that open and close;
//   - the bottom dock, a row of tabs.
//
// A panel moves with Move to… in its menu, or by dragging its tab or section header to
// another area. Where each panel is, which shows, which sections are open, and the areas'
// sizes are kept with the workspace, and can be saved as named layouts.

// areaID names one of the three areas.
type areaID int

const (
	areaLeft areaID = iota
	areaRight
	areaBottom
	areaCount
)

var areaKeys = [areaCount]string{"left", "right", "bottom"}

func (a areaID) label() string {
	return [...]string{"left sidebar", "right sidebar", "bottom dock"}[a]
}

// inWords is a name as it stands within a sentence: "Call stack" is "call stack", and Git stays Git.
func inWords(name string) string {
	if len(name) < 2 || name == "Git" || unicode.IsUpper(rune(name[1])) {
		return name
	}
	return strings.ToLower(name[:1]) + name[1:]
}

// panel is one panel: its tab item carries its title and content.
type panel struct {
	id, group string
	icon      icons.Name
	home      areaID
	item      *container.TabItem
	actions   []fyne.CanvasObject // icon buttons for its header
	onShow    func()              // runs when it comes into view
	full      func() float32      // the height that shows all of it, 0 for as much as there is; nil: 0
	where     *area               // nil while parked: in no area until shown
	open      bool                // in the right sidebar: its section is open
	// parked panels start in no area unless the project boots in QEMU (the machine's), and
	// openByDefault sections start open.
	parked, openByDefault bool
	host                  bool // shows a program debugged on this machine, not the machine in QEMU
}

func (p *panel) title() string { return p.item.Text }

// area is one of the three places panels sit.
type area struct {
	s      *Shell
	id     areaID
	panels []*panel
	active *panel // the left sidebar's panel showing, the bottom dock's selected tab

	tabs    *kit.Tabs       // the bottom dock
	trail   *fyne.Container // the bottom dock's actions, at the end of its tab row
	head    *fyne.Container // the left sidebar's header
	body    *fyne.Container // the left sidebar's panel, or the right sidebar's sections
	banner  *fyne.Container // the right sidebar's one Debug in QEMU, while there is no session
	box     fyne.CanvasObject
	heading *kit.Button             // the left sidebar's title, which lists its panels
	scroll  *container.Scroll       // the right sidebar's sections
	heads   map[*panel]*sectionHead // the right sidebar's section headers, as last built
}

// sideSurface is a sidebar's surface: glass from edge to edge, as the other panels of the window
// are, or a flat tone. head stays at the top.
func sideSurface(head, content fyne.CanvasObject) *kit.Float {
	g := kit.NewGlassFloat(container.New(topFill{}, head, content))
	g.Padding, g.Flush = 0, true
	return g
}

// panelHeader is a sidebar's header: a row and the rule under it.
func panelHeader(row fyne.CanvasObject) *fyne.Container {
	return container.New(layout.NewCustomPaddedVBoxLayout(0),
		container.New(layout.NewCustomPaddedLayout(0, 0, theme.Space1, 0), kit.Row(panelHeaderHeight, row)), kit.NewRule(false))
}

// panelHeaderHeight is a panel header's height (one 28 px row).
const panelHeaderHeight float32 = 28

// panelTitle is a panel header's title: the interface face, semibold, 13 px.
func panelTitle(s string) *kit.Text {
	t := kit.NewText(s, kit.Strong, kit.Primary)
	t.TextSize = theme.TextBody
	return t
}

func headerButton(n icons.Name, label string, run func()) *kit.IconButton {
	b := kit.NewIconButton(n, label, run)
	b.Side = theme.IconButtonSmall
	return b
}

// newArea builds an empty area.
func newArea(s *Shell, id areaID) *area {
	a := &area{s: s, id: id}
	switch id {
	case areaBottom:
		a.tabs = kit.NewTabs()
		a.trail = container.NewHBox()
		a.tabs.Trailing = a.trail
		a.tabs.OnSelected = func(it *container.TabItem) {
			s.activate(regionPanel)
			if p := s.panelOf(it); p != nil {
				a.active = p
				a.syncTrail()
				s.freshen()
				if p.onShow != nil && !s.restoring {
					p.onShow()
				}
			}
		}
		a.tabs.OnContextMenu = func(it *container.TabItem, at fyne.Position) {
			if p := s.panelOf(it); p != nil {
				s.showMenuAt(s.panelMenu(p), at)
			}
		}
		a.tabs.OnDragOut = func(it *container.TabItem, at fyne.Position, done bool) {
			if p := s.panelOf(it); p != nil {
				s.dragPanel(p, at, done)
			}
		}
		s.guideBox = container.New(layout.NewCustomPaddedVBoxLayout(0))
		a.box = kit.NewPane(kit.Sunken, newRegionArea(container.New(footLayout{}, s.regionTabs(regionPanel, a.tabs), s.guideBox),
			func() { s.activate(regionPanel) }))
	case areaLeft:
		a.heading = kit.NewButtonWithIcon("", icons.ChevronDown, func() { s.showMenuAt(a.switchMenu(), a.headingPos()) })
		a.heading.Variant = kit.ButtonTitle
		a.head = container.NewHBox()
		a.body = container.NewStack()
		a.box = newRegionArea(sideSurface(panelHeader(a.head), container.New(layout.NewCustomPaddedLayout(theme.Space1, 0, 0, 0), a.body)),
			func() { s.activate(regionExplorer) })
	case areaRight:
		a.body = container.New(&stackLayout{a: a})
		a.banner = s.newDebugBanner()
		// The sections scroll as one column when what is open does not fit: nothing overlaps.
		a.scroll = container.NewVScroll(a.body)
		head := container.New(layout.NewCustomPaddedVBoxLayout(0), panelHeader(container.NewHBox(panelTitle("Inspector"), layout.NewSpacer(),
			headerButton(icons.PanelRight, "Hide right sidebar", s.ToggleInspector))), a.banner)
		surface := sideSurface(head, a.scroll)
		a.box = newSidePanel(surface, newRegionArea(surface, func() { s.activate(regionInspector) }))
	}
	return a
}

// footLayout gives its second object its height at the foot and the first the rest.
type footLayout struct{}

func (footLayout) Layout(o []fyne.CanvasObject, s fyne.Size) {
	h := o[1].MinSize().Height
	o[0].Resize(fyne.NewSize(s.Width, s.Height-h))
	o[1].Move(fyne.NewPos(0, s.Height-h))
	o[1].Resize(fyne.NewSize(s.Width, h))
}

func (footLayout) MinSize(o []fyne.CanvasObject) fyne.Size {
	a, b := o[0].MinSize(), o[1].MinSize()
	return fyne.NewSize(max(a.Width, b.Width), a.Height+b.Height)
}

func (a *area) headingPos() fyne.Position {
	d := fyne.CurrentApp().Driver()
	return d.AbsolutePositionForObject(a.heading).AddXY(0, a.heading.Size().Height)
}

// switchMenu lists the left sidebar's panels, to show another.
func (a *area) switchMenu() *fyne.Menu {
	var items []*fyne.MenuItem
	for _, p := range a.panels {
		it := fyne.NewMenuItem(p.title(), func() { a.s.showPanel(p.id) })
		it.Checked = p == a.active
		items = append(items, it)
	}
	return fyne.NewMenu("", items...)
}

// add puts p at index i of the area (at the end for i < 0).
func (a *area) add(p *panel, i int) {
	if i < 0 || i > len(a.panels) {
		i = len(a.panels)
	}
	a.panels = slices.Insert(a.panels, i, p)
	p.where = a
	switch a.id {
	case areaBottom:
		keep := a.tabs.OnSelected
		a.tabs.OnSelected = nil
		a.tabs.Append(p.item)
		a.tabs.MoveTab(p.item, i)
		a.tabs.OnSelected = keep
		if a.active == nil {
			a.active = a.s.panelOf(a.tabs.Selected())
			a.syncTrail()
		}
	case areaLeft:
		if a.active == nil {
			a.show(p)
		}
	case areaRight:
		a.sync()
	}
}

// remove takes p out of the area.
func (a *area) remove(p *panel) {
	i := slices.Index(a.panels, p)
	if i < 0 {
		return
	}
	a.panels = slices.Delete(a.panels, i, i+1)
	p.where = nil
	switch a.id {
	case areaBottom:
		keep := a.tabs.OnSelected
		a.tabs.OnSelected = nil
		a.tabs.Remove(p.item)
		a.tabs.OnSelected = keep
		a.active = a.s.panelOf(a.tabs.Selected())
		a.syncTrail()
	case areaLeft:
		if a.active == p {
			a.active = nil
			if len(a.panels) > 0 {
				a.show(a.panels[min(i, len(a.panels)-1)])
			} else {
				a.body.Objects = nil
				a.head.Objects = nil
				a.body.Refresh()
			}
		}
	case areaRight:
		a.sync()
	}
}

// show brings p forward in its area: the left sidebar's panel, the dock's tab, an open
// section.
func (a *area) show(p *panel) {
	switch a.id {
	case areaBottom:
		already := a.tabs.Selected() == p.item
		a.tabs.Select(p.item)
		a.active = p
		a.syncTrail()
		if already && p.onShow != nil && !a.s.restoring {
			p.onShow()
		}
	case areaLeft:
		a.active = p
		a.heading.SetText(p.title())
		// The button's own space goes outward, so that its mark stands where the other sidebar's do.
		a.head.Objects = []fyne.CanvasObject{container.New(layout.NewCustomPaddedLayout(0, 0, -theme.Space2, 0), a.heading), layout.NewSpacer()}
		a.head.Objects = append(a.head.Objects, p.actions...)
		a.head.Add(headerButton(icons.Ellipsis, "More actions for "+inWords(p.title()), func() {
			a.s.showMenuAt(a.s.panelMenu(p), a.headingPos())
		}))
		a.head.Add(headerButton(icons.PanelLeft, "Hide left sidebar", a.s.ToggleExplorer))
		a.head.Refresh()
		a.body.Objects = []fyne.CanvasObject{p.item.Content}
		p.item.Content.Show()
		a.body.Refresh()
		if p.onShow != nil && !a.s.restoring {
			p.onShow()
		}
	case areaRight:
		p.open = true
		a.active = p
		a.sync()
		if p.onShow != nil && !a.s.restoring {
			p.onShow()
		}
	}
	a.s.freshen()
	a.s.ribbonMark()
}

// syncTrail shows the dock's selected panel's actions at the end of its tab row.
func (a *area) syncTrail() {
	if a.trail == nil {
		return
	}
	a.trail.Objects = nil
	if p := a.active; p != nil {
		a.trail.Objects = append(a.trail.Objects, p.actions...)
		a.trail.Add(headerButton(icons.Ellipsis, "More actions for "+inWords(p.title()), func() {
			d := fyne.CurrentApp().Driver()
			a.s.showMenuAt(a.s.panelMenu(p), d.AbsolutePositionForObject(a.trail).AddXY(0, a.trail.Size().Height))
		}))
	}
	// The dock's own controls, after the panel's: maximise or restore, and close.
	if a.id == areaBottom {
		maxIcon, maxTip := icons.ChevronUp, "Maximize bottom dock"
		if a.s.bench.dockMax {
			maxIcon, maxTip = icons.ChevronDown, "Restore bottom dock"
		}
		a.trail.Add(headerButton(maxIcon, maxTip, a.s.ToggleDockMax))
		a.trail.Add(headerButton(icons.X, "Close bottom dock", a.s.ToggleDock))
	}
	a.trail.Refresh()
	a.tabs.Refresh()
}

// sync rebuilds the right sidebar's sections.
func (a *area) sync() {
	if a.id != areaRight {
		return
	}
	var objs []fyne.CanvasObject
	a.heads = map[*panel]*sectionHead{}
	for _, p := range a.panels {
		h := a.s.sectionHead(p)
		a.heads[p] = h
		objs = append(objs, h, p.item.Content)
		if p.open {
			p.item.Content.Show()
		} else {
			p.item.Content.Hide()
		}
	}
	a.body.Objects = objs
	a.s.freshen()
	settleSections(objs, a.body.Size().Width)
	a.body.Refresh()
	a.s.syncDebugBanner()
	a.s.ribbonMark()
}

// reveal scrolls the right sidebar to p's section and lights its header for a moment, so what
// the ribbon or the palette opened is seen.
func (a *area) reveal(p *panel) {
	h := a.heads[p]
	if h == nil || a.scroll == nil {
		return
	}
	a.scroll.Refresh() // it knows the column's new height: a section below the old end is reached
	a.scroll.ScrollToOffset(fyne.NewPos(0, h.Position().Y))
	h.flash()
}

// stackLayout lays the right sidebar's sections out: each header a row; an open section showing
// an empty state as tall as its words; open sections with content sharing what is left, none
// taller than what it has to show.
type stackLayout struct{ a *area }

// full is the height that shows all of section i, or infinity.
func (l *stackLayout) full(i int) float32 {
	if l.a != nil && i/2 < len(l.a.panels) {
		if p := l.a.panels[i/2]; p.full != nil {
			if h := p.full(); h > 0 {
				return h
			}
		}
	}
	return math.MaxFloat32
}

// restack lays the right sidebar out again after a section has more or less to show.
func (s *Shell) restack() {
	if a := s.areas[areaRight]; a != nil && a.body != nil {
		a.body.Refresh()
	}
}

// sectionMin is the least height an open section with content gets: a few rows of a list.
const sectionMin = 140

// heights works out each open section's body height for a column h high: a section showing an
// empty state takes the height of its words, one with content at least sectionMin or all it has,
// and the sections with more to show share what is left, the shortest first. Nothing overlaps:
// when the minimums do not fit, the column scrolls (the area wraps the stack in a scroll).
func (l *stackLayout) heights(objs []fyne.CanvasObject, h float32) ([]float32, float32) {
	hs := make([]float32, len(objs))
	most := make([]float32, len(objs))
	need := float32(len(objs)/2) * (panelHeaderHeight + 1)
	var grow []int
	for i := 1; i < len(objs); i += 2 {
		body := objs[i]
		if !body.Visible() {
			continue
		}
		if showsEmptyState(body) {
			hs[i] = body.MinSize().Height
		} else {
			most[i] = l.full(i)
			hs[i] = max(body.MinSize().Height, sectionMin)
			if most[i] < sectionMin+listRowH { // all of it, when that is no more than a row extra
				hs[i] = max(body.MinSize().Height, most[i])
			}
			grow = append(grow, i)
		}
		need += hs[i]
	}
	// What is left goes to the shortest first, until they are level or show all they have.
	for spare := h - need; spare > 0.5; {
		grow = slices.DeleteFunc(grow, func(i int) bool { return hs[i] >= most[i]-0.5 })
		if len(grow) == 0 {
			break
		}
		low := hs[slices.MinFunc(grow, func(a, b int) int { return cmp.Compare(hs[a], hs[b]) })]
		next := float32(math.MaxFloat32) // where the lowest stop: at the next section's height, or at all they have
		n := 0
		for _, i := range grow {
			if hs[i] <= low+0.5 {
				n++
				next = min(next, most[i])
			} else {
				next = min(next, hs[i])
			}
		}
		add := min(spare/float32(n), next-low)
		for _, i := range grow {
			if hs[i] <= low+0.5 {
				hs[i] += add
			}
		}
		spare -= add * float32(n)
	}
	return hs, need
}

// settleSections gives the open sections the column's width, so wrapped text has its height
// at that width before the heights are shared out: a section just opened was given the height of
// its text unwrapped, and the next section's header was drawn over its last line.
func settleSections(objs []fyne.CanvasObject, w float32) {
	if w <= 0 {
		return // not laid out yet
	}
	for i := 1; i < len(objs); i += 2 {
		if body := objs[i]; body.Visible() && body.Size().Width != w {
			body.Resize(fyne.NewSize(w, body.MinSize().Height))
		}
	}
}

func (l *stackLayout) Layout(objs []fyne.CanvasObject, s fyne.Size) {
	settleSections(objs, s.Width)
	hs, _ := l.heights(objs, s.Height)
	y := float32(0)
	for i := 0; i+1 < len(objs); i += 2 {
		objs[i].Move(fyne.NewPos(0, y))
		objs[i].Resize(fyne.NewSize(s.Width, panelHeaderHeight+1))
		y += panelHeaderHeight + 1
		if body := objs[i+1]; body.Visible() {
			body.Move(fyne.NewPos(0, y))
			body.Resize(fyne.NewSize(s.Width, hs[i+1]))
			y += hs[i+1]
		}
	}
}

func (l *stackLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	_, need := l.heights(objs, 0)
	return fyne.NewSize(minInspector, need)
}

// showsEmptyState says a section's body is showing an empty state (placeholder) and nothing
// else: a list with no rows shows one in its place.
func showsEmptyState(o fyne.CanvasObject) bool {
	empty, other := false, false
	var walk func(o fyne.CanvasObject)
	walk = func(o fyne.CanvasObject) {
		if o == nil || !o.Visible() || other {
			return
		}
		switch o := o.(type) {
		case *fyne.Container:
			if isEmptyState(o) {
				empty = true
				return
			}
			for _, c := range o.Objects {
				walk(c)
			}
		case *container.Scroll:
			walk(o.Content)
		case *kit.FocusFrame:
			walk(o.Content)
		case *widget.List:
			other = o.Length == nil || o.Length() > 0 // a list with no rows sits under its empty state
		case fyne.Widget:
			other = true // a view with content of its own: a tree, an entry, the graph, the hex view
		}
	}
	walk(o)
	return empty && !other
}

// sectionHead is a right-sidebar section's header: a click opens or closes the section, a
// drag moves the panel, a right click opens its menu.
type sectionHead struct {
	widget.BaseWidget
	press   kit.Press
	s       *Shell
	p       *panel
	box     fyne.CanvasObject
	bg      *canvas.Rectangle // clear; lit by flash
	dragged bool
	at      fyne.Position
}

// flash lights the header of a section that was just revealed.
func (h *sectionHead) flash() {
	c := theme.Current().Accent.Primary
	kit.Light(func(level float32) {
		c.A = uint8(56 * level)
		h.bg.FillColor = c
		h.bg.Refresh()
	})
}

var (
	_ fyne.Tappable          = (*sectionHead)(nil)
	_ fyne.SecondaryTappable = (*sectionHead)(nil)
	_ fyne.Draggable         = (*sectionHead)(nil)
)

func (s *Shell) sectionHead(p *panel) *sectionHead {
	h := &sectionHead{s: s, p: p}
	chevron := icons.ChevronRight
	if p.open {
		chevron = icons.ChevronDown
	}
	row := container.NewHBox(kit.NewIcon(chevron, kit.Secondary), panelTitle(p.title()), layout.NewSpacer())
	if p.open {
		for _, a := range p.actions {
			row.Add(a)
		}
	}
	row.Add(headerButton(icons.Ellipsis, "More actions for "+inWords(p.title()), func() {
		d := fyne.CurrentApp().Driver()
		s.showMenuAt(s.panelMenu(p), d.AbsolutePositionForObject(h).AddXY(0, h.Size().Height))
	}))
	h.bg = canvas.NewRectangle(color.Transparent)
	h.bg.CornerRadius = theme.RadiusControl
	h.box = container.NewStack(h.bg, panelHeader(row))
	h.ExtendBaseWidget(h)
	return h
}

func (h *sectionHead) CreateRenderer() fyne.WidgetRenderer { return widget.NewSimpleRenderer(h.box) }

// Tapped opens or closes the section.
func (h *sectionHead) Tapped(*fyne.PointEvent) {
	h.p.open = !h.p.open
	h.p.where.sync()
	if h.p.open && h.p.onShow != nil {
		h.p.onShow()
	}
	h.s.activate(regionInspector)
}

func (h *sectionHead) TappedSecondary(ev *fyne.PointEvent) {
	h.s.showMenuAt(h.s.panelMenu(h.p), ev.AbsolutePosition)
}

// MouseDown and MouseUp implement desktop.Mouseable, for the press.
func (h *sectionHead) MouseDown(e *desktop.MouseEvent) { h.press.Down(e) }
func (h *sectionHead) MouseUp(*desktop.MouseEvent)     {}

func (h *sectionHead) Dragged(ev *fyne.DragEvent) {
	if !h.press.Drag(ev) {
		return
	}
	h.dragged, h.at = true, ev.AbsolutePosition
	h.s.dragPanel(h.p, ev.AbsolutePosition, false)
}

func (h *sectionHead) DragEnd() {
	if at, click := h.press.End(); click {
		h.Tapped(&fyne.PointEvent{Position: at})
		return
	}
	if h.dragged {
		h.dragged = false
		h.s.dragPanel(h.p, h.at, true)
	}
}

// Cursor shows that a section header can be clicked.
func (h *sectionHead) Cursor() desktop.Cursor { return desktop.PointerCursor }

// --- The registry

// registerPanel adds a panel; parked, it joins no area until it is shown.
func (s *Shell) registerPanel(p *panel, parked bool) {
	s.panels[p.id] = p
	s.panelOrder = append(s.panelOrder, p.id)
	if !parked {
		s.areas[p.home].add(p, -1)
	}
}

// panelOf is the panel whose tab item it is.
func (s *Shell) panelOf(it *container.TabItem) *panel {
	if it == nil {
		return nil
	}
	for _, p := range s.panels {
		if p.item == it {
			return p
		}
	}
	return nil
}

// areaOn reports whether an area is shown.
func (s *Shell) areaOn(a areaID) *bool {
	switch a {
	case areaLeft:
		return &s.bench.explorerOn
	case areaRight:
		return &s.bench.inspectorOn
	}
	return &s.bench.dockOn
}

func (a areaID) region() region {
	return [...]region{regionExplorer, regionInspector, regionPanel}[a]
}

// showPanel brings a panel into view: into its home area if it was parked, its area shown, the
// panel shown in it, and its area the active region.
func (s *Shell) showPanel(id string) {
	p := s.panels[id]
	if p == nil {
		return
	}
	if p.where == nil {
		s.areas[p.home].add(p, -1)
	}
	a := p.where
	if on := s.areaOn(a.id); !*on {
		*on = true
		if a.id == areaRight {
			s.inspectorAuto = false
		}
		s.relayout()
	}
	a.show(p)
	switch a.id {
	case areaBottom:
		s.FocusPanel() // the terminal starts and takes the keys, the log list takes focus
	case areaRight:
		a.reveal(p)
		s.activate(regionInspector)
	default:
		s.activate(a.id.region())
	}
}

// homeIndex is where a parked panel goes in its home area: after the panels registered before
// it, so the machine's tabs come back in their places, not at the end.
func (s *Shell) homeIndex(p *panel) int {
	mine := slices.Index(s.panelOrder, p.id)
	n := 0
	for _, q := range s.areas[p.home].panels {
		if slices.Index(s.panelOrder, q.id) < mine {
			n++
		}
	}
	return n
}

// panelShown reports whether a panel is in view: its area shown and the panel the one showing
// (or, in the right sidebar, its section open).
func (s *Shell) panelShown(id string) bool {
	p := s.panels[id]
	if p == nil || p.where == nil || !*s.areaOn(p.where.id) {
		return false
	}
	if p.where.id == areaRight {
		return p.open
	}
	return p.where.active == p
}

// movePanel puts a panel in another area, at its end, and shows it there. One that is there already
// is shown.
func (s *Shell) movePanel(id string, to areaID) {
	p := s.panels[id]
	if p == nil {
		return
	}
	if p.where != nil && p.where.id == to {
		s.showPanel(id)
		s.flashStatus(notifications.Info, p.title()+" is in the "+to.label())
		return
	}
	if p.where != nil {
		p.where.remove(p)
	}
	s.areas[to].add(p, -1)
	s.showPanel(id)
	s.relayout()
}

// hidePanel takes a panel out of its area; the ribbon or the palette brings it back.
func (s *Shell) hidePanel(id string) {
	if p := s.panels[id]; p != nil && p.where != nil {
		p.where.remove(p)
		s.relayout()
		s.ribbonMark()
	}
}

// panelMenu is a panel's menu: move it to another area, or hide it.
func (s *Shell) panelMenu(p *panel) *fyne.Menu {
	var items []*fyne.MenuItem
	for a := areaID(0); a < areaCount; a++ {
		it := fyne.NewMenuItem("Move to "+a.label(), func() { s.movePanel(p.id, a) })
		s.grey(it, unless(p.where == nil || p.where.id != a, reason{"It is there already", ""}))
		items = append(items, it)
	}
	items = append(items, fyne.NewMenuItemSeparator(), fyne.NewMenuItem("Hide "+inWords(p.title()), func() { s.hidePanel(p.id) }))
	return fyne.NewMenu("", items...)
}

// areaAt is the shown area under an absolute position.
func (s *Shell) areaAt(at fyne.Position) (areaID, bool) {
	for a := areaID(0); a < areaCount; a++ {
		if *s.areaOn(a) && within(s.areas[a].box, at) {
			return a, true
		}
	}
	return 0, false
}

// dragPanel follows a panel's tab or section header dragged off its place: the label under the
// pointer says where it would go; let go over another area, it moves there.
func (s *Shell) dragPanel(p *panel, at fyne.Position, done bool) {
	to, ok := s.areaAt(at)
	ok = ok && (p.where == nil || to != p.where.id)
	if done {
		s.hideGhost()
		if ok {
			s.movePanel(p.id, to)
		}
		return
	}
	if at.X < 0 {
		s.hideGhost()
		return
	}
	label := p.title()
	if ok {
		label = "Move " + inWords(p.title()) + " to the " + to.label()
	}
	s.showGhost(label, at)
}

// --- Layouts

// captureLayout records where every panel is and how the areas look.
func (s *Shell) captureLayout() *workspace.Layout {
	l := &workspace.Layout{Areas: map[string][]string{}, Active: map[string]string{}}
	for a := areaID(0); a < areaCount; a++ {
		ar := s.areas[a]
		for _, p := range ar.panels {
			l.Areas[areaKeys[a]] = append(l.Areas[areaKeys[a]], p.id)
			if a == areaRight && p.open {
				l.Open = append(l.Open, p.id)
			}
		}
		if ar.active != nil {
			l.Active[areaKeys[a]] = ar.active.id
		}
	}
	l.Left, l.Right, l.Bottom = boolp(s.bench.explorerOn), boolp(s.bench.inspectorOn), boolp(s.bench.dockOn)
	l.LeftWidth, l.RightWidth, l.BottomHeight = s.bench.explorerW, s.bench.inspectorW, s.bench.dockH
	return l
}

func boolp(b bool) *bool { return &b }

// applyLayout puts the panels where a layout says; panels it does not name keep their place.
func (s *Shell) applyLayout(l *workspace.Layout) {
	if l == nil {
		return
	}
	// Panels are put in place, not used: a restored layout starts no terminal and reads no
	// machine until the user turns to them.
	s.restoring = true
	defer func() { s.restoring = false }()
	for a := areaID(0); a < areaCount; a++ {
		for i, id := range l.Areas[areaKeys[a]] {
			p := s.panels[id]
			if p == nil {
				continue
			}
			if p.where != nil {
				p.where.remove(p)
			}
			p.open = slices.Contains(l.Open, id)
			s.areas[a].add(p, i)
		}
	}
	for a := areaID(0); a < areaCount; a++ {
		if p := s.panels[l.Active[areaKeys[a]]]; p != nil && p.where == s.areas[a] {
			s.areas[a].show(p)
		}
		s.areas[a].sync()
	}
	if l.Left != nil {
		s.bench.explorerOn = *l.Left
	}
	if l.Right != nil {
		s.bench.inspectorOn, s.inspectorAuto = *l.Right, false
	}
	if l.Bottom != nil {
		s.bench.dockOn = *l.Bottom
	}
	s.bench.explorerW, s.bench.inspectorW, s.bench.dockH = l.LeftWidth, l.RightWidth, l.BottomHeight
	s.relayout()
	s.ribbonMark()
}

// layoutHasMachine reports a layout that places one of the machine's panels.
func layoutHasMachine(l *workspace.Layout) bool {
	for _, ids := range l.Areas {
		for _, id := range ids {
			switch id {
			case "machine", "snapshots", "registers", "flags", "memory", "hex", "map", "disasm", "stack":
				return true
			}
		}
	}
	return false
}

// resetLayout puts every panel back in its home area, as a new workspace has them.
func (s *Shell) resetLayout() {
	for _, id := range s.panelOrder {
		p := s.panels[id]
		if p.where != nil {
			p.where.remove(p)
		}
	}
	for _, id := range s.panelOrder {
		p := s.panels[id]
		if p.host && !s.host.active() {
			continue // debugging a program brings them
		}
		if p.parked && !p.host && !s.machineProject() {
			continue
		}
		p.open = p.openByDefault
		s.areas[p.home].add(p, -1)
	}
	for a := areaID(0); a < areaCount; a++ {
		if len(s.areas[a].panels) > 0 && a != areaRight {
			s.areas[a].show(s.areas[a].panels[0])
		}
		s.areas[a].sync()
	}
	s.bench.explorerOn, s.bench.dockOn = false, false // collapsed, as a new workspace starts
	s.bench.inspectorOn, s.inspectorAuto = false, false
	s.bench.explorerW, s.bench.inspectorW, s.bench.dockH = 0, 0, 0
	s.relayout()
	s.ribbonMark()
}
