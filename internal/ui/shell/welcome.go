package shell

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/buildinfo"
	"github.com/obstinix/PyxForge/internal/ui/brand"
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

func welcomeLink(label string, run func()) *widget.Hyperlink {
	link := widget.NewHyperlink(label, nil)
	link.OnTapped = run
	return link
}

func (s *Shell) welcomeView() fyne.CanvasObject {
	title := s.brandRow(52, theme.TextDisplay, true)
	subtitle := kit.NewText("Write, run and ship code in one place", kit.Body, kit.Secondary)
	start := container.NewVBox(kit.Title("Start"),
		welcomeLink("New File", s.newUntitled),
		welcomeLink("Open File", s.openFileDialog),
		welcomeLink("Open Folder", s.openFolder),
		welcomeLink("New Project", s.newProject),
		welcomeLink("Clone Git Repository", s.cloneRepository))
	guide := container.NewVBox(kit.Title("Get Going"),
		welcomeLink("Find Any Command (Ctrl+Shift+P)", s.ShowCommands),
		welcomeLink("Set Up Languages and Tools", func() { s.cmds.Run("tools.dependencies") }),
		welcomeLink("Themes, Fonts and Settings", s.OpenSettings),
		welcomeLink("Documentation", func() { s.openURL("https://github.com/obstinix/PyxForge/tree/main/docs") }))
	s.welcomeRecent = container.NewVBox()
	check := widget.NewCheck("Show Welcome Page on Startup", func(on bool) { s.app.Preferences().SetBool(prefWelcome, on) })
	check.Checked = s.app.Preferences().BoolWithFallback(prefWelcome, true)
	body := container.NewVBox(title, subtitle,
		container.New(&welcomeColumns{}, start, guide),
		kit.Title("Recent Projects"), s.welcomeRecent, check)
	if s.root != "" {
		body.Add(welcomeLink("Close Workspace", s.closeWorkspace))
	}
	footer := kit.NewText("PyxForge "+buildinfo.Version+" · works offline · drop a folder here to open it", kit.Body, kit.Tertiary)
	footer.TextSize = theme.TextSmall
	body.Add(container.NewPadded(footer))
	s.welcomeScroll = container.NewVScroll(container.New(&welcomeLayout{}, body))
	return s.welcomeScroll
}

func (s *Shell) refreshWelcomeRecent() {
	if s.welcomeRecent == nil {
		return
	}
	s.welcomeRecent.RemoveAll()
	paths := s.welcomeFolders()
	if len(paths) == 0 {
		s.welcomeRecent.Add(kit.NewText("No recent projects. Open a folder, or drop one on this window.", kit.Body, kit.Secondary))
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

// These layouts affect only the Welcome tab. Scrolling keeps ten recent projects usable
// in a short editor; the two action groups stack when the editor is narrow.
type welcomeLayout struct{}

func (*welcomeLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	w := max(float32(0), min(float32(640), size.Width-2*theme.Space4))
	o := objects[0]
	o.Resize(fyne.NewSize(w, o.MinSize().Height))
	h := o.MinSize().Height
	o.Resize(fyne.NewSize(w, h))
	o.Move(fyne.NewPos((size.Width-w)/2, max(theme.Space4, (size.Height-h)/2)))
}
func (*welcomeLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, objects[0].MinSize().Height+2*theme.Space4)
}

// welcomeColumns puts the two link groups side by side, or stacks them under 480 points.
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
	w := (size.Width - theme.Space4) / 2
	for i, o := range objects {
		o.Move(fyne.NewPos(float32(i)*(w+theme.Space4), theme.Space4))
		o.Resize(fyne.NewSize(w, o.MinSize().Height))
	}
}

func (l *welcomeColumns) stacked() bool { return l.width < 480 }

// MinSize is the stacked height until the first layout says the columns fit side by side, so
// a first pass at a narrow width never overlaps; after that, the taller column's.
func (l *welcomeColumns) MinSize(objects []fyne.CanvasObject) fyne.Size {
	a, b := objects[0].MinSize().Height, objects[1].MinSize().Height
	if l.stacked() {
		return fyne.NewSize(0, a+b+3*theme.Space4)
	}
	return fyne.NewSize(0, max(a, b)+2*theme.Space4)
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
