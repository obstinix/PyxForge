package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/obstinix/PyxForge/internal/ui/explorer"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/obstinix/PyxForge/internal/askpass"
	"github.com/obstinix/PyxForge/internal/ui/kit"
)

// The test binary doubles as a build tool: with PYX_HELPER=1 it prints its arguments as
// lines (an argument "sleep" waits instead, "fail" exits 1, "pid:FILE" writes its process ID
// to FILE) rather than running tests.
func TestMain(m *testing.M) {
	if askpass.Requested() { // started by git as the askpass helper, as PyxForge's executable is
		os.Exit(askpass.Client(os.Args[1:], os.Stdout))
	}
	if os.Getenv("PYX_HELPER") == "1" {
		code := 0
		for _, a := range os.Args[1:] {
			switch {
			case a == "sleep":
				time.Sleep(30 * time.Second)
			case a == "fail":
				code = 1
			case strings.HasPrefix(a, "pid:"):
				_ = os.WriteFile(strings.TrimPrefix(a, "pid:"), []byte(strconv.Itoa(os.Getpid())), 0o644)
			default:
				fmt.Println(a)
			}
		}
		os.Exit(code)
	}
	// Test windows are on no screen: the desktop's size must not shape theirs (CI's runner has
	// a 1024x768 one).
	screenArea = func() (int, int, float32, bool) { return 0, 0, 0, false }
	// Glass is the default: without this, every palette, Settings and notification a test
	// opens would capture the window in software for the refraction band. The glass tests
	// that measure what the glass shows turn it back on.
	kit.SkipRefraction = true
	timersNeedQueue = true
	WallpaperPath = func() string { return "" } // never this machine's own picture
	explorer.SyncWait = 10 * time.Second        // a folder lists before the test goes on, however busy the machine
	os.Exit(m.Run())
}

func TestBuildPanel(t *testing.T) {
	root := t.TempDir()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	toml := strings.ReplaceAll(`[project]
name = "demo"

[profiles.ok]
tool = TOOL
args = ["assembled"]
env = { PYX_HELPER = "1" }

[profiles.broken]
tool = TOOL
args = ["boot.asm:7: error: instruction expected", "fail"]
env = { PYX_HELPER = "1" }

[profiles.slow]
tool = TOOL
args = ["sleep"]
env = { PYX_HELPER = "1" }
`, "TOOL", "'"+self+"'")

	a := test.NewTempApp(t)
	q := make(queue, 1024)
	s := NewWithOptions(a, root, Options{Dispatch: q.post})
	b := s.buildp
	buildTab := slices.Index(s.dock.Items, b.tab)

	// Without pyxforge.toml the tab says what to add.
	s.showDockTab(buildTab)
	b.reload()
	if b.body.Objects[0] == b.output {
		t.Fatal("the Build tab shows output controls without a pyxforge.toml")
	}

	if err := os.WriteFile(filepath.Join(root, "pyxforge.toml"), []byte(toml), 0o644); err != nil {
		t.Fatal(err)
	}
	if !b.reload() || b.body.Objects[0] != b.output {
		t.Fatal("the Build tab did not pick up pyxforge.toml")
	}
	if want := []string{defaultTargets, "ok", "broken", "slow"}; !slices.Equal(b.pick.Options, want) {
		t.Errorf("profiles %v, want %v", b.pick.Options, want)
	}

	runBuild := func(profile string) {
		t.Helper()
		b.pick.SetSelected(profile)
		b.start()
		if !b.running || b.stop.Disabled() || !b.run.Disabled() {
			t.Fatal("the build did not start")
		}
		q.pumpUntil(t, profile+" to finish", func() bool { return !b.running })
	}

	// A failing tool: its output streams in and its error joins Problems.
	runBuild("broken")
	if !slices.Contains(b.log.Lines(), "boot.asm:7: error: instruction expected") || !slices.ContainsFunc(b.log.Lines(), func(l string) bool { return strings.HasPrefix(l, "FAILED broken") }) {
		t.Errorf("output %q", b.log.Lines())
	}
	if len(s.problems) != 1 || s.problems[0].path != filepath.Join(root, "boot.asm") || s.problems[0].d.Line != 6 ||
		s.problems[0].d.Severity != 1 || s.problemsTab.Text != "Problems (1)" {
		t.Errorf("problems %+v, tab %q", s.problems, s.problemsTab.Text)
	}
	if !strings.HasPrefix(b.state.Text, "Build failed · 1 error") {
		t.Errorf("state %q", b.state.Text)
	}

	// A good build clears the old build errors.
	runBuild("ok")
	if len(s.problems) != 0 || !strings.HasPrefix(b.state.Text, "Built in") || !slices.Contains(b.log.Lines(), "assembled") {
		t.Errorf("after a good build: problems %+v, state %q, lines %q", s.problems, b.state.Text, b.log.Lines())
	}
	if got := a.Preferences().String(prefBuildPick); got != "ok" {
		t.Errorf("remembered profile %q", got)
	}

	// Stop ends a running build.
	b.pick.SetSelected("slow")
	b.start()
	b.halt()
	q.pumpUntil(t, "the stopped build", func() bool { return !b.running })
	if b.state.Text != "Build stopped" {
		t.Errorf("state %q", b.state.Text)
	}
}

// TestBuildProblemsInTheEditor runs a failing build: located errors show in
// Problems once (not again from the editor) and in the open file, a message without a file is
// listed under its tool, and next/previous navigation opens the file at the line.
func TestBuildProblemsInTheEditor(t *testing.T) {
	s, root, q := newEditorShell(t)
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	boot := filepath.Join(root, "boot.asm")
	if err := os.WriteFile(boot, []byte("org 0x7c00\nmov ax,\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	toml := strings.ReplaceAll(`[project]
name = "demo"

[profiles.boot]
tool = TOOL
args = ["boot.asm:2: error: comma expected", "ld: cannot find -lkernel", "fail"]
env = { PYX_HELPER = "1" }

[profiles.silent]
tool = TOOL
args = ["fail"]
env = { PYX_HELPER = "1" }
`, "TOOL", "'"+self+"'")
	if err := os.WriteFile(filepath.Join(root, "pyxforge.toml"), []byte(toml), 0o644); err != nil {
		t.Fatal(err)
	}
	s.OpenFile(boot)
	q.pumpUntil(t, "the editor", func() bool { return len(s.editors.Items) == 1 })

	b := s.buildp
	b.reload()
	b.pick.SetSelected("boot")
	b.start()
	q.pumpUntil(t, "the build and the editor's copy", func() bool {
		if b.running {
			return false
		}
		for _, d := range s.activeDoc().ed.Diagnostics() {
			if d.Range.Start.Line == 1 && strings.Contains(d.Message, "comma expected") {
				return true
			}
		}
		return false
	})
	q.pumpUntil(t, "the Problems list", func() bool { return len(s.problems) == 2 })
	var places []string
	for _, p := range s.problems {
		places = append(places, s.problemPlace(p))
	}
	if !slices.Contains(places, "boot.asm:2:1") || !slices.Contains(places, "ld") {
		t.Errorf("problems at %q", places)
	}
	if !strings.HasPrefix(s.problemSummary.Text, "2 errors") {
		t.Errorf("summary %q", s.problemSummary.Text)
	}

	// Next Problem opens the file at the error.
	s.stepProblem(1)
	if d := s.activeDoc(); d == nil || d.ed.Cur.Line != 1 {
		t.Errorf("Next Problem left the cursor at %v", d.ed.Cur)
	}

	// A failing tool that printed nothing readable still gets an entry; the old ones go.
	b.pick.SetSelected("silent")
	b.start()
	q.pumpUntil(t, "the second build", func() bool { return !b.running && len(s.problems) == 1 })
	if !strings.Contains(s.problems[0].d.Message, "exited with status 1") || s.problems[0].located() {
		t.Errorf("silent failure: %+v", s.problems[0])
	}
	if n := len(s.activeDoc().ed.Diagnostics()); n != 0 {
		t.Errorf("the editor still marks %d problems from the old build", n)
	}
}

// TestBuildChord runs a build with Ctrl+Shift+B as the window delivers it: to the canvas when
// nothing has focus, and to the editor when it has focus (which hands the chord back). Each
// time the Build tab comes up and the profile's tool really runs.
func TestBuildChord(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	toml := "[project]\nname = \"demo\"\n\n[profiles.ok]\ntool = '" + self + "'\nargs = [\"assembled\"]\nenv = { PYX_HELPER = \"1\" }\n"
	check := func(t *testing.T, s *Shell, q queue, send func()) {
		t.Helper()
		b := s.buildp
		s.showDockItem(s.problemsTab)
		send()
		if !b.running && !slices.Contains(b.log.Lines(), "assembled") {
			t.Fatal("Ctrl+Shift+B did not start a build")
		}
		q.pumpUntil(t, "the build", func() bool { return !b.running })
		if s.dock.Selected() != b.tab {
			t.Error("the Build tab is not showing")
		}
		if !slices.Contains(b.log.Lines(), "assembled") || !strings.HasPrefix(b.state.Text, "Built in") {
			t.Errorf("output %q, state %q", b.log.Lines(), b.state.Text)
		}
		if !slices.ContainsFunc(s.logLines, func(l string) bool { return strings.Contains(l, "Build succeeded") }) {
			t.Error("a project build did not announce its success")
		}
	}

	t.Run("canvas", func(t *testing.T) {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, "pyxforge.toml"), []byte(toml), 0o644); err != nil {
			t.Fatal(err)
		}
		q := make(queue, 1024)
		s := NewWithOptions(test.NewTempApp(t), root, Options{Dispatch: q.post})
		// The test window wraps the driver's canvas, whose TypedShortcut is the one a real
		// window calls when no widget has focus.
		inner := reflect.ValueOf(s.win.Canvas()).Elem().FieldByName("WindowlessCanvas")
		if !inner.IsValid() {
			t.Fatal("the test window's canvas no longer wraps the driver's")
		}
		c, ok := inner.Interface().(interface{ TypedShortcut(fyne.Shortcut) })
		if !ok {
			t.Fatal("the window's canvas takes no shortcuts")
		}
		s.win.Canvas().Unfocus()
		check(t, s, q, func() { c.TypedShortcut(chord(fyne.KeyB)) })
	})

	t.Run("editor", func(t *testing.T) {
		s, root, q := newEditorShell(t)
		if err := os.WriteFile(filepath.Join(root, "pyxforge.toml"), []byte(toml), 0o644); err != nil {
			t.Fatal(err)
		}
		boot := filepath.Join(root, "boot.asm")
		if err := os.WriteFile(boot, []byte("bits 16\nhlt\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		s.OpenFile(boot)
		d := s.activeDoc()
		if d == nil || !sameFile(d.path, boot) {
			t.Fatal("boot.asm did not open in the editor")
		}
		check(t, s, q, func() { d.ed.TypedShortcut(chord(fyne.KeyB)) })
	})
}
