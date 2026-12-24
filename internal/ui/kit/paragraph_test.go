package kit

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// TestParagraphWraps: a paragraph is wrapped at word boundaries, not cut off at the edge.
func TestParagraphWraps(t *testing.T) {
	test.NewTempApp(t)
	p := NewParagraph("a long caption that should wrap at word boundaries rather than run off the edge", Tertiary)
	if p.Wrapping != fyne.TextWrapWord {
		t.Error("a paragraph does not wrap")
	}
}
