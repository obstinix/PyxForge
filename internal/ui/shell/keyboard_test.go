package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/obstinix/PyxForge/internal/ui/kit"
)

// TestKeysWorkWhereverTheKeyboardIs: Fyne gives a shortcut to the control with the keyboard and to
// nothing else. In every panel, whatever has it, the window's own keys still work: a text field, the
// Explorer, the editor, a terminal, a graph.
func TestKeysWorkWhereverTheKeyboardIs(t *testing.T) {
	s, root, q := newEditorShell(t)
	s.win.Resize(fyne.NewSize(1440, 900))
	f := filepath.Join(root, "a.md")
	if err := os.WriteFile(f, []byte("# a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.OpenFile(f)
	s.openGraph()
	q.rest()
	c := s.win.Canvas()
	key := s.cmdKeys["view.commands"]
	tried := map[string]bool{}
	try := func(where string) {
		var walk func(o fyne.CanvasObject)
		walk = func(o fyne.CanvasObject) {
			if o == nil || !o.Visible() {
				return
			}
			if w, ok := o.(fyne.Shortcutable); ok {
				kind := fmt.Sprintf("%T", o)
				tried[kind] = true
				w.TypedShortcut(key)
				if !s.palette.Visible() {
					t.Errorf("%s: %s is dead in a %s", where, shortcutLabel(key), kind)
				}
				s.palette.Hide()
			}
			switch o := o.(type) {
			case *fyne.Container:
				for _, child := range o.Objects {
					walk(child)
				}
			case fyne.Widget:
				for _, child := range test.WidgetRenderer(o).Objects() {
					walk(child)
				}
			}
		}
		walk(c.Content())
	}
	for id := range s.panels {
		s.showPanel(id)
		q.rest()
		try("panel " + id)
	}
	s.OpenFile(f)
	s.find.open(true)
	try("Find")
	for _, kind := range []string{"*kit.Field", "*explorer.tree", "*codeedit.Editor", "*termview.View", "*graphview.View", "*shell.findEntry"} {
		if !tried[kind] {
			t.Errorf("no %s was tried", kind)
		}
	}

	// Not over a dialog: the keys act on the window it covers.
	s.OpenSettings()
	kit.Chord(key)
	if s.palette.Visible() {
		t.Error("the palette opened over Settings by its key")
	}
	s.closeSettings()
}
