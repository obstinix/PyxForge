package shell

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"github.com/obstinix/PyxForge/internal/config"
	"github.com/obstinix/PyxForge/internal/git"
	"github.com/obstinix/PyxForge/internal/qemu"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// Settings › Machine and Settings › Source Control. Machine: what this project's
// pyxforge.toml boots, with Set Up Machine… to change it, and two settings every project shares
// that a project does not set itself: QEMU's accelerator and whether it opens a window. Source
// Control: the user's own Git identity and first branch name, read from and written to Git's
// global configuration so the terminal and PyxForge agree, and fetching in the background.

const (
	prefMachineAccel   = "machine.accel"   // qemu.AccelNone, AccelWHPX or AccelKVM
	prefMachineDisplay = "machine.display" // qemu.DisplayWindow or DisplayNone
	prefGitAutoFetch   = "git.autoFetch"   // minutes between background fetches; 0 is off
)

// machineDefaults are the machine settings every project shares, as chosen.
func (s *Shell) machineDefaults() qemu.Defaults {
	p := s.app.Preferences()
	d := qemu.Defaults{Accel: p.String(prefMachineAccel), Display: p.String(prefMachineDisplay)}
	if d.Accel != accelHere() {
		d.Accel = qemu.AccelNone // one saved on the other system, or unknown
	}
	if d.Display != qemu.DisplayNone {
		d.Display = qemu.DisplayWindow
	}
	return d
}

// accelHere is the hardware accelerator QEMU has on this system.
func accelHere() string {
	if runtime.GOOS == "windows" {
		return qemu.AccelWHPX
	}
	return qemu.AccelKVM
}

var accelNames = map[string]string{qemu.AccelNone: "None (emulation)", qemu.AccelWHPX: "Windows Hypervisor Platform", qemu.AccelKVM: "KVM"}

func (m *settingsModal) machinePage() *settingsPage {
	s := m.s
	p := &settingsPage{id: "machine", title: "Machine", icon: icons.Monitor}
	d := s.machineDefaults()

	accels := []string{accelNames[qemu.AccelNone], accelNames[accelHere()]}
	accel := kit.NewDropdown(accels, accelNames[d.Accel], func(v string) {
		id := qemu.AccelNone
		if v == accelNames[accelHere()] {
			id = accelHere()
		}
		s.app.Preferences().SetString(prefMachineAccel, id)
	})
	accel.Label = "Accelerator"
	window := kit.NewSwitch(d.Display == qemu.DisplayWindow, func(on bool) {
		v := qemu.DisplayNone
		if on {
			v = qemu.DisplayWindow
		}
		s.app.Preferences().SetString(prefMachineDisplay, v)
	})
	window.Label = "QEMU window"
	accelAbout := "None emulates every instruction: it runs everywhere and steps exactly under GDB. " + accelNames[accelHere()] +
		" runs the guest on the processor, much faster, once it is enabled in the system"
	if runtime.GOOS == "windows" {
		accelAbout += " (Windows Features > Windows Hypervisor Platform)"
	} else {
		accelAbout += " (/dev/kvm, the kvm group)"
	}
	accelAbout += "; breakpoints and stepping may then be less exact. A project that sets -accel in [qemu] extra_args keeps its own."

	p.content = container.New(layout.NewCustomPaddedVBoxLayout(theme.Space4),
		kit.NewSettingGroup("This project", m.projectMachineRow(p)),
		kit.NewSettingGroup("Every project",
			m.row(p, prefMachineAccel, "Accelerator", accelAbout, accel, "qemu", "whpx", "kvm", "hypervisor", "speed", "tcg"),
			m.row(p, prefMachineDisplay, "QEMU window", "Off, QEMU opens no window: the guest's serial port in the terminal is its output, as in CI. A project that sets -display or -nographic keeps its own. Applies from the next start of the machine.",
				window, "display", "headless", "serial", "nographic"),
		),
		kit.NewSettingGroup("Programs",
			m.row(p, "", "QEMU and GDB", "Which QEMU and GDB PyxForge finds, their versions, and where to choose another copy. The dependency manager installs QEMU on Windows.",
				kit.NewButton("Doctor…", s.openDoctor), "path", "gdb", "qemu-system"),
		),
	)
	return p
}

// projectMachineRow says what this project's machine is, with the way to change it.
func (m *settingsModal) projectMachineRow(p *settingsPage) *kit.SettingRow {
	s := m.s
	if s.root == "" {
		return m.row(p, "", "No project open", "A project's machine is set in its pyxforge.toml; open a folder to see and change it.",
			kit.NewButton("Open folder…", func() { s.closeSettings(); s.openFolder() }), "qemu")
	}
	setup := kit.NewButton("Set up machine…", func() { s.closeSettings(); s.mach.setup() })
	c, err := config.Load(s.root)
	switch {
	case err != nil && !isNotFound(err):
		return m.row(p, "", config.FileName+" has a problem", err.Error(),
			kit.NewButton("Open "+config.FileName, func() { s.closeSettings(); s.OpenFile(filepath.Join(s.root, config.FileName)) }), "qemu")
	case err != nil || c.Qemu == nil || (c.Qemu.BootImage == "" && c.Qemu.Kernel == ""):
		return m.row(p, "", "No machine", filepath.Base(s.root)+" does not boot in QEMU yet. “Set up machine…” writes the [qemu] and [gdb] tables into "+config.FileName+".",
			setup, "qemu", "boot")
	}
	q := c.Qemu
	boots := q.BootImage
	if boots == "" {
		boots = q.Kernel
	}
	about := fmt.Sprintf("Boots %s on %s (%s, %s of memory).", boots, q.Executable, q.Machine, q.Memory)
	if q.Debug.Enabled {
		about += fmt.Sprintf(" “Debug in QEMU” starts it paused, GDB on port %d.", q.Debug.GdbPort)
	}
	if q.Snapshots {
		about += " Its state can be saved."
	}
	name := c.Project.Name
	if name == "" {
		name = filepath.Base(s.root)
	}
	return m.row(p, "", name, about, setup, "qemu", "boot", "memory", "gdb port")
}

func isNotFound(err error) bool { return err != nil && errors.Is(err, config.ErrNotFound) }

// --- Source Control

var fetchChoices = []struct {
	label   string
	minutes int
}{{"Off", 0}, {"Every 5 minutes", 5}, {"Every 15 minutes", 15}, {"Every 30 minutes", 30}}

func (m *settingsModal) sourceControlPage() *settingsPage {
	s := m.s
	p := &settingsPage{id: "sourceControl", title: "Source control", icon: icons.GitBranch}
	name, email, branch := s.newDialogEntry(), s.newDialogEntry(), s.newDialogEntry()
	name.SetPlaceHolder("Ada Lovelace")
	email.SetPlaceHolder("ada@example.com")
	branch.SetPlaceHolder("Git's own (master)")
	fields := map[string]*dialogEntry{git.KeyUserName: name, git.KeyUserEmail: email, git.KeyDefaultBranch: branch}
	save := kit.NewButton("Save to Git", nil)
	save.Variant = kit.ButtonCTA
	save.Allow(false, "Git's settings are being read")
	read := func() {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			vals := map[string]string{}
			var ferr error
			for k := range fields {
				v, err := git.GlobalConfig(ctx, k)
				if err != nil && ferr == nil {
					ferr = err
				}
				vals[k] = v
			}
			s.dispatch(func() {
				if ferr != nil {
					save.Allow(false, "Git's settings could not be read")
					s.Notify(notifications.Warning, "Git's settings could not be read", ferr.Error()+". Run > Doctor… finds or installs it.")
					return
				}
				for k, e := range fields {
					e.SetText(vals[k])
				}
				save.Enable()
			})
		}()
	}
	save.OnTapped = func() {
		vals := map[string]string{}
		for k, e := range fields {
			vals[k] = e.Text
		}
		save.Allow(false, "Git is saving them")
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			var err error
			for _, k := range []string{git.KeyUserName, git.KeyUserEmail, git.KeyDefaultBranch} {
				if err = git.SetGlobalConfig(ctx, k, vals[k]); err != nil {
					break
				}
			}
			s.dispatch(func() {
				save.Enable()
				if err != nil {
					s.Notify(notifications.Error, "Git settings not saved", err.Error())
					return
				}
				s.Notify(notifications.Success, "Git settings saved", "Name, email and first branch are in Git's global settings.")
			})
		}()
	}
	for _, e := range fields {
		e.OnSubmitted = func(string) {
			if !save.Disabled() {
				save.OnTapped()
			}
		}
	}
	// Git is asked when the page is shown, not when Settings is built (its search index builds
	// every page).
	p.onShow = read

	cur := s.app.Preferences().Int(prefGitAutoFetch)
	var labels []string
	selected := fetchChoices[0].label
	for _, c := range fetchChoices {
		labels = append(labels, c.label)
		if c.minutes == cur {
			selected = c.label
		}
	}
	fetch := kit.NewDropdown(labels, selected, func(v string) {
		for _, c := range fetchChoices {
			if c.label == v {
				s.app.Preferences().SetInt(prefGitAutoFetch, c.minutes)
				s.gitp.scheduleFetch()
			}
		}
	})
	fetch.Label = "Fetch in the background"
	field := func(e *dialogEntry) fyne.CanvasObject { return container.New(&fixedWidth{w: 260}, e) }
	p.content = container.New(layout.NewCustomPaddedVBoxLayout(theme.Space4),
		kit.NewSettingGroup("Identity",
			m.row(p, "", "Name", "The author of your commits.", field(name), "user.name", "author", "identity"),
			m.row(p, "", "Email", "Your commits' email. A host's private address (as GitHub's noreply one) keeps yours out of the history.", field(email), "user.email", "author", "identity"),
			m.row(p, "", "First branch", "What “Initialize repository…” and git init name a new repository's first branch; empty is Git's own default.", field(branch), "init.defaultBranch", "main", "master"),
			m.row(p, "", "Save", "Writes these to Git's own settings (git config --global), so commits from the terminal use them too. An empty field removes the setting.",
				save, "git config", "global"),
		),
		kit.NewSettingGroup("Remotes",
			m.row(p, prefGitAutoFetch, "Fetch in the background", "Fetches the open repository's remote on this schedule while PyxForge runs, so the Git panel shows how far behind the branch is. It never pulls, merges or asks for a password: a remote that needs one is skipped, and a failure is only written to the Log panel.",
				fetch, "auto fetch", "remote", "behind", "schedule"),
		),
		kit.NewSettingGroup("Programs",
			m.row(p, "", "Git", "Which Git PyxForge runs, its version, and where to choose another copy. The dependency manager installs MinGit on Windows.",
				kit.NewButton("Doctor…", s.openDoctor), "path", "git.exe"),
		),
	)
	return p
}

// scheduleFetch starts, changes or stops the background fetch, as Settings › Source Control
// says. It runs on the UI thread.
func (g *gitPanel) scheduleFetch() {
	if g.fetchTimer != nil {
		g.fetchTimer.Stop()
		g.fetchTimer = nil
	}
	minutes := g.s.app.Preferences().Int(prefGitAutoFetch)
	if minutes <= 0 || !g.s.timersAllowed() {
		return
	}
	g.fetchTimer = time.AfterFunc(time.Duration(minutes)*fetchMinute, func() {
		if g.s.closed.Load() {
			return
		}
		g.s.dispatch(func() {
			g.autoFetch()
			g.scheduleFetch()
		})
	})
}

// fetchMinute is a minute of the background fetch's schedule; tests shorten it.
var fetchMinute = time.Minute

// autoFetch fetches quietly: only when a repository with a remote is open and trusted and
// nothing else is talking to a remote. Success refreshes the tab; a failure goes to the Log.
func (g *gitPanel) autoFetch() {
	repo := g.repo
	if repo == nil || g.netBusy != "" || len(g.remotes) == 0 || !g.s.trusted(repo.Root) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), git.NetworkTimeout)
	g.netBusy, g.netStop = "Fetching…", cancel
	g.showRemoteState()
	go func() {
		defer cancel()
		err := repo.Fetch(ctx)
		g.s.dispatch(func() {
			g.netBusy, g.netStop = "", nil
			g.fetches++
			if err != nil {
				g.s.logf("Git: background fetch: %v", err)
			}
			g.refresh()
		})
	}()
}
