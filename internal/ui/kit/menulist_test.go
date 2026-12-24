package kit

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// TestMenuList: the arrows go through the rows, past the lines and round the ends; Enter and a click
// choose; a greyed-out row says why and is not chosen; and a row's key can be read.
func TestMenuList(t *testing.T) {
	test.NewTempApp(t)
	tips := NewTooltips()
	tips.Delay = 0
	open, save, quit := fyne.NewMenuItem("Open…", nil), fyne.NewMenuItem("Save", nil), fyne.NewMenuItem("Exit", nil)
	save.Disabled = true
	l := NewMenuList([]*fyne.MenuItem{open, save, fyne.NewMenuItemSeparator(), quit})
	l.Keys = func(it *fyne.MenuItem) string { return map[*fyne.MenuItem]string{open: "Ctrl+O", save: "Ctrl+S"}[it] }
	l.Why = func(*fyne.MenuItem) string { return "No file is open" }
	var chosen, refused []*fyne.MenuItem
	l.OnChosen = func(it *fyne.MenuItem) { chosen = append(chosen, it) }
	l.OnRefused = func(it *fyne.MenuItem) { refused = append(refused, it) }
	w := test.NewTempWindow(t, container.NewStack(container.NewWithoutLayout(l), tips.Layer()))
	w.Resize(fyne.NewSize(500, 300))
	l.Resize(l.MinSize())

	if h := l.MinSize().Height; h != 3*menuRow+menuLine+2*theme.Space1 {
		t.Errorf("three rows and a line are %v high", h)
	}
	for _, want := range []*fyne.MenuItem{open, save, quit, open} {
		if l.Step(1); l.At() != want {
			t.Fatalf("Down is on %v, not %q", l.At(), want.Label)
		}
	}
	if l.Step(-1); l.At() != quit {
		t.Fatal("Up from the first row is not on the last")
	}
	if tips.Text() != "" {
		t.Errorf("a row that works says %q", tips.Text())
	}
	l.Choose()
	l.Step(-1)
	if tips.Text() != "No file is open" {
		t.Errorf("the keys on a greyed-out row say %q", tips.Text())
	}
	l.Choose()
	if len(chosen) != 1 || chosen[0] != quit || len(refused) != 1 || refused[0] != save {
		t.Errorf("chosen %d, refused %d", len(chosen), len(refused))
	}

	at := func(i int) *desktop.MouseEvent {
		return &desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(20, l.top(i)+4)}}
	}
	l.MouseMoved(at(0))
	if tips.Text() != "" || l.At() != open {
		t.Error("the pointer on another row left the reason of the one before")
	}
	l.MouseMoved(at(2))
	if l.At() != nil {
		t.Error("a line between groups is a row")
	}
	test.TapAt(l, at(0).Position)
	if len(chosen) != 2 || chosen[1] != open {
		t.Error("a click on Open… did not choose it")
	}
	l.MouseOut()
	if l.At() != nil {
		t.Error("a row is lit with the pointer gone")
	}

	was := theme.CurrentMaterial()
	t.Cleanup(func() { theme.SetMaterial(was, 0) })
	for _, m := range []theme.Material{theme.Glass, theme.Flat} {
		theme.SetMaterial(m, 0)
		l.Refresh()
		tk := theme.Current()
		if c := theme.Contrast(l.r.rows[0].keys.Role.color(tk), tk.Surface.Overlay); c < 4.5 {
			t.Errorf("material %v: a row's key has %.2f:1", m, c)
		}
	}
}
