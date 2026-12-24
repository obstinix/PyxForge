package shell

import (
	"errors"
	"fmt"
	"runtime"
	"strings"

	"github.com/obstinix/PyxForge/internal/toolchain"
)

// offerMissing answers an action that failed because a program is not installed: it names the
// program and offers the way to get it. what is the action, as a sentence starts with it ("Run in
// QEMU"). It reports false for any other error.
func (s *Shell) offerMissing(err error, what string) bool {
	var missing *toolchain.MissingError
	if !errors.As(err, &missing) {
		return false
	}
	s.offerTool(missing.Program, what, "")
	return true
}

// offerTool says that what needs program, which is not installed. The ways to get it are, in this
// order, PyxForge's own install of it, its installer's command in a terminal, and its publisher's
// instructions; the Doctor lists where it was looked for. hint is how to get a program that
// PyxForge's list of tools does not have.
func (s *Shell) offerTool(program, what, hint string) {
	doctor := choice{label: "Doctor…", run: s.openDoctor}
	tool, known := toolchain.ToolFor(program)
	if !known {
		tool = toolchain.Tool{ID: program, Label: program, Hint: map[string]string{runtime.GOOS: hint}}
	}
	name := tool.Label
	s.logf("%s: %s is missing", what, name)
	text := fmt.Sprintf("%s needs %s, and it is not on this computer.", what, name)
	st := toolchain.Status{Tool: tool}
	if p, ok := managedFor(tool.ID); ok {
		text += fmt.Sprintf(" PyxForge can install it for you: %s, a download of %d MB from its publisher, checked before it is used.", p.Name, (p.Size+500_000)/1_000_000)
		s.choose(name+" is not installed", text, doctor, choice{label: "Install", primary: true, run: func() {
			s.openDependencies()
			s.installToolchain(p)
		}})
		return
	}
	hint = st.Hint()
	if cmd, prog := installCommand(hint); cmd != "" {
		if _, err := lookInstaller(prog); err == nil {
			s.choose(name+" is not installed", text+" This installs it, in a terminal of its own:\n\n"+cmd, doctor,
				choice{label: "Install", primary: true, run: func() { s.runInstall(st, cmd) }})
			return
		}
	}
	if hint != "" {
		text += " To get it: " + strings.TrimSuffix(hint, ".") + "."
	}
	s.choose(name+" is not installed", text, doctor)
}
