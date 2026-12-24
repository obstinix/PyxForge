package shell

import (
	"context"
	"strings"
	"time"

	"github.com/obstinix/PyxForge/internal/qemu"
)

func (m *machine) runMonitor(line string) {
	line = strings.TrimSpace(line)
	if line == "" {
		return
	}
	m.monitor.SetText("")
	if m.inst == nil || m.inst.QMP == nil {
		m.qemuOut.AddNow("QEMU is not running: “Run in QEMU” starts it.")
		return
	}
	q := m.inst.QMP
	m.qemuOut.AddNow("(qemu) " + line)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		out, err := q.HMP(ctx, line)
		if err != nil {
			out = err.Error()
		}
		m.s.dispatch(func() {
			text := strings.TrimRight(strings.ReplaceAll(out, "\r\n", "\n"), "\n")
			m.qemuOut.AddNow(strings.Split(text, "\n")...)
			m.reply.SetText("(qemu) " + line + "\n" + text)
		})
	}()
}

func (m *machine) runGDB(line string) {
	line = strings.TrimSpace(line)
	if line == "" {
		return
	}
	m.gdbInput.SetText("")
	if m.dbg == nil {
		m.gdbOut.AddNow("No machine is being debugged: " + m.s.withKey("Debug in QEMU", "run.debug") + " starts one.")
		return
	}
	d := m.dbg
	m.gdbOut.AddNow("(gdb) " + line)
	m.gdbq.do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if _, err := d.Console(ctx, line); err != nil { // its output streams in through OnConsole
			m.s.dispatch(func() { m.gdbOut.AddNow(err.Error()) })
		}
		m.s.dispatch(func() {
			if m.dbg == d && m.paused {
				m.views.refresh() // the command may have changed registers or memory
			}
		})
	})
}

// serialSession makes, or takes over, the Terminal's QEMU serial session for a new QEMU: what
// is typed there with Send input goes to the serial port.
func (m *machine) serialSession(inst *qemu.Instance) {
	if m.s.term == nil {
		return
	}
	m.s.term.console(kindSerial, "QEMU serial", func(b []byte) {
		if err := inst.SendSerial(b); err != nil {
			m.s.logf("QEMU serial: %v", err)
		}
	})
}

// gdbSession makes, or takes over, the Terminal's GDB session: what is typed there with Send
// input is run as GDB commands, a line at a time.
func (m *machine) gdbSession() {
	if m.s.term == nil {
		return
	}
	var line []byte
	m.s.term.console(kindGDB, "GDB", func(b []byte) {
		m.s.dispatch(func() {
			for _, c := range b {
				switch c {
				case '\r', '\n':
					if l := string(line); l != "" {
						m.runGDB(l)
					}
					line = line[:0]
				case 0x7f, 0x08:
					if len(line) > 0 {
						line = line[:len(line)-1]
					}
				default:
					if c >= 0x20 {
						line = append(line, c)
					}
				}
			}
		})
	})
}

// consoleText is consoleLines for text as it came, which may end within a line.
func (m *machine) consoleText(kind sessionKind, text string) {
	if ts := m.console(kind); ts != nil {
		m.s.term.consoleText(ts, text)
	}
}

// consoleLines shows output in the Terminal's serial or GDB session, when there is one.
func (m *machine) consoleLines(kind sessionKind, lines []string) {
	if ts := m.console(kind); ts != nil {
		m.s.term.consoleText(ts, strings.Join(lines, "\n")+"\n")
	}
}

// console is the Terminal's running serial or GDB session, or nil.
func (m *machine) console(kind sessionKind) *termSession {
	if m.s.term == nil {
		return nil
	}
	for _, ts := range m.s.term.sessions {
		if ts.kind == kind && !ts.done {
			return ts
		}
	}
	return nil
}

// endConsole marks the Terminal's serial or GDB session as over.
func (m *machine) endConsole(kind sessionKind, status int) {
	if t := m.s.term; t != nil {
		for _, ts := range t.sessions {
			if ts.kind == kind {
				t.consoleEnded(ts, status)
			}
		}
	}
}
