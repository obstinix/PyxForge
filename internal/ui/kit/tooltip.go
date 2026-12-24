package kit

import (
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// Tooltips. Fyne 2.8 has none, so a hovered IconButton shows its Label after a
// moment, in a layer of the window's content: a canvas overlay would take the keyboard focus
// manager, and typing in the editor while the pointer rests on a button would go nowhere. For a
// control of a dialog, of Settings or of a menu it is a layer of that overlay, which would cover
// the window's.

// TooltipDelay is how long the pointer rests on a control before its tooltip shows.
const TooltipDelay = 600 * time.Millisecond

// Tooltips is a window's tooltip layer.
type Tooltips struct {
	layer *fyne.Container
	in    *fyne.Container // where the tooltip is now: the layer, or an overlay
	tip   *Float
	text  *Text
	// Dispatch runs a delayed show on the UI thread; nil means fyne.Do. Delay 0 shows at once
	// (tests).
	Dispatch func(func())
	Delay    time.Duration

	mu     sync.Mutex
	owner  fyne.CanvasObject // the control whose tooltip is pending or showing
	beside bool              // the pending tooltip goes to the right of its control
}

// active is the window's tooltips, used by the controls that have one.
var active *Tooltips

// NewTooltips returns a tooltip layer and makes it the one controls use.
func NewTooltips() *Tooltips {
	t := &Tooltips{Delay: TooltipDelay, text: NewText("", Body, Primary)}
	t.tip = NewGlassFloat(container.New(layout.NewCustomPaddedLayout(0, 0, theme.Space1, theme.Space1), t.text))
	t.tip.Padding = theme.Space1
	t.tip.Hide()
	t.layer = container.NewWithoutLayout(t.tip)
	t.in = t.layer
	active = t
	return t
}

// Layer is the object to stack above the workspace, filling it.
func (t *Tooltips) Layer() fyne.CanvasObject { return t.layer }

// Text is the tooltip showing, or "".
func (t *Tooltips) Text() string {
	if !t.tip.Visible() {
		return ""
	}
	return t.text.Text
}

// Hover schedules label as o's tooltip, for a control the kit does not make, such as a widget
// that embeds one of Fyne's; call Unhover when the pointer leaves it. With no tooltip layer, or
// an empty label, nothing shows.
func Hover(o fyne.CanvasObject, label string) {
	if active != nil && label != "" {
		active.hover(o, label)
	}
}

// HoverBeside is Hover with the tooltip to the right of o, for a narrow column of icons.
func HoverBeside(o fyne.CanvasObject, label string) {
	if active != nil && label != "" {
		active.beside = true
		active.hover(o, label)
	}
}

// Unhover hides o's tooltip, or cancels it.
func Unhover(o fyne.CanvasObject) {
	if active != nil {
		active.leave(o)
	}
}

// say shows o's tooltip now, whether or not the pointer is on it (gate).
func (t *Tooltips) say(o fyne.CanvasObject, label string) {
	t.mu.Lock()
	t.owner = o
	t.mu.Unlock()
	t.show(o, label)
}

// hover schedules o's tooltip.
func (t *Tooltips) hover(o fyne.CanvasObject, label string) {
	t.mu.Lock()
	t.owner = o
	t.mu.Unlock()
	if t.Delay == 0 {
		t.show(o, label)
		return
	}
	time.AfterFunc(t.Delay, func() {
		do := t.Dispatch
		if do == nil {
			do = fyne.Do
		}
		do(func() { t.show(o, label) })
	})
}

// leave hides o's tooltip, or cancels it.
func (t *Tooltips) leave(o fyne.CanvasObject) {
	t.mu.Lock()
	mine := t.owner == o
	if mine {
		t.owner = nil
	}
	t.mu.Unlock()
	if mine {
		t.tip.Hide()
	}
}

// show puts the tooltip under o, inside the layer, if the pointer is still on o.
func (t *Tooltips) show(o fyne.CanvasObject, label string) {
	t.mu.Lock()
	still := t.owner == o
	t.mu.Unlock()
	if !still || !o.Visible() {
		return
	}
	d := fyne.CurrentApp().Driver()
	t.moveTo(o)
	at := d.AbsolutePositionForObject(o).Subtract(d.AbsolutePositionForObject(t.in))
	t.text.SetText(label)
	size := t.tip.MinSize()
	x := min(at.X, t.in.Size().Width-size.Width-theme.Space1)
	y := at.Y + o.Size().Height + theme.Space1
	if y+size.Height > t.in.Size().Height { // no room below: above
		y = at.Y - size.Height - theme.Space1
	}
	if t.beside {
		t.beside = false
		x, y = at.X+o.Size().Width+theme.Space2, at.Y+(o.Size().Height-size.Height)/2
	}
	t.tip.Move(fyne.NewPos(max(x, 0), max(y, 0)))
	t.tip.Resize(size)
	t.tip.Show()
	t.tip.Opened()
	t.in.Refresh()
}

// moveTo puts the tooltip in the overlay that o is in, or in the window's layer. PyxForge's overlays
// are containers whose layouts place their first two objects only.
func (t *Tooltips) moveTo(o fyne.CanvasObject) {
	to := t.layer
	if c := fyne.CurrentApp().Driver().CanvasForObject(o); c != nil {
		if over, ok := c.Overlays().Top().(*fyne.Container); ok {
			to = over
		}
	}
	if to == t.in {
		return
	}
	t.in.Remove(t.tip)
	to.Add(t.tip)
	t.in = to
}
