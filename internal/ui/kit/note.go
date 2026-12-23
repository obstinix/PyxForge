package kit

import (
	"fyne.io/fyne/v2"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Note is quiet text that wraps or shortens: tertiary text, for hints, counts and paths. Fyne's
// low-importance label looks alike but takes the colour of a disabled control, which is too
// faint to read. It keeps a label's insets, so the two line up.
type Note struct {
	widget.RichText
	Text string // set it with SetText
	seg  *widget.TextSegment
}

// NewNote returns a note of one line; set Wrapping or Truncation for more.
func NewNote(text string) *Note {
	n := &Note{Text: text, seg: &widget.TextSegment{Text: text, Style: widget.RichTextStyle{
		ColorName: fynetheme.ColorNamePlaceHolder, // the Fyne theme maps it to tertiary text
		Inline:    true, SizeName: fynetheme.SizeNameText}}}
	n.Segments = []widget.RichTextSegment{n.seg}
	n.Scroll = fyne.ScrollNone // the zero value scrolls, and hides how large the text is
	n.ExtendBaseWidget(n)
	return n
}

// Small gives the note the caption size, and returns it.
func (n *Note) Small() *Note {
	n.seg.Style.SizeName = fynetheme.SizeNameCaptionText
	return n
}

// Align sets where the note's text stands, and returns it.
func (n *Note) Align(a fyne.TextAlign) *Note {
	n.seg.Style.Alignment = a
	return n
}

// SetText changes the note.
func (n *Note) SetText(text string) {
	if n.Text == text {
		return
	}
	n.Text, n.seg.Text = text, text
	n.Refresh()
}
