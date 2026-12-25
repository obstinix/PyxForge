package shell

import (
	"os"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"github.com/obstinix/PyxForge/examples"
	"github.com/obstinix/PyxForge/internal/buildinfo"
	"github.com/obstinix/PyxForge/internal/ui/asciiart"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/marks"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// About, the dialog and the page of Settings: what this build is, what it is made with, who made it
// and to whom the names in it belong. It says what the website's Credits page says.

// thanks is what PyxForge works with, and what for.
var thanks = []struct{ name, page, what string }{
	{"QEMU", "https://www.qemu.org", "The machine it boots."},
	{"GDB", "https://www.sourceware.org/gdb/", "The debugger it steps with."},
	{"NASM", "https://www.nasm.us", "The assembler of its boot sectors."},
	{"Chroma", "https://github.com/alecthomas/chroma", "The lexers that colour the code in its editor."},
	{"creack/pty", "https://github.com/creack/pty", "The pseudo-terminals it opens on Linux."},
	{"Git for Windows", "https://gitforwindows.org", "The Git that comes with its Windows installer."},
}

const (
	aboutMade     = "One native program, written in Go. Its window is drawn with Fyne and OpenGL."
	aboutAuthor   = "https://github.com/obstinix"
	aboutTester   = "https://github.com/t7-rehan"
	aboutTestedBy = ", for software testing and help with the documentation."
	aboutNames    = "Go and its logo are trademarks of Google, and the Fyne logo belongs to the developers of Fyne.io. All other names " +
		"belong to their owners too. PyxForge is not affiliated with any of them."
)

// about shows About as a dialog.
func (s *Shell) about() {
	facts := container.New(layout.NewFormLayout())
	for _, f := range s.buildFacts() {
		facts.Add(kit.NewText(f[0], kit.Body, kit.Tertiary))
		facts.Add(container.New(layout.NewCustomPaddedLayout(0, 0, theme.Space4, 0), kit.NewText(f[1], kit.Mono, kit.Primary)))
	}
	content := container.New(layout.NewCustomPaddedLayout(0, 0, 0, theme.Space3), s.aboutContent(facts)) // clear of the scroll bar
	d := escCustom("About", "Close", container.NewVScroll(content), s.win)
	d.Resize(fyne.NewSize(620, 760))
	s.present(d, d.Hide)
}

// buildFacts is what a report about this build has to say, and the folder that is open.
func (s *Shell) buildFacts() [][2]string {
	info := buildinfo.Read()
	revision := info.ShortRevision()
	if revision == "" {
		revision = "not recorded"
	} else if info.Modified {
		revision += " (modified)"
	}
	facts := [][2]string{{"Version", info.Version}, {"Revision", revision}, {"Go", info.Go}, {"Fyne", info.Fyne},
		{"Platform", info.OS + "/" + info.Arch}}
	if s.root != "" {
		facts = append(facts, [2]string{aboutFolder, s.root})
	}
	return facts
}

// aboutFolder is the one fact that is not the build's: it is shown, and not copied into a report.
const aboutFolder = "Folder"

func (s *Shell) copyBuildFacts() {
	lines := []string{"PyxForge " + buildinfo.Friendly()}
	for _, f := range s.buildFacts() {
		if f[0] != aboutFolder {
			lines = append(lines, f[0]+": "+f[1])
		}
	}
	s.app.Clipboard().SetContent(strings.Join(lines, "\n") + "\n")
	s.flashStatus(notifications.Success, "Build details copied")
}

// aboutContent is About with the build's facts shown as the caller likes.
func (s *Shell) aboutContent(facts fyne.CanvasObject) fyne.CanvasObject {
	rows := func(gap float32, o ...fyne.CanvasObject) *fyne.Container {
		return container.New(layout.NewCustomPaddedVBoxLayout(gap), o...)
	}
	link := func(name, page string) *kit.Link { return kit.NewLink(name, page, func() { s.openURL(page) }) }
	words := func(o ...fyne.CanvasObject) *fyne.Container {
		return container.New(layout.NewCustomPaddedHBoxLayout(0), o...)
	}
	text := func(t string) fyne.CanvasObject { return kit.NewText(t, kit.Body, kit.Primary) }
	para := func(t string, r kit.Role) fyne.CanvasObject { return flushText(kit.NewParagraph(t, r)) }

	moves := func() bool { return s.timersAllowed() && !kit.ReduceMotion() }
	// Each logo in a row of its own, with clear space around it.
	goMark := marks.NewGo(38, marks.Stage{Left: 120, Right: 60})
	fyneMark := marks.NewFyne(56, marks.Stage{Left: 26, Right: 26, Top: 22, Bottom: 22})
	logos := container.New(layout.NewFormLayout())
	for _, m := range []struct {
		mark *marks.Mark
		page string
	}{{goMark, "https://go.dev"}, {fyneMark, "https://fyne.io"}} {
		m.mark.Moves, m.mark.OnTapped = moves, func() { s.openURL(m.page) }
		logos.Add(container.NewCenter(m.mark))
		logos.Add(container.New(layout.NewCustomPaddedLayout(theme.Space3, theme.Space3, theme.Space4, 0),
			container.NewHBox(container.NewCenter(link(strings.TrimPrefix(m.page, "https://"), m.page)))))
	}

	helpers := container.New(layout.NewFormLayout())
	for _, t := range thanks {
		helpers.Add(container.NewHBox(link(t.name, t.page)))
		helpers.Add(container.New(layout.NewCustomPaddedLayout(0, 0, theme.Space4, 0), kit.NewText(t.what, kit.Body, kit.Secondary)))
	}

	copyFacts := kit.NewButton("Copy build details", s.copyBuildFacts)
	copyFacts.Compact = true
	licences := kit.NewButton("Third-party licences", s.openLicences)
	licences.Compact = true
	left := func(o fyne.CanvasObject) fyne.CanvasObject { return container.NewHBox(o) }
	return rows(theme.Space4,
		rows(theme.Space3, s.aboutBlock(), container.NewCenter(container.New(layout.NewCustomPaddedHBoxLayout(theme.Space3),
			brandWord(34), container.NewCenter(kit.NewBadge(buildinfo.Friendly()))))),
		rows(theme.Space4, para(aboutMade, kit.Primary), left(logos)),
		kit.NewRule(false),
		rows(theme.Space3, facts, left(copyFacts)),
		kit.NewRule(false),
		rows(theme.Space2, kit.Title("With thanks to"), helpers),
		kit.NewRule(false),
		rows(theme.Space2, words(text("Made by "), link("obstinix", aboutAuthor), text(".")),
			words(text("Special thanks: "), link("t7-rehan", aboutTester), text(aboutTestedBy))),
		kit.NewRule(false),
		rows(theme.Space3, text("Apache License 2.0"), para(aboutNames, kit.Secondary), left(licences)))
}

// aboutBlock is the logo's block in characters, printed with the example's own source: it turns once
// when it is shown, and again at a click. With ASCII artwork off it is the mark.
func (s *Shell) aboutBlock() fyne.CanvasObject {
	if !ASCIIArt(s.app) {
		return container.NewCenter(brandMark(120))
	}
	src, _ := examples.BootSector.ReadFile(exampleID + "/" + exampleFile)
	b := asciiart.NewBlock(200, 170, string(src))
	b.Dispatch, b.OnShown = s.dispatch, true
	b.Moves = func() bool { return s.timersAllowed() && !kit.ReduceMotion() }
	return container.NewCenter(b)
}

// openLicences opens the licences of what PyxForge includes: the notices that its packages carry, or
// in a source checkout the list they are made from.
func (s *Shell) openLicences() {
	if p := licencesPath(); p != "" {
		s.leaveDialog()
		s.OpenFile(p)
		return
	}
	s.Notify(notifications.Warning, "The licences are not here", "PyxForge's packages carry them beside the program; this copy has none. They are also in the repository, in docs/THIRD_PARTY.md.")
}

func licencesPath() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	dir := filepath.Dir(exe)
	for _, p := range []string{filepath.Join(dir, "THIRD-PARTY-NOTICES.txt"),
		filepath.Join(dir, "..", "share", "doc", "pyxforge", "copyright"), "/usr/share/doc/pyxforge/copyright"} {
		if fileExists(p) {
			return p
		}
	}
	return inCheckout("docs/THIRD_PARTY.md")
}

// leaveDialog closes the dialog in front, or Settings: a document that was opened from it would come up
// behind it.
func (s *Shell) leaveDialog() {
	if n := len(s.modals); n > 0 {
		s.modals[n-1].hide()
	}
}
