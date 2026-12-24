package shell

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/obstinix/PyxForge/internal/config"
	"github.com/obstinix/PyxForge/internal/gdb"
	"github.com/obstinix/PyxForge/internal/inspect"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
)

// attach starts GDB, connects it to QEMU's stub, stops at the first instruction of the
// program (0x7c00 for a boot sector, the entry point of an ELF kernel) and continues there.
func (m *machine) attach(gen int, g config.Gdb) {
	q := m.cfg.Qemu
	target := fmt.Sprintf("localhost:%d", q.Debug.GdbPort)
	symbols, stopAt := "", "*0x7c00"
	if q.Kernel != "" {
		k := filepath.Join(m.s.root, filepath.FromSlash(q.Kernel))
		if f, err := os.Open(k); err == nil {
			if e, err := inspect.ReadELF(f); err == nil {
				symbols, stopAt = k, fmt.Sprintf("*0x%x", e.Entry)
			} else {
				stopAt = ""
			}
			f.Close()
		}
	}
	out := m.gdbOut
	m.gdbOut.Clear()
	breaks := m.lineBreaks(m.s.currentBreakpoints())
	go func() {
		var set map[string]string
		var failed []string
		sess, err := gdb.Start(gdb.Options{
			Executable: g.Executable,
			OnConsole: func(text string) {
				for _, l := range strings.Split(strings.TrimRight(text, "\n"), "\n") {
					out.Add(l)
				}
			},
			OnExec: func(r gdb.Record) { m.s.dispatch(func() { m.execEvent(gen, r) }) },
		})
		release := func() {}
		if err == nil {
			var ok bool
			if release, ok = m.hold(sess.Close); !ok {
				return // the shell shut down meanwhile; hold closed GDB
			}
			ctx, cancel := context.WithTimeout(m.life, 20*time.Second)
			err = sess.Attach(ctx, g.Architecture, symbols, target)
			if err == nil && stopAt != "" {
				_, err = sess.Break(ctx, stopAt)
			}
			if err == nil {
				set, failed = setLineBreaks(ctx, sess, breaks, m.listingBreakAddr)
				err = sess.Continue(ctx)
			}
			cancel()
			if err != nil {
				sess.Close()
			}
		}
		m.s.dispatch(func() { release(); m.attached(gen, sess, err, stopAt, set, failed) })
	}()
}

func (m *machine) attached(gen int, sess *gdb.Session, err error, stopAt string, set map[string]string, failed []string) {
	if gen != m.gen {
		if sess != nil && err == nil {
			go sess.Close()
		}
		return
	}
	if err != nil {
		m.gdbOut.AddNow("GDB could not attach: " + err.Error())
		m.setState("Running without GDB")
		if !m.s.offerMissing(err, "Debug in QEMU") {
			m.s.Notify(notifications.Error, "GDB could not attach", err.Error())
		}
		m.debugOn = false
		return
	}
	m.dbg = sess
	m.gdbSession()
	m.bpNums, m.bpDirty = set, false
	m.reportBreaks(set, failed)
	go func() {
		<-sess.Done()
		m.s.dispatch(func() { m.gdbGone(gen, sess) })
	}()
	m.s.logf("GDB attached; stopping at %s", stopAt)
	m.setState("Running to " + strings.TrimPrefix(stopAt, "*") + "…")
}

// gdbGone handles GDB exiting on its own (killed, crashed): QEMU keeps running without it.
// A GDB that PyxForge closed is no longer m.dbg, so its exit is not reported.
func (m *machine) gdbGone(gen int, sess *gdb.Session) {
	if gen != m.gen || m.dbg != sess {
		return
	}
	m.dbg, m.debugOn, m.paused = nil, false, false
	m.gdbOut.AddNow("==> GDB exited")
	m.endConsole(kindGDB, -1)
	m.setState("GDB exited; QEMU is still running")
	m.s.Notify(notifications.Error, "GDB exited", "QEMU keeps running. “Debug in QEMU” starts a new session.")
	m.views.running()
}

// execEvent handles GDB's *stopped and *running records.
func (m *machine) execEvent(gen int, r gdb.Record) {
	if gen != m.gen {
		return
	}
	switch r.Class {
	case "running":
		m.paused = false
		m.setState("Running")
		m.views.running()
		m.s.clearStopLine()
	case "stopped":
		st := gdb.StopOf(r)
		if st.Reason == "exited" || st.Reason == "exited-normally" {
			return
		}
		m.paused, m.pc, m.lastStop = true, st.Addr, st
		resume := m.bpResume
		m.bpResume = false
		if m.bpDirty {
			m.applyBreakpoints()
		}
		// PyxForge's own pause for a breakpoint change runs on once the change is made (in the
		// queue, after it). A stop for any other reason, such as a breakpoint the program
		// reached first, stays a stop.
		if resume && ownStop(st) {
			m.resuming()
			m.setState("Running")
			m.gdbCall("continue", (*gdb.Session).Continue)
			return
		}
		m.setState(fmt.Sprintf("Paused at 0x%x", st.Addr) + whyPaused(st))
		m.views.refresh()
		m.s.refreshWatch()
		file, line := st.File, st.Line
		if file == "" { // a flat binary: its listing may know the line
			if f, l, ok := m.listingLine(st.Addr); ok {
				file, line = f, l
			}
		}
		m.s.showStopLine(file, line)
	}
}

func (m *machine) closeGDB() {
	m.s.clearStopLine()
	if m.dbg != nil {
		d := m.dbg
		m.dbg = nil
		go d.Close()
	}
}

// whyPaused says why the machine stopped, after its address: nothing for a step or a pause, which
// the user asked for.
func whyPaused(st gdb.Stop) string {
	switch st.Reason {
	case "breakpoint-hit":
		return " · breakpoint"
	case "", "end-stepping-range":
		return ""
	case "signal-received":
		switch st.Signal {
		case "", "0", "SIGINT", "SIGTRAP":
			return ""
		}
		return " · " + strings.TrimSuffix(st.Signal+": "+strings.ToLower(st.Meaning), ": ")
	}
	return " · " + strings.ReplaceAll(st.Reason, "-", " ")
}

func (m *machine) togglePause() {
	switch {
	case m.inst == nil:
	case m.dbg != nil && m.paused:
		m.cont()
	case m.dbg != nil:
		m.bpResume = false // the user's pause: a breakpoint change made at it stays paused
		m.gdbCall("pause", (*gdb.Session).Interrupt)
	case m.inst.QMP != nil:
		cmd := "stop"
		if m.paused {
			cmd = "cont"
		}
		q := m.inst.QMP
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := q.Execute(ctx, cmd, nil, nil); err != nil {
				m.s.dispatch(func() { m.s.Notify(notifications.Error, "QEMU did not "+cmd, err.Error()) })
			}
		}()
	}
}

func (m *machine) cont() {
	if m.dbg != nil && m.paused {
		m.resuming()
		m.gdbCall("continue", (*gdb.Session).Continue)
	} else if m.dbg == nil && m.paused {
		m.togglePause()
	}
}

func (m *machine) stepInstruction() {
	if m.dbg != nil && m.paused {
		m.resuming()
		m.gdbCall("step", (*gdb.Session).StepInstruction)
	}
}

func (m *machine) nextInstruction() {
	if m.dbg != nil && m.paused {
		m.resuming()
		m.gdbCall("step over", (*gdb.Session).NextInstruction)
	}
}

// resuming marks the machine running as a Continue or step is sent, before GDB says so: a
// breakpoint changed in between then waits for the next stop, rather than reaching GDB while
// the target runs, where GDB refuses it.
func (m *machine) resuming() { m.paused = false }

// gdbCall runs a GDB command off the UI thread; failures are shown, results arrive as events.
func (m *machine) gdbCall(what string, f func(*gdb.Session, context.Context) error) {
	d := m.dbg
	m.gdbq.do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := f(d, ctx); err != nil {
			m.s.dispatch(func() { m.gdbOut.AddNow("GDB " + what + ": " + err.Error()) })
		}
	})
}

// serial runs functions off the UI thread one after another, in the order they were given.
type serial struct {
	mu       sync.Mutex
	queue    []func()
	draining bool
}

func (q *serial) do(f func()) {
	q.mu.Lock()
	q.queue = append(q.queue, f)
	start := !q.draining
	q.draining = true
	q.mu.Unlock()
	if start {
		go q.drain()
	}
}

func (q *serial) drain() {
	for {
		q.mu.Lock()
		if len(q.queue) == 0 {
			q.draining = false
			q.mu.Unlock()
			return
		}
		f := q.queue[0]
		q.queue = q.queue[1:]
		q.mu.Unlock()
		f()
	}
}
