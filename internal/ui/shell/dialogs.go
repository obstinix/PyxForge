package shell

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/examples"
	"github.com/obstinix/PyxForge/internal/buildinfo"
	"github.com/obstinix/PyxForge/internal/ui/asciiart"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// about shows real build facts: version, toolchain, toolkit, license, workspace.
func (s *Shell) about() {
	info := buildinfo.Read()
	revision := info.ShortRevision()
	if revision == "" {
		revision = "not recorded"
	} else if info.Modified {
		revision += " (modified)"
	}
	name := container.New(layout.NewCustomPaddedVBoxLayout(theme.Space3), s.aboutBlock(),
		container.NewCenter(container.New(layout.NewCustomPaddedHBoxLayout(theme.Space3), brandWord(36), container.NewCenter(kit.NewBadge(buildinfo.Friendly())))))
	facts := container.New(layout.NewFormLayout())
	for _, row := range [][2]string{
		{"Version", info.Version},
		{"Revision", revision},
		{"Go", info.Go},
		{"Fyne", info.Fyne},
		{"Platform", info.OS + "/" + info.Arch},
		{"License", "Apache-2.0"},
		{"Workspace", s.root},
	} {
		facts.Add(kit.NewText(row[0], kit.Body, kit.Tertiary))
		facts.Add(container.New(layout.NewCustomPaddedLayout(0, 0, theme.Space3, 0), kit.NewText(row[1], kit.Mono, kit.Primary)))
	}
	content := container.NewVBox(name,
		kit.NewText("A native development environment for low-level work.", kit.Body, kit.Primary),
		kit.NewText("An editor, a terminal, builds, Git, and debugging with QEMU and GDB, in one program that works offline.", kit.Body, kit.Secondary),
		widget.NewSeparator(), facts)
	d := escCustom("About", "Close", content, s.win)
	s.present(d, d.Hide)
}

// aboutBlock is the logo's block in characters, printed with the example's own source: it turns once
// when it is shown, and again at a click. With ASCII artwork off it is the mark.
func (s *Shell) aboutBlock() fyne.CanvasObject {
	if !ASCIIArt(s.app) {
		return container.NewCenter(brandMark(120))
	}
	src, _ := examples.BootSector.ReadFile(exampleID + "/" + exampleFile)
	b := asciiart.NewBlock(230, 196, string(src))
	b.Dispatch, b.OnShown = s.dispatch, true
	b.Moves = func() bool { return s.timersAllowed() && !kit.ReduceMotion() }
	return container.NewCenter(b)
}

// confirmReset returns appearance to the defaults after asking.
func (s *Shell) confirmReset() {
	reset := func() {
		s.SetSelection(theme.Default)
		s.Notify(notifications.Success, "Appearance reset", s.themeLabel())
	}
	d := escConfirm("Reset appearance",
		"Return to "+theme.Pyxis.Name+", the theme a new PyxForge starts in, with its own accent?",
		func(ok bool) {
			if ok {
				reset()
			}
		}, s.win)
	s.present(d, func() { d.Hide(); reset() })
}
