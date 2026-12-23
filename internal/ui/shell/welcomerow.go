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

// welcomeRow is a line of the Welcome page: an icon and a name, with its keys at the right, or, for a
// project, its path under the name and actions at the right. The whole line is what is clicked;
// Tab reaches it, with the focus ring, and Enter or Space runs it.
type welcomeRow struct {
	widget.BaseWidget
	kit.Clicks
	icon    icons.Name
	title   string
	about   string // a second line
	keys    string
	run     func()
	actions []fyne.CanvasObject
	primary bool // the page's one accented action
	missing bool // the project's folder is gone

	hovered, focused bool
}

var (
	_ fyne.Tappable      = (*welcomeRow)(nil)
	_ fyne.Focusable     = (*welcomeRow)(nil)
	_ desktop.Hoverable  = (*welcomeRow)(nil)
	_ desktop.Cursorable = (*welcomeRow)(nil)
)

func newWelcomeRow(r *welcomeRow) *welcomeRow {
	r.ExtendBaseWidget(r)
	return r
}

func (w *welcomeRow) Tapped(*fyne.PointEvent) { w.run() }

// DragEnd is a click whose pointer moved (kit.Clicks).
func (w *welcomeRow) DragEnd() { w.Click(w, w.Tapped) }

func (w *welcomeRow) MouseIn(*desktop.MouseEvent)    { w.hovered = true; w.Refresh() }
func (w *welcomeRow) MouseMoved(*desktop.MouseEvent) {}
func (w *welcomeRow) MouseOut()                      { w.hovered = false; w.Refresh() }
func (w *welcomeRow) Cursor() desktop.Cursor         { return desktop.PointerCursor }

func (w *welcomeRow) FocusGained()               { w.focused = true; w.Refresh() }
func (w *welcomeRow) FocusLost()                 { w.focused = false; w.Refresh() }
func (w *welcomeRow) TypedRune(r rune)           { activateKey(r, nil, w.Tapped) }
func (w *welcomeRow) TypedKey(e *fyne.KeyEvent)  { activateKey(0, e, w.Tapped) }
func (w *welcomeRow) AccessibilityLabel() string { return w.title }

func (w *welcomeRow) CreateRenderer() fyne.WidgetRenderer {
	r := &welcomeRowRenderer{w: w, wash: canvas.NewRectangle(color.Transparent), glyph: kit.NewIcon(w.icon, kit.Secondary),
		title: kit.NewText(w.title, kit.Label, kit.Primary), about: kit.NewText(w.about, kit.Body, kit.Tertiary),
		keys: kit.NewText(w.keys, kit.Mono, kit.Tertiary), actions: container.NewHBox(w.actions...)}
	r.title.TextSize = theme.TextBody + 1
	r.about.TextSize, r.keys.TextSize = theme.TextSmall, theme.TextSmall
	r.wash.CornerRadius = theme.RadiusControl + 2
	r.Refresh()
	return r
}

type welcomeRowRenderer struct {
	w                  *welcomeRow
	wash               *canvas.Rectangle
	glyph              *kit.Icon
	title, about, keys *kit.Text
	actions            *fyne.Container
}

const (
	welcomeRowHeight     float32 = 36
	welcomeProjectHeight float32 = 48
	welcomeIconAt        float32 = theme.Space3
	welcomeTextAt        float32 = theme.Space3 + 16 + theme.Space3
)

func (r *welcomeRowRenderer) Refresh() {
	w, t := r.w, theme.Current()
	fill, title, glyph, keys := color.NRGBA{}, kit.Primary, kit.Secondary, kit.Tertiary
	switch {
	case w.primary:
		fill, title, glyph, keys = t.Accent.Primary, kit.OnAccent, kit.OnAccent, kit.OnAccent
		if w.hovered {
			fill = t.Accent.Hover
		}
	case w.hovered:
		fill = t.State.Hover
	}
	if w.missing {
		title, glyph = kit.Tertiary, kit.Warning
	}
	r.wash.FillColor, r.wash.StrokeWidth = fill, 0
	if w.focused {
		r.wash.StrokeColor, r.wash.StrokeWidth = t.Accent.Focus, 2
	}
	r.title.Role, r.glyph.Role, r.keys.Role = title, glyph, keys
	r.fit(w.Size())
	for _, o := range []fyne.CanvasObject{r.wash, r.glyph, r.title, r.about, r.keys, r.actions} {
		o.Refresh()
	}
}

func (r *welcomeRowRenderer) Layout(s fyne.Size) {
	r.wash.Resize(s)
	g := r.glyph.MinSize()
	r.glyph.Resize(g)
	r.glyph.Move(fyne.NewPos(welcomeIconAt, (s.Height-g.Height)/2))
	th := r.title.MinSize().Height
	y := (s.Height - th) / 2
	if r.w.about != "" {
		ah := r.about.MinSize().Height
		y = (s.Height - th - ah) / 2
		r.about.Move(fyne.NewPos(welcomeTextAt, y+th))
	}
	r.title.Move(fyne.NewPos(welcomeTextAt, y))
	k := r.keys.MinSize()
	r.keys.Resize(k)
	r.keys.Move(fyne.NewPos(s.Width-k.Width-theme.Space3, (s.Height-k.Height)/2))
	a := r.actions.MinSize()
	r.actions.Resize(a)
	r.actions.Move(fyne.NewPos(s.Width-a.Width-theme.Space2, (s.Height-a.Height)/2))
	r.fit(s)
}

// fit cuts the name and the path to the room before the actions: the path in its middle, where it
// says least.
func (r *welcomeRowRenderer) fit(s fyne.Size) {
	if s.Width <= 0 {
		return
	}
	room := s.Width - welcomeTextAt - theme.Space3
	if len(r.w.actions) > 0 {
		room -= r.actions.MinSize().Width
	}
	r.title.Text = shorten(r.w.title, room, func(x string) float32 {
		return fyne.MeasureText(x, r.title.TextSize, fyne.TextStyle{Bold: true}).Width
	})
	r.about.Text = shorten(r.w.about, room, func(x string) float32 {
		return fyne.MeasureText(x, r.about.TextSize, fyne.TextStyle{}).Width
	})
}

// shorten takes characters out of the middle of x until it is no wider than room.
func shorten(x string, room float32, width func(string) float32) string {
	if width(x) <= room {
		return x
	}
	rs := []rune(x)
	for n := len(rs) - 1; n > 2; n-- {
		if y := string(rs[:n/2]) + "…" + string(rs[len(rs)-(n-n/2):]); width(y) <= room {
			return y
		}
	}
	return "…"
}

func (r *welcomeRowRenderer) MinSize() fyne.Size {
	if r.w.about != "" {
		return fyne.NewSize(160, welcomeProjectHeight)
	}
	return fyne.NewSize(160, welcomeRowHeight)
}

func (r *welcomeRowRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.wash, r.glyph, r.title, r.about, r.keys, r.actions}
}

func (r *welcomeRowRenderer) Destroy() {}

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
