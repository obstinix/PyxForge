package codeedit

import (
	"image/color"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"github.com/obstinix/PyxForge/internal/textbuf"
)

// TestNewlineOverASelection: Enter over a selection that starts on a longer line than it ends on
// replaces it, with the first line's indentation. (It read the cursor's line at the selection's
// start column, and crashed.)
func TestNewlineOverASelection(t *testing.T) {
	m := NewModel(textbuf.New("    a long first line {\nab\n"))
	m.Select(Range{Start: Pos{Line: 0, Col: 18}, End: Pos{Line: 1, Col: 1}})
	m.Newline()
	if got := m.Buf.Text(); got != "    a long first l\n    b\n" {
		t.Errorf("Enter gave %q", got)
	}
	if m.Cur != (Pos{Line: 1, Col: 4}) {
		t.Errorf("the cursor is at %v", m.Cur)
	}
}

// TestReadOnlyKeepsStill: no editing key changes a read-only document or moves its cursor. (The
// cursor moved as if the edit had been made, to line -1, and the next key crashed.)
func TestReadOnlyKeepsStill(t *testing.T) {
	const text = "f(){}\n\n  x\n"
	for name, key := range map[string]func(m *Model){
		"type": func(m *Model) { m.Type('(') }, "enter": (*Model).Newline, "backspace": (*Model).Backspace,
		"delete": (*Model).Delete, "tab": (*Model).Tab, "outdent": (*Model).Outdent, "comment": (*Model).ToggleComment,
		"undo": (*Model).Undo, "redo": (*Model).Redo, "paste": func(m *Model) { m.Paste("p\nq") },
	} {
		for _, at := range []Range{{Start: Pos{Line: 0, Col: 4}, End: Pos{Line: 0, Col: 4}}, {End: Pos{Line: 2, Col: 1}}} {
			b := textbuf.New(text)
			b.ReadOnly = true
			m := NewModel(b)
			m.LineComment = "//"
			m.Select(at)
			key(m)
			key(m)
			if b.Text() != text || m.Selection() != at {
				t.Errorf("%s at %v: text %q, selection %v", name, at, b.Text(), m.Selection())
			}
		}
	}
}

// TestFoldsFollowTheirLines: lines added or removed above a fold move it, an undo moves it
// back, and a fold whose lines go is dropped.
func TestFoldsFollowTheirLines(t *testing.T) {
	m := NewModel(textbuf.New("top\nint f() {\n  a;\n  b;\n}\nend\n"))
	m.ToggleFold(1)
	m.SetCursor(Pos{}, false)
	m.Newline()
	if got := m.VisibleLines(0, 10); !slices.Equal(got, []int{0, 1, 2, 5, 6, 7}) {
		t.Errorf("with a line above the fold, lines %v show", got)
	}
	m.Undo()
	if got := m.VisibleLines(0, 10); !slices.Equal(got, []int{0, 1, 4, 5, 6}) {
		t.Errorf("after undo, lines %v show", got)
	}
	m.Buf.Delete(Range{End: Pos{Line: 5}})
	if len(m.folds) != 0 {
		t.Errorf("the fold outlived its lines: %v", m.folds)
	}
}

// TestMarksFollowTheirLines: gutter marks, problems and lines shown whole move with the text.
func TestMarksFollowTheirLines(t *testing.T) {
	test.NewTempApp(t)
	e, _, _ := open(t, "a.txt", "one\ntwo\nthree\n")
	e.SetMarks(map[int]color.NRGBA{1: {R: 1}})
	e.SetDiagnostics([]Diagnostic{{Range: Range{Start: Pos{Line: 1}, End: Pos{Line: 1, Col: 3}}}, {Range: Range{Start: Pos{Line: 0}, End: Pos{Line: 0, Col: 3}}}})
	e.ShowWholeLine(2)
	e.Buf.Insert(Pos{}, "new\n")
	if _, ok := e.Marks()[2]; !ok || len(e.Marks()) != 1 {
		t.Errorf("marks %v", e.Marks())
	}
	if d := e.Diagnostics(); d[0].Range.Start.Line != 2 || d[0].Range.End.Line != 2 || d[1].Range.Start.Line != 1 {
		t.Errorf("problems %+v", d)
	}
	if !e.whole[3] || e.whole[2] {
		t.Errorf("whole lines %v", e.whole)
	}
	e.Buf.Delete(Range{Start: Pos{Line: 2}, End: Pos{Line: 3}})
	if len(e.Marks()) != 0 || len(e.Diagnostics()) != 1 {
		t.Errorf("after the line went: marks %v, problems %+v", e.Marks(), e.Diagnostics())
	}
}

// TestResizeDrawsTheRest: an editor made larger shows the lines and the width it gained at once. It
// waited for the next change, so a window that was maximized had an empty foot.
func TestResizeDrawsTheRest(t *testing.T) {
	test.NewTempApp(t)
	e, _, _ := open(t, "a.txt", strings.Repeat("line\n", 200))
	e.Resize(fyne.NewSize(300, 6*e.cellH))
	e.Resize(fyne.NewSize(900, 30*e.cellH))
	lines, wide := 0, float32(0)
	for _, o := range test.WidgetRenderer(e).Objects() {
		switch o := o.(type) {
		case *canvas.Text:
			if o.Text == "line" {
				lines++
			}
		case *canvas.Rectangle:
			wide = max(wide, o.Position().X+o.Size().Width)
		}
	}
	if lines < 30 || wide < 899 {
		t.Errorf("%d lines are drawn and the current line ends at %v, want 30 and 900", lines, wide)
	}
}

// TestSlowScrollAddsUp: small wheel and touchpad movements, each less than a line, scroll once
// they add up to one. (Each was cut to nothing, so a slow swipe did not scroll at all.)
func TestSlowScrollAddsUp(t *testing.T) {
	test.NewTempApp(t)
	e, _, _ := open(t, "a.txt", strings.Repeat("line\n", 200))
	for range 20 {
		e.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, -3)})
	}
	if e.top != 7 { // 60 of the 25 to a notch, three lines each: 7.2
		t.Errorf("scrolled to line %d", e.top)
	}
}

// TestHoverBoxGoesWithThePointer: the box a problem shows under the pointer closes when the
// pointer leaves it; one asked for by key stays.
func TestHoverBoxGoesWithThePointer(t *testing.T) {
	test.NewTempApp(t)
	e, _, _ := open(t, "a.txt", "bad line\nfine\n")
	e.SetDiagnostics([]Diagnostic{{Message: "wrong", Range: Range{End: Pos{Col: 3}}}})
	at := func(line, col int) *desktop.MouseEvent {
		return &desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(e.gutterWidth()+(float32(col)+0.3)*e.cellW, (float32(line)+0.5)*e.cellH)}}
	}
	e.MouseMoved(at(0, 1))
	if e.info != "wrong" {
		t.Fatalf("over the problem the box says %q", e.info)
	}
	e.MouseMoved(at(1, 1))
	if e.info != "" {
		t.Errorf("off the problem the box still says %q", e.info)
	}
	e.MouseMoved(at(0, 1))
	e.MouseOut()
	if e.info != "" {
		t.Errorf("outside the editor the box still says %q", e.info)
	}
	e.info = "asked for"
	e.MouseMoved(at(1, 1))
	if e.info != "asked for" {
		t.Error("moving the pointer closed a box it had not opened")
	}
}
