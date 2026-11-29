package shell

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/obstinix/PyxForge/internal/ui/kit"
)

// TestDialogFrame (Phase 9): a dialog is PyxForge's frame, not Fyne's: the title in a header row
// with a close button that answers as Cancel, the body on a plate, the buttons right-aligned with
// the default action last, at least dialogMinW wide and centred; every close callback runs.
func TestDialogFrame(t *testing.T) {
	s, _ := newTestShell(t)
	s.win.Resize(fyne.NewSize(1200, 800))
	var answer *bool
	d := escConfirm("Delete boot.asm?", "It goes to the recycle bin.", func(ok bool) { answer = &ok }, s.win)
	closed := 0
	d.SetOnClosed(func() { closed++ })
	s.present(d, d.Confirm)

	top := s.win.Canvas().Overlays().Top()
	if top != d.layer {
		t.Fatalf("the dialog is not the top overlay: %T", top)
	}
	var title bool
	plates := 0
	for _, o := range test.LaidOutObjects(d.float) {
		switch o := o.(type) {
		case *kit.Text:
			title = title || (o.Text == "Delete boot.asm?" && o.Face == kit.Strong)
		case *kit.Plate:
			plates++
		}
	}
	if !title || plates != 1 {
		t.Errorf("header title %v, plates %d", title, plates)
	}
	no, yes := findDialogButton(top, "No"), findDialogButton(top, "Yes")
	if no == nil || yes == nil || yes.Variant != kit.ButtonCTA {
		t.Fatal("the dialog lacks No, or a Yes that is the default action")
	}
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject
	if !(pos(no).X < pos(yes).X) || pos(yes).X+yes.Size().Width < d.float.Position().X+d.float.Size().Width-40 {
		t.Errorf("buttons not right-aligned with Yes last: No at %v, Yes at %v, dialog %v+%v",
			pos(no), pos(yes), d.float.Position(), d.float.Size())
	}
	if w := d.float.Size().Width; w < dialogMinW {
		t.Errorf("the dialog is %v wide", w)
	}
	if c := d.float.Position().X + d.float.Size().Width/2; c < 595 || c > 605 {
		t.Errorf("the dialog is not centred: its middle is at %v", c)
	}

	test.Tap(d.close)
	if answer == nil || *answer {
		t.Error("the close button did not answer as Cancel")
	}
	if closed != 1 || len(s.modals) != 0 || s.win.Canvas().Overlays().Top() == d.layer {
		t.Errorf("closing ran %d close callbacks, left %d modals", closed, len(s.modals))
	}
}
