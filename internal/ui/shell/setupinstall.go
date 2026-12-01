package shell

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/obstinix/PyxForge/internal/managed"
	"github.com/obstinix/PyxForge/internal/toolchain"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// Installing from the setup wizard. Every missing tool gets what can be done about it, on its
// own row: Install for a package PyxForge manages (a pinned, checked download into its own
// folder), Install for a tool whose installer is a command (winget, npm, go install, rustup,
// cargo, pip, apt-get), run in a terminal session of its own so its prompts and output are
// seen, and the steps to follow for the rest. The wizard steps aside while a command runs, so
// its prompts (winget's agreements, sudo's password) can be answered, and comes back when it
// ends; then the tools are checked again.

// installers are the programs whose install hints PyxForge runs as they are.
var installers = map[string]bool{"winget": true, "npm": true, "go": true, "rustup": true, "cargo": true,
	"pip": true, "pip3": true, "apt-get": true, "apt": true, "dnf": true, "pacman": true, "brew": true}

// lookInstaller finds an installer program; tests replace it.
var lookInstaller = exec.LookPath

// installArgv is how an install command runs: through the system's shell, as typed (npm is a
// batch file on Windows). Tests replace it.
var installArgv = func(cmd string) []string {
	if runtime.GOOS == "windows" {
		return []string{"cmd.exe", "/d", "/c", cmd}
	}
	return []string{"sh", "-c", cmd}
}

// installCommand is the command in a tool's install hint, and the program that runs it, or ""
// when the hint is not a command ("installed with QEMU", "download a release…"). What follows
// the command, a note in brackets or another way after ", or", is left out.
func installCommand(hint string) (cmd, prog string) {
	h := hint
	if i := strings.Index(h, " ("); i >= 0 {
		h = h[:i]
	}
	if i := strings.Index(h, ", or "); i >= 0 {
		h = h[:i]
	}
	f := strings.Fields(h)
	if len(f) < 2 {
		return "", ""
	}
	prog = f[0]
	if prog == "sudo" {
		prog = f[1]
	}
	if !installers[prog] {
		return "", ""
	}
	return strings.Join(f, " "), prog
}

// managedFor is the package PyxForge manages that provides tool id.
func managedFor(id string) (managed.Package, bool) {
	for _, p := range managed.ForPlatform() {
		if slices.Contains(p.Provides, id) {
			return p, true
		}
	}
	return managed.Package{}, false
}

// runInstall runs a tool's install command in a terminal session of its own. The wizard steps
// aside meanwhile; when the command ends the tools are checked again and the wizard is back.
func (s *Shell) runInstall(st toolchain.Status, cmd string) {
	if s.cmdInstalls[st.Tool.ID] != nil {
		return
	}
	home, _ := os.UserHomeDir()
	ts := s.term.run("Install "+st.Tool.Label, installArgv(cmd), home, "", "", nil)
	if ts == nil {
		return // the terminal said why
	}
	if s.cmdInstalls == nil {
		s.cmdInstalls = map[string]*termSession{}
	}
	s.cmdInstalls[st.Tool.ID] = ts
	label := st.Tool.Label
	ts.onEnd = func(status int) {
		delete(s.cmdInstalls, st.Tool.ID)
		if status == 0 {
			s.Notify(notifications.Success, label+": install finished", "Checking the tools again.")
		} else {
			s.Notify(notifications.Warning, label+": install did not finish", exitDescription("The command", status)+". Its terminal shows why.")
		}
		toolchain.ExtendPath()
		s.checkTools(false)
		if w := s.setup; w != nil {
			w.comeBack()
		}
	}
	if w := s.setup; w != nil {
		w.stepAside()
	}
}

// toolRow is one tool of the wizard: found, or missing with what can be done about it. A
// toolchain that provides several missing tools is offered once, on the first of them; offered
// records which are already on the page.
func (w *setupWizard) toolRow(st toolchain.Status, offered map[string]bool) fyne.CanvasObject {
	s := w.s
	title := kit.NewText(st.Tool.Label, kit.Strong, kit.Primary)
	feature := kit.NewText(st.Tool.Feature, kit.Body, kit.Tertiary)
	feature.TextSize = theme.TextSmall
	text := container.NewVBox(title, feature)
	if st.Found() {
		return container.NewBorder(nil, nil, container.NewCenter(kit.NewIcon(icons.CircleCheck, kit.Success)),
			kit.NewText(st.Version+" · "+sourceName(st.Source), kit.Mono, kit.Secondary), text)
	}
	icon := container.NewCenter(kit.NewIcon(icons.Circle, kit.Tertiary))
	missing := "missing"
	if st.Tool.Optional {
		missing = "missing (optional)"
	}
	var action fyne.CanvasObject
	if p, ok := managedFor(st.Tool.ID); ok {
		m, err := s.toolchainManager()
		first := !offered[p.ID]
		offered[p.ID] = true
		switch {
		case !first:
			action = kit.NewText("with "+p.Name+", above", kit.Body, kit.Tertiary)
		case err != nil:
			action = kit.NewText(missing, kit.Mono, kit.Tertiary)
		case s.depInstalls[p.ID] != nil:
			in := s.depInstalls[p.ID]
			bar := widget.NewProgressBar()
			if in.last.Total > 0 {
				bar.SetValue(float64(in.last.Done) / float64(in.last.Total))
			}
			phase := "Starting"
			if in.last.Phase != "" {
				phase = in.last.Phase
			}
			text.Add(container.NewBorder(nil, nil, nil, container.NewHBox(kit.NewText(phase+"…", kit.Body, kit.Secondary),
				kit.NewButton("Cancel", in.cancel)), bar))
		case m.Status(p).State == managed.Installed:
			action = kit.NewText("installed · check again", kit.Body, kit.Secondary)
		default:
			b := kit.NewButton(fmt.Sprintf("Install %s (%.0f MB)", p.Name, float64(p.Size)/1e6), func() {
				s.installToolchain(p)
				w.render()
			})
			b.Variant = kit.ButtonCTA
			action = b
			feature.SetText(st.Tool.Feature + ". Into PyxForge's own folder; PATH is not changed.")
		}
		return container.NewBorder(nil, nil, icon, action, text)
	}
	hint := st.Hint()
	cmd, prog := installCommand(hint)
	switch {
	case s.cmdInstalls[st.Tool.ID] != nil:
		action = container.NewHBox(kit.NewText("Installing in the terminal…", kit.Body, kit.Secondary),
			kit.NewButton("Show", w.stepAside))
	case cmd != "":
		if _, err := lookInstaller(prog); err != nil {
			action = kit.NewText("needs "+prog, kit.Mono, kit.Warning)
		} else {
			b := kit.NewButton("Install", func() { s.runInstall(st, cmd) })
			b.Variant = kit.ButtonCTA
			action = b
		}
		c := kit.NewText(cmd, kit.Mono, kit.Secondary)
		c.TextSize = theme.TextSmall
		text.Add(c)
	case hint != "":
		action = kit.NewText(missing, kit.Mono, kit.Tertiary)
		text.Add(kit.NewParagraph(strings.ToUpper(hint[:1])+hint[1:]+".", kit.Secondary))
	default:
		action = kit.NewText(missing, kit.Mono, kit.Tertiary)
	}
	return container.NewBorder(nil, nil, icon, action, text)
}

// installable says whether the wizard can install a missing tool itself.
func (w *setupWizard) installable(st toolchain.Status) bool {
	if st.Found() {
		return false
	}
	if _, ok := managedFor(st.Tool.ID); ok {
		return true
	}
	cmd, _ := installCommand(st.Hint())
	return cmd != ""
}

// others are the missing tools the other kinds of work use that the wizard can install.
func (w *setupWizard) others() []toolchain.Status {
	var out []toolchain.Status
	seen := map[string]bool{}
	for _, id := range w.profile.tools {
		seen[id] = true
	}
	for _, p := range devProfiles {
		for _, id := range p.tools {
			if seen[id] {
				continue
			}
			seen[id] = true
			if st, ok := toolchain.ByID(w.s.tools, id); ok && w.installable(st) {
				out = append(out, st)
			}
		}
	}
	return out
}

// stepAside hides the wizard while an install runs in the terminal; it keeps its place.
func (w *setupWizard) stepAside() {
	if w.aside {
		return
	}
	w.aside = true
	w.d.Hide()
	w.s.showDockItem(w.s.term.tab)
	w.s.Notify(notifications.Info, "Setup Wizard", "Installing in the terminal. Setup comes back when it ends; Help > Setup Wizard… brings it back now.")
}

// comeBack shows the wizard again where it was.
func (w *setupWizard) comeBack() {
	if !w.aside {
		w.render()
		return
	}
	w.aside = false
	w.show()
	w.render()
}
