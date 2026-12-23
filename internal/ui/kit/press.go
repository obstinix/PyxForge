package kit

import (
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

// Fyne's GL driver calls a press a drag once the pointer has moved 2 points, gives it to the
// topmost Draggable under the pointer (a control's own container, or whatever lies behind a
// floating one) and then sends no tap: a click with a slightly moving hand did nothing. Clicks
// and Press are how PyxForge's controls take such a click all the same.

// Clicks is embedded by a control that is clicked but never dragged. It makes the control the
// one that gets the drag, and the control's DragEnd is a click when the pointer is let go over it:
//
//	func (b *Button) DragEnd() { b.Click(b, b.Tapped) }
type Clicks struct{ at fyne.Position }

// Dragged implements fyne.Draggable.
func (c *Clicks) Dragged(e *fyne.DragEvent) { c.at = e.Position }

// Click runs tap when the pointer was let go over o.
func (c *Clicks) Click(o fyne.CanvasObject, tap func(*fyne.PointEvent)) {
	if s := o.Size(); c.at.X >= 0 && c.at.Y >= 0 && c.at.X < s.Width && c.at.Y < s.Height {
		tap(&fyne.PointEvent{Position: c.at})
	}
}

// ClickSlop is how far a press on something that is both clicked and dragged may move, in
// points, and still be a click.
const ClickSlop = 8

// Press tells a click from a drag for a control that takes both: a tab, an explorer row, a
// section's header.
type Press struct {
	button desktop.MouseButton
	began  bool
	far    bool          // it moved past ClickSlop: a drag from then on
	from   fyne.Position // where in the control it began
	fromAt fyne.Position // the same on the canvas
}

// Down is told of every press (desktop.Mouseable), so that only the primary button drags and
// clicks.
func (p *Press) Down(e *desktop.MouseEvent) { *p = Press{button: e.Button} }

// Drag reports whether the press is a drag by now.
func (p *Press) Drag(e *fyne.DragEvent) bool {
	if !p.began {
		p.began = true
		p.from = e.Position.SubtractXY(e.Dragged.DX, e.Dragged.DY)
		p.fromAt = e.AbsolutePosition.SubtractXY(e.Dragged.DX, e.Dragged.DY)
	}
	d := e.AbsolutePosition.Subtract(p.fromAt)
	if math.Hypot(float64(d.X), float64(d.Y)) > ClickSlop {
		p.far = true
	}
	return p.far && p.primary()
}

// End ends the press: click says it was a click after all, at from in the control.
func (p *Press) End() (from fyne.Position, click bool) {
	from, click = p.from, p.began && !p.far && p.primary()
	*p = Press{}
	return from, click
}

func (p *Press) primary() bool { return p.button == 0 || p.button == desktop.MouseButtonPrimary }
