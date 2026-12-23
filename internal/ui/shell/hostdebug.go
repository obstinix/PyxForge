package shell

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/obstinix/PyxForge/internal/crash"
	"github.com/obstinix/PyxForge/internal/gdb"
	"github.com/obstinix/PyxForge/internal/runfile"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
)

// Debug Current File for C, C++ and Rust (#59). GDB runs on pipes, where PyxForge speaks to it,
// and the program has a Terminal session to itself. Each stop fills the Debugger panel's call
// stack and the Variables panel, and moves the editor to the line. The panels are in
// debugpanels.go; a machine in QEMU has its own session and views (machine.go).

// hostState is what the debugged program is doing.
type hostState int

const (
	hostIdle hostState = iota
	hostStarting
	hostRunning
	hostStopped
	hostEnded
)

// hostDebugger is the one program debugged on this machine. Its fields are the UI thread's.
type hostDebugger struct {
	s    *Shell
	view *debugPanels

	state hostState
	gen   int // counts sessions: what an earlier one still reports is dropped
	name  string
	host  runfile.HostDebug
	again func() // debugs the same file once more
	gdb   *gdb.Session
	ts    *termSession
	calls *serial // GDB's commands, in the order they were given

	stop    gdb.Stop
	stops   int // counts stops: what was read for an earlier one is dropped
	frames  []gdb.Frame
	frame   int
	breaks  map[fileLineKey]string // the editor's breakpoints GDB has, by its number for them
	pausing bool                   // the pause asked for is PyxForge's own, to change breakpoints
	want    []Breakpoint           // the breakpoints to have once it has stopped
	told    bool                   // notHere has shown the panel
}

type fileLineKey struct {
	file string
	line int
}

// maxFrames bounds the call stack read at a stop: a runaway recursion has many thousands.
const maxFrames = 100

func (h *hostDebugger) active() bool {
	return h != nil && (h.state == hostStarting || h.state == hostRunning || h.state == hostStopped)
}

// start debugs plan's program in a Terminal session of its own, replacing the program debugged
// before.
func (h *hostDebugger) start(name, session string, plan runfile.Plan, again func()) {
	h.end("")
	ts := h.s.term.runPiped(session, append([]string{plan.Host.GDB}, gdb.Args()...), plan.Host.Dir)
	if ts == nil {
		return // runPiped said why
	}
	h.gen++
	gen := h.gen
	h.state, h.name, h.host, h.again, h.ts = hostStarting, name, *plan.Host, again, ts
	h.gdb, h.calls, h.breaks, h.frames, h.frame = nil, &serial{}, map[fileLineKey]string{}, nil, 0
	h.pausing, h.want = false, nil
	ts.again = again
	h.sync()
	h.s.showPanel("debugger")
	h.s.showPanel("variables")

	list := h.s.currentBreakpoints()
	calls, host, terminal := h.calls, h.host, ts.t
	calls.do(func() {
		ui := func(f func()) {
			h.s.dispatch(func() {
				if h.gen == gen {
					f()
				}
			})
		}
		d, err := gdb.Connect(terminal, gdb.Options{OnExec: func(r gdb.Record) { ui(func() { h.event(r) }) }})
		if err != nil {
			ui(func() { h.fail("GDB did not start", err) })
			return
		}
		ui(func() { h.gdb = d })
		crash.Go("Debugger", func() {
			<-d.Done()
			d.Close()
			ui(func() { h.ended() })
		})
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		err = d.Load(ctx, gdb.Program{Path: host.Program, Dir: host.Dir, Terminal: terminal.Device()})
		if err != nil {
			ui(func() { h.fail("GDB cannot debug "+name, err) })
			return
		}
		set, notSet := setBreakpoints(ctx, d, host, list)
		if len(set) == 0 { // stop somewhere rather than run past the user
			if _, err := d.BreakOnce(ctx, host.Entry); err != nil {
				notSet = append(notSet, fmt.Errorf("the start (%s): %w", host.Entry, err))
			}
		}
		ui(func() {
			h.breaks = set
			for _, err := range notSet {
				h.view.say("Breakpoint not set at " + err.Error())
			}
		})
		if err := d.Start(ctx); err != nil {
			ui(func() { h.fail("GDB cannot start "+name, err) })
		}
	})
}

// location names a line as GDB finds it. The debugged file goes by its base name: the compiler
// and the editor can spell its path differently (a short Windows name, a link). Another file of
// the program goes by its folder too, since many share a base name (mod.rs).
func location(host runfile.HostDebug, k fileLineKey) string {
	base := filepath.Base(k.file)
	if !host.IsFile(k.file) {
		base = filepath.Base(filepath.Dir(k.file)) + "/" + base
	}
	return fmt.Sprintf("%s:%d", base, k.line)
}

// setBreakpoints sets the editor's breakpoints of the program's files. Those outside the file
// being debugged may belong to another program, so GDB not knowing them is not worth a word.
func setBreakpoints(ctx context.Context, d *gdb.Session, host runfile.HostDebug, list []Breakpoint) (map[fileLineKey]string, []error) {
	set := map[fileLineKey]string{}
	var notSet []error
	for _, k := range hostBreakpoints(host, list) {
		loc := location(host, k)
		b, err := d.Break(ctx, loc)
		if err == nil {
			set[k] = b.Number
		} else if host.IsFile(k.file) {
			notSet = append(notSet, fmt.Errorf("%s: %w", loc, err))
		}
	}
	return set, notSet
}

func hostBreakpoints(host runfile.HostDebug, list []Breakpoint) []fileLineKey {
	var out []fileLineKey
	for _, b := range list {
		if host.Covers(b.File) {
			for _, l := range b.Lines {
				out = append(out, fileLineKey{b.File, l})
			}
		}
	}
	return out
}

// event follows the program: running, stopped, ended.
func (h *hostDebugger) event(r gdb.Record) {
	switch r.Class {
	case "running":
		h.running()
	case "stopped":
		st := gdb.StopOf(r)
		if st.Exited() {
			h.exited(st)
			return
		}
		h.stops++
		h.stop = st
		own := h.pausing && st.Reason == "signal-received" && (st.Signal == "SIGINT" || st.Signal == "0" || st.Signal == "SIGTRAP")
		h.pausing = false
		if h.want != nil {
			h.changeBreakpoints(own)
		}
		if own { // paused only to change breakpoints; it goes on
			return
		}
		h.state = hostStopped
		h.read(-1)
		h.sync()
	}
}

func (h *hostDebugger) running() {
	h.stops++
	h.state = hostRunning
	h.s.clearStopLine()
	h.sync()
}

// exited says how the program ended, and lets GDB go, which ends the Terminal session.
func (h *hostDebugger) exited(st gdb.Stop) {
	switch {
	case st.Reason == "exited-signalled":
		h.ts.result, h.ts.failed = fmt.Sprintf("%s was ended by %s (%s)", h.name, st.Signal, strings.ToLower(st.Meaning)), true
	case st.Exit != 0:
		h.ts.result, h.ts.failed = exitDescription(h.name, st.Exit), true
	default:
		h.ts.result = h.name + " exited"
	}
	h.finish(h.ts.result + ".")
}

// fail ends a session that did not start.
func (h *hostDebugger) fail(title string, err error) {
	h.s.Notify(notifications.Error, title, err.Error())
	h.ts.result, h.ts.failed = title, true
	h.finish(title + ": " + err.Error())
}

// ended is GDB gone without the program having said it exited: killed, or its session closed.
func (h *hostDebugger) ended() {
	if h.active() {
		h.finish("The debug session ended.")
	}
}

// finish leaves the last session's end in the panels and lets GDB go.
func (h *hostDebugger) finish(why string) {
	if h.gdb != nil {
		crash.Go("Debugger", h.gdb.Close)
	} else if h.ts != nil && h.ts.t != nil {
		h.ts.t.Close()
	}
	h.gdb, h.state, h.frames = nil, hostEnded, nil
	h.gen++
	h.s.clearStopLine()
	h.view.ended(why)
	h.sync()
}

// end stops the program, if one is debugged.
func (h *hostDebugger) end(why string) {
	if h.active() {
		h.ts.result = h.name + " was stopped"
		h.finish(why)
	}
}

func (h *hostDebugger) stopDebugging() { h.end(h.name + " was stopped.") }

// restart debugs the last program again, built anew.
func (h *hostDebugger) restart() {
	if h.again == nil {
		h.s.Notify(notifications.Info, "Nothing to restart", "Debug Current File starts a program under its debugger.")
		return
	}
	again, ts := h.again, h.ts
	h.end("")
	if ts != nil {
		h.s.term.closeSession(ts)
	}
	again()
}

// notHere says in the panels that a program's debugger is in the Terminal, with its calls and
// variables; the first time, it brings the panel into view.
func (h *hostDebugger) notHere(name string, plan runfile.Plan) {
	if h.active() {
		return // the panels are another program's
	}
	h.view.elsewhere(name, plan)
	if !h.told {
		h.told = true
		h.s.showPanel("debugger")
	}
}

// call gives GDB a command after those before it; a failure is said in the panel.
func (h *hostDebugger) call(what string, f func(*gdb.Session, context.Context) error) {
	d, gen := h.gdb, h.gen
	if d == nil {
		return
	}
	h.calls.do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := f(d, ctx); err != nil {
			h.s.dispatch(func() {
				if h.gen == gen {
					h.view.say(what + ": " + err.Error())
				}
			})
		}
	})
}

// resume runs on from a stop. The program counts as running from here, not from when GDB says
// so: a second key press must not reach GDB in between.
func (h *hostDebugger) resume(what string, f func(*gdb.Session, context.Context) error) {
	if h.state != hostStopped {
		return
	}
	stops := h.stops + 1
	h.running()
	h.call(what, func(d *gdb.Session, ctx context.Context) error {
		err := f(d, ctx)
		if err != nil { // it has not moved ("finish" in the outermost frame)
			h.s.dispatch(func() {
				if h.gdb == d && h.stops == stops && h.state == hostRunning {
					h.state = hostStopped
					h.read(-1)
					h.sync()
				}
			})
		}
		return err
	})
}

func (h *hostDebugger) cont()     { h.resume("Continue", (*gdb.Session).Continue) }
func (h *hostDebugger) stepOver() { h.step("Step Over", (*gdb.Session).Next) }
func (h *hostDebugger) stepInto() { h.step("Step Into", (*gdb.Session).Step) }
func (h *hostDebugger) stepOut()  { h.step("Step Out", (*gdb.Session).Finish) }

func (h *hostDebugger) step(what string, f func(*gdb.Session, context.Context, string) error) {
	thread := h.stop.Thread
	h.resume(what, func(d *gdb.Session, ctx context.Context) error { return f(d, ctx, thread) })
}

func (h *hostDebugger) pause() {
	if h.state == hostRunning {
		h.pausing = false // the user's pause stays paused
		h.call("Pause", (*gdb.Session).Interrupt)
	}
}

// read reads the stack, and the variables of a frame of it: frame, or for -1 the innermost one
// whose source is on this machine, so a pause inside a system call shows the user's code.
func (h *hostDebugger) read(frame int) {
	stops, thread := h.stops, h.stop.Thread
	have := h.frames
	if frame < 0 {
		have = nil
	}
	open := h.view.opened()
	h.call("Reading the program", func(d *gdb.Session, ctx context.Context) error {
		frames, at := have, frame
		if frames == nil {
			var err error
			if frames, thread, err = stackWithSource(ctx, d, thread); err != nil {
				return err
			}
			at = innermostSource(frames)
		}
		if at >= len(frames) {
			return nil
		}
		vars, err := d.Variables(ctx, thread, frames[at].Level)
		var tree []*varNode
		if err == nil {
			tree = varTree(ctx, d, vars, "", open)
		}
		h.s.dispatch(func() {
			if h.gdb != d || h.stops != stops || h.state != hostStopped {
				return // it has run on since
			}
			h.frames, h.frame, h.stop.Thread = frames, at, thread
			h.view.show(tree, err)
			h.sync()
			h.showFrame()
			h.s.refreshWatch()
		})
		return nil
	})
}

// stackWithSource is the stack of the thread that stopped or, when none of its code has source
// here, of the oldest thread that does: Windows pauses a program by starting a thread in it that
// stops, which is not the one the user means.
func stackWithSource(ctx context.Context, d *gdb.Session, thread string) ([]gdb.Frame, string, error) {
	frames, err := d.FramesOf(ctx, thread, maxFrames)
	if err != nil || hasSource(frames) {
		return frames, thread, err
	}
	ids, _ := d.Threads(ctx)
	for _, id := range ids[:min(len(ids), 32)] {
		if fs, err := d.FramesOf(ctx, id, maxFrames); err == nil && hasSource(fs) {
			return fs, id, d.SelectThread(ctx, id)
		}
	}
	return frames, thread, nil
}

func hasSource(frames []gdb.Frame) bool {
	return len(frames) > 0 && sourceHere(frames[innermostSource(frames)])
}

func sourceHere(f gdb.Frame) bool { return f.File != "" && f.Line > 0 && fileExists(f.File) }

// innermostSource is the index of the innermost frame with a source file here, else 0.
func innermostSource(frames []gdb.Frame) int {
	for i, f := range frames {
		if sourceHere(f) {
			return i
		}
	}
	return 0
}

// selectFrame shows a caller's variables and moves the editor to its line.
func (h *hostDebugger) selectFrame(i int) {
	if h.state != hostStopped || i < 0 || i >= len(h.frames) {
		return
	}
	h.frame = i
	h.sync()
	h.read(i)
}

// showFrame moves the editor to the selected frame. The stopped line's mark stays where the
// program is; a caller's line is where it will return to.
func (h *hostDebugger) showFrame() {
	f := h.frames[h.frame]
	if h.frame == innermostSource(h.frames) {
		h.s.showStopLine(filepath.FromSlash(f.File), f.Line)
		return
	}
	if sourceHere(f) {
		h.s.openAt(filepath.FromSlash(f.File), f.Line-1, 0)
	}
}

// evaluate reads an expression in the selected frame, for the Watch panel.
func (h *hostDebugger) evaluate() func(context.Context, string) (string, error) {
	if h == nil || h.state != hostStopped || h.gdb == nil || h.frame >= len(h.frames) {
		return nil
	}
	d, thread, level := h.gdb, h.stop.Thread, h.frames[h.frame].Level
	return func(ctx context.Context, expr string) (string, error) { return d.EvaluateIn(ctx, thread, level, expr) }
}

// syncBreakpoints passes a change of the editor's breakpoints to GDB, pausing a running program
// for as long as that takes.
func (h *hostDebugger) syncBreakpoints(list []Breakpoint) {
	if !h.active() || h.gdb == nil {
		return // starting: the list is read when GDB is ready, or the next change brings it
	}
	h.want = append([]Breakpoint{}, list...)
	switch {
	case h.state == hostStopped:
		h.changeBreakpoints(false)
	case !h.pausing:
		h.pausing = true
		h.call("Pausing to change breakpoints", (*gdb.Session).Interrupt)
	}
}

// changeBreakpoints makes GDB's breakpoints the wanted ones, with the program stopped.
func (h *hostDebugger) changeBreakpoints(goOn bool) {
	want := map[fileLineKey]bool{}
	var set []fileLineKey
	for _, k := range hostBreakpoints(h.host, h.want) {
		if want[k] = true; h.breaks[k] == "" {
			set = append(set, k)
		}
	}
	h.want = nil
	var gone []string
	for k, n := range h.breaks {
		if !want[k] {
			gone = append(gone, n)
			delete(h.breaks, k)
		}
	}
	host := h.host
	h.call("Changing breakpoints", func(d *gdb.Session, ctx context.Context) error {
		for _, n := range gone {
			if err := d.Delete(ctx, n); err != nil {
				return err
			}
		}
		for _, k := range set {
			b, err := d.Break(ctx, location(host, k))
			h.s.dispatch(func() {
				switch {
				case h.gdb != d:
				case err == nil:
					h.breaks[k] = b.Number
				case host.IsFile(k.file):
					h.view.say("Breakpoint not set at " + location(host, k) + ": " + err.Error())
				}
			})
		}
		if goOn {
			return d.Continue(ctx)
		}
		return nil
	})
}

// console runs a command as typed at GDB's prompt and shows what it printed.
func (h *hostDebugger) console(line string) {
	if line = strings.TrimSpace(line); line == "" {
		return
	}
	if h.state != hostStopped {
		h.view.say("(gdb) " + line + "\nGDB takes commands while the program is paused.")
		return
	}
	d, gen, stops := h.gdb, h.gen, h.stops
	h.calls.do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		out, err := d.Console(ctx, line)
		if err != nil {
			out = err.Error()
		}
		h.s.dispatch(func() {
			if h.gen != gen {
				return
			}
			h.view.say(strings.TrimRight("(gdb) "+line+"\n"+out, "\n"))
			if h.state == hostStopped && h.stops == stops {
				h.read(-1) // it may have changed a value, or chosen a frame
			}
		})
	})
}

func (h *hostDebugger) sync() {
	h.view.sync()
	h.s.syncHeader()
}

// title is the state in words.
func (h *hostDebugger) title() string {
	switch h.state {
	case hostStarting:
		return "Starting " + h.name
	case hostRunning:
		return h.name + " is running"
	case hostStopped:
		switch h.stop.Reason {
		case "breakpoint-hit":
			return "Paused at a breakpoint"
		case "function-finished":
			return "Paused after the call returned"
		case "signal-received":
			switch h.stop.Signal {
			case "SIGINT", "0", "SIGTRAP", "":
				return "Paused"
			}
			return strings.TrimSuffix(h.stop.Signal+": "+strings.ToLower(h.stop.Meaning), ": ")
		}
		return "Paused"
	}
	return ""
}

// varNode is a row of the Variables panel and what it holds.
type varNode struct {
	gdb.Variable
	path  string // its names from the outermost variable: what stays open across stops
	depth int
	open  bool
	kids  []*varNode
	more  bool // there are more parts than kids lists
	err   error
}

// partsAtOnce is how many of a value's parts are read, and added by Show More.
const partsAtOnce = 100

// varTree makes rows of variables, with the parts of those the user has open: how many parts
// are read of each is open's.
func varTree(ctx context.Context, d *gdb.Session, vars []gdb.Variable, under string, open map[string]int) []*varNode {
	nodes := make([]*varNode, len(vars))
	for i, v := range vars {
		n := &varNode{Variable: v, path: under + "/" + v.Name, depth: strings.Count(under, "/")}
		nodes[i] = n
		if limit := open[n.path]; limit > 0 && v.More {
			n.open = true
			readParts(ctx, d, n, limit, open)
		}
	}
	return nodes
}

func readParts(ctx context.Context, d *gdb.Session, n *varNode, limit int, open map[string]int) {
	parts, more, err := d.Children(ctx, n.Variable, 0, limit)
	n.more, n.err = more, err
	n.kids = varTree(ctx, d, parts, n.path, open)
}

// expand reads a row's parts, limit of them, and shows them.
func (h *hostDebugger) expand(n *varNode, limit int) {
	stops, open := h.stops, h.view.opened()
	h.call("Reading "+n.Name, func(d *gdb.Session, ctx context.Context) error {
		got := *n
		readParts(ctx, d, &got, limit, open)
		h.s.dispatch(func() {
			if h.gdb != d || h.stops != stops {
				return
			}
			n.kids, n.more, n.err, n.open = got.kids, got.more, got.err, true
			h.view.rows()
		})
		return nil
	})
}

// DebugPaused reports a debugged program that is paused, with its calls and variables shown.
func (s *Shell) DebugPaused() bool { return s.host.state == hostStopped && len(s.host.frames) > 0 }

// OpenVariable opens the row of a variable named by its path ("/s/at"), for review renders.
func (s *Shell) OpenVariable(path string) {
	for _, n := range s.host.view.shown {
		if n.path == path && n.Name != "" && !n.open {
			s.host.view.choose(n)
			return
		}
	}
}
