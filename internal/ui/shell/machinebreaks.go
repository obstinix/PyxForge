package shell

import (
	"context"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/gdb"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
)

// addBreakpoint asks for a location and sets a breakpoint there.
func (m *machine) addBreakpoint() {
	if m.dbg == nil {
		m.s.Notify(notifications.Info, "No debug session", "Debug (Ctrl+Shift+D) starts QEMU with GDB attached.")
		return
	}
	entry := m.s.newDialogEntry()
	entry.SetPlaceHolder("*0x7c10, a symbol, or file:line")
	d := escForm("Add Breakpoint", "Add", "Cancel", []*widget.FormItem{widget.NewFormItem("Location", entry)},
		func(ok bool) {
			loc := strings.TrimSpace(entry.Text)
			if !ok || loc == "" || m.dbg == nil {
				return
			}
			dbg := m.dbg
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				bp, err := dbg.Break(ctx, loc)
				m.s.dispatch(func() {
					if err != nil {
						m.s.Notify(notifications.Error, "No breakpoint", err.Error())
						return
					}
					m.gdbOut.AddNow(fmt.Sprintf("Breakpoint %s at %s", bp.Number, bp.Addr))
				})
			}()
		}, m.s.win)
	d.Resize(fyne.NewSize(380, d.MinSize().Height))
	m.s.submitForm(d, entry)
	m.s.win.Canvas().Focus(entry)
	m.s.lastDialog = d
}

// lineBreak is an editor breakpoint as GDB is given it.
type lineBreak struct {
	key  string // "file:line", the file relative to the project
	file string // slash-separated, relative to the project: GDB matches the end of a source name
	line int
}

// lineBreaks are the editor's breakpoints in files of the project; others are no part of it.
func (m *machine) lineBreaks(list []Breakpoint) []lineBreak {
	var out []lineBreak
	for _, b := range list {
		rel, err := filepath.Rel(resolved(m.s.root), resolved(b.File)) // one spelling for both
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		for _, l := range b.Lines {
			f := filepath.ToSlash(rel)
			out = append(out, lineBreak{key: fmt.Sprintf("%s:%d", f, l), file: f, line: l})
		}
	}
	return out
}

// setLineBreaks sets breakpoints in a stopped session and returns the numbers of those set and
// why the others were not. A line GDB has no address for (a flat binary has no debug
// information) is set at the address addr gives it from a NASM listing, when it can (#61).
func setLineBreaks(ctx context.Context, sess *gdb.Session, breaks []lineBreak, addr func(file string, line int) (uint64, bool)) (map[string]string, []string) {
	set := map[string]string{}
	var failed []string
	for _, b := range breaks {
		bp, err := sess.BreakAt(ctx, b.file, b.line)
		if err != nil && addr != nil {
			if a, ok := addr(b.file, b.line); ok {
				bp, err = sess.Break(ctx, fmt.Sprintf("*0x%x", a))
			}
		}
		if err != nil {
			failed = append(failed, b.key+": "+err.Error())
			continue
		}
		set[b.key] = bp.Number
	}
	return set, failed
}

// listingBreakAddr is setLineBreaks' addr for this project: file is relative to it.
func (m *machine) listingBreakAddr(file string, line int) (uint64, bool) {
	return m.listingAddr(filepath.Join(m.s.root, filepath.FromSlash(file)), line)
}

// reportBreaks says in the GDB tab which editor breakpoints are set and which are not: a line
// of a program built without debug information (a flat boot sector) has no address GDB knows.
func (m *machine) reportBreaks(set map[string]string, failed []string) {
	keys := slices.Sorted(maps.Keys(set))
	for _, k := range keys {
		m.gdbOut.AddNow(fmt.Sprintf("Breakpoint %s at %s (from the editor)", set[k], k))
	}
	for _, f := range failed {
		m.gdbOut.AddNow("Breakpoint not set at " + f)
	}
	if len(failed) > 0 {
		m.s.logf("Editor breakpoints not set in GDB: %s", strings.Join(failed, "; "))
	}
}

// syncBreakpoints passes a change of the editor's breakpoints to the running session.
func (m *machine) syncBreakpoints(list []Breakpoint) {
	if m == nil || m.dbg == nil {
		return
	}
	m.bpWant = list
	if !m.paused {
		// GDB can't change breakpoints while the target runs: pause it, change them at the stop
		// and continue (execEvent), so a breakpoint set while the machine runs takes effect at
		// once (#20) rather than at whatever stops it next.
		m.bpDirty = true
		if !m.bpResume && !m.starting {
			m.bpResume = true
			m.setState("Running · setting breakpoints")
			m.gdbCall("pause to change breakpoints", (*gdb.Session).Interrupt)
		}
		return
	}
	m.applyBreakpoints()
}

// ownStop reports a stop that is PyxForge's own pause for a breakpoint change, not one the
// user or the program caused: GDB reports an interrupt as a received signal.
func ownStop(st gdb.Stop) bool {
	return st.Reason == "signal-received" || st.Reason == ""
}

// applyBreakpoints makes the session's editor breakpoints those of bpWant: it deletes the ones
// cleared and sets the new ones, with the machine stopped.
func (m *machine) applyBreakpoints() {
	m.bpDirty = false
	dbg := m.dbg
	want := m.lineBreaks(m.bpWant)
	wanted := map[string]bool{}
	var add []lineBreak
	for _, b := range want {
		wanted[b.key] = true
		if _, ok := m.bpNums[b.key]; !ok {
			add = append(add, b)
		}
	}
	var del []string
	for k, n := range m.bpNums {
		if !wanted[k] {
			del = append(del, n)
			delete(m.bpNums, k)
		}
	}
	if len(add) == 0 && len(del) == 0 {
		return
	}
	// In the queue, so a Continue asked for next reaches GDB after the change, not before it.
	m.gdbq.do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		for _, n := range del {
			if err := dbg.Delete(ctx, n); err != nil {
				m.s.dispatch(func() { m.gdbOut.AddNow("Breakpoint " + n + " not deleted: " + err.Error()) })
			}
		}
		set, failed := setLineBreaks(ctx, dbg, add, m.listingBreakAddr)
		m.s.dispatch(func() {
			if m.dbg != dbg {
				return
			}
			if m.bpNums == nil {
				m.bpNums = map[string]string{}
			}
			maps.Copy(m.bpNums, set)
			m.reportBreaks(set, failed)
		})
	})
}
