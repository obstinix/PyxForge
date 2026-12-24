package shell

import (
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/obstinix/PyxForge/internal/ui/kit"
)

// TestRightSidebarSections: with every panel open in the right
// sidebar and no debug session, the sidebar holds one Debug in QEMU (its banner), not one per
// debug panel; sections follow each other without overlapping, an empty one as tall as its words;
// and the column scrolls rather than squeezing them. With the debug panels closed the banner goes.
func TestRightSidebarSections(t *testing.T) {
	// A queue: Backlinks and the Local Graph read the workspace on workers.
	s, _, q := newEditorShell(t)
	s.win.Resize(fyne.NewSize(1440, 900))
	ids := []string{"localGraph", "backlinks", "breakpoints", "disasm", "watch", "registers", "hex", "map", "stack"}
	for _, id := range ids {
		s.Commands().Run("panel." + id)
	}
	drainQueue(q)
	a := s.areas[areaRight]
	debugButtons := 0
	for _, o := range test.LaidOutObjects(a.box) {
		if b, ok := o.(*kit.Button); ok && b.Text == "Debug in QEMU" && b.Visible() {
			debugButtons++
		}
	}
	if debugButtons != 1 || !a.banner.Visible() {
		t.Errorf("%d Debug in QEMU buttons in the right sidebar, banner shown %v", debugButtons, a.banner.Visible())
	}
	objs := a.body.Objects
	end := float32(0)
	for i, o := range objs {
		if !o.Visible() {
			continue
		}
		if o.Position().Y < end-0.5 {
			t.Errorf("object %d starts at %v, above the end of the one before (%v)", i, o.Position().Y, end)
		}
		end = o.Position().Y + o.Size().Height
		if i%2 == 1 && showsEmptyState(o) && o.Size().Height > o.MinSize().Height+0.5 {
			t.Errorf("an empty section is %v tall, its words %v", o.Size().Height, o.MinSize().Height)
		}
	}
	if a.body.MinSize().Height <= 0 {
		t.Error("the sections ask for no height: the column would squeeze them")
	}

	for _, p := range a.panels {
		if p.group == "Debug" {
			p.open = false
		}
	}
	a.sync()
	if a.banner.Visible() {
		t.Error("the banner shows with no debug panel open")
	}
}

// TestRightSidebarComesBack: a narrow window hides the right sidebar, and one step to a wide one, as
// maximizing is, brings it back.
func TestRightSidebarComesBack(t *testing.T) {
	s, _ := newTestShell(t)
	s.showPanel("registers")
	for _, c := range []struct {
		width float32
		shown bool
	}{{1440, true}, {900, false}, {1440, true}} {
		s.win.Resize(fyne.NewSize(c.width, 900))
		box := s.areas[areaRight].box
		if d := fyne.CurrentApp().Driver(); box.Visible() != c.shown || c.shown && d.AbsolutePositionForObject(box).X+box.Size().Width < c.width-4 {
			t.Errorf("%v wide: the sidebar shown %v, ends at %v", c.width, box.Visible(), d.AbsolutePositionForObject(box).X+box.Size().Width)
		}
	}
}

// TestDockControls: the bottom dock's tab row ends in Maximize and
// Close; maximized it takes the editor's height and the editor hides; Restore gives the editor
// back; Close hides the dock, and it opens again at its own height.
func TestDockControls(t *testing.T) {
	s, _ := newTestShell(t)
	s.win.Resize(fyne.NewSize(1440, 900))
	a := s.areas[areaBottom]
	button := func(tip string) *kit.IconButton {
		for _, o := range a.trail.Objects {
			if b, ok := o.(*kit.IconButton); ok && b.Label == tip {
				return b
			}
		}
		return nil
	}
	max := button("Maximize Bottom Dock")
	if max == nil || button("Close Bottom Dock") == nil {
		t.Fatal("the dock's tab row has no Maximize or Close")
	}
	test.Tap(max)
	if !s.bench.dockMax || a.box.Size().Height < 700 {
		t.Errorf("maximized: the dock is %v tall", a.box.Size().Height)
	}
	test.Tap(button("Restore Bottom Dock"))
	if s.bench.dockMax || a.box.Size().Height > 500 {
		t.Errorf("restored: the dock is %v tall", a.box.Size().Height)
	}
	test.Tap(max)
	test.Tap(button("Close Bottom Dock"))
	if s.bench.dockOn || s.bench.dockMax {
		t.Error("Close left the dock shown or maximized")
	}
}

// TestSectionsShareTheSidebar: what the open sections leave free goes to the shortest first, so
// a tall section doesn't keep a short one at three rows.
func TestSectionsShareTheSidebar(t *testing.T) {
	section := func(h float32) []fyne.CanvasObject {
		body := canvas.NewRectangle(nil)
		body.SetMinSize(fyne.NewSize(100, h))
		return []fyne.CanvasObject{canvas.NewRectangle(nil), container.NewStack(body)}
	}
	objs := append(section(240), section(20)...)
	heads := float32(2 * (panelHeaderHeight + 1))
	for _, c := range []struct{ free, tall, short float32 }{
		{380, 240, 140}, // the least each gets
		{460, 240, 220}, // all of it to the short one
		{600, 300, 300}, // level, then both grow
	} {
		hs, _ := (&stackLayout{}).heights(objs, heads+c.free)
		if hs[1] != c.tall || hs[3] != c.short {
			t.Errorf("%v free: heights %v and %v, want %v and %v", c.free, hs[1], hs[3], c.tall, c.short)
		}
	}
}

// TestShownSectionIsInView: a panel of the right sidebar that a command shows is scrolled into view,
// though the open sections before it fill the column.
func TestShownSectionIsInView(t *testing.T) {
	s, _, q := newEditorShell(t)
	s.win.Resize(fyne.NewSize(1440, 700))
	for _, id := range []string{"localGraph", "backlinks", "breakpoints", "watch", "debugger"} {
		s.cmds.Run("panel." + id)
		q.rest()
		a := s.areas[areaRight]
		h := a.heads[s.panels[id]]
		if y := h.Position().Y - a.scroll.Offset.Y; y < 0 || y+h.Size().Height > a.scroll.Size().Height {
			t.Errorf("Show %s leaves its section at %.0f in a column %.0f high", s.panels[id].title(), y, a.scroll.Size().Height)
		}
	}
}
