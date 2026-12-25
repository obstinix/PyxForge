package shell

import (
	"context"
	"errors"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/config"
	"github.com/obstinix/PyxForge/internal/gdb"
	"github.com/obstinix/PyxForge/internal/inspect"
	"github.com/obstinix/PyxForge/internal/qemu"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// machine runs the project in QEMU and, for a debug session, attaches GDB to it. It owns the
// QEMU and GDB tabs and feeds the inspector's machine views. Its state changes on the UI thread
// only; QEMU and GDB report through s.dispatch.
type machine struct {
	s         *Shell
	gdbq      serial // what the user asks GDB, in the order asked
	qemuTab   *container.TabItem
	gdbTab    *container.TabItem
	qemuOut   *outputView
	gdbOut    *outputView
	state     *kit.Text
	run       *kit.IconButton
	debug     *kit.IconButton
	pause     *kit.IconButton
	step      *kit.IconButton
	stop      *kit.IconButton
	monitor   *kit.Field
	gdbInput  *kit.Field
	controls  *fyne.Container // the bar holding the buttons, laid out again as they show and hide
	resetBtn  *kit.IconButton
	facts     *fyne.Container   // the [qemu] settings (machinepanel.go)
	reply     *widget.Label     // the QEMU monitor's last reply
	setupView fyne.CanvasObject // Set Up Machine…, in place of the output while there is no machine
	prev      *qemu.Instance    // the QEMU last stopped, which a new launch waits for

	cfg      *config.Config
	inst     *qemu.Instance
	dbg      *gdb.Session
	arch     string
	mode     inspect.Mode
	debugOn  bool // this session has GDB
	paused   bool
	pc       uint64
	lastStop gdb.Stop // the last stop GDB reported: where, why, and its source line if known
	starting bool
	crashed  bool // QEMU last ended on its own with an error, not stopped by the user
	halting  bool // the user stopped it
	gen      int  // the session; events from older sessions are ignored
	views    *machineViews

	// Editor breakpoints in this GDB session: "file:line" (relative to the project) → GDB's
	// number. GDB sets breakpoints in a remote target only while it is stopped, so a change
	// made while the machine runs is kept (bpDirty, bpWant) and PyxForge pauses the machine to
	// make it, then continues (bpResume).
	bpNums   map[string]string
	bpWant   []Breakpoint
	bpDirty  bool
	bpResume bool // PyxForge paused the machine to change breakpoints; continue at that stop

	// Launches run in the background and hand QEMU and GDB to the UI thread through
	// s.dispatch, which drops work once the shell has shut down. Until a process is handed
	// over it is held here, so that shutdown stops it all the same.
	life     context.Context // ends at shutdown, cancelling launches in progress
	endLife  context.CancelFunc
	heldMu   sync.Mutex
	held     map[int]func() // how to stop each process not yet handed over
	nextHeld int
	down     bool // shutdown has run
}

func (s *Shell) buildMachine() (*container.TabItem, *container.TabItem) {
	m := &machine{s: s, views: s.mviews, held: map[int]func(){}} // the inspector, and its views, are built first
	m.life, m.endLife = context.WithCancel(context.Background())
	s.mach = m
	m.qemuOut = newOutputView(s, 5000)
	m.gdbOut = newOutputView(s, 5000)
	// The serial port and GDB's console are Terminal sessions too.
	m.qemuOut.tee = func(lines ...string) { m.consoleLines(kindSerial, lines) }
	m.qemuOut.teeText = func(text string) { m.consoleText(kindSerial, text) }
	m.gdbOut.tee = func(lines ...string) { m.consoleLines(kindGDB, lines) }
	m.state = kit.NewText("QEMU is not running", kit.Body, kit.Secondary)
	m.state.TextSize = theme.TextSmall
	m.run = s.newCommandButton(icons.Play, "Run in QEMU", "run.run")
	m.debug = s.newCommandButton(icons.Bug, "Debug in QEMU", "run.debug")
	m.pause = kit.NewIconButton(icons.Pause, "Pause", m.togglePause)
	m.step = kit.NewIconButton(icons.StepForward, "Step into", m.stepInstruction)
	m.stop = s.newCommandButton(icons.Square, "Stop QEMU", "run.stop")
	m.resetBtn = kit.NewIconButton(icons.Refresh, "Reset the machine", m.reset)
	m.controls = container.NewHBox(m.state, layout.NewSpacer(), m.run, m.debug, m.pause, m.step, m.resetBtn, m.stop)

	m.monitor = kit.NewField()
	m.monitor.SetPlaceHolder("QEMU monitor command, such as info registers or x /16xb 0x7c00")
	m.monitor.OnSubmitted = m.runMonitor
	// In a scroll: the dock may be shorter than the message, which must not spill over the bar.
	m.setupView = container.NewVScroll(placeholderAction(icons.CPU, "No machine set up",
		"“Run in QEMU” and “Debug in QEMU” boot this project from the [qemu] table of "+config.FileName+".",
		"Set up machine…", m.setup))
	body := container.NewStack(m.machineSummary(), m.setupView)
	m.qemuTab = container.NewTabItem("QEMU", container.NewBorder(dockBar(m.controls), dockField(m.monitor), nil, nil, body))
	m.showSetup()

	m.gdbInput = kit.NewField()
	m.gdbInput.SetPlaceHolder("GDB command, such as info registers, x/8i $pc or break *0x7c10")
	m.gdbInput.OnSubmitted = m.runGDB
	m.gdbTab = container.NewTabItem("GDB", container.NewBorder(nil, dockField(m.gdbInput), nil, nil, m.gdbOut.Widget()))
	m.sync()
	return m.qemuTab, m.gdbTab
}

// sync shows the controls for the current state: Run and Debug while nothing runs; Pause or
// Continue, Step and Stop while QEMU runs.
func (m *machine) sync() {
	running := m.inst != nil || m.starting
	show := func(b *kit.IconButton, on bool) {
		if on {
			b.Show()
		} else {
			b.Hide()
		}
	}
	show(m.run, !running)
	show(m.debug, !running)
	show(m.pause, running)
	show(m.step, running && m.debugOn)
	show(m.stop, running)
	show(m.resetBtn, m.inst != nil)
	if m.paused {
		m.pause.Icon, m.pause.Label = icons.Play, m.s.withKey("Continue", "debug.continue")
	} else {
		m.pause.Icon, m.pause.Label = icons.Pause, m.s.withKey("Pause", "debug.pause")
	}
	m.step.Label = m.s.withKey("Step into", "debug.stepInstruction")
	wait := "QEMU is starting"
	if m.inst != nil { // while GDB attaches, QEMU must not be resumed behind its back
		wait = "GDB is attaching"
	}
	m.pause.Allow(m.inst != nil && (m.dbg != nil || !m.debugOn), wait)
	if m.dbg != nil {
		wait = "the machine is running; pause it first"
	}
	m.step.Allow(m.debugOn && m.paused && m.dbg != nil, wait)
	m.pause.Refresh()
	m.controls.Refresh()
	m.s.syncButtons()
}

func (m *machine) setState(text string) {
	if m.starting {
		m.crashed = false
	}
	m.state.SetText(text)
	defer m.s.syncHeader()
	m.s.statusMachine.SetText(text)
	if visible := m.inst != nil || m.starting; visible != m.s.statusMachine.Visible() {
		if visible {
			m.s.statusMachine.Show()
		} else {
			m.s.statusMachine.Hide()
		}
		m.s.statusMachine.bar.Refresh()
	}
	m.sync()
}

func (m *machine) showTab() {
	m.s.showDockItem(m.qemuTab)
}

// start builds the project, then boots it; with debug, QEMU starts paused and GDB attaches.
// A running machine is stopped first.
func (m *machine) start(debug bool) {
	if !m.s.requireWorkspace() {
		return
	}
	if m.starting {
		return
	}
	m.s.showMachineTools() // the QEMU, GDB and Snapshots tabs, in a project that had none
	if debug && !m.s.bench.inspectorOn {
		m.s.inspectorAuto = false
		m.s.bench.inspectorOn = true // registers and memory follow each stop
		right := m.s.areas[areaRight]
		if p := m.s.panels["registers"]; p.where == right && !slices.ContainsFunc(right.panels, func(p *panel) bool { return p.open }) {
			right.show(p) // a sidebar of closed sections would show nothing of it
		}
		m.s.relayout()
	}
	if m.inst != nil {
		m.halt()
	}
	c, err := config.Load(m.s.root)
	file := filepath.Join(m.s.root, config.FileName)
	switch {
	case errors.Is(err, config.ErrNotFound) || err == nil && c.Qemu == nil:
		m.showTab()
		m.showSetup()
		m.s.choose("No machine set up", "This project has no [qemu] table in "+config.FileName+" saying what to boot. Set one up: the file to boot, the QEMU that boots it, and the port GDB connects to.",
			choice{label: "Set up machine…", primary: true, run: m.setupForm})
		return
	case err != nil:
		m.s.choose("Cannot run: "+config.FileName+" has a problem", err.Error(),
			choice{label: "Open " + config.FileName, primary: true, run: func() { m.s.OpenFile(file) }})
		return
	}
	if !m.s.trusted(m.s.root) {
		action := "Run in QEMU"
		if debug {
			action = "Debug in QEMU"
		}
		cmds := buildCommands(c, nil)
		if len(c.Profiles) == 0 {
			cmds = nil
		}
		cmds = append(cmds, append([]string{c.Qemu.Executable}, qemu.Args(c.Qemu, m.s.root, debug, "…", m.s.machineDefaults())...))
		if debug {
			cmds = append(cmds, []string{c.GdbFor("").Executable, "--interpreter=mi"})
		}
		m.s.askTrust(m.s.root, action, cmds, func() { m.start(debug) })
		return
	}
	m.cfg = c
	m.showTab()
	m.qemuOut.Clear()
	m.starting = true
	if len(c.Profiles) == 0 {
		m.launch(debug)
		return
	}
	if m.s.buildp.running {
		m.starting = false
		m.s.Notify(notifications.Info, "A build is running", "Run again when it ends.")
		m.sync()
		return
	}
	m.setState("Building…")
	m.s.buildp.after = func(ok bool) {
		if !ok {
			m.starting = false
			m.setState("The build failed; not booting")
			return
		}
		m.launch(debug)
	}
	m.s.buildp.start()
	if !m.s.buildp.running { // the build could not start; start explains why
		m.s.buildp.after = nil
		m.starting = false
		m.setState("QEMU is not running")
	}
}

func (m *machine) launch(debug bool) {
	m.setState("Starting QEMU…")
	cfg, root, out, prev, defaults := m.cfg, m.s.root, m.qemuOut, m.prev, m.s.machineDefaults()
	go func() {
		if prev != nil { // a QEMU being stopped may still hold the GDB and QMP ports
			select {
			case <-prev.Done():
			case <-time.After(5 * time.Second):
			case <-m.life.Done():
			}
		}
		opts := qemu.Options{Root: root, Debug: debug, OnOutput: out.AddText, Defaults: defaults}
		if cfg.Qemu.Snapshots && cfg.Qemu.BootImage != "" {
			// Boot through the overlay that holds the machine's states; without it, boot the image.
			dir, err := qemu.OverlayDir(root)
			if err == nil {
				var made string
				opts.Overlay, made, err = qemu.PrepareOverlay(m.life, filepath.Join(root, filepath.FromSlash(cfg.Qemu.BootImage)), dir)
				switch {
				case err != nil || made == "":
				case made == qemu.NewOverlay:
					out.Add("==> Machine states are saved in " + made)
				default:
					out.Add("==> " + made + ": earlier machine states no longer apply")
				}
			}
			if err != nil {
				out.Add("==> Machine states cannot be saved: " + err.Error())
			}
		}
		ctx, cancel := context.WithTimeout(m.life, 20*time.Second)
		defer cancel()
		inst, err := qemu.Launch(ctx, cfg.Qemu, opts)
		release := func() {}
		if err == nil {
			var ok bool
			if release, ok = m.hold(inst.Stop); !ok {
				return // the shell shut down meanwhile; hold stopped QEMU
			}
		}
		m.s.dispatch(func() { release(); m.launched(inst, err, debug) })
	}()
}

// hold keeps stop until the UI thread takes the process over (release), so that a shutdown
// in between still stops it. After shutdown it stops the process at once and reports false.
func (m *machine) hold(stop func()) (release func(), ok bool) {
	m.heldMu.Lock()
	if m.down {
		m.heldMu.Unlock()
		stop()
		return nil, false
	}
	id := m.nextHeld
	m.nextHeld++
	m.held[id] = stop
	m.heldMu.Unlock()
	return func() {
		m.heldMu.Lock()
		delete(m.held, id)
		m.heldMu.Unlock()
	}, true
}

func (m *machine) launched(inst *qemu.Instance, err error, debug bool) {
	m.starting = false
	if err != nil {
		m.qemuOut.AddNow(strings.Split(err.Error(), "\n")...)
		m.setState("QEMU did not start")
		if !m.s.offerMissing(err, "Run in QEMU") {
			m.s.Notify(notifications.Error, "QEMU did not start", firstLine(err.Error()))
		}
		return
	}
	m.gen++
	gen := m.gen
	m.inst, m.debugOn, m.paused, m.pc = inst, debug && m.cfg.Qemu.Debug.Enabled, false, 0
	g := m.cfg.GdbFor("")
	m.arch, m.mode = g.Architecture, inspect.ModeOf(g.Architecture)
	m.serialSession(inst)
	m.qemuOut.retell() // what the machine wrote before it had a session
	m.qemuOut.AddNow(commandLines(filepath.Base(inst.Path), inst.Args)...)
	m.s.logf("QEMU started (pid %d)", inst.Pid())
	go func() {
		<-inst.Done()
		m.s.dispatch(func() { m.exited(gen, inst) })
	}()
	if inst.QMP != nil {
		go func() {
			for ev := range inst.QMP.Events() {
				m.s.dispatch(func() { m.qmpEvent(gen, ev) })
			}
		}()
	}
	m.s.snaps.refresh()
	if !m.debugOn {
		m.setState("Running")
		m.s.reached(guideDebug)
		return
	}
	m.s.reached(guideDone)
	m.paused = true
	m.setState("Paused at reset; attaching GDB…")
	m.attach(gen, g)
}

// qmpEvent follows pauses and resets QEMU reports itself (a run without GDB, or the monitor).
func (m *machine) qmpEvent(gen int, ev qemu.Event) {
	if gen != m.gen || m.dbg != nil {
		return
	}
	switch ev.Name {
	case "STOP":
		m.paused = true
		m.setState("Paused")
	case "RESUME":
		m.paused = false
		m.setState("Running")
	case "RESET":
		m.qemuOut.AddNow("==> The machine was reset")
	}
}

func (m *machine) exited(gen int, inst *qemu.Instance) {
	if m.inst == inst {
		m.inst = nil
	}
	if gen != m.gen {
		return
	}
	m.closeGDB()
	m.paused, m.debugOn = false, false
	msg := "QEMU exited"
	if err := inst.Err(); err != nil {
		msg += ": " + err.Error()
	}
	m.crashed = !m.halting && (inst.Err() != nil || inst.ExitCode() != 0)
	m.halting = false
	m.qemuOut.AddNow("==> " + msg)
	m.endConsole(kindSerial, inst.ExitCode())
	m.setState(msg)
	m.views.running()
	m.s.logf("%s", msg)
}

// halt stops QEMU and GDB.
func (m *machine) halt() {
	inst := m.inst
	m.gen++ // what the old session reports from now on is ignored
	m.halting, m.crashed = true, false
	m.inst, m.paused, m.debugOn, m.starting = nil, false, false, false
	m.closeGDB()
	if inst != nil {
		m.prev = inst
		go inst.Stop()
		m.qemuOut.AddNow("==> Stopped")
		m.s.logf("QEMU stopped")
	}
	m.setState("QEMU is not running")
	m.views.running()
	m.s.snaps.show() // machine states are listed only while QEMU runs
}

// shutdown stops everything before the window closes, waiting for QEMU to end.
func (m *machine) shutdown() {
	if m == nil {
		return
	}
	m.heldMu.Lock()
	m.down = true
	held := slices.Collect(maps.Values(m.held))
	clear(m.held)
	m.heldMu.Unlock()
	m.endLife()
	for _, stop := range held {
		stop()
	}
	inst, d := m.inst, m.dbg
	m.inst, m.dbg = nil, nil
	m.gen++
	if d != nil {
		d.Close()
	}
	if inst != nil {
		inst.Stop()
	}
}

// showSetup shows “Set up machine…” in the Machine panel while the project has no machine and the panel
// has nothing else to show.
func (m *machine) showSetup() {
	_, ok, problem := machineSetUp(m.s.root)
	if ok || problem != nil || m.inst != nil || m.starting || len(m.qemuOut.Lines()) > 0 {
		m.setupView.Hide()
		m.monitor.Show()
	} else {
		m.setupView.Show()
		m.monitor.Hide() // no QEMU to send commands to
	}
}

// commandLines lays out a command line one option to a line, so a long one is read whole
// instead of being cut at the panel's edge: "==> qemu-system-i386", then "      -m 16M".
func commandLines(program string, args []string) []string {
	lines := []string{"==> " + program}
	for _, a := range args {
		if strings.HasPrefix(a, "-") || len(lines) == 1 {
			lines = append(lines, "      "+a)
			continue
		}
		lines[len(lines)-1] += " " + a
	}
	return lines
}
