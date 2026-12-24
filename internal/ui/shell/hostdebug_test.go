package shell

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/obstinix/PyxForge/internal/toolchain"
	"github.com/obstinix/PyxForge/internal/ui/codeedit"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
)

const shapesC = `#include <stdio.h>
struct point { int x, y; };
struct shape { const char *name; struct point at; int sides[4]; };

static int area(struct shape *s, int scale) {
  int total = 0;
  for (int i = 0; i < 4; i++)
    total += s->sides[i] * scale;
  return total;
}

int main(void) {
  struct shape square = {"square", {3, 4}, {1, 2, 3, 4}};
  int got = area(&square, 10);
  printf("area %d\n", got);
  return 3;
}
`

func needTools(t *testing.T, tools ...string) {
	t.Helper()
	for _, tool := range tools {
		if _, err := toolchain.LookPath(tool); err != nil {
			t.Skip(tool + " is not installed")
		}
	}
}

// debugFile opens a file of a new shell and debugs it, trusted, stopping at the lines given.
func debugFile(t *testing.T, name, src string, lines ...int) (*Shell, string, queue) {
	t.Helper()
	s, root, q := newNativeShell(t, map[string]string{name: src}) // without a trust store, every folder is trusted
	file := filepath.Join(root, name)
	s.OpenFile(file)
	q.pumpUntil(t, "the file in the editor", func() bool { d := s.activeDoc(); return d != nil && d.path == file })
	for _, l := range lines {
		s.activeDoc().ed.SetCursor(codeedit.Pos{Line: l - 1}, false)
		s.toggleBreakpoint()
	}
	t.Cleanup(func() {
		if t.Failed() {
			t.Logf("state %v, GDB said:\n%s\nlog:\n%s", s.host.state, strings.Join(s.host.view.output.Lines(), "\n"), strings.Join(s.logLines, "\n"))
		}
	})
	s.runCurrentFile(runDebug)
	return s, file, q
}

func paused(s *Shell) func() bool {
	return func() bool { return s.host.state == hostStopped && len(s.host.frames) > 0 }
}

// variable is the row of the Variables panel at a path such as "/s/at".
func variable(s *Shell, path string) *varNode {
	i := slices.IndexFunc(s.host.view.shown, func(n *varNode) bool { return n.path == path && n.Name != "" })
	if i < 0 {
		return nil
	}
	return s.host.view.shown[i]
}

func (n *varNode) is(value string) bool { return n != nil && n.Value == value }

// TestDebugShowsCallsAndVariables debugs a C program stopped at an editor
// breakpoint shows its call stack and the variables of the chosen call; a structure opens, and
// stays open with new values over a step; choosing the caller moves the editor to it.
func TestDebugShowsCallsAndVariables(t *testing.T) {
	needTools(t, "gcc", "gdb")
	s, file, q := debugFile(t, "shapes.c", shapesC, 8)
	h := s.host
	q.pumpWithin(t, "the stop at line 8", time.Minute, paused(s))
	if d := s.activeDoc(); h.frames[0].Func != "area" || h.frames[0].Line != 8 || d.stopLine != 8 {
		t.Fatalf("stopped in %+v, the editor's mark at line %d", h.frames[0], d.stopLine)
	}
	if !s.panelShown("debugger") || !s.panelShown("variables") {
		t.Error("the Debugger and Variables panels are not in view")
	}
	if got := h.title(); got != "Paused at a breakpoint" {
		t.Errorf("the state reads %q", got)
	}
	if !variable(s, "/total").is("0") || !variable(s, "/scale").is("10") || !variable(s, "/scale").Arg {
		t.Errorf("variables: %+v", h.view.shown)
	}

	// Open s, a pointer to a structure, then the array in it.
	h.view.vars.OnSelected(slices.Index(h.view.shown, variable(s, "/s")))
	q.pumpUntil(t, "the fields of s", func() bool { return variable(s, "/s/sides") != nil })
	if v := variable(s, "/s/name"); v == nil || !strings.Contains(v.Value, `"square"`) {
		t.Errorf("s->name: %+v", v)
	}
	if v := variable(s, "/s/sides"); valueText(v) != "int [4]" {
		t.Errorf("the array reads %q", valueText(v))
	}
	h.view.choose(variable(s, "/s/sides"))
	q.pumpUntil(t, "the elements", func() bool { return variable(s, "/s/sides/[3]").is("4") })

	// Watch reads the chosen call too.
	s.watches = []string{"s->sides[1] * 100", "nothing_like_this"}
	s.refreshWatch()
	q.pumpUntil(t, "the watch", func() bool {
		return s.watchList.rows[0].detail == "200" && strings.HasPrefix(s.watchList.rows[1].detail, "error: ")
	})

	// Nothing is drawn over anything else, though every row was made empty and then filled.
	for _, l := range []*widget.List{h.view.stack, h.view.vars} {
		if n := overlaps(l); n > 0 {
			t.Errorf("%d texts are drawn over another in a list", n)
		}
	}

	// A step: the values follow, and what was open stays open.
	stop := h.stops
	s.cmds.Run("debug.nextInstruction")
	s.cmds.Run("debug.nextInstruction") // a second press before GDB answers is not a second step
	q.pumpUntil(t, "the step", func() bool { return h.stops > stop+1 && paused(s)() })
	q.pumpUntil(t, "total after it", func() bool { return variable(s, "/total").is("10") })
	if !h.view.changed["/total"] || h.view.changed["/scale"] {
		t.Errorf("marked as changed: %v", h.view.changed)
	}
	if variable(s, "/s/sides/[3]") == nil {
		t.Error("the open array closed at the step")
	}

	// The caller: its variables, and the editor at the call.
	h.stackTap(1)
	q.pumpUntil(t, "main's variables", func() bool { return variable(s, "/square") != nil })
	if variable(s, "/total") != nil {
		t.Error("area's variables are still listed")
	}
	if d := s.activeDoc(); d.path != file || d.ed.Cur.Line != 13 {
		t.Errorf("the editor is at line %d, not at the call in line 14", d.ed.Cur.Line+1)
	}

	// Out to main, and on to the end, which the panel and the Terminal both report.
	s.setBreakpointsAt(file)
	q.pumpUntil(t, "the breakpoint gone from GDB", func() bool { return len(h.breaks) == 0 })
	s.cmds.Run("debug.stepOut")
	q.pumpUntil(t, "main", func() bool { return paused(s)() && h.frames[0].Func == "main" })
	ts := h.ts
	s.cmds.Run("debug.continue")
	q.pumpUntil(t, "the end", func() bool { return h.state == hostEnded && ts.done })
	if got := strings.Join(texts(s.term.body), " "); !strings.Contains(got, "shapes.c exited with status 3") {
		t.Errorf("the Terminal says %q", got)
	}
	if screenCount(ts, "area 100") == 0 {
		t.Error("the program's output is not in the Terminal")
	}
	if s.activeDoc().stopLine != 0 || variable(s, "/square") != nil {
		t.Error("the ended session left its mark or its variables")
	}
}

// setBreakpointsAt replaces a file's breakpoints, as the editor does.
func (s *Shell) setBreakpointsAt(file string, lines ...int) {
	d := s.docFor(file)
	for _, l := range slices.Clone(s.linesOf(file)) {
		d.ed.SetCursor(codeedit.Pos{Line: l - 1}, false)
		s.toggleBreakpoint()
	}
	for _, l := range lines {
		d.ed.SetCursor(codeedit.Pos{Line: l - 1}, false)
		s.toggleBreakpoint()
	}
}

func (s *Shell) linesOf(file string) []int {
	for _, b := range s.currentBreakpoints() {
		if b.File == file {
			return b.Lines
		}
	}
	return nil
}

func (h *hostDebugger) stackTap(i int) { h.view.stack.OnSelected(i) }

const spinC = "volatile long n;\nstatic void turn(void) {\n  n++;\n}\nint main(void) {\n  for (;;)\n    turn();\n}\n"

// TestDebugRunningProgram: a running program can be paused, given a breakpoint without staying
// paused, and stopped; Restart then starts it again, and closing its Terminal session ends it.
func TestDebugRunningProgram(t *testing.T) {
	needTools(t, "gcc", "gdb")
	s, file, q := debugFile(t, "spin.c", spinC)
	h := s.host
	q.pumpWithin(t, "the stop at main", time.Minute, paused(s))
	if h.frames[0].Func != "main" {
		t.Errorf("without a breakpoint it stopped in %+v", h.frames[0])
	}
	test.Tap(h.view.run) // Continue, then Pause: the panel's one button for both
	time.Sleep(300 * time.Millisecond)
	test.Tap(h.view.run)
	q.pumpUntil(t, "the pause", paused(s))
	if got := h.title(); got != "Paused" {
		t.Errorf("paused, the state reads %q", got)
	}
	if f := h.frames[h.frame]; filepath.Base(f.File) != "spin.c" {
		t.Errorf("the pause shows %+v, not the program's own code", f)
	}
	s.cmds.Run("debug.continue")
	q.pumpUntil(t, "running", func() bool { return h.state == hostRunning })
	time.Sleep(200 * time.Millisecond)
	s.setBreakpointsAt(file, 3)
	q.pumpUntil(t, "the new breakpoint hit", func() bool { return paused(s)() && h.frames[0].Line == 3 })
	if h.stop.Reason != "breakpoint-hit" {
		t.Errorf("stopped by %+v", h.stop)
	}

	first := h.ts
	s.cmds.Run("debug.stop")
	q.pumpUntil(t, "the stop", func() bool { return !h.active() && first.done })
	s.cmds.Run("debug.restart")
	q.pumpWithin(t, "the second session", time.Minute, func() bool { return h.ts != first && paused(s)() })
	if slices.Contains(s.term.sessions, first) {
		t.Error("the first session's tab is still there")
	}
	s.term.closeSession(h.ts)
	q.pumpUntil(t, "the end with its Terminal session", func() bool { return !h.active() })
}

// TestDebugConsole: a command typed at GDB answers in the panel, and what it changes shows.
func TestDebugConsole(t *testing.T) {
	needTools(t, "gcc", "gdb")
	s, _, q := debugFile(t, "shapes.c", shapesC, 8)
	h := s.host
	q.pumpWithin(t, "the stop", time.Minute, paused(s))
	h.view.input.SetText("set var total = 77")
	h.view.input.OnSubmitted(h.view.input.Text)
	q.pumpUntil(t, "the new value", func() bool { return variable(s, "/total").is("77") })
	h.console("print total + 1")
	q.pumpUntil(t, "the answer", func() bool { return slices.Contains(h.view.output.Lines(), "$1 = 78") })
	h.console("no-such-command")
	q.pumpUntil(t, "the refusal", func() bool {
		return strings.Contains(strings.Join(h.view.output.Lines(), "\n"), "Undefined command")
	})
}

// TestDebuggerNotRead: a Python program runs under pdb in the Terminal, and the panels say that
// they do not show its calls and variables, and where to ask for them.
func TestDebuggerNotRead(t *testing.T) {
	if _, err := toolchain.LookPath("python"); err != nil {
		needTools(t, "python3")
	}
	s, _, q := debugFile(t, "greet.py", "name = 'x'\nprint(name)\n")
	q.pumpUntil(t, "pdb", func() bool { return s.term.current != nil && screenCount(s.term.current, "(Pdb)") > 0 })
	for _, body := range []string{shownText(s.host.view.body), shownText(s.host.view.varsBody)} {
		if !strings.Contains(body, "pdb") || !strings.Contains(body, "Python") || !strings.Contains(body, "Terminal") {
			t.Errorf("a panel says %q", body)
		}
	}
	if s.host.active() || !s.panelShown("debugger") {
		t.Error("the panel that says so is not in view")
	}
}

// shownText is the visible words under o, wrapped paragraphs included.
func shownText(o fyne.CanvasObject) string {
	out := texts(o)
	var walk func(fyne.CanvasObject)
	walk = func(o fyne.CanvasObject) {
		switch o := o.(type) {
		case *widget.RichText:
			out = append(out, o.String())
		case *fyne.Container:
			for _, c := range o.Objects {
				walk(c)
			}
		case *container.Scroll:
			walk(o.Content)
		}
	}
	walk(o)
	return strings.Join(out, " ")
}

// overlaps counts the texts under o drawn over another, or cut to less than they need.
func overlaps(o fyne.CanvasObject) int {
	type box struct{ x1, y1, x2, y2 float32 }
	var boxes []box
	n := 0
	var walk func(o fyne.CanvasObject, at fyne.Position)
	walk = func(o fyne.CanvasObject, at fyne.Position) {
		if !o.Visible() {
			return
		}
		at = at.Add(o.Position())
		switch o := o.(type) {
		case *kit.Text:
			if o.Text == "" {
				return
			}
			need := o.MinSize()
			b := box{at.X, at.Y, at.X + need.Width, at.Y + need.Height}
			for _, c := range boxes {
				if b.x1 < c.x2-0.5 && c.x1 < b.x2-0.5 && b.y1 < c.y2-0.5 && c.y1 < b.y2-0.5 {
					n++
				}
			}
			boxes = append(boxes, b)
		case *fyne.Container:
			for _, c := range o.Objects {
				walk(c, at)
			}
		case fyne.Widget:
			for _, c := range test.WidgetRenderer(o).Objects() {
				walk(c, at)
			}
		}
	}
	walk(o, fyne.Position{})
	return n
}

// TestPauseButton: while a program runs, the Debugger's first button shows Pause and pauses; stopped,
// it shows Continue.
func TestPauseButton(t *testing.T) {
	s, _, _ := newEditorShell(t)
	h, b := s.host, s.host.view.run
	shown := func() icons.Name {
		for _, o := range test.WidgetRenderer(b).Objects() {
			if i, ok := o.(*kit.Icon); ok {
				return i.Name
			}
		}
		return ""
	}
	for _, c := range []struct {
		state hostState
		icon  icons.Name
		label string
	}{{hostStopped, icons.Play, "Continue"}, {hostRunning, icons.Pause, "Pause"}, {hostStopped, icons.Play, "Continue"}} {
		h.state = c.state
		h.view.sync()
		if shown() != c.icon || !strings.HasPrefix(b.Label, c.label) || b.Disabled() {
			t.Errorf("state %v shows %s, %q", c.state, shown(), b.Label)
		}
	}
	h.state = hostIdle
}
