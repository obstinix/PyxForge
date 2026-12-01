package shell

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"github.com/obstinix/PyxForge/internal/pty"
)

// TestTerminalFlood (owner review F13, Gate 10): cat of a 50 MB file and yes | head -n 2000000
// in the terminal never hold the UI thread over 200 ms, and the screen is redrawn at most about
// once a frame however fast the output comes. It runs the commands in bash (Git Bash on
// Windows), timing every piece of work the session posts to the UI thread.
func TestTerminalFlood(t *testing.T) {
	if testing.Short() || raceEnabled {
		t.Skip("writes 50 MB and times the UI thread; the race detector slows it past meaning")
	}
	bash := ""
	for _, sh := range pty.Shells() {
		if sh.Kind() == "bash" || sh.Kind() == "sh" {
			bash = sh.Argv[0]
			break
		}
	}
	if bash == "" {
		t.Skip("no bash here")
	}
	s, root, q := newEditorShell(t)
	s.win.Resize(fyne.NewSize(1440, 900))
	s.showDockItem(s.term.tab)
	big := filepath.Join(root, "big.txt")
	line := strings.Repeat("0123456789abcdef", 6) + "\n"
	var b strings.Builder
	for b.Len() < 50<<20 {
		b.WriteString(line)
	}
	if err := os.WriteFile(big, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, cmd string
		probe     string // the same output at 1/scale the size, read with no terminal view
		scale     int
	}{
		{"cat 50 MB", "cat big.txt", "cat big.txt", 1},
		{"yes | head -n 2000000", "yes | head -n 2000000", "yes | head -n 200000", 10},
	} {
		raw := rawPTY(t, bash, c.probe, root) * time.Duration(c.scale)
		allowed := max(3*time.Minute, 2*raw+30*time.Second)
		s.term.run(c.name, []string{bash, "-c", c.cmd}, root, "", "", nil)
		ts := s.term.current
		start := time.Now()
		var worst time.Duration
		works := 0
		for deadline := start.Add(allowed); time.Now().Before(deadline) && !(ts.done && len(q) == 0); {
			select {
			case f := <-q:
				t0 := time.Now()
				f()
				works++
				worst = max(worst, time.Since(t0))
			case <-time.After(10 * time.Millisecond):
			}
		}
		took := time.Since(start)
		if !ts.done {
			t.Fatalf("%s did not finish in %v; read with no terminal view it takes about %v", c.name, allowed.Round(time.Second), raw.Round(time.Second))
		}
		frames := int(took / frame)
		t.Logf("%s on %s: %v (about %v with no terminal view), %d pieces of UI work for %d frames, the longest %v", c.name, runtime.GOOS, took.Round(time.Millisecond), raw.Round(time.Millisecond), works, frames, worst.Round(time.Millisecond))
		if worst > 200*time.Millisecond {
			t.Errorf("%s held the UI thread for %v", c.name, worst)
		}
		if works > frames*2+50 {
			t.Errorf("%s: %d pieces of UI work in %d frames: redraws are not batched", c.name, works, frames)
		}
	}
}

// rawPTY is how long bash -c cmd takes to run in a pseudo-terminal whose output is read and
// thrown away: the pace the terminal panel is held to.
func rawPTY(t *testing.T, bash, cmd, dir string) time.Duration {
	t.Helper()
	p, err := pty.Start(pty.Options{Argv: []string{bash, "-c", cmd}, Dir: dir, Cols: 200, Rows: 50})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	start := time.Now()
	buf := make([]byte, 64<<10)
	for {
		if _, err := p.Read(buf); err != nil {
			break
		}
	}
	return time.Since(start)
}
