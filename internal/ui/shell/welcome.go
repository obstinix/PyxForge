package shell

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/buildinfo"
	"github.com/obstinix/PyxForge/internal/ui/brand"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

const prefWelcome = "welcome.showOnStartup"

func (s *Shell) showWelcome() {
	if s.welcome == nil {
		s.welcome = container.NewTabItem("Welcome", s.welcomeView())
		s.editors.Append(s.welcome)
	}
	s.refreshWelcomeRecent()
	s.showTab(s.welcome)
	s.syncEditor()
}

// welcomeView is the Welcome page: what to start with and its keys beside the projects opened
// before, which is what most visits are for.
func (s *Shell) welcomeView() fyne.CanvasObject {
	title := container.NewHBox(s.brandRow(48, theme.TextDisplay, true))
	if c := buildinfo.Channel(buildinfo.Version); c != "" {
		title.Add(container.NewCenter(welcomeChip(c, kit.Accent)))
	}
	about := kit.NewText("Edit, build, boot in QEMU and debug with GDB, in one window.", kit.Body, kit.Secondary)
	about.TextSize = theme.TextLarge

	row := func(icon icons.Name, title, command string, run func()) *welcomeRow {
		return newWelcomeRow(&welcomeRow{icon: icon, title: title, keys: s.keyLabel(command), run: run})
	}
	first := row(icons.FolderOpen, "Open Folder…", "file.openFolder", s.openFolder)
	first.primary = true
	start := welcomeSection("Start", container.New(layout.NewCustomPaddedVBoxLayout(theme.Space1/2),
		first,
		row(icons.Layers, "New Project…", "file.newProject", s.newProject),
		row(icons.GitFork, "Clone Repository…", "git.clone", s.cloneRepository),
		row(icons.File, "Open File…", "file.open", s.openFileDialog),
		row(icons.Plus, "New File", "file.new", s.newUntitled),
		row(icons.Command, "All Commands", "view.commands", s.ShowCommands)))
	s.welcomeRecent = container.New(layout.NewCustomPaddedVBoxLayout(theme.Space1 / 2))
	recent := welcomeSection("Recent projects", s.welcomeRecent)

	help := container.NewHBox(
		welcomeAction(icons.Hammer, "Set Up Tools", func() { s.cmds.Run("help.setup") }),
		welcomeAction(icons.Palette, "Themes and Settings", s.OpenSettings),
		welcomeAction(icons.Command, "Keyboard Shortcuts", func() { s.OpenSettingsAt("hotkeys") }),
		welcomeAction(icons.BookOpen, "Documentation", func() { s.cmds.Run("help.docs") }))
	if s.root != "" {
		help.Add(welcomeAction(icons.X, "Close Workspace", s.closeWorkspace))
	}
	check := widget.NewCheck("Show this page on start-up", func(on bool) { s.app.Preferences().SetBool(prefWelcome, on) })
	check.Checked = s.app.Preferences().BoolWithFallback(prefWelcome, true)
	version := kit.NewText(buildinfo.Version, kit.Body, kit.Tertiary)
	version.TextSize = theme.TextSmall

	edge := func(o fyne.CanvasObject) fyne.CanvasObject { // a ghost button's icon and a check's box on the column's edge
		return container.New(layout.NewCustomPaddedLayout(0, 0, -theme.Space2, 0), o)
	}
	body := container.New(layout.NewCustomPaddedVBoxLayout(0),
		title, container.New(layout.NewCustomPaddedLayout(theme.Space1, 0, 0, 0), about),
		container.New(layout.NewCustomPaddedLayout(theme.Space6+theme.Space3, theme.Space6, 0, 0), container.New(&welcomeColumns{}, start, recent)),
		kit.NewRule(false),
		container.New(layout.NewCustomPaddedLayout(theme.Space3, 0, 0, 0), edge(container.NewHScroll(help))),
		container.New(layout.NewCustomPaddedLayout(theme.Space1, 0, 0, 0), container.NewBorder(nil, nil, edge(check), version)))
	s.welcomeScroll = container.NewVScroll(container.New(&welcomeLayout{}, body))
	return s.welcomeScroll
}

// welcomeSection is a titled list of the page.
func welcomeSection(title string, rows fyne.CanvasObject) fyne.CanvasObject {
	t := kit.NewText(title, kit.Strong, kit.Primary)
	t.TextSize = theme.TextLarge
	return container.NewVBox(container.New(layout.NewCustomPaddedLayout(0, theme.Space1, 0, 0), t), rows)
}

// welcomeAction is a compact action at the page's foot: an icon and a name, as a ghost button.
func welcomeAction(icon icons.Name, label string, run func()) fyne.CanvasObject {
	b := kit.NewButtonWithIcon(label, icon, run)
	b.Variant = kit.ButtonGhost
	return b
}

// keyLabel is a command's key as the keymap shows it, or "" when it has none.
func (s *Shell) keyLabel(id string) string {
	if c, ok := s.cmds.Get(id); ok {
		return c.Keys
	}
	return ""
}

func (s *Shell) refreshWelcomeRecent() {
	if s.welcomeRecent == nil {
		return
	}
	s.welcomeRecent.RemoveAll()
	paths := s.welcomeFolders()
	if len(paths) == 0 {
		note := kit.NewNote("No recent projects. Folders you open are listed here. You can also drop one on this window.")
		note.Wrapping = fyne.TextWrapWord
		s.welcomeRecent.Add(note)
		s.relayoutWelcome()
		return
	}
	for _, path := range paths {
		s.welcomeRecent.Add(s.recentRow(path))
	}
	s.relayoutWelcome()
}

// relayoutWelcome lays the page out again for a recent list of a new length: the list sits in a
// layout that sizes the page from its contents only when it is laid out.
func (s *Shell) relayoutWelcome() {
	if s.welcomeScroll != nil {
		s.welcomeScroll.Content.Refresh()
		s.welcomeScroll.Refresh()
	}
}

// welcomeWidth is the page's widest.
const welcomeWidth float32 = 820

// These layouts affect only the Welcome tab. Scrolling keeps ten recent projects usable
// in a short editor; the two lists stack when the editor is narrow.
type welcomeLayout struct{}

func (*welcomeLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	w := max(float32(0), min(welcomeWidth, size.Width-2*theme.Space6))
	o := objects[0]
	o.Resize(fyne.NewSize(w, o.MinSize().Height))
	h := o.MinSize().Height
	o.Resize(fyne.NewSize(w, h))
	o.Move(fyne.NewPos((size.Width-w)/2, max(theme.Space6, (size.Height-h)*0.42))) // a little above the middle, where it looks centred
}
func (*welcomeLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, objects[0].MinSize().Height+2*theme.Space6)
}

// welcomeColumns puts the two lists side by side, the second the wider, or stacks them when the page is
// narrower than 600 points.
type welcomeColumns struct{ width float32 } // the width it was last laid out at

func (l *welcomeColumns) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	l.width = size.Width
	if l.stacked() {
		y := theme.Space4
		for _, o := range objects {
			o.Move(fyne.NewPos(0, y))
			o.Resize(fyne.NewSize(size.Width, o.MinSize().Height))
			y += o.MinSize().Height + theme.Space4
		}
		return
	}
	gap := 2 * theme.Space6
	first := (size.Width - gap) * 0.42
	objects[0].Move(fyne.NewPos(0, 0))
	objects[0].Resize(fyne.NewSize(first, objects[0].MinSize().Height))
	objects[1].Move(fyne.NewPos(first+gap, 0))
	objects[1].Resize(fyne.NewSize(size.Width-gap-first, objects[1].MinSize().Height))
}

func (l *welcomeColumns) stacked() bool { return l.width < 600 }

// MinSize is the stacked height until the first layout says the columns fit side by side, so
// a first pass at a narrow width never overlaps; after that, the taller column's.
func (l *welcomeColumns) MinSize(objects []fyne.CanvasObject) fyne.Size {
	a, b := objects[0].MinSize().Height, objects[1].MinSize().Height
	if l.stacked() {
		return fyne.NewSize(0, a+b+3*theme.Space4)
	}
	return fyne.NewSize(0, max(a, b))
}

// brandRow is PyxForge's mark beside its name, as the logo has them: the mark for the theme's
// polarity, redrawn when the theme changes, and the name in the interface's own semibold.
func (s *Shell) brandRow(markSide, textSize float32, follow bool) fyne.CanvasObject {
	mark := canvas.NewImageFromResource(brand.Mark(theme.Current().Polarity == theme.Light))
	mark.FillMode = canvas.ImageFillContain
	mark.SetMinSize(fyne.NewSize(markSide, markSide))
	if follow { // the Welcome page, which stays open; a dialog is drawn anew each time
		if s.welcomeMark == nil { // one hook for the window, whichever Welcome page is current
			s.onWindowAppearance(func() {
				s.welcomeMark.Resource = brand.Mark(theme.Current().Polarity == theme.Light)
				s.welcomeMark.Refresh()
			})
		}
		s.welcomeMark = mark
	}
	name := kit.NewText("PyxForge", kit.Heading, kit.Primary)
	name.TextSize = textSize
	return container.NewHBox(mark, container.NewCenter(name))
}
