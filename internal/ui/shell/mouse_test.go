package shell

import (
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"github.com/obstinix/PyxForge/internal/ui/codeedit"
	"github.com/obstinix/PyxForge/internal/ui/mousetest"
)

// lineAt is the canvas position of a column of a document's line (0-based), as drawn.
func lineAt(d *nativeDoc, line, col int) fyne.Position {
	p := d.ed.PointOf(codeedit.Pos{Line: line, Col: col})
	return fyne.CurrentApp().Driver().AbsolutePositionForObject(d.ed).Add(p)
}

// TestKeysActOnASelection: lines selected with the mouse are deleted by Backspace and Delete, and
// replaced by typing, wherever the pointer was let go: over the text, the tabs above it, the
// ribbon beside it or the status bar below.
func TestKeysActOnASelection(t *testing.T) {
	const text = "one\ntwo\nthree\nfour\nfive\n"
	s, root, _ := newNativeShell(t, map[string]string{"a.txt": text})
	s.win.Resize(fyne.NewSize(1200, 800))
	s.OpenFile(filepath.Join(root, "a.txt"))
	d := s.activeDoc()
	s.win.Canvas().Focus(d.ed)
	m := mousetest.New(s.win.Canvas())
	from := lineAt(d, 3, 4) // the end of "four"
	ends := map[string]fyne.Position{
		"in the text":      lineAt(d, 0, 0).AddXY(1, 0),
		"over the tabs":    fyne.NewPos(lineAt(d, 0, 0).X+1, mousetest.Centre(d.ed).Y-d.ed.Size().Height/2-15),
		"on the ribbon":    fyne.NewPos(10, lineAt(d, 0, 0).Y),
		"over the menu":    fyne.NewPos(lineAt(d, 0, 0).X+1, 10),
		"on the statusbar": fyne.NewPos(40, 795),
	}
	for name, to := range ends {
		for key, want := range map[fyne.KeyName]string{fyne.KeyBackspace: "", fyne.KeyDelete: "", "x": "x"} {
			m.Drag(from, to)
			picked := d.ed.SelectedText()
			if picked == "" {
				t.Fatalf("%s: nothing is selected", name)
			}
			if s.win.Canvas().Focused() != fyne.Focusable(d.ed) {
				t.Errorf("%s: the editor lost the keyboard to %T", name, s.win.Canvas().Focused())
			}
			typeOn(s.win.Canvas(), key)
			got := d.ed.Buf.Text()
			if len(got) != len(text)-len(picked)+len(want) || d.ed.HasSelection() {
				t.Errorf("%s, %s: of %q selected, the text is now %q", name, key, picked, got)
			}
			d.ed.Undo()
			if d.ed.Buf.Text() != text {
				t.Fatalf("undone, the text is %q", d.ed.Buf.Text())
			}
		}
	}
}

// walkObjects runs f on o and everything drawn in it.
func walkObjects(o fyne.CanvasObject, f func(fyne.CanvasObject)) {
	if o == nil || !o.Visible() {
		return
	}
	f(o)
	switch w := o.(type) {
	case *fyne.Container:
		for _, c := range w.Objects {
			walkObjects(c, f)
		}
	case fyne.Widget:
		for _, c := range test.WidgetRenderer(w).Objects() {
			walkObjects(c, f)
		}
	}
}

// typeOn types a key as Fyne's driver sends it: to what has focus, else to the canvas.
func typeOn(c fyne.Canvas, key fyne.KeyName) {
	r := []rune(string(key))
	switch f := c.Focused(); {
	case len(r) == 1 && f != nil:
		f.TypedRune(r[0])
	case len(r) == 1:
		c.OnTypedRune()(r[0])
	case f != nil:
		f.TypedKey(&fyne.KeyEvent{Name: key})
	default:
		c.OnTypedKey()(&fyne.KeyEvent{Name: key})
	}
}

// TestKeysAfterAClickElsewhere: after a click on a button or the status bar, which takes keyboard
// focus from the editor, Backspace still deletes the selection that shows; with a dialog open it
// does not.
func TestKeysAfterAClickElsewhere(t *testing.T) {
	s, root, _ := newNativeShell(t, map[string]string{"a.txt": "one\ntwo\n"})
	s.win.Resize(fyne.NewSize(1200, 800))
	s.OpenFile(filepath.Join(root, "a.txt"))
	d := s.activeDoc()
	c := s.win.Canvas()
	d.ed.SelectAll()
	c.Unfocus()
	s.OpenSettings()
	c.OnTypedKey()(&fyne.KeyEvent{Name: fyne.KeyBackspace})
	if d.ed.Buf.Text() != "one\ntwo\n" {
		t.Fatal("a key typed in Settings changed the file behind it")
	}
	s.closeSettings()
	c.Unfocus()
	s.activate(regionEditor)
	typeOn(c, fyne.KeyBackspace)
	if d.ed.Buf.Text() != "" || c.Focused() != fyne.Focusable(d.ed) {
		t.Errorf("text %q, focus %T", d.ed.Buf.Text(), c.Focused())
	}
}

// TestShakyClicks: a click whose pointer moves a few points between press and release counts, on an
// explorer row, a tab, a section's header and a button in it.
func TestShakyClicks(t *testing.T) {
	s, root, _ := newNativeShell(t, map[string]string{"a.txt": "a\n", "b.txt": "b\n"})
	s.win.Resize(fyne.NewSize(1400, 900))
	m := mousetest.New(s.win.Canvas())
	for _, shake := range []fyne.Delta{{}, {DX: 3}, {DX: -2, DY: 4}, {DX: 5, DY: 4}} {
		s.FocusExplorer()
		for _, name := range []string{"a.txt", "b.txt"} {
			row := s.explorer.RowOf(name)
			if row == nil {
				t.Fatalf("%s has no row", name)
			}
			m.Click(mousetest.Centre(row), shake)
			if got := filepath.Base(s.activeFile()); got != name {
				t.Errorf("moved by %v: a click on %s shows %s", shake, name, got)
			}
		}
		s.OpenFile(filepath.Join(root, "a.txt"))
		s.OpenFile(filepath.Join(root, "b.txt"))
		m.Click(mousetest.Centre(s.editors.Button(s.nat.docFor(filepath.Join(root, "a.txt")).item)).AddXY(-8, 0), shake)
		if got := filepath.Base(s.activeFile()); got != "a.txt" {
			t.Errorf("moved by %v: a click on a.txt's tab shows %s", shake, got)
		}
		s.showPanel("registers")
		p := s.panels["registers"]
		open := p.open
		var head *sectionHead
		walkObjects(s.areas[areaRight].box, func(o fyne.CanvasObject) {
			if h, ok := o.(*sectionHead); ok && h.p == p && h.Visible() {
				head = h
			}
		})
		m.Click(mousetest.Centre(head).AddXY(-40, 0), shake)
		if p.open == open {
			t.Errorf("moved by %v: a click on a section's header did nothing", shake)
		}
	}
}

// TestPreviewTab: files clicked one after another share a tab; one double-clicked, edited or
// pinned keeps its own.
func TestPreviewTab(t *testing.T) {
	s, _, q := newNativeShell(t, map[string]string{"a.txt": "a\n", "b.txt": "b\n", "c.txt": "c\n", "d.txt": "d\n"})
	s.win.Resize(fyne.NewSize(1400, 900))
	s.FocusExplorer()
	m := mousetest.New(s.win.Canvas())
	click := func(name string, times int) {
		t.Helper()
		for range times {
			m.Click(mousetest.Centre(s.explorer.RowOf(name)), fyne.Delta{})
		}
	}
	tabs := func() (out []string) {
		for _, it := range s.editors.Items {
			if f := s.tabFile(it); f != "" {
				out = append(out, filepath.Base(f))
			}
		}
		return out
	}
	check := func(what string, want ...string) {
		t.Helper()
		got := tabs()
		if len(got) != len(want) {
			t.Fatalf("%s: tabs %v, want %v", what, got, want)
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("%s: tabs %v, want %v", what, got, want)
			}
		}
	}
	click("a.txt", 1)
	if s.win.Canvas().Focused() == fyne.Focusable(s.activeDoc().ed) {
		t.Error("one click took the keyboard from the tree")
	}
	if s.explorerFrame.Focused() {
		t.Error("a click draws the keyboard's focus ring")
	}
	s.win.Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	if !s.explorerFrame.Focused() {
		t.Error("the arrow keys draw no focus ring")
	}
	click("b.txt", 1)
	check("two files looked at", "b.txt")
	click("a.txt", 2)
	check("one double-clicked", "a.txt")
	q.pumpUntil(t, "the editor to take the keyboard", func() bool {
		return s.win.Canvas().Focused() == fyne.Focusable(s.activeDoc().ed)
	})
	if s.editors.Preview() != nil {
		t.Error("a double click left the file only looked at")
	}
	click("c.txt", 1)
	s.activeDoc().ed.TypedRune('x')
	click("d.txt", 1)
	check("one edited", "a.txt", "c.txt", "d.txt")
	click("b.txt", 1)
	check("the last only looked at", "a.txt", "c.txt", "b.txt")
}

// TestMiddleClickOnATab closes it once, and a slight move with it does not click another.
func TestMiddleClickOnATab(t *testing.T) {
	s, root, _ := newNativeShell(t, map[string]string{"a.txt": "a\n", "b.txt": "b\n"})
	s.win.Resize(fyne.NewSize(1200, 800))
	s.OpenFile(filepath.Join(root, "a.txt"))
	s.OpenFile(filepath.Join(root, "b.txt"))
	a := s.nat.docFor(filepath.Join(root, "a.txt"))
	m := mousetest.New(s.win.Canvas())
	at := mousetest.Centre(s.editors.Button(a.item))
	m.Move(at)
	m.Press(desktop.MouseButtonTertiary)
	m.Move(at.AddXY(3, 1))
	m.Release()
	if s.nat.docFor(filepath.Join(root, "a.txt")) != nil || filepath.Base(s.activeFile()) != "b.txt" {
		t.Errorf("a.txt is open: %v; showing %s", s.nat.docFor(filepath.Join(root, "a.txt")) != nil, s.activeFile())
	}
}

// TestEditMenuAfterItsClick: the Edit menu acts on the editor though the click that opened it took
// keyboard focus away.
func TestEditMenuAfterItsClick(t *testing.T) {
	s, root, _ := newNativeShell(t, map[string]string{"a.txt": "one\n"})
	s.OpenFile(filepath.Join(root, "a.txt"))
	d := s.activeDoc()
	d.ed.SelectAll()
	s.win.Canvas().Unfocus()
	if s.editTarget() != fyne.Focusable(d.ed) {
		t.Fatal("the Edit menu has nothing to act on")
	}
	s.editAction("cut")
	if d.ed.Buf.Text() != "" || s.app.Clipboard().Content() != "one\n" {
		t.Errorf("cut left %q, clipboard %q", d.ed.Buf.Text(), s.app.Clipboard().Content())
	}
}
