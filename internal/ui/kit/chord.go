package kit

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// Chord runs the window's command for a shortcut and reports whether there is one. Fyne gives a
// shortcut to the control that has the keyboard and to nothing else, so a control that takes
// shortcuts of its own hands Chord the rest: without it Ctrl+Shift+P and every other key of the
// window would be dead while that control has the keyboard. The shell sets it.
var Chord = func(fyne.Shortcut) bool { return false }

// Field is Fyne's text field with the window's keys working in it (Chord). Copy, paste, undo and
// moving by words stay the field's own: the window has no commands on those.
type Field struct {
	widget.Entry
}

// clipText is how Fyne's own constructors have an entry treat a long line: it scrolls.
const clipText = fyne.TextWrap(fyne.TextTruncateClip)

// NewField returns a one-line text field.
func NewField() *Field {
	f := &Field{}
	f.Wrapping = clipText
	f.ExtendBaseWidget(f)
	return f
}

// NewMultiLineField returns a text field of many lines.
func NewMultiLineField() *Field {
	f := &Field{}
	f.MultiLine, f.Wrapping = true, clipText
	f.ExtendBaseWidget(f)
	return f
}

// TypedShortcut implements fyne.Shortcutable.
func (f *Field) TypedShortcut(sc fyne.Shortcut) {
	if !Chord(sc) {
		f.Entry.TypedShortcut(sc)
	}
}
