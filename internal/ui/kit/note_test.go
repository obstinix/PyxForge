package kit

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// A note takes a label's place without moving anything: the same size for the same text, on
// one line and wrapped.
func TestNoteSizesAsALabel(t *testing.T) {
	test.NewTempApp(t)
	const text = "Files open in PyxForge's editor. Language servers installed on this computer add completion."
	n, l := NewNote(""), widget.NewLabel("")
	n.SetText(text)
	l.SetText(text)
	if n.MinSize() != l.MinSize() {
		t.Errorf("one line: the note needs %v, a label %v", n.MinSize(), l.MinSize())
	}
	n.Wrapping, l.Wrapping = fyne.TextWrapWord, fyne.TextWrapWord
	n.Refresh()
	l.Refresh()
	for _, w := range []float32{400, 200} {
		n.Resize(fyne.NewSize(w, 10))
		l.Resize(fyne.NewSize(w, 10))
		if n.MinSize() != l.MinSize() {
			t.Errorf("wrapped at %v: the note needs %v, a label %v", w, n.MinSize(), l.MinSize())
		}
	}
}
