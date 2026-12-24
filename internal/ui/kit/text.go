package kit

import (
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// Text is a single line of themed text.
type Text struct {
	widget.BaseWidget
	Text     string
	Role     Role
	Face     Face
	TextSize float32 // 0 means the face's default size
	Upper    bool    // uppercase, for panel titles and section labels only
	Align    fyne.TextAlign
	Fit      bool // shortened with an ellipsis to the width it is given, which it does not ask for
}

// NewText returns themed text.
func NewText(s string, f Face, r Role) *Text {
	t := &Text{Text: s, Face: f, Role: r}
	t.ExtendBaseWidget(t)
	return t
}

// Title returns an uppercase panel title in the display face, Geist SemiBold (DESIGN_SYSTEM.md §7).
func Title(s string) *Text {
	t := NewText(s, Display, Secondary)
	t.Upper = true
	t.TextSize = theme.TextSmall
	return t
}

// Width is how wide the whole text is.
func (t *Text) Width() float32 { return t.measure(t.shown()).Width }

func (t *Text) measure(s string) fyne.Size {
	z, _ := fyne.CurrentApp().Driver().RenderedTextSize(s, t.size(), t.style(), t.Face.font())
	return z
}

func (t *Text) shown() string {
	if t.Upper {
		return strings.ToUpper(t.Text)
	}
	return t.Text
}

func (t *Text) size() float32 {
	if t.TextSize == 0 {
		return t.Face.size()
	}
	return t.TextSize
}

func (t *Text) style() fyne.TextStyle { return fyne.TextStyle{Monospace: t.Face == Mono} }

// fitted is the text, with its end left out where it does not fit the width.
func (t *Text) fitted(w float32) string {
	s := t.shown()
	if !t.Fit || t.measure(s).Width <= w+0.5 {
		return s
	}
	rs := []rune(s)
	n := sort.Search(len(rs), func(n int) bool { return t.measure(string(rs[:n+1])+"…").Width > w })
	return strings.TrimRight(string(rs[:n]), " ") + "…"
}

// SetText changes the text and redraws it.
func (t *Text) SetText(s string) {
	t.Text = s
	t.Refresh()
}

func (t *Text) CreateRenderer() fyne.WidgetRenderer {
	r := &textRenderer{t: t, c: canvas.NewText("", nil)}
	r.Refresh()
	return r
}

type textRenderer struct {
	t *Text
	c *canvas.Text
}

func (r *textRenderer) Refresh() {
	r.c.Text = r.t.shown()
	if w := r.t.Size().Width; w > 0 {
		r.c.Text = r.t.fitted(w)
	}
	r.c.Color = r.t.Role.color(theme.Current())
	r.c.FontSource = r.t.Face.font()
	r.c.TextStyle = r.t.style()
	r.c.TextSize = r.t.size()
	r.c.Alignment = r.t.Align
	r.c.Refresh()
}

func (r *textRenderer) Layout(s fyne.Size) {
	r.c.Resize(s)
	if x := r.t.fitted(s.Width); x != r.c.Text {
		r.c.Text = x
		r.c.Refresh()
	}
}

func (r *textRenderer) MinSize() fyne.Size {
	if r.t.Fit {
		return r.t.measure("…")
	}
	return r.c.MinSize()
}

func (r *textRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.c} }
func (r *textRenderer) Destroy()                     {}
