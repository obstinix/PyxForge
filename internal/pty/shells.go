package pty

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf16"

	"github.com/obstinix/PyxForge/internal/proc"
)

// Shell is a shell profile the Terminal panel can start (decision D24; WSL distributions and
// per-profile environments, owner review F13).
type Shell struct {
	Name string   // as Settings > Terminal > Shell lists it
	Argv []string // the program and its arguments
	Env  []string // added to the environment it starts in
	id   string   // what identifies it among the profiles; Argv[0] when empty
}

// ID identifies the profile: its program, or "wsl:<distribution>" for one of WSL's, which all
// run wsl.exe. Settings saves it.
func (s Shell) ID() string {
	if s.id != "" {
		return s.id
	}
	if len(s.Argv) == 0 {
		return ""
	}
	return s.Argv[0]
}

// colourEnv is what every profile is started with: a terminal that draws 256 and 24-bit colour.
var colourEnv = []string{"TERM=xterm-256color", "COLORTERM=truecolor"}

// Kind is the shell's family: "pwsh", "powershell", "cmd", "bash", "zsh", "fish", "sh" or the
// program's base name. Command blocks (D24) support the first five but cmd.
func (s Shell) Kind() string {
	if len(s.Argv) == 0 {
		return ""
	}
	name := strings.ToLower(s.Argv[0])
	if i := strings.LastIndexAny(name, `/\`); i >= 0 { // either separator: a saved path may be Windows'
		name = name[i+1:]
	}
	return strings.TrimSuffix(name, ".exe")
}

// lookups are how Shells finds programs; tests replace them.
var (
	lookPath  = exec.LookPath
	getenv    = os.Getenv
	exists    = func(p string) bool { fi, err := os.Stat(p); return err == nil && !fi.IsDir() }
	etcShells = "/etc/shells"
)

// Shells lists the shells found on this machine, the preferred one first: on Windows
// PowerShell 7 (pwsh), Windows PowerShell, the Command Prompt (%COMSPEC%) and Git Bash; on other
// systems $SHELL and then the other shells in /etc/shells that exist.
func Shells() []Shell { return shells(true) }

// Chosen is the shell to start for a saved choice, as ShellFor picks it from Shells. WSL is asked
// for its distributions, which takes wsl.exe a while, only when the choice is one of them.
func Chosen(choice string) Shell { return ShellFor(choice, shells(strings.HasPrefix(choice, "wsl:"))) }

func shells(wsl bool) []Shell {
	if runtime.GOOS == "windows" {
		return windowsShells(wsl)
	}
	return unixShells()
}

func windowsShells(withWSL bool) []Shell {
	var out []Shell
	if p, err := lookPath("pwsh"); err == nil {
		out = append(out, Shell{Name: "PowerShell 7 (pwsh)", Argv: []string{p, "-NoLogo"}})
	}
	if p, err := lookPath("powershell"); err == nil {
		out = append(out, Shell{Name: "Windows PowerShell", Argv: []string{p, "-NoLogo"}})
	}
	cmd := getenv("COMSPEC")
	if cmd == "" {
		cmd = "cmd.exe"
	}
	out = append(out, Shell{Name: "Command Prompt (cmd.exe)", Argv: []string{cmd}})
	// Git for Windows' bash, in the bin folder of the Git installation that holds git.exe
	// (cmd\git.exe, bin\git.exe or mingw64\bin\git.exe): never System32\bash.exe, which is
	// WSL's launcher.
	if git, err := lookPath("git"); err == nil {
		for dir, i := filepath.Dir(git), 0; i < 3; dir, i = filepath.Dir(dir), i+1 {
			if b := filepath.Join(dir, "bin", "bash.exe"); exists(b) {
				out = append(out, Shell{Name: "Git Bash", Argv: []string{b, "--login", "-i"}})
				break
			}
		}
	}
	// Each WSL distribution: wsl.exe -d <name> starts its default shell in the folder wsl.exe
	// was started in, mapped to /mnt/…; WSLENV passes the colour variables through.
	if wsl, err := lookPath("wsl"); withWSL && err == nil {
		for _, d := range wslDistros(wsl) {
			out = append(out, Shell{Name: d + " (WSL)", Argv: []string{wsl, "-d", d}, id: "wsl:" + d,
				Env: []string{"WSLENV=TERM/u:COLORTERM/u"}})
		}
	}
	for i := range out {
		out[i].Env = append(slices.Clone(colourEnv), out[i].Env...)
	}
	return out
}

// listDistros runs wsl.exe -l -q; tests replace it.
var listDistros = func(wsl string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, wsl, "-l", "-q")
	proc.NoWindow(cmd) // PyxForge has no console: wsl.exe would open one
	return cmd.Output()
}

var (
	distrosOnce sync.Once
	distros     []string
)

// wslDistros are the installed WSL distributions, read once a run: wsl.exe writes UTF-16.
func wslDistros(wsl string) []string {
	distrosOnce.Do(func() {
		out, err := listDistros(wsl)
		if err != nil {
			return
		}
		distros = parseDistros(out)
	})
	return distros
}

// parseDistros reads wsl.exe -l -q's list: UTF-16 little-endian (or plain text from a newer
// wsl.exe with WSL_UTF8=1), one name a line.
func parseDistros(b []byte) []string {
	if len(b) >= 2 && (b[1] == 0 || b[0] == 0xff && b[1] == 0xfe) {
		u := make([]uint16, 0, len(b)/2)
		for i := 0; i+1 < len(b); i += 2 {
			u = append(u, uint16(b[i])|uint16(b[i+1])<<8)
		}
		b = []byte(string(utf16.Decode(u)))
	}
	var out []string
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(strings.TrimPrefix(line, "\ufeff"))
		if line != "" && !strings.HasPrefix(line, "docker-desktop") { // Docker's own, no shell
			out = append(out, line)
		}
	}
	return out
}

func unixShells() []Shell {
	var out []Shell
	seen := map[string]bool{}
	add := func(p string) {
		if p == "" || seen[p] || !exists(p) {
			return
		}
		seen[p] = true
		out = append(out, Shell{Name: filepath.Base(p) + " (" + p + ")", Argv: []string{p}, Env: slices.Clone(colourEnv)})
	}
	add(getenv("SHELL"))
	if f, err := os.Open(etcShells); err == nil {
		defer f.Close()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line != "" && !strings.HasPrefix(line, "#") {
				add(line)
			}
		}
	}
	if len(out) == 0 {
		out = append(out, Shell{Name: "sh (/bin/sh)", Argv: []string{"/bin/sh"}})
	}
	return out
}

// ShellFor is the shell to start for a saved choice: the listed shell whose program is choice,
// or, for "" or a program no longer found, the preferred one (the first listed).
func ShellFor(choice string, shells []Shell) Shell {
	if i := slices.IndexFunc(shells, func(s Shell) bool { return s.ID() == choice }); i >= 0 {
		return shells[i]
	}
	if len(shells) == 0 {
		return Shell{Name: "Default", Argv: DefaultShell(), Env: slices.Clone(colourEnv)}
	}
	return shells[0]
}
