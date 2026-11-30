package shell

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// welcomeTile is one of the Welcome page's actions: an icon, what it does and a line on what it
// is for, on a card that lights under the pointer. A click, Enter or Space runs it; Tab reaches
// it, with the focus ring.
type welcomeTile struct {
	widget.BaseWidget
	icon         icons.Name
	title, about string
	run          func()
	primary      bool // the page's first action: its icon on the accent

	hovered, focused bool
}

var (
	_ fyne.Tappable      = (*welcomeTile)(nil)
	_ fyne.Focusable     = (*welcomeTile)(nil)
	_ desktop.Hoverable  = (*welcomeTile)(nil)
	_ desktop.Cursorable = (*welcomeTile)(nil)
)

func newWelcomeTile(icon icons.Name, title, about string, run func()) *welcomeTile {
	t := &welcomeTile{icon: icon, title: title, about: about, run: run}
	t.ExtendBaseWidget(t)
	return t
}

func (t *welcomeTile) Tapped(*fyne.PointEvent) {
	if c := fyne.CurrentApp().Driver().CanvasForObject(t); c != nil {
		c.Focus(t)
	}
	t.run()
}

func (t *welcomeTile) MouseIn(*desktop.MouseEvent)    { t.hovered = true; t.Refresh() }
func (t *welcomeTile) MouseMoved(*desktop.MouseEvent) {}
func (t *welcomeTile) MouseOut()                      { t.hovered = false; t.Refresh() }
func (t *welcomeTile) Cursor() desktop.Cursor         { return desktop.PointerCursor }

func (t *welcomeTile) FocusGained()   { t.focused = true; t.Refresh() }
func (t *welcomeTile) FocusLost()     { t.focused = false; t.Refresh() }
func (t *welcomeTile) TypedRune(rune) {}
func (t *welcomeTile) TypedKey(e *fyne.KeyEvent) {
	if e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter || e.Name == fyne.KeySpace {
		t.run()
	}
}

func (t *welcomeTile) CreateRenderer() fyne.WidgetRenderer {
	r := &welcomeTileRenderer{t: t, card: canvas.NewRectangle(nil), well: canvas.NewRectangle(nil)}
	r.glyph = kit.NewIcon(t.icon, kit.Accent)
	r.title = kit.NewText(t.title, kit.Strong, kit.Primary)
	r.about = kit.NewText(t.about, kit.Body, kit.Tertiary)
	r.about.TextSize = theme.TextSmall
	r.card.CornerRadius, r.well.CornerRadius = theme.RadiusControl+2, theme.RadiusControl
	r.content = container.New(layout.NewCustomPaddedLayout(theme.Space3, theme.Space3, theme.Space3, theme.Space3),
		container.NewBorder(nil, nil, container.NewCenter(container.NewStack(
			container.New(layout.NewGridWrapLayout(fyne.NewSize(36, 36)), r.well), container.NewCenter(r.glyph))), nil,
			container.New(layout.NewCustomPaddedLayout(0, 0, theme.Space3, 0), container.NewVBox(layout.NewSpacer(), r.title, r.about, layout.NewSpacer()))))
	r.Refresh()
	return r
}

type welcomeTileRenderer struct {
	t            *welcomeTile
	card, well   *canvas.Rectangle
	glyph        *kit.Icon
	title, about *kit.Text
	content      *fyne.Container
}

func (r *welcomeTileRenderer) Refresh() {
	tk := theme.Current()
	r.card.FillColor = theme.Pane(tk.Surface.Raised)
	r.card.StrokeColor, r.card.StrokeWidth = tk.Border.Hairline, 1
	if r.t.hovered {
		r.card.FillColor = tk.State.Hover
		r.card.StrokeColor = tk.Border.Strong
	}
	if r.t.focused {
		r.card.StrokeColor, r.card.StrokeWidth = tk.Accent.Focus, 2
	}
	well := tk.Accent.Primary
	well.A = 0x26
	r.glyph.Role = kit.Accent
	if r.t.primary {
		well = tk.Accent.Primary
		r.glyph.Role = kit.OnAccent
	}
	r.well.FillColor = well
	r.card.Refresh()
	r.well.Refresh()
	r.glyph.Refresh()
	r.title.Refresh()
	r.about.Refresh()
}

func (r *welcomeTileRenderer) Layout(s fyne.Size) {
	r.card.Resize(s)
	r.content.Resize(s)
}

func (r *welcomeTileRenderer) MinSize() fyne.Size { return r.content.MinSize() }
func (r *welcomeTileRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.card, r.content}
}
func (r *welcomeTileRenderer) Destroy() {}

// welcomeChip is a small label on a tinted pill: the Beta mark, a missing folder's "Not found".
func welcomeChip(text string, role kit.Role) fyne.CanvasObject {
	label := kit.NewText(text, kit.Label, role)
	bg := canvas.NewRectangle(color.Transparent)
	bg.CornerRadius = 9
	c := theme.Current().Accent.Primary
	if role == kit.Warning {
		c = theme.Current().Status.Warning
	}
	c.A = 0x2e
	bg.FillColor = c
	return container.NewCenter(container.NewStack(bg, container.New(layout.NewCustomPaddedLayout(2, 2, 8, 8), label)))
}
