package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
)

// closeWhenTold makes the test binary PyxForge itself, whose window closes at a line on stdin.
const closeWhenTold = "PYXFORGE_TEST_CLOSE"

func TestMain(m *testing.M) {
	if os.Getenv(closeWhenTold) == "" {
		os.Exit(m.Run())
	}
	go func() {
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
		fyne.Do(func() {
			for _, w := range fyne.CurrentApp().Driver().AllWindows() {
				if strings.Contains(w.Title(), "PyxForge") {
					w.Close()
				}
			}
		})
	}()
	main() // here, not in a test: the window toolkit needs the main thread
	fmt.Fprintln(os.Stderr, "main returned")
	os.Exit(0)
}

// TestClosingTheWindowEndsPyxForge starts PyxForge with a real window and closes it: the program
// ends. It did not while the start-up screen, which is hidden and not closed, was still in the
// toolkit's list of windows. It opens a window, so it runs only where PYXFORGE_WINDOW_TESTS is
// set, as CI does with a virtual display.
func TestClosingTheWindowEndsPyxForge(t *testing.T) {
	if os.Getenv("PYXFORGE_WINDOW_TESTS") == "" {
		t.Skip("PYXFORGE_WINDOW_TESTS is not set: this test opens a window")
	}
	home := t.TempDir()
	for _, d := range []string{"config", "local", "tmp"} {
		if err := os.Mkdir(filepath.Join(home, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0])
	cmd.Env = append(os.Environ(), closeWhenTold+"=1", "PYXFORGE_STARTUP_TIME=1",
		"HOME="+home, "USERPROFILE="+home, "XDG_CONFIG_HOME="+filepath.Join(home, "config"), "XDG_DATA_HOME="+filepath.Join(home, "local"),
		"APPDATA="+filepath.Join(home, "config"), "LOCALAPPDATA="+filepath.Join(home, "local"))
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var said []string
	var closed time.Time
	for sc := bufio.NewScanner(stderr); sc.Scan(); {
		said = append(said, sc.Text())
		if strings.Contains(sc.Text(), "started in") {
			closed = time.Now()
			time.AfterFunc(20*time.Second, cancel) // far longer than closing takes
			fmt.Fprintln(stdin)
		}
	}
	err = cmd.Wait()
	switch {
	case closed.IsZero():
		t.Fatalf("PyxForge did not start: %v\n%s", err, strings.Join(said, "\n"))
	case ctx.Err() != nil:
		t.Fatalf("PyxForge was still running %v after its window closed", time.Since(closed).Round(time.Second))
	case err != nil || said[len(said)-1] != "main returned":
		t.Fatalf("PyxForge ended with %v\n%s", err, strings.Join(said, "\n"))
	}
	t.Logf("ended %v after its window closed", time.Since(closed).Round(time.Millisecond))
}
