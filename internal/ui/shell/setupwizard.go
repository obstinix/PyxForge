package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/buildinfo"
	"github.com/obstinix/PyxForge/internal/managed"
	"github.com/obstinix/PyxForge/internal/toolchain"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// The setup wizard (Help > Setup Wizard…, and once on the first start) walks someone new
// through what PyxForge needs on this computer: what they will build, which of its tools are
// here, installing the missing ones PyxForge manages (internal/managed: pinned, checked
// downloads into PyxForge's own folder), and a first project. Every step acts on the real
// state: the tool check, the Dependency Manager's installs, the New Project presets. Skipping
// it leaves everything working; nothing is installed unless asked.

const (
	prefSetupDone    = "setup.wizardDone"
	prefSetupProfile = "setup.profile"
)

// devProfile is a kind of work, and the tools it uses (toolchain IDs).
type devProfile struct {
	id, name, about string
	tools           []string
}

var devProfiles = []devProfile{
	{"systems", "Systems and OS development", "C, C++ and assembly; boot sectors and kernels in QEMU, debugged with GDB",
		[]string{"cc", "cxx", "ld", "nasm", "make", "gdb", "objdump", "qemu-x86_64", "qemu-img", "git", "clangd", "asm-lsp"}},
	{"rust", "Rust", "Cargo projects, debugged with GDB",
		[]string{"cargo", "rustc", "gdb", "git", "rust-analyzer"}},
	{"go", "Go", "Go modules, debugged with Delve",
		[]string{"go", "git", "gopls"}},
	{"python", "Python", "Scripts and packages, debugged with pdb",
		[]string{"python", "git", "pyright"}},
	{"java", "Java", "Java programs, debugged with jdb",
		[]string{"java", "git", "jdtls"}},
	{"web", "JavaScript and TypeScript", "Node.js programs, debugged with node inspect",
		[]string{"node", "git", "typescript-language-server"}},
	{"general", "General", "Editing, the terminal and Git",
		[]string{"git"}},
}

func profileByID(id string) devProfile {
	for _, p := range devProfiles {
		if p.id == id {
			return p
		}
	}
	return devProfiles[0]
}

type setupWizard struct {
	s       *Shell
	d       dialog.Dialog
	step    int
	title   *kit.Text
	count   *kit.Note
	body    *fyne.Container
	back    *kit.Button
	next    *kit.Button
	profile devProfile
	picks   map[string]bool // managed packages chosen to install, by ID
	touched bool            // the user changed the picks: profile changes no longer reset them
	main    bool            // the step on view has a main button of its own
	aside   bool            // hidden while an install runs in the terminal
	scroll  *container.Scroll
}

var setupSteps = []string{"Welcome", "What you will build", "Your tools", "Install", "First project"}

// openSetupWizard shows the wizard, from its first step, or where it was when it stepped aside
// for an install.
func (s *Shell) openSetupWizard() {
	if s.setup != nil {
		s.setup.comeBack()
		return
	}
	w := &setupWizard{s: s, picks: map[string]bool{},
		profile: profileByID(s.app.Preferences().StringWithFallback(prefSetupProfile, "systems"))}
	s.setup = w
	w.title = kit.NewText("", kit.Heading, kit.Primary)
	w.count = kit.NewNote("").Align(fyne.TextAlignTrailing)
	w.body = container.NewStack()
	w.back = kit.NewButton("Back", func() { w.go_(w.step - 1) })
	w.next = kit.NewButton("Next", func() { w.go_(w.step + 1) })
	w.next.Variant = kit.ButtonCTA
	skip := kit.NewButton("Skip setup", w.finish)
	// The steps keep one width: long lines wrap or shorten instead of widening the dialog,
	// which moved its buttons from step to step.
	scroll := container.NewVScroll(container.New(&wizardWidth{w: wizardBodyWidth}, w.body))
	scroll.SetMinSize(fyne.NewSize(wizardBodyWidth, 400))
	w.scroll = scroll
	head := container.NewVBox(container.NewBorder(nil, nil, container.NewCenter(w.title), nil,
		container.New(layout.NewCustomPaddedLayout(0, 0, 0, -textPad), w.count)), kit.NewRule(false))
	foot := container.NewVBox(kit.NewRule(false), container.NewHBox(skip, layout.NewSpacer(), w.back, w.next))
	// The scroll starts left of the text, so that it does not cut the ring round a radio button.
	content := container.NewBorder(head, foot, nil, nil, container.New(layout.NewCustomPaddedLayout(0, 0, -textPad, 0), scroll))
	w.d = newPyxDialog("Set up PyxForge", content, s.win)
	w.d.Resize(fyne.NewSize(760, 560))
	w.show()
	w.render()
}

// OpenSetupWizardAt opens the setup wizard at step i (0 is Welcome).
func (s *Shell) OpenSetupWizardAt(i int) {
	s.openSetupWizard()
	s.setup.go_(i)
}

// show puts the wizard on screen.
func (w *setupWizard) show() {
	s := w.s
	s.presentWithClosed(w.d, func() { w.go_(w.step + 1) }, func() {
		if w.aside {
			return // stepped aside for an install: it comes back
		}
		s.app.Preferences().SetBool(prefSetupDone, true) // closed is dismissed: not again at start-up
		if s.setup == w {
			s.setup = nil
		}
	})
	s.lastDialog = w.d
}

// go_ moves to step i; past the last step it finishes.
func (w *setupWizard) go_(i int) {
	if i >= len(setupSteps) {
		w.finish()
		return
	}
	w.step = max(i, 0)
	w.render()
	w.scroll.ScrollToTop() // a new step starts at its top, not where the last one was scrolled
}

// wizardBodyWidth is the width of the wizard's steps, and tickText where the text of a flush check box
// starts.
const (
	wizardBodyWidth = 680
	tickText        = 20
)

// wizardWidth lays its one object out at the width the wizard has, and asks no more than that:
// the steps' long lines shorten or wrap rather than widen the dialog.
type wizardWidth struct{ w float32 }

func (l *wizardWidth) Layout(objs []fyne.CanvasObject, s fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(fyne.NewSize(s.Width, objs[0].MinSize().Height))
}

func (l *wizardWidth) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(l.w, objs[0].MinSize().Height)
}

// finish records that setup was done (or skipped) and closes the wizard.
func (w *setupWizard) finish() {
	p := w.s.app.Preferences()
	p.SetBool(prefSetupDone, true)
	p.SetBool(prefSetupOffered, true) // the Dependency Manager is not offered on top of it
	w.aside = false
	w.d.Hide()
}

// render draws the current step; it runs again when the tool check or an install moves on.
func (w *setupWizard) render() {
	w.title.SetText(setupSteps[w.step])
	w.count.SetText(fmt.Sprintf("Step %d of %d", w.step+1, len(setupSteps)))
	w.back.Allow(w.step > 0, "This is the first step")
	w.next.SetText("Next")
	if w.step == len(setupSteps)-1 {
		w.next.SetText("Finish")
	}
	w.main = false
	var c fyne.CanvasObject
	switch w.step {
	case 0:
		c = w.welcome()
	case 1:
		c = w.profiles()
	case 2:
		c = w.tools()
	case 3:
		c = w.install()
	default:
		c = w.project()
	}
	// One main button on a step: its own when it has one, else the one that goes on.
	w.next.Variant = kit.ButtonCTA
	if w.main {
		w.next.Variant = kit.ButtonDefault
	}
	w.next.Refresh()
	w.body.Objects = []fyne.CanvasObject{container.New(layout.NewCustomPaddedLayout(theme.Space4, theme.Space2, textPad, theme.Space2), c)}
	w.body.Refresh()
}

// wizardRows are the parts of a step, one below the other, all from the edge its rules and buttons
// start at.
func wizardRows(o ...fyne.CanvasObject) *fyne.Container {
	return container.New(layout.NewCustomPaddedVBoxLayout(theme.Space3), o...)
}

// wizardFact is a value in the welcome step, shortened with an ellipsis when it is long.
func wizardFact(p string) fyne.CanvasObject {
	l := widget.NewLabel(p)
	l.TextStyle = fyne.TextStyle{Monospace: true}
	l.Truncation = fyne.TextTruncateEllipsis
	return l
}

// wizardChecking is a step that waits for the tool check: what it is doing, over a thin bar.
func wizardChecking() fyne.CanvasObject {
	return wizardRows(para("Checking which tools are on this computer…", kit.Secondary),
		container.New(thinBar{}, widget.NewProgressBarInfinite()))
}

// thinBar draws a progress bar 4 points tall; Fyne's is as tall as a button.
type thinBar struct{}

func (thinBar) Layout(objs []fyne.CanvasObject, s fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(s)
}

func (thinBar) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, theme.Space1) }

func para(text string, role kit.Role) fyne.CanvasObject {
	return flushText(kit.NewParagraph(text, role))
}

func (w *setupWizard) welcome() fyne.CanvasObject {
	settings, _ := os.UserConfigDir()
	toolsDir := "your package manager's folders"
	if m, err := w.s.toolchainManager(); err == nil && len(managed.ForPlatform()) > 0 {
		toolsDir = m.Root
	}
	facts := container.New(layout.NewFormLayout(),
		kit.NewNote("PyxForge"), wizardFact(buildinfo.Version),
		kit.NewNote("System"), wizardFact(runtime.GOOS+" "+runtime.GOARCH),
		kit.NewNote("Settings"), wizardFact(filepath.Join(settings, "PyxForge")),
		kit.NewNote("Toolchains"), wizardFact(toolsDir),
	)
	return wizardRows(
		para("PyxForge edits, builds, runs and debugs your code in one window. Its editor and terminal need nothing else; compilers, debuggers, QEMU and language servers each add a feature when they are installed.", kit.Primary),
		para("This takes a minute: say what you will build, see which tools are already here, install the missing ones PyxForge can manage, and open a first project. Nothing is downloaded unless you choose it, and nothing outside PyxForge's own folder changes.", kit.Secondary),
		kit.NewRule(false), container.New(layout.NewCustomPaddedLayout(-textPad, 0, -textPad, 0), facts))
}

func (w *setupWizard) profiles() fyne.CanvasObject {
	var names []string
	for _, p := range devProfiles {
		names = append(names, p.name)
	}
	about := kit.NewParagraph(w.profile.about, kit.Secondary)
	r := widget.NewRadioGroup(names, nil)
	r.Required = true
	r.SetSelected(w.profile.name)
	r.OnChanged = func(name string) {
		for _, p := range devProfiles {
			if p.name == name && p.id != w.profile.id {
				w.profile = p
				w.s.app.Preferences().SetString(prefSetupProfile, p.id)
				if !w.touched {
					clear(w.picks) // the next step suggests again for this profile
				}
				about.Segments[0].(*widget.TextSegment).Text = p.about
				about.Refresh()
			}
		}
	}
	return wizardRows(
		para("Choose the work you do most. It decides which tools the next steps check and suggest; you can install anything else later from Run > Dependency manager…", kit.Secondary),
		container.New(layout.NewCustomPaddedLayout(0, 0, 2-textPad, 0), r), flushText(about))
}

// wanted are the profile's tools as the last check found them.
func (w *setupWizard) wanted() []toolchain.Status {
	var out []toolchain.Status
	for _, id := range w.profile.tools {
		if st, ok := toolchain.ByID(w.s.tools, id); ok {
			out = append(out, st)
		}
	}
	return out
}

func (w *setupWizard) tools() fyne.CanvasObject {
	if len(w.s.tools) == 0 {
		return wizardChecking()
	}
	box := wizardRows(para("What "+w.profile.name+" uses, as PyxForge finds it now. What is missing can be installed from here; PyxForge keeps what it installs in its own folder and does not change your PATH. Run > Doctor… shows every tool and lets you point at one by hand.", kit.Secondary))
	offered := map[string]bool{} // toolchains whose Install is already on the page
	found := 0
	for _, st := range w.wanted() {
		if st.Found() {
			found++
		}
		box.Add(w.toolRow(st, offered))
	}
	head := kit.NewText(fmt.Sprintf("%d of %d found", found, len(w.wanted())), kit.Label, kit.Secondary)
	again := kit.NewButton("Check again", func() { w.s.checkTools(false) })
	again.Variant = kit.ButtonGhost
	box.Objects = slices.Insert(box.Objects, 1, fyne.CanvasObject(container.NewBorder(nil, nil, head, again)))
	return box
}

// candidates are the packages PyxForge manages that provide a missing tool of the profile, and
// whether each is installed.
func (w *setupWizard) candidates() []managed.Package {
	var out []managed.Package
	for _, p := range managed.ForPlatform() {
		for _, st := range w.wanted() {
			if !st.Found() && slices.Contains(p.Provides, st.Tool.ID) {
				out = append(out, p)
				break
			}
		}
	}
	return out
}

func (w *setupWizard) install() fyne.CanvasObject {
	s := w.s
	if len(s.tools) == 0 {
		return wizardChecking()
	}
	box := wizardRows()
	offered := map[string]bool{} // toolchains whose Install is already on the page
	cands := w.candidates()
	m, merr := s.toolchainManager()
	if len(cands) > 0 && merr == nil {
		box.Add(para("PyxForge can install these into its own folder, each pinned to a version and checked against its published SHA-256. Your PATH and your own installations are not changed.", kit.Secondary))
		if len(w.picks) == 0 {
			for _, p := range cands {
				w.picks[p.ID] = m.Status(p).State != managed.Installed
			}
		}
		var total int64
		for _, p := range cands {
			p := p
			st := m.Status(p)
			busy := s.depInstalls[p.ID]
			label := fmt.Sprintf("%s %s (%.0f MB)", p.Name, p.Version, float64(p.Size)/1e6)
			var row fyne.CanvasObject
			switch {
			case busy != nil:
				bar := widget.NewProgressBar()
				if busy.last.Total > 0 {
					bar.SetValue(float64(busy.last.Done) / float64(busy.last.Total))
				}
				phase := "Starting"
				if busy.last.Phase != "" {
					phase = busy.last.Phase
				}
				row = container.NewVBox(kit.NewText(label, kit.Strong, kit.Primary),
					container.NewBorder(nil, nil, nil, container.NewHBox(kit.NewText(phase+"…", kit.Body, kit.Secondary),
						kit.NewButton("Cancel", busy.cancel)), bar))
			case st.State == managed.Installed || st.State == managed.External:
				row = container.NewHBox(kit.NewIcon(icons.CircleCheck, kit.Success), kit.NewText(label+" · installed", kit.Body, kit.Primary))
			default:
				c := widget.NewCheck(label, func(on bool) { w.picks[p.ID] = on; w.touched = true })
				c.SetChecked(w.picks[p.ID])
				row = container.New(layout.NewCustomPaddedVBoxLayout(0), flushCheck(c), container.New(layout.NewCustomPaddedLayout(0, 0, tickText, 0), para(p.About, kit.Tertiary)))
				if w.picks[p.ID] {
					total += p.Size
				}
			}
			box.Add(row)
		}
		start := kit.NewButton("Install selected", func() {
			for _, p := range cands {
				if w.picks[p.ID] && s.depInstalls[p.ID] == nil && m.Status(p).State != managed.Installed {
					s.installToolchain(p)
				}
			}
			w.render()
		})
		start.Variant = kit.ButtonCTA
		w.main = total > 0
		start.Allow(total > 0, "Tick what to install first")
		box.Add(container.NewHBox(start, kit.NewText(fmt.Sprintf("%.0f MB to download", float64(total)/1e6), kit.Body, kit.Tertiary)))
		box.Add(para("Installs go on in the background; you can carry on and finish setup meanwhile.", kit.Tertiary))
	}
	// The other missing tools: installed by their own installer in the terminal, or how to get them.
	var rest []toolchain.Status
	for _, st := range w.wanted() {
		if st.Found() || slices.ContainsFunc(cands, func(p managed.Package) bool { return slices.Contains(p.Provides, st.Tool.ID) }) {
			continue
		}
		rest = append(rest, st)
	}
	if len(rest) > 0 {
		if len(box.Objects) > 0 {
			box.Add(kit.NewRule(false))
		}
		box.Add(para("These come from their own installers. “Install” runs the command shown in a terminal of its own, where you can answer its questions; the tools are checked again when it ends.", kit.Secondary))
		for _, st := range rest {
			box.Add(w.toolRow(st, offered))
		}
	}
	if len(box.Objects) == 0 {
		box.Add(container.NewHBox(kit.NewIcon(icons.CircleCheck, kit.Success),
			kit.NewText("Everything "+w.profile.name+" uses is already here.", kit.Strong, kit.Primary)))
	}
	if more := w.others(); len(more) > 0 {
		box.Add(kit.NewRule(false))
		box.Add(kit.Title("For other work"))
		box.Add(para("Missing tools the other kinds of work use, that PyxForge can install for you.", kit.Tertiary))
		for _, st := range more {
			box.Add(w.toolRow(st, offered))
		}
	}
	again := kit.NewButton("Check again", func() { s.checkTools(false) })
	again.Variant = kit.ButtonGhost
	box.Add(container.NewHBox(again))
	return box
}

func (w *setupWizard) project() fyne.CanvasObject {
	s := w.s
	open := kit.NewButton("Open folder…", func() { w.finish(); s.openFolder() })
	create := kit.NewButton("New project…", func() { w.finish(); s.newProject() })
	create.Variant = kit.ButtonCTA
	w.main = true
	return wizardRows(
		para("Open the folder you work in, or start a project from a preset: an empty folder, a boot sector that builds and boots in QEMU, or a C program. Each comes with a pyxforge.toml that builds as it is.", kit.Secondary),
		container.NewHBox(create, open),
		para("Or press “Finish” and open one later from the File menu. Help > Setup wizard… brings this back any time.", kit.Tertiary))
}
