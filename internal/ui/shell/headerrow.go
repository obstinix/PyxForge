package shell

import (
	"path/filepath"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// The header row: the menus, then where you are (the workspace and the active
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
	s.headerPalette = kit.NewButtonWithIcon("Commands", icons.Search, s.ShowCommands)
	s.headerPalette.Variant = kit.ButtonGhost
	build := s.newCommandButton(icons.Hammer, "Build", "build.run")
	s.headerRun = kit.NewIconButton(icons.Play, "Run", func() {
		_, id := s.whatToRun()
		s.cmds.Run(id)
	})
	build.Side, s.headerRun.Side = theme.IconButtonField, theme.IconButtonField
	s.pill = kit.NewButtonWithIcon("Stopped", icons.Square, func() {
		s.showMachineTools()
		s.showPanel("machine")
	})
	s.pill.Variant = kit.ButtonGhost
	s.syncHeader()
	s.headerRow = container.New(&headerLayout{s: s}, s.crumb, container.NewHBox(s.headerPalette, build, s.headerRun, s.pill))
	return s.headerRow
}

// whatToRun is what the header's Run button runs: the machine in a project that boots one, else the
// file in the editor.
func (s *Shell) whatToRun() (name, id string) {
	if s.machineProject() {
		return "Run in QEMU", "run.run"
	}
	return "Run current file", "run.file"
}

// headerLayout puts the buttons at the right and the breadcrumb in the middle of what is left
// of the menus. In a narrow window the breadcrumb gives way: it drops folders from its start
// and keeps the file's name, and hides when not even that fits.
type headerLayout struct{ s *Shell }

func (l *headerLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	crumb, buttons := l.s.crumb, objs[1]
	bw := buttons.MinSize().Width
	buttons.Move(fyne.NewPos(size.Width-bw, 0))
	buttons.Resize(fyne.NewSize(bw, size.Height))
	room := size.Width - bw - 2*theme.Space3
	text, fits := l.fit(room)
	if !fits {
		crumb.Hide()
		return
	}
	crumb.Show()
	if crumb.Text != text {
		crumb.SetText(text)
	}
	m := crumb.MinSize()
	crumb.Move(fyne.NewPos(theme.Space3+(room-m.Width)/2, (size.Height-m.Height)/2))
	crumb.Resize(m)
}

// fit is the breadcrumb as it fits in w points.
func (l *headerLayout) fit(w float32) (string, bool) {
	parts := l.s.crumbParts
	for i := range parts {
		text := strings.Join(parts[i:], crumbSep)
		if i > 0 {
			text = "…" + crumbSep + text
		}
		if fyne.MeasureText(text, theme.TextBody, fyne.TextStyle{}).Width <= w {
			return text, true
		}
	}
	return "", false
}

func (l *headerLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(objs[1].MinSize().Width, max(objs[0].MinSize().Height, objs[1].MinSize().Height))
}

// crumbSep stands between the breadcrumb's parts.
const crumbSep = "  ›  "

// syncHeader shows the active file's place and the machine's state.
func (s *Shell) syncHeader() {
	if s.crumb == nil {
		return
	}
	s.syncDebugBanner()
	parts := []string{workspaceName(s.root)}
	if p := s.activeFile(); p != "" {
		if rel, err := filepath.Rel(s.root, p); err == nil && s.root != "" && !strings.HasPrefix(rel, "..") {
			parts = append(parts, strings.Split(filepath.ToSlash(rel), "/")...)
		} else {
			parts = append(parts, filepath.Base(p))
		}
	}
	if !slices.Equal(s.crumbParts, parts) {
		s.crumbParts = parts
		s.crumb.SetText(strings.Join(parts, crumbSep)) // shortened when it is laid out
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
	if s.headerRow != nil {
		s.headerRow.Refresh() // the pill's width or the breadcrumb's changed
	}
	s.syncButtons()
}
