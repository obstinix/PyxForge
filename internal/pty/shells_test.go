package pty

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
)

// fakeMachine replaces the lookups for one test.
func fakeMachine(t *testing.T, paths map[string]string, env map[string]string, files ...string) {
	t.Helper()
	ol, og, oe, os_ := lookPath, getenv, exists, etcShells
	t.Cleanup(func() { lookPath, getenv, exists, etcShells = ol, og, oe, os_ })
	lookPath = func(name string) (string, error) {
		if p, ok := paths[name]; ok {
			return p, nil
		}
		return "", errors.New("not found")
	}
	getenv = func(k string) string { return env[k] }
	have := map[string]bool{}
	for _, f := range files {
		have[f] = true
	}
	exists = func(p string) bool { return have[p] }
}

func names(ss []Shell) []string {
	var out []string
	for _, s := range ss {
		out = append(out, s.Name)
	}
	return out
}

// TestWindowsShells: PowerShell 7 first, then Windows PowerShell, the Command Prompt and Git
// Bash found beside Git (never WSL's System32 launcher); with only cmd.exe, cmd.exe.
func TestWindowsShells(t *testing.T) {
	git := filepath.Join("C:", "Program Files", "Git")
	fakeMachine(t, map[string]string{"pwsh": `C:\pwsh\pwsh.exe`, "powershell": `C:\WINDOWS\powershell.exe`,
		"git": filepath.Join(git, "cmd", "git.exe"), "bash": `C:\WINDOWS\System32\bash.exe`},
		map[string]string{"COMSPEC": `C:\WINDOWS\system32\cmd.exe`}, filepath.Join(git, "bin", "bash.exe"))
	got := windowsShells(true)
	want := []string{"PowerShell 7 (pwsh)", "Windows PowerShell", "Command Prompt (cmd.exe)", "Git Bash"}
	if len(got) != 4 || names(got)[0] != want[0] || names(got)[3] != want[3] || got[3].Argv[0] != filepath.Join(git, "bin", "bash.exe") {
		t.Fatalf("shells %v (%v)", names(got), got)
	}
	if got[0].Kind() != "pwsh" || got[1].Kind() != "powershell" || got[2].Kind() != "cmd" || got[3].Kind() != "bash" {
		t.Errorf("kinds %q %q %q %q", got[0].Kind(), got[1].Kind(), got[2].Kind(), got[3].Kind())
	}
	if ShellFor("", got).Kind() != "pwsh" || ShellFor(`C:\WINDOWS\system32\cmd.exe`, got).Kind() != "cmd" ||
		ShellFor(`D:\gone\fish.exe`, got).Kind() != "pwsh" {
		t.Error("ShellFor does not prefer pwsh, keep a choice, or fall back from a missing one")
	}

	// Git found as mingw64\bin\git.exe, two folders below its root.
	fakeMachine(t, map[string]string{"git": filepath.Join(git, "mingw64", "bin", "git.exe")},
		map[string]string{"COMSPEC": `C:\WINDOWS\system32\cmd.exe`}, filepath.Join(git, "bin", "bash.exe"))
	if got := windowsShells(true); len(got) != 2 || got[1].Argv[0] != filepath.Join(git, "bin", "bash.exe") {
		t.Errorf("with Git's mingw64 git.exe on PATH: %v", got)
	}

	fakeMachine(t, nil, map[string]string{"COMSPEC": `C:\WINDOWS\system32\cmd.exe`})
	if got := windowsShells(true); len(got) != 1 || got[0].Kind() != "cmd" {
		t.Errorf("with nothing but cmd.exe: %v", names(got))
	}
}

// TestUnixShells: $SHELL first, then /etc/shells without repeats, comments or missing programs.
func TestUnixShells(t *testing.T) {
	f := filepath.Join(t.TempDir(), "shells")
	os.WriteFile(f, []byte("# valid login shells\n/bin/sh\n/bin/bash\n/usr/bin/zsh\n/usr/bin/fish\n/bin/bash\n"), 0o644)
	fakeMachine(t, nil, map[string]string{"SHELL": "/usr/bin/zsh"}, "/bin/sh", "/bin/bash", "/usr/bin/zsh")
	etcShells = f
	got := unixShells()
	if len(got) != 3 || got[0].Argv[0] != "/usr/bin/zsh" || got[1].Argv[0] != "/bin/sh" || got[2].Argv[0] != "/bin/bash" {
		t.Fatalf("shells %v", names(got))
	}
	if got[0].Name != "zsh (/usr/bin/zsh)" {
		t.Errorf("name %q", got[0].Name)
	}
}

// TestShellsOnThisMachine: the real lookups find at least one shell that exists.
func TestShellsOnThisMachine(t *testing.T) {
	got := Shells()
	if len(got) == 0 {
		t.Fatal("no shell found")
	}
	if runtime.GOOS != "windows" {
		if _, err := os.Stat(got[0].Argv[0]); err != nil {
			t.Errorf("%v: %v", got[0], err)
		}
	}
}

// TestWSLProfiles (owner review F13): each installed WSL distribution is a profile of its own,
// read from wsl.exe's UTF-16 list (Docker's own left out); profiles are told apart by ID, not
// by program, since all of WSL's run wsl.exe; every profile starts with 256-colour variables,
// and WSL's pass them through.
func TestWSLProfiles(t *testing.T) {
	utf16le := func(s string) []byte {
		b := []byte{0xff, 0xfe}
		for _, r := range s {
			b = append(b, byte(r), byte(r>>8))
		}
		return b
	}
	if got := parseDistros(utf16le("Ubuntu-24.04\r\ndocker-desktop\r\nDebian\r\n")); len(got) != 2 || got[0] != "Ubuntu-24.04" || got[1] != "Debian" {
		t.Errorf("UTF-16 list read as %q", got)
	}
	if got := parseDistros([]byte("Arch\nUbuntu\n")); len(got) != 2 {
		t.Errorf("plain list read as %q", got)
	}

	fakeMachine(t, map[string]string{"powershell": `C:\ps.exe`, "wsl": `C:\Windows\System32\wsl.exe`}, map[string]string{"COMSPEC": `C:\cmd.exe`})
	ol, od := listDistros, distros
	t.Cleanup(func() { listDistros, distros, distrosOnce = ol, od, sync.Once{} })
	distrosOnce = sync.Once{}
	listDistros = func(string) ([]byte, error) { return utf16le("Ubuntu\r\nDebian\r\n"), nil }
	shells := windowsShells(true)
	if got := names(shells); len(got) != 4 || got[2] != "Ubuntu (WSL)" || got[3] != "Debian (WSL)" {
		t.Fatalf("profiles: %q", got)
	}
	deb := ShellFor("wsl:Debian", shells)
	if deb.Name != "Debian (WSL)" || len(deb.Argv) != 3 || deb.Argv[2] != "Debian" {
		t.Errorf("wsl:Debian chose %+v", deb)
	}
	if ShellFor(`C:\ps.exe`, shells).Name != "Windows PowerShell" {
		t.Error("a saved program no longer finds its profile")
	}
	// Only a saved choice of WSL's is worth asking wsl.exe about: it can take seconds.
	if runtime.GOOS == "windows" {
		if got := Chosen("wsl:Debian").Name; got != "Debian (WSL)" {
			t.Errorf("the saved wsl:Debian starts %q", got)
		}
		distrosOnce = sync.Once{}
		listDistros = func(string) ([]byte, error) { t.Error("wsl.exe was asked for nothing"); return nil, nil }
		if got := Chosen("").Name; got != "Windows PowerShell" {
			t.Errorf("no choice starts %q", got)
		}
	}
	has := func(env []string, kv string) bool {
		for _, e := range env {
			if e == kv {
				return true
			}
		}
		return false
	}
	if !has(deb.Env, "COLORTERM=truecolor") || !has(deb.Env, "WSLENV=TERM/u:COLORTERM/u") || !has(shells[0].Env, "TERM=xterm-256color") {
		t.Errorf("profile environments: %v / %v", deb.Env, shells[0].Env)
	}
}
