package shell

import (
	"time"

	"github.com/obstinix/PyxForge/internal/pty"
)

// prefTerminalShell is the program new terminal sessions run (Settings > Terminal > Shell, D24):
// its path, or "" for the preferred shell found on this machine.
const prefTerminalShell = "terminal.shell"

// terminalShell is the shell new sessions start: the one chosen in Settings, or the preferred
// one (pwsh, then Windows PowerShell, then cmd.exe on Windows; $SHELL elsewhere).
//
// The rail asks at every refresh, and looking along PATH takes some 15 ms on Windows, so the
// answer is kept for a few seconds.
func (s *Shell) terminalShell() pty.Shell {
	choice := s.app.Preferences().String(prefTerminalShell)
	if k := &s.shellFound; k.at.IsZero() || k.choice != choice || time.Since(k.at) > 10*time.Second {
		*k = shellFound{choice: choice, shell: pty.Chosen(choice), at: time.Now()}
	}
	return s.shellFound.shell
}

// shellFound is the shell terminalShell last found, for which choice.
type shellFound struct {
	choice string
	shell  pty.Shell
	at     time.Time
}
