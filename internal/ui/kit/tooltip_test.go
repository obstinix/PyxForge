package kit

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"github.com/obstinix/PyxForge/internal/ui/icons"
)

// TestTooltips: resting on an icon button shows its label under it, inside the window;
// leaving, or clicking, hides it; a button with no label has none.
func TestTooltips(t *testing.T) {
	test.NewTempApp(t)
	tips := NewTooltips()
	tips.Delay = 0
	b := NewIconButton(icons.Refresh, "Reload Explorer", func() {})
	plain := NewIconButton(icons.X, "", func() {})
	content := container.NewStack(container.NewVBox(b, plain), tips.Layer())
	w := test.NewTempWindow(t, content)
	w.Resize(fyne.NewSize(400, 300))

	b.MouseIn(nil)
	if tips.Text() != "Reload Explorer" {
		t.Fatalf("tooltip %q", tips.Text())
	}
	if tips.tip.Position().Y < b.Position().Y+b.Size().Height {
		t.Errorf("the tooltip covers its button: tip at %v, button %v+%v", tips.tip.Position(), b.Position(), b.Size())
	}
	b.MouseOut()
	if tips.Text() != "" {
		t.Error("the tooltip stayed after the pointer left")
	}
	b.MouseIn(nil)
	test.Tap(b)
	if tips.Text() != "" {
		t.Error("the tooltip stayed after a click")
	}
	// Greyed out, it says why: under the pointer, and at once at a click or a key.
	b.Allow(false, "no folder is open")
	b.MouseIn(nil)
	if tips.Text() != "Reload Explorer: no folder is open" {
		t.Errorf("a greyed-out button's tooltip is %q", tips.Text())
	}
	b.MouseOut()
	b.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if tips.Text() == "" {
		t.Error("Enter on a greyed-out button says nothing")
	}
	b.FocusLost()
	if tips.Text() != "" {
		t.Error("the tooltip stayed after the keyboard left")
	}
	word := NewButton("Commit", func() { t.Error("a greyed-out button ran") })
	word.Allow(false, "nothing is staged")
	content.Add(word)
	test.Tap(word)
	if tips.Text() != "nothing is staged" {
		t.Errorf("a click on a greyed-out button says %q", tips.Text())
	}
	word.Enable()
	word.MouseOut()
	word.MouseIn(nil)
	if tips.Text() != "" {
		t.Errorf("a button that works has the tooltip %q", tips.Text())
	}
	plain.MouseIn(nil)
	if tips.Text() != "" {
		t.Error("a button with no label showed a tooltip")
	}
}

// TestTooltipsOverDialogs: a control of an overlay has its tooltip in that overlay, which covers the
// window's own layer; the next control of the window has it in the window again.
func TestTooltipsOverDialogs(t *testing.T) {
	test.NewTempApp(t)
	tips := NewTooltips()
	tips.Delay = 0
	b := NewIconButton(icons.Refresh, "Reload Explorer", func() {})
	w := test.NewTempWindow(t, container.NewStack(container.NewVBox(b), tips.Layer()))
	w.Resize(fyne.NewSize(400, 300))
	shut := NewIconButton(icons.X, "Close", func() {})
	dialog := container.NewWithoutLayout(container.NewVBox(shut))
	shut.Resize(shut.MinSize())
	dialog.Objects[0].Move(fyne.NewPos(100, 100))
	dialog.Objects[0].Resize(shut.MinSize())
	w.Canvas().Overlays().Add(dialog)
	shut.MouseIn(nil)
	if tips.Text() != "Close" || dialog.Objects[len(dialog.Objects)-1] != fyne.CanvasObject(tips.tip) {
		t.Fatalf("the dialog's own tooltip %q is not in the dialog", tips.Text())
	}
	if p := tips.tip.Position(); p.X != 100 || p.Y <= 100+shut.Size().Height {
		t.Errorf("it is at %v, not under its button", p)
	}
	shut.MouseOut()
	w.Canvas().Overlays().Remove(dialog)
	b.MouseIn(nil)
	if tips.Text() != "Reload Explorer" || len(tips.layer.Objects) != 1 || len(dialog.Objects) != 1 {
		t.Error("the tooltip did not come back to the window")
	}
}
