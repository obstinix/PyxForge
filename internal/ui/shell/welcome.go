package shell

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/buildinfo"
	"github.com/obstinix/PyxForge/internal/ui/ambience"
	"github.com/obstinix/PyxForge/internal/ui/asciiart"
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
// before, which is what most visits are for, on one glass card. The compass fills the page behind
// it, in characters, strongest at the right and at the foot, where the card is not.
func (s *Shell) welcomeView() fyne.CanvasObject {
	about := kit.NewText("Edit, build, boot in QEMU and debug with GDB, in one window.", kit.Body, kit.Primary)
	about.TextSize = theme.TextLarge
	news := kit.NewButton("What's new in "+buildinfo.Number(), s.openChangelog)
	news.Variant, news.Compact = kit.ButtonGhost, true
	name := container.New(layout.NewCustomPaddedHBoxLayout(theme.Space3), brandMark(56), brandWord(44),
		container.NewCenter(kit.NewBadge(buildinfo.Friendly())), container.NewCenter(news))
	s.welcomeHead = container.New(layout.NewCustomPaddedVBoxLayout(theme.Space2), name, about)

	row := func(icon icons.Name, title, command string, run func()) *welcomeRow {
		return newWelcomeRow(&welcomeRow{icon: icon, title: title, keys: s.keyLabel(command), run: run})
	}
	first := row(icons.FolderOpen, "Open Folder…", "file.openFolder", s.openFolder)
	first.primary = true
	s.welcomeFirst = first
	start := welcomeSection("Start", container.New(layout.NewCustomPaddedVBoxLayout(theme.Space1/2),
		first,
		row(icons.Layers, "New Project…", "file.newProject", s.newProject),
		row(icons.GitFork, "Clone Repository…", "git.clone", s.cloneRepository),
		row(icons.File, "Open File…", "file.open", s.openFileDialog),
		row(icons.Plus, "New File", "file.new", s.newUntitled),
		row(icons.Command, "All Commands", "view.commands", s.ShowCommands)))
	s.welcomeRecent = container.New(layout.NewCustomPaddedVBoxLayout(theme.Space1 / 2))
	recent := welcomeSection("Recent projects", s.welcomeRecent)

	help := []fyne.CanvasObject{
		welcomeAction(icons.Hammer, "Set Up Tools", func() { s.cmds.Run("help.setup") }),
		welcomeAction(icons.Palette, "Themes and Settings", s.OpenSettings),
		welcomeAction(icons.Command, "Keyboard Shortcuts", func() { s.OpenSettingsAt("hotkeys") }),
		welcomeAction(icons.BookOpen, "Documentation", func() { s.cmds.Run("help.docs") })}
	if s.root != "" {
		help = append(help, welcomeAction(icons.X, "Close Workspace", s.closeWorkspace))
	}
	check := widget.NewCheck("Show this page on start-up", func(on bool) { s.app.Preferences().SetBool(prefWelcome, on) })
	check.Checked = s.app.Preferences().BoolWithFallback(prefWelcome, true)

	plate := kit.NewPlate(container.New(layout.NewCustomPaddedLayout(theme.Space4, theme.Space4, theme.Space4, theme.Space4),
		container.New(&welcomeColumns{}, start, kit.NewRule(true), recent)))
	// The foot's icons and its last word stand under the edges of the rows above.
	foot := container.New(layout.NewCustomPaddedLayout(0, 0, theme.Space1, theme.Space2), container.New(&flowLayout{}, append(help, check)...))
	card := kit.NewGlassFloat(container.New(layout.NewCustomPaddedVBoxLayout(theme.Space2), plate, foot))
	card.Padding = theme.Space2

	s.welcomeScroll = container.NewVScroll(container.New(&welcomeLayout{}, s.welcomeHead, card))
	s.welcomeArt = asciiart.NewBackdrop(asciiart.View{X: 0.8, Y: 0.45, Fade: welcomeFade})
	s.welcomeArt.Grounds = func(t theme.Tokens) []color.NRGBA { return ambience.Grounds(t, t.Surface.Base) }
	s.welcomeArt.Words = s.welcomeWords
	s.welcomeArt.Dispatch = s.dispatch
	s.welcomeArt.Moves = s.artMoves
	s.welcomeArt.Hidden = !s.artShown()
	s.welcomeScroll.OnScrolled = func(fyne.Position) { s.welcomeArt.Again() } // the words moved
	return container.NewStack(s.welcomeArt, s.welcomeScroll)
}

// artShown says pictures made of characters are shown: Settings has them on, and there is a way to
// draw them on a worker (timersAllowed).
func (s *Shell) artShown() bool { return ASCIIArt(s.app) && s.timersAllowed() }

// artMoves says a picture made of characters may move now: the window is in front and nobody
// asked for less motion.
func (s *Shell) artMoves() bool { return s.focusedWindow && !kit.ReduceMotion() }

// syncArt shows or hides the pictures made of characters after the setting changed.
func (s *Shell) syncArt() {
	if s.welcomeArt != nil {
		s.welcomeArt.Hidden = !s.artShown()
		s.welcomeArt.Refresh()
	}
	s.content.Refresh()
	s.appearanceChanged()
}

// ArtDrawn says the page behind the Welcome page is up to date, for tools/snapshot.
func (s *Shell) ArtDrawn() bool {
	return s.welcomeArt == nil || s.welcomeArt.Hidden || s.editors.Selected() != s.welcome || s.welcomeArt.Drawn()
}

// welcomeFade is how strong the compass is at a place of the page: strongest at the right and at
// the foot, faint behind the card.
func welcomeFade(x, y float64) float64 {
	ease := func(v, a, b float64) float64 {
		v = min(max((v-a)/(b-a), 0), 1)
		return v * v * (3 - 2*v)
	}
	return 0.3 + 0.7*max(ease(x, 0.4, 0.75), ease(y, 0.6, 0.95))
}

// welcomeWords is where text stands straight on the compass: the name and the line under it.
func (s *Shell) welcomeWords() []asciiart.Box {
	h, d := s.welcomeHead, fyne.CurrentApp().Driver()
	if h == nil || h.Size().Width <= 0 {
		return nil
	}
	at := d.AbsolutePositionForObject(h).Subtract(d.AbsolutePositionForObject(s.welcomeArt))
	var out []asciiart.Box
	for _, o := range h.Objects {
		out = append(out, asciiart.Box{X: at.X + o.Position().X, Y: at.Y + o.Position().Y, W: o.MinSize().Width, H: o.Size().Height})
	}
	return out
}

// openChangelog shows what is new, as the changelog shipped with PyxForge has it.
func (s *Shell) openChangelog() {
	s.openDoc("CHANGELOG.md")
	if s.activeFile() == docPath("CHANGELOG.md") && s.nat != nil {
		s.openPreview()
	}
}

// welcomeSection is a titled list of the page.
func welcomeSection(title string, rows fyne.CanvasObject) fyne.CanvasObject {
	t := kit.NewText(title, kit.Strong, kit.Primary)
	t.TextSize = theme.TextLarge
	return container.New(layout.NewCustomPaddedVBoxLayout(theme.Space2), t, rows)
}

// welcomeAction is a compact action at the card's foot: an icon and a name, as a ghost button.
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
		// A first visit meets something to do, not an empty column.
		s.welcomeRecent.Add(newWelcomeRow(&welcomeRow{icon: icons.CPU, title: "Boot your first sector",
			about: "512 bytes you build, boot and debug yourself", offer: true, run: s.bootFirstSector}))
		note := kit.NewNote("It opens PyxForge's example, and the line under the terminal shows the next key. " +
			"Folders you open are listed here; you can also drop one on this window.")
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

// welcomeWidth is the card's widest.
const welcomeWidth float32 = 880

// welcomeLayout puts the name over the card, both at the same left edge: a little left of the
// middle where there is room, so the compass has the right side. Scrolling keeps ten recent
// projects usable in a short window.
type welcomeLayout struct{}

const welcomeGap = theme.Space6 // between the name and the card

func (*welcomeLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	margin := theme.Space6
	if size.Width >= 1000 {
		margin *= 2
	}
	w := max(0, min(welcomeWidth, size.Width-2*margin))
	x := margin + (size.Width-w-2*margin)*0.2
	head, card := objects[0], objects[1]
	head.Resize(fyne.NewSize(w, head.MinSize().Height))
	card.Resize(fyne.NewSize(w, card.MinSize().Height)) // the lists stack, or not, at this width
	card.Resize(fyne.NewSize(w, card.MinSize().Height))
	h := head.MinSize().Height + welcomeGap + card.MinSize().Height
	y := max(theme.Space6, (size.Height-h)*0.42) // a little above the middle, where it looks centred
	head.Move(fyne.NewPos(x, y))
	card.Move(fyne.NewPos(x, y+head.MinSize().Height+welcomeGap))
}

func (*welcomeLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, objects[0].MinSize().Height+welcomeGap+objects[1].MinSize().Height+2*theme.Space6)
}

// welcomeColumns puts the two lists side by side with a line between them, the second the wider,
// or stacks them when the page is narrower than 600 points.
type welcomeColumns struct{ width float32 } // the width it was last laid out at

func (l *welcomeColumns) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	l.width = size.Width
	a, rule, b := objects[0], objects[1], objects[2]
	if l.stacked() {
		rule.Hide()
		h := a.MinSize().Height
		a.Move(fyne.NewPos(0, 0))
		a.Resize(fyne.NewSize(size.Width, h))
		b.Move(fyne.NewPos(0, h+theme.Space6))
		b.Resize(fyne.NewSize(size.Width, b.MinSize().Height))
		return
	}
	rule.Show()
	gap := 2 * theme.Space4
	first := (size.Width - gap) * 0.42
	a.Move(fyne.NewPos(0, 0))
	a.Resize(fyne.NewSize(first, a.MinSize().Height))
	rule.Move(fyne.NewPos(first+gap/2, 0))
	rule.Resize(fyne.NewSize(1, size.Height))
	b.Move(fyne.NewPos(first+gap, 0))
	b.Resize(fyne.NewSize(size.Width-gap-first, b.MinSize().Height))
}

func (l *welcomeColumns) stacked() bool { return l.width < 600 }

// MinSize is the stacked height until the first layout says the columns fit side by side, so
// a first pass at a narrow width never overlaps; after that, the taller column's.
func (l *welcomeColumns) MinSize(objects []fyne.CanvasObject) fyne.Size {
	a, b := objects[0].MinSize().Height, objects[2].MinSize().Height
	if l.stacked() {
		return fyne.NewSize(0, a+b+theme.Space6)
	}
	return fyne.NewSize(0, max(a, b))
}

// flowLayout puts objects one after the other and goes on in the next row when one is full; the
// last object stands at the right edge of its row.
type flowLayout struct{ width float32 }

const flowGap = theme.Space1

// place works out where each object goes in a width, and how high that is.
func (l *flowLayout) place(objects []fyne.CanvasObject, width float32) ([]fyne.Position, float32) {
	at := make([]fyne.Position, len(objects))
	x, y, row := float32(0), float32(0), float32(0)
	for i, o := range objects {
		m := o.MinSize()
		if x > 0 && x+m.Width > width {
			x, y, row = 0, y+row+flowGap, 0
		}
		at[i] = fyne.NewPos(x, y)
		if i == len(objects)-1 && i > 0 {
			at[i].X = max(x, width-m.Width)
		}
		x += m.Width + flowGap
		row = max(row, m.Height)
	}
	return at, y + row
}

func (l *flowLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	l.width = size.Width
	at, _ := l.place(objects, size.Width)
	for i, o := range objects {
		o.Move(at[i])
		o.Resize(o.MinSize())
	}
}

// MinSize is as wide as the widest object, and as high as the rows at the width it was last laid
// out at.
func (l *flowLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	w := float32(0)
	for _, o := range objects {
		w = max(w, o.MinSize().Width)
	}
	_, h := l.place(objects, max(l.width, w))
	return fyne.NewSize(w, h)
}

// brandPicture is a drawing of the brand that follows the theme between its dark and its light
// version.
type brandPicture struct {
	widget.BaseWidget
	draw func(light bool) fyne.Resource
	size fyne.Size
	name string
}

// brandMark is PyxForge's mark, side units high and wide.
func brandMark(side float32) fyne.CanvasObject {
	p := &brandPicture{draw: brand.Mark, size: fyne.NewSize(side, side)}
	p.ExtendBaseWidget(p)
	return p
}

// brandWord is PyxForge's name in its lettering, in a frame high units high.
func brandWord(high float32) fyne.CanvasObject {
	p := &brandPicture{draw: brand.Word, size: fyne.NewSize(high*brand.WordAspect, high), name: "PyxForge"}
	p.ExtendBaseWidget(p)
	return container.NewCenter(p)
}

// AccessibilityLabel names what it shows.
func (p *brandPicture) AccessibilityLabel() string { return p.name }

func (p *brandPicture) CreateRenderer() fyne.WidgetRenderer {
	r := &brandRenderer{p: p, img: canvas.NewImageFromResource(nil)}
	r.img.FillMode = canvas.ImageFillContain
	r.Refresh()
	return r
}

type brandRenderer struct {
	p   *brandPicture
	img *canvas.Image
}

func (r *brandRenderer) Refresh() {
	r.img.Resource = r.p.draw(theme.Current().Polarity == theme.Light)
	r.img.Refresh()
}
func (r *brandRenderer) Layout(s fyne.Size)           { r.img.Resize(s) }
func (r *brandRenderer) MinSize() fyne.Size           { return r.p.size }
func (r *brandRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.img} }
func (r *brandRenderer) Destroy()                     {}
