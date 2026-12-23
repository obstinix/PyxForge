package proc

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestArgumentsReachABatchFile: each argument reaches the program a batch file starts, as npm's
// launchers do, as it was given, and nothing in one is run as a command.
func TestArgumentsReachABatchFile(t *testing.T) {
	if os.Getenv("PYXFORGE_PROC_ARGS") != "" {
		f, err := os.Create(os.Getenv("PYXFORGE_PROC_ARGS"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		for i, a := range os.Args {
			if a == "--" {
				for _, a := range os.Args[i+1:] {
					f.WriteString(a + "\n")
				}
				return
			}
		}
		return
	}
	dir := filepath.Join(t.TempDir(), "R&D (new)")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	launcher := filepath.Join(dir, "tool.cmd")
	if err := os.WriteFile(launcher, []byte("@\""+exe+"\" -test.run ^^TestArgumentsReachABatchFile$ -- %*\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ran := filepath.Join(dir, "ran.txt") // made only if an argument is run
	for _, arg := range []string{
		"plain", "-DX=1,2", `C:\R&D\a.ts`, `C:\R&D new\a.ts`, "a&echo x>ran.txt", "a|b", "x^y", "(z)", `say "hi"`, `ends in \`, `C:\R&D\`, "",
	} {
		out := filepath.Join(dir, "args.txt")
		os.Remove(out)
		cmd := exec.Command(launcher, arg, "last")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "PYXFORGE_PROC_ARGS="+out)
		NoWindow(cmd)
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%q: %v\n%s", arg, err, b)
			continue
		}
		if got, _ := os.ReadFile(out); string(got) != arg+"\nlast\n" {
			t.Errorf("%q arrived as %q", arg, got)
		}
		if _, err := os.Stat(ran); err == nil {
			t.Fatalf("part of %q was run", arg)
		}
	}
}
