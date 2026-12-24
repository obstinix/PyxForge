package shell

import (
	"fyne.io/fyne/v2"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// DockBreakpoint is the window width below which the inspector floats instead of docking.
const DockBreakpoint = 1280

// Indices of the workbench's objects, in paint order. The sashes come after the panels they
// separate, so their whole grip, which overlaps both panels, is on top and takes the drag.
const (
	objRail = iota
	objRailRule
	objExplorer
	objEditor
	objDock
	objInspector
	objExplorerRule // the sash between the explorer and the editor
	objDockRule     // the sash between the editor and the dock
	objInspectorRule
	objStatusRule
	objStatus
	objNotifications
	objCount
)

// Limits on the resizable panels: the editor keeps room to work in.
const (
	minExplorer   = 160
	minInspector  = 220
	maxInspector  = 600
	minDock       = 72 // a tab row and three terminal lines
	minEditorW    = 360
	minEditorH    = 160
	sashHalfWidth = (kit.SashGrip - 1) / 2
)

// workbench lays out the window: rail, explorer, editor over dock, inspector, status bar.
// Panels are flush and separated by 1 px rules (DESIGN_SYSTEM.md §8); the rules beside the
// explorer, the dock and the inspector are sashes the user drags to resize them.
type workbench struct {
	// Whether each area is shown (the left sidebar, the bottom dock, the right
	// sidebar). An area with no panels is not laid out whatever its flag says.
	explorerOn, dockOn, inspectorOn bool
	// dockMax gives the bottom dock the editor's height too (its maximise button).
	dockMax   bool
	inspector *sidePanel
	// empty reports an area with no panels in it.
	empty func(areaID) bool
	// railW is the ribbon's width; 0 means icons only (theme.RailWidth).
	railW float32
	width float32 // last laid-out width, for the narrow rule
	// onBreakpoint runs when the window crosses DockBreakpoint, before the inspector is placed:
	// docks collapse below the breakpoint and reopen as overlays.
	onBreakpoint func(narrow bool)

	// The sizes the user chose by dragging; 0 means the default. Layout keeps them inside the
	// limits for the window's size and records what it used in the laid-out fields.
	explorerW, dockH, inspectorW    float32
	laidExplorer, laidDock, laidIns float32
}

func clamp(v, lo, hi float32) float32 { return max(lo, min(v, hi)) }

func orDefault(v, d float32) float32 {
	if v <= 0 {
		return d
	}
	return v
}

func (l *workbench) rail() float32 { return orDefault(l.railW, theme.RailWidth) }

// shown reports whether an area is laid out: on, and holding a panel.
func (l *workbench) shown(a areaID) bool {
	on := [...]bool{l.explorerOn, l.inspectorOn, l.dockOn}[a]
	return on && (l.empty == nil || !l.empty(a))
}

func (l *workbench) Layout(o []fyne.CanvasObject, s fyne.Size) {
	l.width = s.Width
	floating := s.Width < DockBreakpoint
	if l.inspector.floating != floating {
		if l.onBreakpoint != nil {
			l.onBreakpoint(floating)
		}
		l.inspector.setFloating(floating)
	}
	explorerOn, dockOn, inspectorOn := l.shown(areaLeft), l.shown(areaBottom), l.shown(areaRight)
	show := func(i int, x, y, w, h float32) {
		o[i].Move(fyne.NewPos(x, y))
		o[i].Resize(fyne.NewSize(w, h))
		o[i].Show()
	}
	h := s.Height - theme.StatusBarHeight - 1
	show(objStatusRule, 0, h, s.Width, 1)
	show(objStatus, 0, h+1, s.Width, theme.StatusBarHeight)
	show(objNotifications, 0, 0, s.Width, s.Height)

	docked := inspectorOn && !floating
	iw := float32(0)
	if inspectorOn {
		iw = clamp(orDefault(l.inspectorW, theme.InspectorWidth), minInspector, maxInspector)
	}

	x := float32(0)
	show(objRail, x, 0, l.rail(), h)
	show(objRailRule, l.rail(), 0, 1, h)
	x = l.rail() + 1
	if explorerOn {
		room := s.Width - x - 1 - minEditorW // the explorer's rule takes a pixel
		if docked {
			room -= iw
		}
		ew := clamp(orDefault(l.explorerW, theme.ExplorerWidth), minExplorer, max(minExplorer, room))
		l.laidExplorer = ew
		show(objExplorer, x, 0, ew, h)
		show(objExplorerRule, x+ew-sashHalfWidth, 0, kit.SashGrip, h)
		x += ew + 1
	} else {
		o[objExplorer].Hide()
		o[objExplorerRule].Hide()
	}

	right := s.Width
	switch {
	case !inspectorOn:
		o[objInspector].Hide()
		o[objInspectorRule].Hide()
	case floating:
		// Over the editor, clear of the rail and status bar, as a floating panel.
		show(objInspector, s.Width-theme.InspectorWidth-theme.Space2, theme.Space2,
			theme.InspectorWidth, h-2*theme.Space2)
		o[objInspectorRule].Hide()
	default:
		right -= iw
		l.laidIns = iw
		show(objInspector, right, 0, iw, h)
		show(objInspectorRule, right-sashHalfWidth, 0, kit.SashGrip, h)
	}

	w := right - x
	if dockOn && l.dockMax {
		o[objEditor].Hide()
		o[objDockRule].Hide()
		show(objDock, x, 0, w, h)
	} else if dockOn {
		dock := clamp(orDefault(l.dockH, theme.DockHeight), minDock, max(minDock, h-1-minEditorH))
		l.laidDock = dock
		show(objEditor, x, 0, w, h-dock-1)
		show(objDockRule, x, h-dock-1-sashHalfWidth, w, kit.SashGrip)
		show(objDock, x, h-dock, w, dock)
	} else {
		show(objEditor, x, 0, w, h)
		o[objDockRule].Hide()
		o[objDock].Hide()
	}
}

func (l *workbench) MinSize([]fyne.CanvasObject) fyne.Size {
	w := l.rail() + 1 + 420
	if l.shown(areaLeft) {
		w += minExplorer + 1
	}
	return fyne.NewSize(w, 400)
}

// topFill puts its first object across the top at its own height and gives the second the
// rest, with nothing between them: the menu bar over the workbench, a panel's head over what it
// shows. A border layout leaves the theme's padding there, a strip where the backdrop would show
// bare.
type topFill struct{}

func (topFill) Layout(o []fyne.CanvasObject, s fyne.Size) {
	o[0].Resize(fyne.NewSize(s.Width, o[0].MinSize().Height)) // wrapped text has its height at this width
	h := o[0].MinSize().Height
	o[0].Move(fyne.NewPos(0, 0))
	o[0].Resize(fyne.NewSize(s.Width, h))
	o[1].Move(fyne.NewPos(0, h))
	o[1].Resize(fyne.NewSize(s.Width, s.Height-h))
}

func (topFill) MinSize(o []fyne.CanvasObject) fyne.Size {
	a, b := o[0].MinSize(), o[1].MinSize()
	return fyne.NewSize(max(a.Width, b.Width), a.Height+b.Height)
}
