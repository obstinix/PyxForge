package shell

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/pty"
	"github.com/obstinix/PyxForge/internal/shellint"
	"github.com/obstinix/PyxForge/internal/term"
	"github.com/obstinix/PyxForge/internal/ui/commandpalette"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
	"github.com/obstinix/PyxForge/internal/ui/termview"
	"github.com/obstinix/PyxForge/internal/vt"
)

// terminalHost runs the Terminal panel: each session is a program on a
// pseudo-terminal of its own (internal/term: ConPTY on Windows, a Unix pty elsewhere), the
// user's shell or a program Run Current File started, or the machine's QEMU serial port or
// GDB console. The session rail on the right lists them; one or two panes, side by side, show
// sessions; the others keep running while hidden, their output kept. Shells PyxForge can
// integrate (shellint) mark their commands, which the panes draw as blocks.
type terminalHost struct {
	card     *fyne.Container // the floating-card frame, made the first time it is chosen
	s        *Shell
	tab      *container.TabItem
	body     *fyne.Container // the panes while a session shows; otherwise a message
	frame    fyne.CanvasObject
	rail     *sessionRail
	find     *termSearch
	panes    []*termPane
	active   int            // the pane keys and the rail act on
	view     *termview.View // the active pane's view
	current  *termSession   // the active pane's session
	sessions []*termSession
	next     int // the number for the next shell's default name
	split    float32
}

// frame is the least time between two redraws of a session: about 60 a second.
const frame = 16 * time.Millisecond

// prefTerminalBlocks turns command blocks on and off (Settings > Terminal > Command blocks).
const prefTerminalBlocks = "terminal.blocks"

func (s *Shell) blocksOn() bool {
	return s.app.Preferences().BoolWithFallback(prefTerminalBlocks, true)
}

func (s *Shell) buildTerminal() *container.TabItem {
	t := &terminalHost{s: s, next: 1, split: 0.5}
	s.term = t
	t.rail = newSessionRail(t)
	t.find = newTermSearch(t)
	t.body = container.NewStack(t.noSession())
	t.addPane()
	t.frame = container.New(&terminalLayout{t: t}, container.NewBorder(t.find.box, nil, nil, nil, t.body), kit.NewRule(true), t.rail.object())
	t.tab = container.NewTabItem("Terminal", t.frame)
	s.applyTermCard()
	return t.tab
}

// noSession is what the panel shows while there is no session.
func (t *terminalHost) noSession() fyne.CanvasObject {
	where := "your home folder"
	if t.s.root != "" {
		where = workspaceName(t.s.root)
	}
	b := kit.NewButton("New Terminal", t.newSession)
	b.Variant = kit.ButtonCTA
	words := append(emptyWords("No terminal session", "New Terminal starts a shell in "+where+"."), container.NewCenter(b))
	return t.s.newHero(150, 300, false, container.NewVBox(words...))
}

// placeholderAction is a placeholder with one button under its text.
func placeholderAction(icon icons.Name, title, detail, label string, run func()) fyne.CanvasObject {
	p := placeholder(icon, title, detail).(*fyne.Container)
	b := kit.NewButton(label, run)
	b.Variant = kit.ButtonCTA
	p.Objects[0].(*fyne.Container).Add(container.NewCenter(b))
	return p
}

func (t *terminalHost) show(o fyne.CanvasObject) {
	t.body.Objects = []fyne.CanvasObject{o}
	t.body.Refresh()
}

// start opens the first session when the panel is first shown. Sessions that exited are left
// for the user to restart. A shell made without the editor (tests) starts no programs.
func (t *terminalHost) start() {
	if len(t.sessions) > 0 || !t.s.editorEnabled {
		return
	}
	t.newSession()
}

// launch starts a program in a terminal the view's size: the user's shell in the workspace
// root (the home folder without one) when argv is nil, with PyxForge's shell integration when
// command blocks are on and the shell can have it.
func (t *terminalHost) launch(ts *termSession) error {
	argv, dir := ts.argv, ts.dir
	var env []string
	ts.blocks, ts.plainShell = false, false
	if argv == nil {
		sh := t.s.terminalShell()
		if ts.shell != nil {
			sh = *ts.shell
		}
		argv, dir = sh.Argv, t.s.processFolder()
		env = append(os.Environ(), sh.Env...) // the profile's own
		if t.s.blocksOn() {
			if l, err := shellint.Prepare(sh, shellint.Dir()); err == nil {
				argv, env, ts.blocks = l.Argv, append(env, l.Env...), true
			} else if err == shellint.ErrUnsupported {
				ts.plainShell = true
			} else {
				t.s.logf("Terminal: no command blocks: %v", err)
			}
		}
	}
	cols, rows := t.view.GridSize()
	if cols < 2 {
		cols, rows = 100, 12
	}
	var self *term.Session
	sess, err := term.Start(pty.Options{Argv: argv, Dir: dir, Env: env, Cols: cols, Rows: rows, Pipes: ts.pipes}, term.Hooks{
		// From the session's read goroutine: the panes are the UI thread's, so redrawing the
		// ones showing it waits for that thread, once however much output arrives meanwhile.
		// At most one redraw a frame: a flood of output (cat of a large file,
		// yes | head) would otherwise rebuild the grid back to back, as fast as the UI thread
		// could, and the window would stop answering.
		Changed: func() {
			if !ts.redraw.CompareAndSwap(false, true) {
				return
			}
			draw := func() {
				t.s.dispatch(func() {
					ts.redraw.Store(false)
					ts.lastDraw.Store(time.Now().UnixNano())
					for _, p := range t.panes {
						if p.session == ts {
							p.view.Refresh()
						}
					}
				})
			}
			if wait := frame - time.Duration(time.Now().UnixNano()-ts.lastDraw.Load()); wait > 0 {
				time.AfterFunc(wait, draw)
				return
			}
			draw()
		},
		Exited: func(status int) {
			t.s.dispatch(func() { t.closed(ts, self, status) })
		},
	})
	if err != nil {
		return err
	}
	self = sess
	ts.t, ts.done, ts.status, ts.start, ts.end = sess, false, 0, time.Now(), time.Time{}
	return nil
}

// newSession starts another shell and shows it in the active pane.
func (t *terminalHost) newSession() {
	if !t.s.editorEnabled {
		return
	}
	ts := &termSession{name: fmt.Sprintf("Shell %d", t.next), kind: kindShell}
	if err := t.launch(ts); err != nil {
		t.show(placeholderAction(icons.Terminal, "The shell did not start", err.Error(), "Try Again", t.newSession))
		t.s.logf("Terminal: the shell did not start: %v", err)
		return
	}
	t.next++
	t.sessions = append(t.sessions, ts)
	t.showSession(ts)
	t.s.logf("Terminal: %s started in %s", ts.name, t.s.processFolder())
}

// run starts a program in a session of its own and shows it, so it can read what is typed;
// Restart runs it again. The session is named after it.
// typeAt and typed, when set, are lines typed into the program at its prompt (Plan.Type).
func (t *terminalHost) run(name string, argv []string, dir, typeAfter, typeAt string, typed []string) *termSession {
	kind := kindRun
	if strings.HasPrefix(name, "Debug ") {
		kind = kindDebug
	}
	ts := t.add(&termSession{name: t.freeName(name), kind: kind, argv: argv, dir: dir})
	if ts != nil && len(typed) > 0 {
		sess := ts.t
		go func() {
			if n := sess.TypeAtPrompt(typeAfter, typeAt, typed, 30*time.Second); n < len(typed) {
				t.s.dispatch(func() {
					t.s.logf("Terminal: %s: typed %d of %d commands; the rest: %s", ts.name, n, len(typed), strings.Join(typed[n:], "; "))
				})
			}
		}()
	}
	return ts
}

// runPiped starts a debugger PyxForge speaks to over pipes, on a terminal for the program it
// debugs.
func (t *terminalHost) runPiped(name string, argv []string, dir string) *termSession {
	return t.add(&termSession{name: t.freeName(name), kind: kindDebug, argv: argv, dir: dir, pipes: true})
}

// add starts a session's program and shows it, or says why it did not start and returns nil.
func (t *terminalHost) add(ts *termSession) *termSession {
	if err := t.launch(ts); err != nil {
		t.s.Notify(notifications.Error, "Cannot run "+ts.name, err.Error())
		return nil
	}
	t.sessions = append(t.sessions, ts)
	t.s.showDockItem(t.tab)
	t.showSession(ts)
	t.s.logf("Terminal: %s: %s in %s", ts.name, strings.Join(ts.argv, " "), ts.dir)
	return ts
}

// console is a serial or GDB session: a screen PyxForge writes lines into, read only until
// Send input is on, when what is typed goes to send. It is made, or found, by name.
func (t *terminalHost) console(kind sessionKind, name string, send func([]byte)) *termSession {
	for _, ts := range t.sessions {
		if ts.kind == kind {
			ts.send, ts.done, ts.end = send, false, time.Time{}
			return ts
		}
	}
	ts := &termSession{name: t.freeName(name), kind: kind, screen: vt.New(100, 12), send: send, start: time.Now()}
	t.sessions = append(t.sessions, ts)
	t.rail.refresh()
	return ts
}

// consoleText adds text to a serial or GDB session. A line end alone starts the next line at its
// beginning, as kernels that write only a line feed expect.
func (t *terminalHost) consoleText(ts *termSession, text string) {
	ts.screen.Write([]byte(strings.ReplaceAll(text, "\n", "\r\n")))
	for _, p := range t.panes {
		if p.session == ts {
			p.view.Changed()
		}
	}
}

// consoleEnded marks a serial or GDB session as over (QEMU or GDB exited).
func (t *terminalHost) consoleEnded(ts *termSession, status int) {
	if ts == nil || ts.done {
		return
	}
	ts.done, ts.status, ts.end, ts.send = true, status, time.Now(), nil
	t.sync()
}

// showSession shows ts in the active pane. When the other pane shows it, the two panes swap
// sessions, so a session is never on view twice.
func (t *terminalHost) showSession(ts *termSession) {
	p := t.pane()
	for i, o := range t.panes {
		if i != t.active && o.session == ts {
			o.session = p.session
			if o.session != nil {
				o.view.BlocksOn = o.session.blocks
				o.view.SetScreen(o.session.Screen())
			}
			break
		}
	}
	p.session, t.current = ts, ts
	p.view.BlocksOn = ts.blocks
	p.view.SetScreen(ts.Screen())
	t.sync()
	t.focus()
}

// freeName is name, or name with a number after it, so no two sessions share a name.
func (t *terminalHost) freeName(name string) string {
	taken := func(n string) bool {
		return slices.ContainsFunc(t.sessions, func(o *termSession) bool { return o.name == n })
	}
	for i, n := 2, name; ; i++ {
		if !taken(n) {
			return n
		}
		n = fmt.Sprintf("%s (%d)", name, i)
	}
}

// selectSession shows a session, or its exit status if it ended.
func (t *terminalHost) selectSession(ts *termSession) {
	if ts == nil {
		return
	}
	for _, p := range t.panes { // already on view in a pane: make that pane active
		if p.session == ts {
			t.activate(p)
			t.sync()
			t.focus()
			return
		}
	}
	t.showSession(ts)
}

// cycle shows the next (1) or previous (-1) session in the active pane.
func (t *terminalHost) cycle(step int) {
	n := len(t.sessions)
	if n < 2 {
		return
	}
	i := slices.Index(t.sessions, t.current)
	t.showSession(t.sessions[((i+step)%n+n)%n])
}

// restart replaces the active session's program with a new one, keeping its name: the shell,
// or the program it ran, again. Serial and GDB sessions restart with the machine.
func (t *terminalHost) restart() { t.restartSession(t.current) }

func (t *terminalHost) restartSession(ts *termSession) {
	if ts == nil {
		t.newSession()
		return
	}
	if ts.kind == kindSerial || ts.kind == kindGDB {
		t.s.Notify(notifications.Info, ts.name+" restarts with the machine", "Run or Debug starts QEMU again.")
		return
	}
	if ts.again != nil {
		again := ts.again
		t.closeSession(ts)
		again()
		return
	}
	old := ts.t
	if err := t.launch(ts); err != nil {
		if ts.argv != nil {
			t.s.Notify(notifications.Error, "Cannot run "+ts.name, err.Error())
		} else {
			t.show(placeholderAction(icons.Terminal, "The shell did not start", err.Error(), "Try Again", t.restart))
		}
		return
	}
	if old != nil {
		old.Close() // ends the old program if it still runs
	}
	for _, p := range t.panes {
		if p.session == ts {
			p.view.BlocksOn = ts.blocks
			p.view.SetScreen(ts.Screen())
		}
	}
	t.selectSession(ts)
}

// clear empties the active session's scrollback and has its shell clear the screen.
func (t *terminalHost) clear() {
	if ts := t.current; ts != nil && ts.t != nil {
		ts.t.Clear()
		t.view.SetScreen(ts.t.Screen)
	}
	t.focus()
}

// closeCurrent ends the active session's program and removes it.
func (t *terminalHost) closeCurrent() { t.closeSession(t.current) }

// closeSession ends a session's program and removes it; a pane that showed it shows another,
// and a second pane left with nothing to show closes.
func (t *terminalHost) closeSession(ts *termSession) {
	if ts == nil {
		return
	}
	i := slices.Index(t.sessions, ts)
	if i < 0 {
		return
	}
	t.sessions = slices.Delete(t.sessions, i, i+1)
	if ts.t != nil {
		ts.t.Close()
	}
	for pi := len(t.panes) - 1; pi >= 0; pi-- {
		p := t.panes[pi]
		if p.session != ts {
			continue
		}
		p.session = nil
		if pi > 0 {
			t.closePane(pi)
			continue
		}
		if other := t.unshown(); other != nil {
			p.session = other
			p.view.BlocksOn = other.blocks
			p.view.SetScreen(other.Screen())
		} else if len(t.panes) > 1 { // the second pane's session moves over
			q := t.panes[1]
			p.session = q.session
			p.view.BlocksOn = q.view.BlocksOn
			p.view.SetScreen(q.session.Screen())
			t.closePane(1)
		} else {
			p.view.SetScreen(nil)
		}
	}
	t.active = min(t.active, len(t.panes)-1)
	t.view, t.current = t.pane().view, t.pane().session
	t.s.logf("Terminal: %s closed", ts.name)
	t.sync()
	t.focus()
}

// closeExited removes every session whose program ended.
func (t *terminalHost) closeExited() {
	for _, ts := range slices.Clone(t.sessions) {
		if ts.done {
			t.closeSession(ts)
		}
	}
}

// unshown is a session no pane shows, the most recent first.
func (t *terminalHost) unshown() *termSession {
	for i := len(t.sessions) - 1; i >= 0; i-- {
		ts := t.sessions[i]
		if !slices.ContainsFunc(t.panes, func(p *termPane) bool { return p.session == ts }) {
			return ts
		}
	}
	return nil
}

// renameCurrent asks for a new name for the active session.
func (t *terminalHost) renameCurrent() { t.renameSession(t.current) }

func (t *terminalHost) renameSession(ts *termSession) {
	if ts == nil {
		return
	}
	entry := t.s.newDialogEntry()
	entry.SetText(ts.name)
	d := escForm("Rename Terminal", "Rename", "Cancel", []*widget.FormItem{widget.NewFormItem("Name", entry)},
		func(ok bool) {
			if ok {
				t.rename(ts, entry.Text)
			}
		}, t.s.win)
	d.Resize(fyne.NewSize(360, d.MinSize().Height))
	t.s.submitForm(d, entry)
	t.s.win.Canvas().Focus(entry)
	t.s.lastDialog = d
}

// rename gives a session a name no other session has.
func (t *terminalHost) rename(ts *termSession, name string) {
	name = strings.TrimSpace(name)
	if name == "" || name == ts.name {
		return
	}
	for _, o := range t.sessions {
		if o != ts && o.name == name {
			t.s.Notify(notifications.Info, "Name in use", "Another terminal is called "+name+".")
			return
		}
	}
	ts.name, ts.named = name, true
	t.sync()
}

// chooseSession lists the sessions in the palette.
func (t *terminalHost) chooseSession() {
	if len(t.sessions) == 0 {
		t.s.showDockItem(t.tab)
		return
	}
	var items []commandpalette.Item
	for _, ts := range t.sessions {
		detail := ts.kind.label() + ", " + sessionState(ts)
		if ts == t.current {
			detail += ", current"
		}
		items = append(items, commandpalette.Item{Title: ts.name, Detail: detail, Icon: ts.kind.icon(), Run: func() {
			t.s.showDockItem(t.tab)
			t.selectSession(ts)
		}})
	}
	t.s.palette.Show("Switch to a terminal", items)
}

// sync shows the panes, each its session with a line above it when there is something to say
// (it ended; it is read only; its shell has no command blocks), and the rail.
func (t *terminalHost) sync() {
	t.rail.refresh()
	if t.current == nil && len(t.sessions) == 0 {
		t.show(t.noSession())
		return
	}
	var shown []fyne.CanvasObject
	for i, p := range t.panes {
		ts := p.session
		p.view.SetCursorShown(ts != nil && ts.running() && (ts.t != nil || ts.sendInput))
		var top fyne.CanvasObject
		switch {
		case ts == nil:
		case ts.done:
			// The output stays, under a line saying how it ended.
			why, failed := ts.ending()
			top = container.NewPadded(exitStrip(why+".", failed, func() { t.restartSession(ts) }))
		case ts.kind == kindSerial || ts.kind == kindGDB:
			top = container.NewPadded(t.inputStrip(ts))
		case ts.plainShell && !t.s.noBlocksNoted:
			top = container.NewPadded(t.noBlocksStrip())
		}
		p.box.Objects = []fyne.CanvasObject{p.view}
		if top != nil {
			p.box.Objects = []fyne.CanvasObject{p.view, top}
			p.box.Layout = layoutBorderTop(top)
		} else {
			p.box.Layout = layoutBorderTop(nil)
		}
		p.box.Refresh()
		if i > 0 {
			shown = append(shown, kit.NewSash(true, func(dx float32) { t.dragSplit(dx) }))
		}
		shown = append(shown, p.box)
	}
	t.markPanes()
	if len(t.panes) == 1 {
		t.show(t.panes[0].box)
	} else {
		t.show(container.New(&splitLayout{t: t}, shown...))
	}
}

// inputStrip is the line above a serial or GDB session: read only, or sending what is typed.
func (t *terminalHost) inputStrip(ts *termSession) fyne.CanvasObject {
	note := kit.NewText("Read only: Send input types into "+ts.kind.label()+".", kit.Body, kit.Secondary)
	if ts.sendInput {
		note.SetText("What you type goes to " + ts.kind.label() + ".")
	}
	sw := kit.NewSwitch(ts.sendInput, func(on bool) {
		ts.sendInput = on
		t.sync()
		t.focus()
	})
	sw.Label = "Send input"
	return container.NewBorder(nil, kit.NewRule(false), kit.NewIcon(ts.kind.icon(), kit.Secondary),
		container.NewHBox(kit.NewText("Send input", kit.Body, kit.Secondary), sw), note)
}

// noBlocksStrip is the one line saying why a cmd.exe session has no command blocks.
func (t *terminalHost) noBlocksStrip() fyne.CanvasObject {
	note := kit.NewText("Command blocks need PowerShell, bash, zsh or fish.", kit.Body, kit.Secondary)
	open := kit.NewButton("Terminal settings", func() { t.s.openSettingsAt("terminal") })
	open.Variant = kit.ButtonGhost
	dismiss := kit.NewIconButton(icons.X, "Dismiss", func() { t.s.noBlocksNoted = true; t.sync() })
	dismiss.Side = 24
	return container.NewBorder(nil, kit.NewRule(false), kit.NewIcon(icons.Info, kit.Secondary),
		container.NewHBox(open, dismiss), note)
}

// closed records a program's exit; its output stays on view under a line saying how it ended
// . The exit of a program a restart or a close replaced is not the session's.
func (t *terminalHost) closed(ts *termSession, sess *term.Session, status int) {
	if ts.t != sess || ts.done || !slices.Contains(t.sessions, ts) {
		return
	}
	ts.done, ts.status, ts.end = true, status, time.Now()
	why, _ := ts.ending()
	t.s.logf("Terminal: %s: %s", ts.name, why)
	t.sync()
	if ts.onEnd != nil {
		ts.onEnd(status)
	}
}

// focus gives the active pane keyboard focus when its session takes input.
func (t *terminalHost) focus() {
	ts := t.current
	if ts == nil || ts.done {
		return
	}
	if c := t.s.win.Canvas(); c != nil {
		c.Focus(t.view)
	}
}

// syncTheme redraws the terminal in the current theme: its colours, ANSI ones included, are
// the theme's, read as it draws.
func (t *terminalHost) syncTheme() {
	if t == nil {
		return
	}
	for _, p := range t.panes {
		p.view.Refresh()
	}
	t.rail.refresh()
}

// setTextSize sets every pane's text size.
func (t *terminalHost) setTextSize(size float32) {
	for _, p := range t.panes {
		p.view.SetTextSize(size)
	}
}

// stop ends every session's program and waits, at most stopWait, for them to go: they hold
// the workspace open as their folder.
func (t *terminalHost) stop() {
	if t == nil {
		return
	}
	for _, ts := range t.sessions {
		if ts.t != nil {
			ts.t.Close()
		}
	}
	limit := time.After(stopWait)
	for _, ts := range t.sessions {
		if ts.t == nil {
			continue
		}
		select {
		case <-ts.t.Ended():
		case <-limit:
			return
		}
	}
}

// stopWait is how long stop waits for the terminals' programs: Close kills one that is still
// running 2 s after its terminal closed.
const stopWait = 3 * time.Second
