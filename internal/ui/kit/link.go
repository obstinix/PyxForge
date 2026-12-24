package kit

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// Link is a name or a few words that open a page: underlined, in the colour of the text around it, so
// that the accent keeps its meaning. A click, Space or Enter opens it.
type Link struct {
	widget.BaseWidget
	Clicks
	Text     string
	Tip      string // where it leads, for the tooltip
	OnTapped func()

	hovered, focused bool
}

var (
	_ fyne.Tappable      = (*Link)(nil)
	_ fyne.Focusable     = (*Link)(nil)
	_ desktop.Hoverable  = (*Link)(nil)
	_ desktop.Cursorable = (*Link)(nil)
	_ fyne.Accessible    = (*Link)(nil)
)

// NewLink returns a link.
func NewLink(text, tip string, tapped func()) *Link {
	l := &Link{Text: text, Tip: tip, OnTapped: tapped}
	l.ExtendBaseWidget(l)
	return l
}

// Tapped opens the link.
func (l *Link) Tapped(*fyne.PointEvent) {
	if l.OnTapped != nil {
		l.OnTapped()
	}
}

// DragEnd is a click whose pointer moved (kit.Clicks).
func (l *Link) DragEnd()                       { l.Click(l, l.Tapped) }
func (l *Link) MouseIn(*desktop.MouseEvent)    { l.hovered = true; l.Refresh(); Hover(l, l.Tip) }
func (l *Link) MouseMoved(*desktop.MouseEvent) {}
func (l *Link) MouseOut()                      { l.hovered = false; l.Refresh(); Unhover(l) }
func (l *Link) FocusGained()                   { l.focused = true; l.Refresh() }
func (l *Link) FocusLost()                     { l.focused = false; l.Refresh() }
func (l *Link) TypedRune(r rune) {
	if r == ' ' {
		l.Tapped(nil)
	}
}
func (l *Link) TypedKey(e *fyne.KeyEvent) {
	if e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter {
		l.Tapped(nil)
	}
}

// Cursor shows that it can be clicked.
func (l *Link) Cursor() desktop.Cursor { return desktop.PointerCursor }

// AccessibilityLabel is the link's text.
func (l *Link) AccessibilityLabel() string { return l.Text }

// AccessibilityRole is a link's.
func (l *Link) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

// CreateRenderer implements fyne.Widget.
func (l *Link) CreateRenderer() fyne.WidgetRenderer {
	r := &linkRenderer{l: l, text: canvas.NewText(l.Text, nil), line: canvas.NewRectangle(nil), ring: NewFocusRing()}
	r.Refresh()
	return r
}

type linkRenderer struct {
	l          *Link
	text       *canvas.Text
	line, ring *canvas.Rectangle
}

func (r *linkRenderer) Refresh() {
	t := theme.Current()
	r.text.Text, r.text.TextSize, r.text.FontSource, r.text.Color = r.l.Text, theme.TextBody, theme.FontUI, t.Text.Primary
	r.line.FillColor = t.Border.Strong
	if r.l.hovered {
		r.line.FillColor = t.Text.Primary
	}
	r.text.Refresh()
	r.line.Refresh()
	StyleFocusRing(r.ring, r.l.focused)
}

func (r *linkRenderer) Layout(s fyne.Size) {
	m := r.text.MinSize()
	y := (s.Height - m.Height) / 2
	r.text.Move(fyne.NewPos(0, y))
	r.text.Resize(m)
	r.line.Move(fyne.NewPos(0, y+m.Height-1))
	r.line.Resize(fyne.NewSize(m.Width, 1))
	r.ring.Move(fyne.NewPos(-theme.Space1, y-2))
	r.ring.Resize(fyne.NewSize(m.Width+2*theme.Space1, m.Height+4))
}

func (r *linkRenderer) MinSize() fyne.Size { return r.text.MinSize() }
func (r *linkRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.text, r.line, r.ring}
}
func (r *linkRenderer) Destroy() {}
