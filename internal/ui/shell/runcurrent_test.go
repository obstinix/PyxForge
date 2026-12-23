package shell

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"github.com/obstinix/PyxForge/internal/runfile"
	"github.com/obstinix/PyxForge/internal/toolchain"
	"github.com/obstinix/PyxForge/internal/ui/codeedit"
)

// TestRunCurrentFile runs the file in the editor with Run Current File, in a project with no
// pyxforge.toml: a Python script runs in a Terminal session of its own and reads what is
// typed; a C file is compiled in the Build panel, into PyxForge's cache and not the project,
// then run; a compile error goes to Problems and nothing runs; Restart runs the program again.
func TestRunCurrentFile(t *testing.T) {
	s, root, q := newEditorShell(t)
	tm := s.term
	t.Cleanup(func() {
		if !t.Failed() {
			return
		}
		for _, ts := range tm.sessions {
			for i, l := range ts.t.Screen.Lines() {
				t.Logf("%s %3d| %s", ts.name, i, l)
			}
		}
		t.Logf("log:\n%s", strings.Join(s.logLines, "\n"))
	})
	write := func(name, body string) string {
		t.Helper()
		p := filepath.Join(root, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	runIt := func(path string) {
		t.Helper()
		s.OpenFile(path)
		d := s.activeDoc()
		if d == nil || !sameFile(d.path, path) {
			t.Fatalf("%s is not in the editor", filepath.Base(path))
		}
		d.ed.TypedShortcut(chord(fyne.KeyF9)) // Ctrl+Shift+F9 in the editor
	}
	ran := func(name string) *termSession {
		for _, ts := range tm.sessions {
			if ts.name == "Run "+name {
				return ts
			}
		}
		return nil
	}
	// shown counts want in the selected session's screen and scrollback.
	shown := func(want string) int { return screenCount(tm.current, want) }

	// typeLine types a line into the selected session.
	typeLine := func(text string) {
		t.Helper()
		for _, r := range text {
			tm.view.TypedRune(r)
		}
		tm.view.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	}

	if _, err := runfile.For(filepath.Join(root, "x.py"), t.TempDir(), toolchain.LookPath); err == nil {
		py := write("greet.py", "name = input('name? ')\nprint('hello', name)\n")
		runIt(py)
		q.pumpUntil(t, "the Python session", func() bool { return ran("greet.py") != nil })
		q.pumpUntil(t, "the prompt", func() bool { return shown("name?") > 0 })
		typeLine("PyxForge")
		q.pumpUntil(t, "the script's exit", func() bool {
			ts := ran("greet.py")
			if ts == nil {
				t.Fatalf("the Python session is gone; log:\n%s", strings.Join(s.logLines, "\n"))
			}
			return ts.done && ts.status == 0
		})
		q.pumpUntil(t, "its answer", func() bool { return shown("hello PyxForge") > 0 })
	} else {
		t.Log("Python part skipped: ", err)
	}

	if _, err := toolchain.LookPath("gcc"); err != nil {
		if _, err := toolchain.LookPath("clang"); err != nil {
			t.Skip("no C compiler is installed")
		}
	}
	c := write("hello.c", "#include <stdio.h>\nint main(void) { puts(\"hello from C\"); return 0; }\n")
	runIt(c)
	q.pumpWithin(t, "the C program", time.Minute, func() bool { ts := ran("hello.c"); return ts != nil && ts.done })
	q.pumpUntil(t, "its output", func() bool { return shown("hello from C") > 0 })
	if ts := ran("hello.c"); ts.status != 0 || ts.argv == nil {
		t.Errorf("C program session %+v", ts)
	}
	if !slices.Contains(texts(tm.body), "hello.c exited.") {
		t.Errorf("the panel says %q, not that hello.c exited", texts(tm.body))
	}
	// Compiling it is part of running it, not a build the user started: no success toast (#27).
	if slices.ContainsFunc(s.logLines, func(l string) bool { return strings.Contains(l, "Build succeeded") }) {
		t.Error("running a C file announced \"Build succeeded\"")
	}
	entries, _ := os.ReadDir(root)
	if names := len(entries); names != 2 { // greet.py or not, hello.c and nothing compiled
		var list []string
		for _, e := range entries {
			list = append(list, e.Name())
		}
		if !slices.Equal(list, []string{"greet.py", "hello.c"}) && !slices.Equal(list, []string{"hello.c"}) {
			t.Errorf("the project folder holds %v: the program was compiled into it", list)
		}
	}

	// Restart runs it again.
	before := ran("hello.c").t
	tm.current = ran("hello.c")
	tm.restart()
	q.pumpWithin(t, "the second run", time.Minute, func() bool {
		ts := ran("hello.c")
		if ts == nil {
			t.Fatal("the session of hello.c is gone")
		}
		return ts.t != before && ts.done && ts.status == 0
	})

	// Debug Current File in the Terminal: GDB stops at main in a session of its own; continue runs it out.
	if _, err := toolchain.LookPath("gdb"); err == nil {
		s.OpenFile(c)
		q.pumpUntil(t, "hello.c in the editor", func() bool { d := s.activeDoc(); return d != nil && filepath.Base(d.path) == "hello.c" })
		s.runCurrentFile(runDebugIn)
		q.pumpWithin(t, "GDB at main", time.Minute, func() bool {
			return ran("hello.c") != nil && tm.current != nil && tm.current.name == "Debug hello.c" && shown("Breakpoint 1, main") > 0
		})
		typeLine("continue")
		q.pumpWithin(t, "the program run out under GDB", time.Minute, func() bool { return shown("exited normally") > 0 })
	} else {
		t.Log("Debug part skipped: gdb is not installed")
	}

	// A breakpoint set with F9 in the editor: GDB runs to it, not to main.
	if _, err := toolchain.LookPath("gdb"); err == nil {
		count := write("count.c", "#include <stdio.h>\nint main(void) {\n  int n = 6 * 7;\n  printf(\"n is %d\\n\", n);\n  return 0;\n}\n")
		s.OpenFile(count)
		q.pumpUntil(t, "count.c in the editor", func() bool { d := s.activeDoc(); return d != nil && filepath.Base(d.path) == "count.c" })
		s.activeDoc().ed.SetCursor(codeedit.Pos{Line: 3}, false)
		s.activeDoc().ed.TypedKey(&fyne.KeyEvent{Name: fyne.KeyF9})
		q.pumpUntil(t, "the breakpoint reported", func() bool {
			return len(s.breakpoints) == 1 && slices.Equal(s.breakpoints[0].Lines, []int{4})
		})
		s.runCurrentFile(runDebugIn)
		q.pumpWithin(t, "GDB at line 4", time.Minute, func() bool {
			if tm.current == nil || tm.current.name != "Debug count.c" || shown("Breakpoint 1, main") == 0 {
				return false
			}
			for _, l := range tm.current.t.Screen.Lines() {
				if l := strings.TrimSpace(l); strings.HasPrefix(l, "4") && strings.Contains(l, "printf") {
					return true
				}
			}
			return false
		})
		if shown("n is 42") > 0 {
			t.Error("the program ran past its breakpoint")
		}
	}

	// A compile error: Problems has it, and nothing new runs.
	bad := write("broken.c", "int main(void) { return missing; }\n")
	runIt(bad)
	q.pumpWithin(t, "the failed compile", time.Minute, func() bool { return !s.buildp.running && len(s.buildp.diags) > 0 })
	if ran("broken.c") != nil {
		t.Error("a file that did not compile was run")
	}
	if d := s.buildp.diags[0]; !strings.EqualFold(filepath.Clean(d.path), filepath.Clean(bad)) || d.d.Line != 0 || !strings.Contains(d.d.Message, "missing") {
		t.Errorf("the compile error: %+v", d)
	}

	// A kind of file it does not know, said so.
	unknown := write("notes.xyz", "?\n")
	runIt(unknown)
	q.pumpUntil(t, "the refusal", func() bool { return logged(s, "Cannot run notes.xyz") })
}

// TestRunOutDir: one run folder per workspace. Windows ignores case, so a workspace spelled in
// capitals is the same one there; elsewhere it is another workspace with its own folder (#23).
func TestRunOutDir(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Kernel")
	lower := filepath.Join(filepath.Dir(root), "kernel")
	a, b := (&Shell{root: root}).runOutDir(), (&Shell{root: lower}).runOutDir()
	if same := a == b; same != (runtime.GOOS == "windows") {
		t.Errorf("%s and %s share a run folder: %v (on %s)", root, lower, same, runtime.GOOS)
	}
	if other := (&Shell{root: t.TempDir()}).runOutDir(); other == a {
		t.Error("two workspaces share a run folder")
	}
}
