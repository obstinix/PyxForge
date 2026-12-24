package kit

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// Badge is a word set apart from the text around it on a tint of the accent, "3.2 Beta", or a key
// as the keyboard has it, "Ctrl+Shift+B".
type Badge struct {
	widget.BaseWidget
	Text string
	key  bool
}

// NewBadge returns a badge.
func NewBadge(text string) *Badge {
	b := &Badge{Text: text}
	b.ExtendBaseWidget(b)
	return b
}

// NewKeys returns a badge that shows a key or a combination of keys.
func NewKeys(keys string) *Badge {
	b := NewBadge(keys)
	b.key = true
	return b
}

// CreateRenderer implements fyne.Widget.
func (b *Badge) CreateRenderer() fyne.WidgetRenderer {
	r := &badgeRenderer{b: b, bg: canvas.NewRectangle(nil), label: NewText(b.Text, Label, Primary)}
	if b.key {
		r.label = NewText(b.Text, Mono, Primary)
		r.label.TextSize = theme.TextSmall
	}
	r.Refresh()
	return r
}

type badgeRenderer struct {
	b     *Badge
	bg    *canvas.Rectangle
	label *Text
}

func (r *badgeRenderer) Refresh() {
	t := theme.Current()
	// Opaque, so the word reads the same whatever is behind the badge.
	r.bg.FillColor = theme.Over(t.Accent.Muted, t.Surface.Raised)
	r.bg.StrokeColor, r.bg.StrokeWidth = t.Accent.Border, 1
	if r.b.key {
		r.bg.FillColor, r.bg.StrokeColor = t.Surface.Raised, t.Border.Strong
	}
	r.bg.CornerRadius = theme.RadiusControl
	r.label.Text = r.b.Text
	r.bg.Refresh()
	r.label.Refresh()
}

func (r *badgeRenderer) Layout(s fyne.Size) {
	r.bg.Resize(s)
	m := r.label.MinSize()
	r.label.Resize(m)
	r.label.Move(fyne.NewPos((s.Width-m.Width)/2, (s.Height-m.Height)/2))
}

func (r *badgeRenderer) MinSize() fyne.Size {
	return r.label.MinSize().AddWidthHeight(2*theme.Space2, theme.Space1)
}

func (r *badgeRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.bg, r.label} }
func (r *badgeRenderer) Destroy()                     {}
