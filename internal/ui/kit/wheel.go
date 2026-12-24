package kit

import "fyne.io/fyne/v2"

// notch is how far Fyne says one notch of the mouse wheel scrolls, on Windows and Linux.
const notch = 25

// Wheel turns scroll events into whole lines, three to a notch as in other programs. What is less
// than a line is kept, so that slow swipes on a touchpad add up.
type Wheel struct{ rest float32 }

// Lines is how many lines an event scrolls: up for a positive number.
func (w *Wheel) Lines(e *fyne.ScrollEvent) int { return w.count(e.Scrolled.DY / notch * 3) }

// Notches is how many whole notches an event turns the wheel.
func (w *Wheel) Notches(e *fyne.ScrollEvent) int { return w.count(e.Scrolled.DY / notch) }

func (w *Wheel) count(by float32) int {
	w.rest += by
	n := int(w.rest)
	w.rest -= float32(n)
	return n
}
