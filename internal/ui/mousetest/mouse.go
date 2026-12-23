// Package mousetest is a mouse for tests that acts as Fyne's desktop driver does
// (fyne/internal/driver/glfw/window.go): which object gets a press, when a press becomes a drag
// and no longer a tap, and when a click takes keyboard focus away. Fyne's own test.Tap calls
// Tapped on an object and shows none of that, so clicks the app dropped passed every test.
package mousetest

import (
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
)

// dragThreshold is the driver's: a press that moved this far is a drag.
const dragThreshold = 2

// Mouse is a pointer over a canvas. Positions are the canvas's, in points.
type Mouse struct {
	c   fyne.Canvas
	pos fyne.Position

	button   desktop.MouseButton // held, 0 for none
	pressed  fyne.CanvasObject   // what a tap would go to
	dragPos  fyne.Position
	dragged  fyne.Draggable
	dragOff  fyne.Position
	dragging bool
}

// New is a mouse at the canvas's top left.
func New(c fyne.Canvas) *Mouse { return &Mouse{c: c} }

// Move moves the pointer to at, dragging when a button is held.
func (m *Mouse) Move(at fyne.Position) {
	was := m.pos
	m.pos = at
	if m.button == 0 || m.button == desktop.MouseButtonSecondary {
		return
	}
	if !m.dragging {
		o, pos := m.under(was, func(o fyne.CanvasObject) bool { _, ok := o.(fyne.Draggable); return ok })
		d := at.Subtract(m.dragPos)
		if o != nil && (math.Abs(float64(d.X)) >= dragThreshold || math.Abs(float64(d.Y)) >= dragThreshold) {
			m.dragged, m.dragOff, m.dragging = o.(fyne.Draggable), was.Subtract(pos), true
		}
	}
	if m.dragged != nil {
		m.dragged.Dragged(&fyne.DragEvent{
			PointEvent: fyne.PointEvent{Position: at.Subtract(m.dragOff), AbsolutePosition: at},
			Dragged:    fyne.NewDelta(at.X-m.dragPos.X, at.Y-m.dragPos.Y),
		})
		m.dragPos = at
	}
}

// Press presses a button where the pointer is.
func (m *Mouse) Press(b desktop.MouseButton) {
	m.dragPos = m.pos
	o, pos := m.target(false)
	if w, ok := o.(desktop.Mouseable); ok {
		w.MouseDown(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: pos, AbsolutePosition: m.pos}, Button: b})
	}
	m.unfocus(o)
	m.button, m.pressed = b, nil
	if _, ok := o.(fyne.Tappable); ok {
		m.pressed = o
	}
}

// Release lets the button go where the pointer is.
func (m *Mouse) Release() {
	o, pos := m.target(m.dragging)
	at := fyne.PointEvent{Position: pos, AbsolutePosition: m.pos}
	if w, ok := o.(desktop.Mouseable); ok {
		if d, ok := m.dragged.(desktop.Mouseable); ok {
			w, at.Position = d, m.pos.Subtract(m.dragOff)
		}
		w.MouseUp(&desktop.MouseEvent{PointEvent: at, Button: m.button})
	}
	m.unfocus(o)
	b, dragged := m.button, m.dragging
	m.button = 0
	if m.dragged != nil {
		m.dragging = false
		d := m.dragged
		m.dragged = nil
		d.DragEnd()
	}
	if b != desktop.MouseButtonPrimary || dragged || o != m.pressed {
		return
	}
	if _, waits := o.(fyne.DoubleTappable); waits {
		return // the driver holds this tap back until no second one can come: not a click's answer
	}
	if t, ok := o.(fyne.Tappable); ok {
		t.Tapped(&fyne.PointEvent{Position: pos, AbsolutePosition: m.pos})
	}
}

// Click clicks at a point with a hand that moves by shake meanwhile.
func (m *Mouse) Click(at fyne.Position, shake fyne.Delta) {
	m.Move(at)
	m.Press(desktop.MouseButtonPrimary)
	if !shake.IsZero() {
		m.Move(at.AddXY(shake.DX/2, shake.DY/2))
		m.Move(at.AddXY(shake.DX, shake.DY))
	}
	m.Release()
}

// Drag presses at from, moves to to in steps and lets go.
func (m *Mouse) Drag(from, to fyne.Position) {
	m.Move(from)
	m.Press(desktop.MouseButtonPrimary)
	for i := float32(1); i <= 10; i++ {
		m.Move(from.AddXY((to.X-from.X)*i/10, (to.Y-from.Y)*i/10))
	}
	m.Release()
}

// target is the object a press or release goes to.
func (m *Mouse) target(dragging bool) (fyne.CanvasObject, fyne.Position) {
	return m.under(m.pos, func(o fyne.CanvasObject) bool {
		switch o.(type) {
		case fyne.Tappable, fyne.SecondaryTappable, fyne.DoubleTappable, fyne.Focusable, desktop.Mouseable:
			return true
		case fyne.Draggable:
			return dragging
		}
		return false
	})
}

// unfocus takes keyboard focus away, unless the click went to what has it or that is under the
// pointer.
func (m *Mouse) unfocus(o fyne.CanvasObject) {
	focused := m.c.Focused()
	if f, ok := o.(fyne.Focusable); ok && f == focused {
		return
	}
	if fo, ok := focused.(fyne.CanvasObject); ok {
		if under, _ := m.under(m.pos, func(o fyne.CanvasObject) bool { return o == fo }); under != nil {
			return
		}
	}
	m.c.Unfocus()
}

// under is the last object at a point, in drawing order, that matches: the topmost one, or the only
// one that matches of those behind it.
func (m *Mouse) under(at fyne.Position, matches func(fyne.CanvasObject) bool) (found fyne.CanvasObject, pos fyne.Position) {
	root := m.c.Content()
	if top := m.c.Overlays().Top(); top != nil {
		root = top
	}
	var walk func(o fyne.CanvasObject, off fyne.Position)
	walk = func(o fyne.CanvasObject, off fyne.Position) {
		if o == nil || !o.Visible() {
			return
		}
		p := off.Add(o.Position())
		in := at.X >= p.X && at.Y >= p.Y && at.X < p.X+o.Size().Width && at.Y < p.Y+o.Size().Height
		if in && matches(o) {
			found, pos = o, at.Subtract(p)
		}
		switch w := o.(type) {
		case *fyne.Container:
			for _, c := range w.Objects {
				walk(c, p)
			}
		case fyne.Widget:
			if _, clips := o.(fyne.Scrollable); clips && !in {
				return // a scrolled part out of view is not under the pointer
			}
			for _, c := range test.WidgetRenderer(w).Objects() {
				walk(c, p)
			}
		}
	}
	walk(root, fyne.Position{})
	return found, pos
}

// Centre is the middle of an object, on the canvas.
func Centre(o fyne.CanvasObject) fyne.Position {
	p := fyne.CurrentApp().Driver().AbsolutePositionForObject(o)
	return p.AddXY(o.Size().Width/2, o.Size().Height/2)
}
