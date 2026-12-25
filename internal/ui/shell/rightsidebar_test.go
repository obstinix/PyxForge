package shell

import (
	"cmp"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"github.com/obstinix/PyxForge/internal/ui/icons"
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
	max := button("Maximize bottom dock")
	if max == nil || button("Close bottom dock") == nil {
		t.Fatal("the dock's tab row has no Maximize or Close")
	}
	test.Tap(max)
	if !s.bench.dockMax || a.box.Size().Height < 700 {
		t.Errorf("maximized: the dock is %v tall", a.box.Size().Height)
	}
	test.Tap(button("Restore bottom dock"))
	if s.bench.dockMax || a.box.Size().Height > 500 {
		t.Errorf("restored: the dock is %v tall", a.box.Size().Height)
	}
	test.Tap(max)
	test.Tap(button("Close bottom dock"))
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

// TestSectionsTakeWhatTheyNeed: a section is no taller than what it has to show, however much room the
// sidebar has, and it grows with its rows; what follows moves up to it.
func TestSectionsTakeWhatTheyNeed(t *testing.T) {
	s, root := newTestShell(t)
	s.win.Resize(fyne.NewSize(1440, 1200))
	s.setBreakpoints([]Breakpoint{{File: filepath.Join(root, "a.c"), Lines: []int{1}}})
	s.showPanel("breakpoints")
	body := s.panels["breakpoints"].item.Content
	if h := body.Size().Height; h != listRowH+listGap {
		t.Errorf("one breakpoint takes %v, want %v", h, listRowH+listGap)
	}
	s.setBreakpoints([]Breakpoint{{File: filepath.Join(root, "a.c"), Lines: []int{1, 2, 3}}})
	if h := body.Size().Height; h != 3*(listRowH+listGap) {
		t.Errorf("three breakpoints take %v, want %v", h, 3*(listRowH+listGap))
	}
	a := s.areas[areaRight]
	y := float32(0)
	for i, o := range a.body.Objects {
		if !o.Visible() {
			continue
		}
		if o.Position().Y != y {
			t.Errorf("object %d of the sidebar is at %v, the one before ends at %v", i, o.Position().Y, y)
		}
		y += o.Size().Height
		if i%2 == 0 && o.Size().Height != panelHeaderHeight+1 {
			t.Errorf("a section's title is %v high", o.Size().Height)
		}
	}
}

// TestPanelRowsLineUp: in every list of the panels the icons begin under the mark of the panel's
// title, a row's end is as far from the other edge, and long words are cut with an ellipsis.
func TestPanelRowsLineUp(t *testing.T) {
	test.NewTempApp(t)
	for _, remove := range []func(int){nil, func(int) {}} {
		l := newRowList(canvas.NewRectangle(nil), nil, remove)
		c := l.create().(*fyne.Container)
		l.rows = []listRow{{title: strings.Repeat("long ", 40), detail: strings.Repeat("words ", 40), icon: icons.File}, {title: "Linked from", detail: "3", heading: true}}
		for i := range l.rows {
			l.update(i, c)
			c.Resize(fyne.NewSize(240, listRowH))
			title, detail := c.Objects[1].(*kit.Text), c.Objects[2].(*kit.Text)
			first := c.Objects[0]
			if l.rows[i].heading {
				first = title
			}
			if x := first.Position().X; x != panelInset {
				t.Errorf("row %d begins at %v", i, x)
			}
			for _, o := range []*kit.Text{title, detail} {
				if end := o.Position().X + o.Size().Width; end > 240-panelInset {
					t.Errorf("row %d: %q ends at %v of 240", i, o.Text[:5], end)
				}
			}
			if shown := test.WidgetRenderer(title).Objects()[0].(*canvas.Text).Text; !l.rows[i].heading && !strings.HasSuffix(shown, "…") {
				t.Errorf("the long title is not cut: %q", shown)
			}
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

// TestFirstDebugShowsRegisters: a debug session that brings the right sidebar up shows the registers when
// every section of it is closed, and leaves the sections alone when one is open.
func TestFirstDebugShowsRegisters(t *testing.T) {
	for _, open := range []string{"", "breakpoints"} {
		s, root, _ := newEditorShell(t) // with a queue: the machine that cannot start says so there
		if err := os.WriteFile(filepath.Join(root, "pyxforge.toml"), []byte("[project]\nname = \"x\"\n\n[qemu]\nboot_image = \"none.bin\"\nexecutable = \"no-such-emulator\"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if open != "" {
			s.showPanel(open)
		}
		for _, p := range s.areas[areaRight].panels {
			p.open = p.id == open
		}
		s.bench.inspectorOn = false
		s.mach.start(true)
		var shown []string
		for _, p := range s.areas[areaRight].panels {
			if p.open {
				shown = append(shown, p.id)
			}
		}
		if want := cmp.Or(open, "registers"); !s.bench.inspectorOn || !slices.Equal(shown, []string{want}) {
			t.Errorf("with %q open before, %v is open, the sidebar %v", open, shown, s.bench.inspectorOn)
		}
	}
}

// TestSummaryAboveRows: when the line above a list of values wraps to more lines, or to fewer, the list moves
// with it; its first rows were drawn over the second line.
func TestSummaryAboveRows(t *testing.T) {
	test.NewTempApp(t)
	v := newRowsView(placeholder(icons.CPU, "No registers", ""), 60, nil)
	w := test.NewTempWindow(t, v.body)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(280, 400))
	rows := []row{{name: "ax", value: "0000"}, {name: "bx", value: "0000"}}
	for _, head := range []string{"short", "Real mode · next instruction 0x7c01 · click a value to copy it", "short"} {
		v.set(head, rows)
		if at, want := v.list.Position().Y, v.top.MinSize().Height; math.Abs(float64(at-want)) > 0.5 {
			t.Errorf("under %q the rows begin at %v, want %v", head, at, want)
		}
	}
}
