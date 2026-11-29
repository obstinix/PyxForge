package shell

import (
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
)

// The header row (owner review F9): the menus, then where you are (the workspace and the active
// file as a breadcrumb), the command palette, Build and Run, and the machine's state as a pill.
// Fyne's main menu cannot be styled, so the row is PyxForge's own (menus.go).

// machineState is what the machine is doing, as the pill says it.
type machineState int

const (
	machineStopped machineState = iota
	machineBooting
	machineRunning
	machinePaused
	machineCrashed
)

// pillLook is a state's words and its icon: each state has its own shape, so colour is never
// the only signal (the Crimson accent made Running and Crashed hard to tell apart).
func (st machineState) pillLook() (string, icons.Name) {
	switch st {
	case machineBooting:
		return "Booting", icons.Refresh
	case machineRunning:
		return "Running", icons.Play
	case machinePaused:
		return "Paused", icons.Pause
	case machineCrashed:
		return "Crashed", icons.TriangleAlert
	}
	return "Stopped", icons.Square
}

// machineNow is the machine's state.
func (s *Shell) machineNow() (machineState, string) {
	m := s.mach
	switch {
	case m == nil:
		return machineStopped, ""
	case m.starting:
		return machineBooting, ""
	case m.inst != nil && m.paused:
		why := ""
		if m.lastStop.Reason == "breakpoint-hit" {
			why = " at breakpoint"
		}
		return machinePaused, why
	case m.inst != nil:
		return machineRunning, ""
	case m.crashed:
		return machineCrashed, ""
	}
	return machineStopped, ""
}

// buildHeaderExtras is the right part of the header row.
func (s *Shell) buildHeaderExtras() fyne.CanvasObject {
	s.crumb = kit.NewText("", kit.Body, kit.Secondary)
	palette := kit.NewButtonWithIcon("Commands  Ctrl+Shift+P", icons.Search, s.ShowCommands)
	palette.Variant = kit.ButtonGhost
	build := kit.NewIconButton(icons.Hammer, "Build (Ctrl+Shift+B)", func() { s.cmds.Run("build.run") })
	run := kit.NewIconButton(icons.Play, "Run", func() {
		if s.machineProject() {
			s.cmds.Run("run.run")
		} else {
			s.cmds.Run("run.file")
		}
	})
	build.Side, run.Side = 28, 28
	s.pill = kit.NewButtonWithIcon("Stopped", icons.Square, func() {
		s.showMachineTools()
		s.showPanel("machine")
	})
	s.pill.Variant = kit.ButtonGhost
	s.syncHeader()
	return container.NewHBox(layout.NewSpacer(), container.NewCenter(s.crumb), layout.NewSpacer(),
		palette, build, run, s.pill)
}

// syncHeader shows the active file's place and the machine's state.
func (s *Shell) syncHeader() {
	if s.crumb == nil {
		return
	}
	parts := []string{workspaceName(s.root)}
	if p := s.activeFile(); p != "" {
		if rel, err := filepath.Rel(s.root, p); err == nil && s.root != "" && !strings.HasPrefix(rel, "..") {
			parts = append(parts, strings.Split(filepath.ToSlash(rel), "/")...)
		} else {
			parts = append(parts, filepath.Base(p))
		}
	}
	crumb := strings.Join(parts, "  ›  ")
	if s.crumb.Text != crumb {
		s.crumb.SetText(crumb)
	}
	st, why := s.machineNow()
	text, icon := st.pillLook()
	text = "Machine: " + text + why
	if s.pill.Text != text || s.pill.Icon != icon {
		s.pill.Text, s.pill.Icon = text, icon
		s.pill.Refresh()
	}
	// The pill is for projects that boot something, and for any machine that has run.
	if s.machineProject() || st != machineStopped {
		s.pill.Show()
	} else {
		s.pill.Hide()
	}
}

// pillText is the pill's words, for tests.
func (s *Shell) pillText() string { return s.pill.Text }
