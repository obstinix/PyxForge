package codeedit

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"fyne.io/fyne/v2/test"

	"github.com/obstinix/PyxForge/internal/syntax"
	"github.com/obstinix/PyxForge/internal/textbuf"
)

// TestColoursFollowEdits: right after an edit, before the document is coloured again, the text
// around it has the colours a fresh colouring gives.
func TestColoursFollowEdits(t *testing.T) {
	const text = "int one = 1; // first\n/* a\n b */ return \"two words\";\nint three;\n"
	for _, tc := range []struct {
		name     string
		from, to Pos
		text     string
	}{
		{"a space before the comment", Pos{Line: 0, Col: 12}, Pos{Line: 0, Col: 12}, "  "},
		{"at the end of a comment", Pos{Line: 0, Col: 21}, Pos{Line: 0, Col: 21}, " one"},
		{"inside a string", Pos{Line: 2, Col: 19}, Pos{Line: 2, Col: 19}, "ab"},
		{"a new line", Pos{Line: 0, Col: 12}, Pos{Line: 0, Col: 12}, "\n"},
		{"two lines joined", Pos{Line: 2, Col: 27}, Pos{Line: 3, Col: 0}, " "},
		{"a word deleted", Pos{Line: 2, Col: 16}, Pos{Line: 2, Col: 20}, ""},
		{"a line put in", Pos{Line: 3, Col: 0}, Pos{Line: 3, Col: 0}, "\n"},
		{"everything deleted", Pos{}, Pos{Line: 4}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			buf := textbuf.New(text)
			e := New(buf, filepath.Join(t.TempDir(), "a.c"))
			e.Dispatch = func(func()) {} // no colouring arrives
			e.Resize(fyne.NewSize(800, 200))
			test.WidgetRenderer(e).Refresh()
			if len(e.spans) == 0 {
				t.Fatal("the document was not coloured when it opened")
			}
			buf.Replace(textbuf.Range{Start: tc.from, End: tc.to}, tc.text)
			want := e.hl.Lines(buf.Text())
			if len(e.spans) != len(want) {
				t.Fatalf("%d lines of colours for %d", len(e.spans), len(want))
			}
			for l := range want {
				if !slices.Equal(e.spans[l], want[l]) {
					t.Errorf("line %d %q: %v, want %v", l, string(buf.Line(l)), e.spans[l], want[l])
				}
			}
		})
	}
}

// TestColouredAgainAfterAnEdit: the document is coloured again behind an edit, and a key never
// waits for it.
func TestColouredAgainAfterAnEdit(t *testing.T) {
	test.NewTempApp(t)
	buf := textbuf.New("in one;\n")
	e := New(buf, "a.c")
	jobs := make(chan func(), 8)
	e.Dispatch = func(f func()) { jobs <- f }
	e.Resize(fyne.NewSize(800, 200))
	r := test.WidgetRenderer(e)
	r.Refresh()
	e.SetCursor(Pos{Col: 2}, false)
	e.TypedRune('t')
	r.Refresh()
	for {
		select {
		case f := <-jobs:
			f()
		case <-time.After(5 * time.Second):
			t.Fatalf("never coloured again: %v", e.spans)
		}
		if len(e.spans[0]) > 0 && e.spans[0][0] == (syntax.Span{Start: 0, End: 3, Kind: syntax.Type}) {
			return
		}
	}
}
