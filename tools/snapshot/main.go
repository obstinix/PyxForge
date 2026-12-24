// Command snapshot renders the PyxForge shell with Fyne's software renderer, for design
// reviews and the README. It writes one PNG per scenario.
//
//	go run ./tools/snapshot -out dist/renders
//
// The renders use the real shell; review-only steps (opening a dialog, posting a notification)
// are listed in the scenario table below.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/obstinix/PyxForge/examples"
	"github.com/obstinix/PyxForge/internal/ui/graphview"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
	"github.com/obstinix/PyxForge/internal/ui/shell"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

type scenario struct {
	name  string
	sel   theme.Selection
	size  fyne.Size
	setup func(s *shell.Shell, root string)
}

// scenarioRoots are workspaces for scenarios that do not show -root, by scenario name.
var scenarioRoots = map[string]string{}

// demoHome gives the render a home folder of its own, and returns the projects in it. A picture for
// others shows no folder of this machine: PyxForge writes the home folder as ~.
func demoHome() ([]string, error) {
	home := filepath.Join(os.TempDir(), "pyxforge-snapshot-home")
	var projects []string
	for _, name := range []string{"tinykernel", "boot-sector", "c-program"} {
		dir := filepath.Join(home, "Projects", name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
		projects = append(projects, dir)
	}
	for _, v := range []string{"USERPROFILE", "HOME"} {
		if err := os.Setenv(v, home); err != nil {
			return nil, err
		}
	}
	return projects, nil
}

func main() {
	out := flag.String("out", filepath.Join("dist", "renders"), "folder for the PNG files")
	rootFlag := flag.String("root", ".", "workspace shown in the explorer")
	emptyWorkspace := flag.Bool("empty-workspace", false, "render without selecting a workspace")
	only := flag.String("only", "", "render only the scenarios whose names contain one of these, comma-separated")
	scale := flag.Float64("scale", 1, "pixels per unit, as a display set to 150 % or 200 % has")
	flag.Parse()
	root, err := filepath.Abs(*rootFlag)
	if err != nil {
		fail(err)
	}
	if *emptyWorkspace {
		root = ""
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		fail(err)
	}
	// Never this machine's own Git identity (Settings › Source Control): an empty Git
	// configuration of the render's own.
	gitconfig := filepath.Join(os.TempDir(), "pyxforge-snapshot-gitconfig")
	if err := os.WriteFile(gitconfig, nil, 0o644); err != nil {
		fail(err)
	}
	os.Setenv("GIT_CONFIG_GLOBAL", gitconfig)
	projects, err := demoHome()
	if err != nil {
		fail(err)
	}

	wide, mid, narrow := fyne.NewSize(1440, 900), fyne.NewSize(1280, 800), fyne.NewSize(1024, 640)
	openReadme := func(s *shell.Shell, root string) { s.OpenFile(filepath.Join(root, "README.md")) }
	openBoot := func(s *shell.Shell, root string) {
		s.OpenFile(filepath.Join(root, "examples", "boot-sector", "boot.asm"))
	}
	sel := func(p theme.Palette, a theme.Accent) theme.Selection {
		return theme.Selection{PaletteID: p.ID, AccentID: a.ID}
	}

	var scenarios []scenario
	for _, p := range theme.Palettes {
		for _, a := range theme.HouseAccents {
			scenarios = append(scenarios, scenario{
				fmt.Sprintf("workspace-%s-%s-1440", p.ID, a.ID), sel(p, a), wide, openBoot})
		}
	}
	sk, ip, vf := theme.SmokedKraft, theme.InkPaper, theme.VerdigrisForge
	scenarios = append(scenarios,
		scenario{"workspace-smoked-kraft-crimson-1280", sel(sk, theme.Crimson), mid, openReadme},
		scenario{"workspace-smoked-kraft-crimson-1024", sel(sk, theme.Crimson), narrow, openReadme},
		scenario{"workspace-ink-paper-crimson-1024", sel(ip, theme.Crimson), narrow, openReadme},
		scenario{"inspector-floating-verdigris-forge-crimson-1024", sel(vf, theme.Crimson), narrow,
			func(s *shell.Shell, root string) {
				openReadme(s, root)
				s.ToggleInspector() // reopened below the breakpoint: it floats
			}},
		scenario{"empty-smoked-kraft-crimson-1440", sel(sk, theme.Crimson), wide, nil},
		scenario{"empty-smoked-kraft-crimson-1024", sel(sk, theme.Crimson), narrow, nil},
		scenario{"empty-smoked-kraft-crimson-800", sel(sk, theme.Crimson), fyne.NewSize(800, 640), nil},
	)
	for _, p := range []theme.Palette{sk, ip, vf} {
		scenarios = append(scenarios,
			scenario{"palette-" + p.ID + "-crimson-1440", sel(p, theme.Crimson), wide,
				func(s *shell.Shell, root string) {
					openReadme(s, root)
					s.ShowCommands()
					test.Type(s.Window().Canvas().Focused(), "theme")
				}},
		)
	}
	scenarios = append(scenarios,
		scenario{"editor-native-smoked-kraft-crimson-1440", sel(sk, theme.Crimson), wide, openBoot},
		scenario{"editor-native-ink-paper-amber-1440", sel(ip, theme.Amber), wide, openBoot},
		// Two editor groups: boot.asm split to the right of README.md and INSTALL.md.
		scenario{"editor-groups-smoked-kraft-crimson-1440", sel(sk, theme.Crimson), wide,
			func(s *shell.Shell, root string) {
				openReadme(s, root)
				s.OpenFile(filepath.Join(root, "docs", "INSTALL.md"))
				openBoot(s, root)
				s.Commands().Run("view.splitRight")
			}},
		// A pinned tab: boot.asm opened second, pinned, so it moves to the front with its pin.
		scenario{"tabs-pinned-smoked-kraft-crimson-1440", sel(sk, theme.Crimson), wide,
			func(s *shell.Shell, root string) {
				openReadme(s, root)
				s.OpenFile(filepath.Join(root, "docs", "INSTALL.md"))
				openBoot(s, root)
				s.Commands().Run("view.pinTab")
			}},
	)
	run := func(ids ...string) func(s *shell.Shell, root string) {
		return func(s *shell.Shell, root string) {
			openReadme(s, root)
			for _, id := range ids {
				s.Commands().Run(id)
			}
		}
	}
	scenarios = append(scenarios,
		// Keyboard focus and the active region.
		scenario{"focus-explorer-ink-paper-crimson-1440", sel(ip, theme.Crimson), wide,
			run("view.focusExplorer")},
		scenario{"focus-panel-log-monochrome-amber-1440", sel(theme.Monochrome, theme.Amber), wide,
			run("panel.log")},
	)
	scenarios = append(scenarios,
		// Review-only: the notification texts are the ones the shell really posts.
		scenario{"notifications-smoked-kraft-crimson-1440", sel(sk, theme.Crimson), wide,
			func(s *shell.Shell, root string) {
				openReadme(s, root)
				s.Notify(notifications.Error, "Cannot read folder", "open build: Access is denied.")
				s.Notify(notifications.Success, "Appearance reset", "System (Smoked Kraft) · Crimson")
			}},
		scenario{"setup-wizard-smoked-kraft-crimson-1440", sel(sk, theme.Crimson), wide,
			func(s *shell.Shell, root string) { s.Commands().Run("help.setup") }},
		scenario{"setup-wizard-ink-paper-amber-1440", sel(ip, theme.Amber), wide,
			func(s *shell.Shell, root string) { s.Commands().Run("help.setup") }},
		scenario{"about-smoked-kraft-crimson-1440", sel(sk, theme.Crimson), wide,
			func(s *shell.Shell, root string) {
				openReadme(s, root)
				s.Commands().Run("help.about")
			}},
		scenario{"about-pyxis-1440", theme.Selection{PaletteID: theme.Pyxis.ID, AccentID: theme.ThemeAccent.ID}, wide,
			func(s *shell.Shell, root string) {
				openReadme(s, root)
				s.Commands().Run("help.about")
			}},
	)

	scenarios = append(scenarios,
		// The Build tab after building examples/boot-sector (pass -root examples/boot-sector).
		scenario{"build-smoked-kraft-crimson-1440", sel(sk, theme.Crimson), wide,
			func(s *shell.Shell, root string) {
				s.OpenFile(filepath.Join(root, "boot.asm"))
				s.Commands().Run("build.run")
				waitIdle(s)
			}},
		// A debug session paused at the boot sector's first instruction (-root examples/boot-sector).
		scenario{"debug-verdigris-forge-crimson-1440", sel(theme.VerdigrisForge, theme.Crimson), wide,
			func(s *shell.Shell, root string) {
				s.OpenFile(filepath.Join(root, "boot.asm"))
				s.Commands().Run("run.debug")
				waitIdle(s)
				s.Commands().Run("debug.stepInstruction")
				for range 20 { // let the step's stop arrive and its views be read
					time.Sleep(20 * time.Millisecond)
					waitIdle(s)
				}
			}},
		// The same session with the Memory panel showing in the bottom dock.
		scenario{"debug-memory-verdigris-forge-crimson-1440", sel(theme.VerdigrisForge, theme.Crimson), wide,
			func(s *shell.Shell, root string) {
				s.OpenFile(filepath.Join(root, "boot.asm"))
				s.Commands().Run("run.debug")
				waitIdle(s)
				s.Commands().Run("debug.stepInstruction")
				for range 20 {
					time.Sleep(20 * time.Millisecond)
					waitIdle(s)
				}
				s.Commands().Run("panel.memory")
				for range 10 {
					time.Sleep(20 * time.Millisecond)
					waitIdle(s)
				}
			}},
		scenario{"debug-disasm-ink-paper-amber-1440", sel(ip, theme.Amber), wide,
			func(s *shell.Shell, root string) {
				s.Commands().Run("run.debug")
				waitIdle(s)
				s.Commands().Run("inspector.disasm")
				s.Commands().Run("panel.gdb")
			}},
		// The boot-sector map of examples/boot-sector (pass -root examples/boot-sector).
		scenario{"map-smoked-kraft-crimson-1440", sel(sk, theme.Crimson), wide,
			func(s *shell.Shell, root string) {
				s.Commands().Run("inspector.map")
			}},
		// The side-by-side diff of boot.asm in a repository where it has changed (gitDemo).
		scenario{"git-diff-smoked-kraft-crimson-1440", sel(sk, theme.Crimson), wide,
			func(s *shell.Shell, root string) {
				s.OpenFile(filepath.Join(root, "boot.asm"))
				waitIdle(s)
				s.Commands().Run("git.diffCurrent")
				for range 50 { // the diff is read in the background
					time.Sleep(20 * time.Millisecond)
					waitIdle(s)
				}
			}},
		scenario{"git-diff-ink-paper-amber-1440", sel(ip, theme.Amber), wide,
			func(s *shell.Shell, root string) {
				s.OpenFile(filepath.Join(root, "boot.asm"))
				waitIdle(s)
				s.Commands().Run("git.diffCurrent")
				for range 50 { // the diff is read in the background
					time.Sleep(20 * time.Millisecond)
					waitIdle(s)
				}
			}},
		// The Git tab on this repository (pass -root .).
		scenario{"git-ink-paper-crimson-1440", sel(ip, theme.Crimson), wide,
			func(s *shell.Shell, root string) {
				openReadme(s, root)
				s.Commands().Run("panel.git")
				waitIdle(s)
			}},
	)

	repo := gitDemo()
	defer os.RemoveAll(filepath.Dir(repo))
	for _, name := range []string{"git-diff-smoked-kraft-crimson-1440", "git-diff-ink-paper-amber-1440"} {
		scenarioRoots[name] = repo
	}

	// A C program paused under GDB inside a function, a structure open in Variables. It is
	// written to a folder of its own, and needs gcc and gdb.
	for _, v := range []struct {
		p    theme.Palette
		size fyne.Size
	}{{sk, wide}, {ip, wide}, {theme.PureBlack, wide}, {sk, narrow}} {
		name := fmt.Sprintf("debug-program-%s-crimson-%.0f", v.p.ID, v.size.Width)
		scenarioRoots[name] = debugDemo()
		scenarios = append(scenarios, scenario{name, sel(v.p, theme.Crimson), v.size,
			func(s *shell.Shell, root string) {
				s.OpenFile(filepath.Join(root, "shapes.c"))
				waitIdle(s)
				s.Commands().Run("run.debugFile")
				until(s.DebugPaused)
				for _, id := range []string{"debug.nextInstruction", "debug.stepInstruction", "debug.nextInstruction", "debug.nextInstruction", "debug.nextInstruction"} {
					s.Commands().Run(id)
					until(s.DebugPaused)
				}
				for _, path := range []string{"/s", "/s/at"} {
					s.OpenVariable(path)
					drain()
				}
			}})
	}

	// Settings as a modal: General, Appearance, a search across pages and Hotkeys, over a
	// file, in every theme and accent.
	for _, p := range theme.Palettes {
		for _, a := range theme.HouseAccents {
			for _, v := range []struct {
				name string
				run  func(s *shell.Shell)
			}{
				{"general", func(s *shell.Shell) { s.OpenSettingsAt("general") }},
				{"appearance", func(s *shell.Shell) { s.OpenSettingsAt("appearance") }},
				{"search", func(s *shell.Shell) { s.OpenSettingsAt("general"); s.SearchSettings("size") }},
				{"hotkeys", func(s *shell.Shell) { s.OpenSettingsAt("hotkeys") }},
				{"machine", func(s *shell.Shell) { s.OpenSettingsAt("machine") }},
				{"source-control", func(s *shell.Shell) { s.OpenSettingsAt("sourceControl") }},
			} {
				scenarios = append(scenarios, scenario{fmt.Sprintf("settings-%s-%s-%s-1440", v.name, p.ID, a.ID), sel(p, a), wide,
					func(s *shell.Shell, root string) { openBoot(s, root); v.run(s) }})
			}
		}
	}

	// Liquid Glass: the palette and Settings over a busy editor, in every theme and
	// accent, so the blur, the tint, the rim and the plates can be judged.
	for _, p := range theme.Palettes {
		for _, a := range theme.HouseAccents {
			scenarios = append(scenarios,
				scenario{fmt.Sprintf("palette-glass-%s-%s-1440", p.ID, a.ID), sel(p, a), wide,
					func(s *shell.Shell, root string) {
						s.SetMaterial(true, 1)
						openBoot(s, root)
						s.ShowCommands()
						test.Type(s.Window().Canvas().Focused(), "go to")
					}},
				scenario{fmt.Sprintf("settings-glass-%s-%s-1440", p.ID, a.ID), sel(p, a), wide,
					func(s *shell.Shell, root string) {
						s.SetMaterial(true, 1)
						openBoot(s, root)
						s.ShowSetting("appearance", "appearance.reduceMotion")
					}},
			)
		}
	}
	scenarios = append(scenarios,
		scenario{"notifications-glass-smoked-kraft-crimson-1440", sel(sk, theme.Crimson), wide,
			func(s *shell.Shell, root string) {
				s.SetMaterial(true, 1)
				openBoot(s, root)
				s.Notify(notifications.Success, "Build succeeded", "boot.img (512 bytes) in 0.4 s.")
				s.Notify(notifications.Error, "Build failed", "boot.asm:12: error: label or instruction expected at start of line")
				s.Notify(notifications.Warning, "Cannot read folder", "open build: Access is denied.")
				s.Notify(notifications.Warning, "Cannot read folder", "open dist: Access is denied.") // grouped: ×2
			}},
	)

	// The Terminal: command blocks (one success, one failure with
	// its header on hover, one collapsed), the rail at its narrow width, and two panes.
	for _, p := range theme.Palettes {
		for _, a := range theme.HouseAccents {
			scenarios = append(scenarios,
				scenario{fmt.Sprintf("terminal-blocks-%s-%s-1440", p.ID, a.ID), sel(p, a), wide,
					func(s *shell.Shell, root string) { openBoot(s, root); s.ShowTerminalDemo(false) }},
				scenario{fmt.Sprintf("terminal-rail-narrow-%s-%s-960", p.ID, a.ID), sel(p, a), fyne.NewSize(960, 640),
					func(s *shell.Shell, root string) { openBoot(s, root); s.ShowTerminalDemo(false) }},
				scenario{fmt.Sprintf("terminal-split-%s-%s-1440", p.ID, a.ID), sel(p, a), wide,
					func(s *shell.Shell, root string) { openBoot(s, root); s.ShowTerminalDemo(true) }},
			)
		}
	}

	// The terminal skin: the low-poly background on, the terminal as
	// a floating card, two panes side by side.
	for _, c := range []struct {
		p              theme.Palette
		ambience, look string
	}{{sk, "facets", "beam"}, {theme.CatppuccinMocha, "facets", "block"}, {theme.PureBlack, "facets", "beam"}} {
		c := c
		scenarios = append(scenarios, scenario{"terminal-skin-" + c.p.ID + "-" + c.ambience + "-1440",
			theme.Selection{PaletteID: c.p.ID, AccentID: theme.ThemeAccent.ID}, wide,
			func(s *shell.Shell, root string) {
				openBoot(s, root)
				s.SetLowPoly(true)
				s.SetAmbience(c.ambience)
				s.SetTerminalCard(true)
				s.SetTerminalCursor(c.look)
				s.ShowTerminalDemo(true)
			}})
	}

	// The graph view: this repository's graph, the Local Graph of
	// boot.asm, and the controls panel open, in every theme and each colour scheme.
	graphReady := func(s *shell.Shell, scheme graphview.Scheme) *graphview.View {
		s.Commands().Run("view.graph")
		until(func() bool { v, _ := s.GraphView(); return v != nil && v.Graph() != nil })
		v, _ := s.GraphView()
		v.Synchronous = true // one capture: the frame drawn now, not the last one
		gs := v.Settings()
		gs.Scheme = scheme
		v.SetSettings(gs)
		_, c := s.GraphView()
		c.Rebuild() // the panel shows the scheme set here
		v.Settle(1500)
		v.Fit()
		return v
	}
	for _, p := range theme.Palettes {
		for si, scheme := range graphview.SchemeNames {
			name := strings.ToLower(scheme)
			sch := graphview.Scheme(si)
			scenarios = append(scenarios,
				scenario{fmt.Sprintf("graph-pyxforge-repo-%s-%s-1440", p.ID, name), sel(p, theme.Crimson), wide,
					func(s *shell.Shell, root string) {
						graphReady(s, sch)
					}},
				scenario{fmt.Sprintf("graph-controls-%s-%s-1440", p.ID, name), sel(p, theme.Crimson), wide,
					func(s *shell.Shell, root string) {
						graphReady(s, sch)
						_, c := s.GraphView()
						c.Toggle() // closed at first
						for _, sec := range []string{"Groups", "Forces"} {
							c.OpenSection(sec)
						}
					}},
				scenario{fmt.Sprintf("graph-local-%s-%s-1440", p.ID, name), sel(p, theme.Crimson), wide,
					func(s *shell.Shell, root string) {
						openReadme(s, root) // README.md links to the docs
						s.ShowLocalGraph()
						until(func() bool { return s.LocalGraph().Graph() != nil })
						l := s.LocalGraph()
						l.Synchronous = true
						gs := l.Settings()
						gs.Scheme = sch
						l.SetSettings(gs)
						l.Settle(1500)
						l.Fit()
					}},
			)
		}
	}

	// Forge Notes: a note in the editor with its preview beside it,
	// and the Backlinks of boot.asm, in a demo project: the boot-sector example and two notes.
	demo := notesDemo(root)
	for _, p := range theme.Palettes {
		for _, a := range theme.HouseAccents {
			preview, back := fmt.Sprintf("notes-preview-%s-%s-1440", p.ID, a.ID), fmt.Sprintf("backlinks-%s-%s-1440", p.ID, a.ID)
			scenarioRoots[preview], scenarioRoots[back] = demo, demo
			scenarios = append(scenarios,
				scenario{name: preview, sel: sel(p, a), size: wide,
					setup: func(s *shell.Shell, root string) {
						s.OpenFile(filepath.Join(root, "notes", "boot-hang.md"))
						s.Commands().Run("notes.preview")
					}},
				scenario{name: back, sel: sel(p, a), size: wide,
					setup: func(s *shell.Shell, root string) {
						s.OpenFile(filepath.Join(root, "boot.asm"))
						s.ShowBacklinks()
						until(func() bool { return s.BacklinksShown() })
					}},
			)
		}
	}

	// The Welcome page with a pinned and a missing folder,
	// a binary in the paged hex view, a line cut off, Settings > Files & Explorer, and the
	// question before opening the home folder.
	big := largeDemo()
	for _, p := range theme.Palettes {
		for _, a := range theme.HouseAccents {
			id := p.ID + "-" + a.ID
			scenarioRoots["welcome-"+id+"-1440"] = ""
			scenarios = append(scenarios,
				scenario{"welcome-" + id + "-1440", sel(p, a), wide, func(s *shell.Shell, _ string) {
					s.App().Preferences().SetStringList("recent.folders", []string{projects[0], filepath.Join(filepath.Dir(projects[0]), "gone-project")})
					s.App().Preferences().SetStringList("recent.pinned", projects[:1])
					s.Commands().Run("help.welcome")
				}},
				scenario{"hexview-" + id + "-1440", sel(p, a), wide, func(s *shell.Shell, _ string) {
					s.OpenFile(filepath.Join(big, "disk.img"))
				}},
				scenario{"longline-" + id + "-1440", sel(p, a), wide, func(s *shell.Shell, _ string) {
					s.OpenFile(filepath.Join(big, "one-line.json"))
				}},
				scenario{"settings-files-" + id + "-1440", sel(p, a), wide, func(s *shell.Shell, _ string) {
					s.OpenSettingsAt("files")
				}},
				scenario{"broad-folder-" + id + "-1440", sel(p, a), wide, func(s *shell.Shell, _ string) {
					home, _ := os.UserHomeDir()
					s.OpenFolder(home)
					until(func() bool { return s.ModalOpen() })
				}},
			)
		}
	}

	// The Welcome page on a first visit, in the smallest and in a very large window, on glass
	// and on Flat.
	for _, v := range []struct {
		name  string
		p     theme.Palette
		size  fyne.Size
		first bool
		flat  bool
	}{{"welcome-first-smoked-kraft-1440", sk, wide, true, false}, {"welcome-first-ink-paper-1440", ip, wide, true, false},
		{"welcome-flat-smoked-kraft-1440", sk, wide, false, true}, {"welcome-flat-ink-paper-1440", ip, wide, false, true},
		{"welcome-small-smoked-kraft-800", sk, fyne.NewSize(800, 640), false, false}, {"welcome-small-first-ink-paper-800", ip, fyne.NewSize(800, 640), true, false},
		{"welcome-large-smoked-kraft-2560", sk, fyne.NewSize(2560, 1440), false, false}} {
		scenarioRoots[v.name] = ""
		scenarios = append(scenarios, scenario{v.name, sel(v.p, theme.ThemeAccent), v.size, func(s *shell.Shell, _ string) {
			s.SetMaterial(!v.flat, 1)
			if !v.first {
				s.App().Preferences().SetStringList("recent.folders", projects)
			}
			s.Commands().Run("help.welcome")
		}})
	}

	// The terminal panel with no session, in the dock and maximized.
	for _, p := range []theme.Palette{sk, ip} {
		for _, large := range []bool{false, true} {
			name := "terminal-empty-" + p.ID + "-1440"
			if large {
				name = "terminal-empty-large-" + p.ID + "-1440"
			}
			scenarios = append(scenarios, scenario{name, sel(p, theme.ThemeAccent), wide, func(s *shell.Shell, root string) {
				openBoot(s, root)
				s.ShowTerminalEmpty()
				if large {
					s.ToggleDockMax()
				}
			}})
		}
	}

	// The ribbon with its names, the Outline of the open file, and
	// Breakpoints and the Local Graph in the right sidebar.
	for _, p := range theme.Palettes {
		for _, a := range theme.HouseAccents {
			scenarios = append(scenarios, scenario{"workbench-" + p.ID + "-" + a.ID + "-1440", sel(p, a), wide,
				func(s *shell.Shell, root string) {
					s.OpenFile(filepath.Join(root, "README.md"))
					s.Commands().Run("view.ribbonNames")
					s.Commands().Run("panel.outline")
					s.Commands().Run("panel.breakpoints")
					for range 15 { // let the outline arrive from its worker
						time.Sleep(20 * time.Millisecond)
						drain()
					}
				}})
		}
	}

	// The optional low-poly background: off by default, so the
	// workbench renders above show without it; these show it on, in a dark and a light theme.
	for _, p := range []theme.Palette{sk, ip, theme.VerdigrisForge, theme.CatppuccinMocha} {
		scenarios = append(scenarios, scenario{"lowpoly-" + p.ID + "-crimson-1440", sel(p, theme.Crimson), wide,
			func(s *shell.Shell, root string) {
				s.OpenFile(filepath.Join(root, "README.md"))
				s.Commands().Run("panel.breakpoints")
				s.SetLowPoly(true)
			}})
	}

	// The accents: presets fitted to the theme, a custom colour.
	for _, p := range []theme.Palette{sk, ip, theme.Nord} {
		scenarios = append(scenarios, scenario{"settings-accent-" + p.ID + "-1440", theme.Selection{PaletteID: p.ID, AccentID: "azure"}, wide,
			func(s *shell.Shell, _ string) { s.ShowSetting("appearance", "appearance.accent") }})
	}

	// The graph's symbols and a linker script's links: the test project, where every
	// link can be read, and this repository with its symbols.
	ldRoot, _ := filepath.Abs(filepath.Join("internal", "graph", "testdata", "ld"))
	for _, c := range []struct{ name, root string }{{"graph-symbols-linker-script-smoked-kraft-1440", ldRoot}, {"graph-symbols-repo-smoked-kraft-1440", ""}} {
		c := c
		if c.root != "" {
			scenarioRoots[c.name] = c.root
		}
		scenarios = append(scenarios, scenario{c.name, sel(sk, theme.Crimson), wide,
			func(s *shell.Shell, root string) {
				v := graphReady(s, graphview.SchemeTheme)
				gs := v.Settings()
				gs.Symbols, gs.LabelAt = true, 2
				v.SetSettings(gs)
				until(func() bool { g, _ := s.GraphView(); return g != nil && g.Graph() != nil && g.Graph().HasSymbols() })
				v, _ = s.GraphView()
				v.Synchronous = true
				v.Settle(1500)
				v.Fit()
			}})
	}

	scenarioRoots["readme-welcome-1440"] = ""
	scenarios = append(scenarios, scenario{"readme-welcome-1440", sel(sk, theme.Crimson), wide, func(s *shell.Shell, _ string) {
		s.App().Preferences().SetStringList("recent.folders", projects)
		s.Commands().Run("help.welcome")
	}})
	// The README's screenshots: three theme and ambience combinations, the workbench
	// with a boot sector open, its outline, the terminal's blocks and the right sidebar.
	for _, c := range []struct {
		p        theme.Palette
		ambience string
	}{{sk, "wallpaper"}, {theme.CatppuccinMocha, "facets"}, {ip, "wallpaper"}} {
		c := c
		scenarios = append(scenarios, scenario{"readme-" + c.p.ID + "-" + c.ambience + "-1440",
			theme.Selection{PaletteID: c.p.ID, AccentID: theme.ThemeAccent.ID}, wide,
			func(s *shell.Shell, root string) {
				openBoot(s, root)
				if c.ambience == "facets" {
					s.SetLowPoly(true)
					s.SetAmbience(c.ambience)
				} else { // the glass over a stand-in desktop picture, never the machine's own
					shell.WallpaperPath = func() string { return standInWallpaper() }
					s.RefreshWallpaper()
				}
				s.Commands().Run("panel.outline")
				s.Commands().Run("panel.breakpoints")
				s.ShowTerminalDemo(false)
				for range 15 {
					time.Sleep(20 * time.Millisecond)
					drain()
				}
			}})
	}

	// The README's theme gallery (Beta): every theme in its own accent, the workbench as the
	// README's first screenshot shows it, without the desktop picture.
	for _, p := range theme.Palettes {
		scenarios = append(scenarios, scenario{"theme-" + p.ID + "-1440",
			theme.Selection{PaletteID: p.ID, AccentID: theme.ThemeAccent.ID}, wide,
			func(s *shell.Shell, root string) {
				openBoot(s, root)
				s.Commands().Run("panel.outline")
				s.ShowTerminalDemo(false)
				for range 10 {
					time.Sleep(20 * time.Millisecond)
					drain()
				}
			}})
	}

	// The glass over a desktop picture, with a stand-in for the
	// picture: a render never shows the machine's own wallpaper.
	for _, p := range []theme.Palette{sk, ip, theme.CatppuccinMocha} {
		scenarios = append(scenarios, scenario{"glass-wallpaper-" + p.ID + "-1440", theme.Selection{PaletteID: p.ID, AccentID: theme.ThemeAccent.ID}, wide,
			func(s *shell.Shell, root string) {
				shell.WallpaperPath = func() string { return standInWallpaper() }
				s.RefreshWallpaper()
				s.OpenFile(filepath.Join(root, "README.md"))
				s.Commands().Run("panel.breakpoints")
				s.ShowTerminalDemo(false)
				for range 10 {
					time.Sleep(30 * time.Millisecond)
					drain()
				}
			}})
	}

	// The right sidebar with every panel open and no debug session: one
	// Debug in QEMU banner, compact empty states, nothing overlapping.
	for _, p := range []theme.Palette{ip, sk} {
		scenarios = append(scenarios, scenario{"inspector-all-" + p.ID + "-crimson-1440", sel(p, theme.Crimson), wide,
			func(s *shell.Shell, root string) {
				s.OpenFile(filepath.Join(root, "README.md"))
				for _, id := range []string{"localGraph", "backlinks", "breakpoints", "disasm", "watch", "registers", "hex", "map", "stack"} {
					s.Commands().Run("panel." + id)
				}
				for range 10 {
					time.Sleep(20 * time.Millisecond)
					drain()
				}
			}})
	}

	// The sidebars as cards, a menu at the far end of the bar on the same glass as the first,
	// and the setup wizard's tools and install steps.
	for _, p := range []theme.Palette{ip, sk} {
		for _, m := range []string{"File", "Help", "Git"} {
			scenarios = append(scenarios, scenario{"menu-" + strings.ToLower(m) + "-" + p.ID + "-1440", theme.Selection{PaletteID: p.ID, AccentID: theme.ThemeAccent.ID}, wide,
				func(s *shell.Shell, root string) {
					openBoot(s, root)
					s.Commands().Run("view.inspector")
					s.OpenMenu(m)
				}})
		}
		for i, step := range []string{"tools", "install"} {
			scenarios = append(scenarios, scenario{"wizard-" + step + "-" + p.ID + "-1440", theme.Selection{PaletteID: p.ID, AccentID: theme.ThemeAccent.ID}, wide,
				func(s *shell.Shell, root string) { s.OpenSetupWizardAt(2 + i) }})
		}
	}

	// Every kit component in every state, in every theme and accent.
	for _, p := range theme.Palettes {
		for _, a := range theme.HouseAccents {
			scenarios = append(scenarios, scenario{fmt.Sprintf("kit-gallery-%s-%s-1440", p.ID, a.ID), sel(p, a), wide,
				func(s *shell.Shell, _ string) { s.Window().SetContent(kit.NewGallery()) }})
		}
	}

	for _, sc := range scenarios {
		if !slices.ContainsFunc(strings.Split(*only, ","), func(o string) bool { return strings.Contains(sc.name, o) }) {
			continue
		}
		p := filepath.Join(*out, sc.name+".png")
		if err := render(p, root, sc, float32(*scale)); err != nil {
			fail(fmt.Errorf("%s: %w", sc.name, err))
		}
		fmt.Println(p)
	}
}

// gitDemo is a repository with the example's boot sector, changed since it was committed.
func gitDemo() string {
	tmp, err := os.MkdirTemp("", "pyxforge-snapshot-git-")
	if err != nil {
		fail(err)
	}
	dir := filepath.Join(tmp, "boot-sector")
	file := filepath.Join(dir, "boot.asm")
	src, err := examples.BootSector.ReadFile("boot-sector/boot.asm")
	if err != nil {
		fail(err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail(err)
	}
	if err := os.WriteFile(file, src, 0o644); err != nil {
		fail(err)
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "boot.asm"},
		{"-c", "user.name=PyxForge", "-c", "user.email=demo@localhost", "commit", "-q", "--allow-empty", "-m", "Boot sector"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			fail(fmt.Errorf("git %s: %v: %s", args[0], err, out))
		}
	}
	changed := strings.Replace(string(src), "    mov ds, ax\n", "    mov ds, ax\n    mov fs, ax\n    mov gs, ax\n", 1)
	if err := os.WriteFile(file, []byte(changed), 0o644); err != nil {
		fail(err)
	}
	return dir
}

// debugDemo is a folder with a C program to debug.
func debugDemo() string {
	dir := filepath.Join(os.TempDir(), "pyxforge-snapshot-debug", "shapes")
	src := `#include <stdio.h>

struct point { int x, y; };
struct shape { const char *name; struct point at; int sides[4]; };

static int perimeter(struct shape *s, int scale) {
  int total = 0;
  for (int i = 0; i < 4; i++)
    total += s->sides[i] * scale;
  return total;
}

int main(void) {
  struct shape square = {"square", {3, 4}, {5, 5, 5, 5}};
  printf("%s: %d\n", square.name, perimeter(&square, 10));
  return 0;
}
`
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "shapes.c"), []byte(src), 0o644); err != nil {
		fail(err)
	}
	return dir
}

// standInWallpaper writes a stand-in desktop picture once: a pale sky, a warm band and dark
// ground, in large flat shapes the blur softens.
func standInWallpaper() string {
	p := filepath.Join(os.TempDir(), "pyxforge-snapshot-wallpaper.png")
	if _, err := os.Stat(p); err == nil {
		return p
	}
	img := image.NewNRGBA(image.Rect(0, 0, 320, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 320; x++ {
			c := color.NRGBA{R: 96, G: 150, B: 214, A: 255}
			switch {
			case y > 140:
				c = color.NRGBA{R: 38, G: 70, B: 52, A: 255}
			case y > 104 && x < 210:
				c = color.NRGBA{R: 214, G: 130, B: 74, A: 255}
			case x > 230 && y < 60:
				c = color.NRGBA{R: 240, G: 226, B: 180, A: 255}
			}
			img.SetNRGBA(x, y, c)
		}
	}
	f, err := os.Create(p)
	if err != nil {
		return ""
	}
	defer f.Close()
	png.Encode(f, img)
	return p
}

func render(path, root string, sc scenario, scale float32) error {
	if r, ok := scenarioRoots[sc.name]; ok {
		root = r
	}
	shell.WallpaperPath = func() string { return "" } // never this machine's own picture
	a := test.NewApp()
	a.Preferences().SetBool(shell.PrefReduceMotion, true) // surfaces open at once: a render shows them at rest
	defer a.Quit()
	// No toolchain probe, so renders stay deterministic. Background work (a build, QEMU, GDB)
	// posts UI updates to uiQueue, which waitIdle drains on this goroutine: Fyne's test driver
	// would otherwise run them on the posting goroutines, at the same time as each other.
	opts := shell.Options{Editor: true, Dispatch: func(f func()) { uiQueue <- f }} // files open in the editor
	s := shell.NewWithOptions(a, root, opts)
	defer s.StopAll()
	s.SetSelection(sc.sel)
	if c, ok := s.Window().Canvas().(interface{ SetScale(float32) }); ok {
		c.SetScale(scale)
	}
	s.Window().Resize(sc.size)
	if sc.setup != nil {
		sc.setup(s, root)
	}
	drain() // what the app would run on the next pass of its loop: a relayout, a refresh
	// The glass's backdrop is drawn 150 ms after the window settles, on a worker.
	until(s.BackdropDrawn)
	until(s.ArtDrawn)
	drain()
	img := s.Window().Canvas().Capture()
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

var uiQueue = make(chan func(), 4096)

// until runs queued UI work until cond holds, at most 30 s.
func until(cond func() bool) {
	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline) && !cond(); {
		select {
		case f := <-uiQueue:
			f()
		case <-time.After(10 * time.Millisecond):
		}
	}
}

// drain runs the UI work already queued, and what that queues in turn, until nothing more
// arrives for a moment.
func drain() {
	for {
		select {
		case f := <-uiQueue:
			f()
		case <-time.After(50 * time.Millisecond):
			return
		}
	}
}

// waitIdle runs queued UI work until background work a scenario started (a build, a Git
// refresh, a debug session reaching its first stop) has settled.
func waitIdle(s *shell.Shell) {
	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); {
		select {
		case f := <-uiQueue:
			f()
			continue
		case <-time.After(20 * time.Millisecond):
		}
		if s.Idle() {
			return
		}
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "snapshot:", err)
	os.Exit(1)
}
