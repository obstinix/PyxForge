package shell

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"github.com/obstinix/PyxForge/internal/ui/termview"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// The breadcrumb gives way to the buttons beside it: in a narrow window it drops folders from
// its start and keeps the file's name.
func TestBreadcrumbGivesWay(t *testing.T) {
	s, _ := newTestShell(t)
	s.crumbParts = []string{"PyxForge", "examples", "boot-sector", "boot.asm"}
	buttons := s.headerRow.Objects[1]
	for _, w := range []float32{900, 620, 560, 440, 400, 200} {
		s.headerRow.Resize(fyne.NewSize(w, 32))
		s.headerRow.Layout.Layout(s.headerRow.Objects, fyne.NewSize(w, 32))
		if !s.crumb.Visible() {
			if w > 440 {
				t.Errorf("at %v the breadcrumb is hidden though the file's name fits", w)
			}
			continue
		}
		if s.crumb.Position().X < 0 || s.crumb.Position().X+s.crumb.Size().Width > buttons.Position().X {
			t.Errorf("at %v the breadcrumb %q runs under the buttons", w, s.crumb.Text)
		}
		if !strings.HasSuffix(s.crumb.Text, "boot.asm") {
			t.Errorf("at %v the breadcrumb %q lost the file's name", w, s.crumb.Text)
		}
	}
}

// A decision dialog's buttons stand at its right, as every dialog's do.
func TestDecisionButtonsAtTheRight(t *testing.T) {
	s, _ := newTestShell(t)
	s.win.Resize(fyne.NewSize(1000, 700))
	s.choose("Branch has changes", "Switch anyway?", choice{label: "Switch", primary: true, run: func() {}})
	d := s.lastDialog.(*pyxDialog)
	last := d.foot.Objects[len(d.foot.Objects)-1]
	if b, ok := last.(*dialogButton); !ok || b.Text != "Switch" {
		t.Fatalf("the last button is %#v, want Switch", last)
	}
	if right := last.Position().X + last.Size().Width; right < d.foot.Size().Width-1 {
		t.Errorf("the default button ends at %v of %v", right, d.foot.Size().Width)
	}
}

// The split in a dock panel moves with its sash, keeps each part its least width, and goes
// back on a double click.
func TestSashSplit(t *testing.T) {
	newTestShell(t)
	a, b := canvas.NewRectangle(nil), canvas.NewRectangle(nil)
	a.SetMinSize(fyne.NewSize(50, 10))
	b.SetMinSize(fyne.NewSize(80, 10))
	box := newSashSplit(0.5, a, b)
	box.Resize(fyne.NewSize(401, 100))
	l := box.Layout.(*sashSplit)
	if a.Size().Width != 200 || b.Size().Width != 200 {
		t.Fatalf("halves are %v and %v wide", a.Size().Width, b.Size().Width)
	}
	for _, c := range []struct{ dx, want float32 }{{60, 260}, {1000, 320}, {-1000, 50}} {
		l.at = l.first
		l.drag(c.dx, a, b)
		l.Layout(box.Objects, box.Size())
		if got := a.Size().Width; got < c.want-1 || got > c.want+1 {
			t.Errorf("dragged by %v the left part is %v wide, want %v", c.dx, got, c.want)
		}
	}
}

// The breadcrumb names the file on view, whichever way its tab was chosen: a click on a tab
// left it, and the Outline, on the file before.
func TestBreadcrumbFollowsTheTab(t *testing.T) {
	s, root, q := newNativeShell(t, map[string]string{"a.c": "int a;\n", "b.c": "int b;\n"})
	for _, name := range []string{"a.c", "b.c"} {
		s.OpenFile(filepath.Join(root, name))
		q.pumpUntil(t, name+" open", func() bool { return s.activeFile() == filepath.Join(root, name) })
	}
	last := func() string { return s.crumbParts[len(s.crumbParts)-1] }
	if last() != "b.c" {
		t.Fatalf("the breadcrumb ends in %q with b.c open", last())
	}
	s.editors.Select(s.editors.Items[0]) // as a click on the tab does
	if last() != "a.c" {
		t.Errorf("a.c's tab was chosen; the breadcrumb ends in %q", last())
	}
	s.moveToGroup(s.editors.Items[1], 1)
	if last() != "b.c" {
		t.Errorf("b.c moved to a second group; the breadcrumb ends in %q", last())
	}
	s.focusGroup(1)
	if last() != "a.c" {
		t.Errorf("the first group is active; the breadcrumb ends in %q", last())
	}
}

// drawn is what o draws: the colour and place of every text, shape and picture in view. Painting
// it for each panel would take minutes under the race detector.
func drawn(o fyne.CanvasObject) []string {
	var out []string
	var walk func(o fyne.CanvasObject, at fyne.Position)
	walk = func(o fyne.CanvasObject, at fyne.Position) {
		if o == nil || !o.Visible() {
			return
		}
		at = at.Add(o.Position())
		look := ""
		switch o := o.(type) {
		case *fyne.Container:
			for _, c := range o.Objects {
				walk(c, at)
			}
			return
		case *termview.View: // its ground alone: a shell may print between two looks
			walk(test.WidgetRenderer(o).Objects()[0], at)
			return
		case fyne.Widget:
			for _, c := range test.WidgetRenderer(o).Objects() {
				walk(c, at)
			}
			return
		case *canvas.Text:
			look = fmt.Sprint(o.Text, o.Color, o.TextSize)
		case *canvas.Rectangle:
			look = fmt.Sprint(o.FillColor, o.StrokeColor)
		case *canvas.Image:
			if o.Resource != nil {
				look = o.Resource.Name() + fmt.Sprint(len(o.Resource.Content()))
			}
		}
		out = append(out, fmt.Sprintf("%T %s %v %v", o, look, at, o.Size()))
	}
	walk(o, fyne.Position{})
	return out
}

// A panel that was out of sight while the theme changed shows the new colours when it is opened.
func TestHiddenPanelsTakeTheTheme(t *testing.T) {
	s, _, _ := newNativeShell(t, map[string]string{"a.c": "int a;\n"})
	s.win.Resize(fyne.NewSize(1200, 800))
	s.showMachineTools()
	s.SetSelection(theme.Selection{PaletteID: theme.PureBlack.ID, AccentID: theme.Crimson.ID})
	for id := range s.panels { // every panel has been seen in the first theme
		s.showPanel(id)
		drawn(s.panels[id].item.Content)
	}
	s.SetSelection(theme.Selection{PaletteID: theme.InkPaper.ID, AccentID: theme.Amber.ID})
	for id := range s.panels {
		s.showPanel(id)
		if !s.panelShown(id) {
			continue
		}
		got := drawn(s.panels[id].item.Content)
		if a := s.panels[id].where; a.id == areaBottom {
			a.tabs.Selected().Content.Refresh()
		} else {
			a.body.Refresh()
		}
		if now := drawn(s.panels[id].item.Content); !slices.Equal(got, now) {
			t.Errorf("%s is not drawn as the new theme and its place have it until it is drawn twice", id)
		}
	}
}
