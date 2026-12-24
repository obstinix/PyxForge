package kit

import "fyne.io/fyne/v2"

// gate is whether a control works now and, when it does not, why: every control that can be greyed
// out has one. A greyed-out control is never dead without a word. Its tooltip has the reason, and a
// click or a key on it shows that at once.
type gate struct {
	disabled bool
	why      string
}

// Disabled reports whether the control is greyed out.
func (g *gate) Disabled() bool { return g.disabled }

// allow sets the gate, and reports whether that changed it.
func (g *gate) allow(on bool, why string) bool {
	if on {
		why = ""
	}
	if g.disabled == !on && g.why == why {
		return false
	}
	g.disabled, g.why = !on, why
	return true
}

// tip is the control's tooltip: its name, and why it is greyed out when it is.
func (g *gate) tip(name string) string {
	if g.why == "" || name == "" {
		return name + g.why
	}
	return name + ": " + g.why
}

// closed reports whether the control is greyed out, and answers the click or the key on it with
// why.
func (g *gate) closed(o fyne.CanvasObject, name string) bool {
	if g.why != "" && active != nil {
		active.say(o, g.tip(name))
	}
	return g.disabled
}

// left takes the answer away when the pointer or the keyboard leaves the control.
func (g *gate) left(o fyne.CanvasObject) {
	if active != nil {
		active.leave(o)
	}
}
