package kit

import (
	"fyne.io/fyne/v2"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// NewParagraph is body text that wraps at word boundaries to the width it is given: captions
// and explanations longer than one line. Text (a single canvas line) is cut off at the edge.
// Primary, Secondary and Tertiary are the only roles a paragraph takes.
func NewParagraph(text string, r Role) *widget.RichText {
	name := fynetheme.ColorNameForeground
	switch r {
	case Secondary:
		name = theme.ColorNameTextSecondary
	case Tertiary:
		name = fynetheme.ColorNamePlaceHolder // the Fyne theme maps it to tertiary text
	}
	p := widget.NewRichText(&widget.TextSegment{Text: text,
		Style: widget.RichTextStyle{ColorName: name, Inline: true, SizeName: fynetheme.SizeNameText, TextStyle: fyne.TextStyle{}}})
	p.Wrapping = fyne.TextWrapWord
	return p
}
