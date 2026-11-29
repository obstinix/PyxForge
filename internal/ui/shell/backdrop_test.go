package shell

import (
	"image"
	"testing"

	"fyne.io/fyne/v2"

	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// TestBackdrop (D26): the ambience is drawn on a worker at a quarter of the window's size once
// the window settles, with facets that show; a theme change draws it again for that theme; None
// is the base alone; Flat hides it; drift is off by default and starts and stops cleanly.
func TestBackdrop(t *testing.T) {
	s, _, q := newEditorShell(t)
	b := s.backdrop
	s.win.Resize(fyne.NewSize(1024, 640))
	q.pumpUntil(t, "the backdrop", s.BackdropDrawn)
	img, ok := b.img.Image.(*image.NRGBA)
	if !ok || b.img.Hidden {
		t.Fatalf("no backdrop on screen: %T, hidden %v", b.img.Image, b.img.Hidden)
	}
	if w := int(b.Size().Width) / ambienceScale; img.Rect.Dx() != w {
		t.Errorf("the backdrop is %d px wide, want a quarter of the window's, %d", img.Rect.Dx(), w)
	}
	spread := func(img *image.NRGBA) int {
		lo, hi := 255, 0
		for i := 0; i < len(img.Pix); i += 4 {
			v := int(img.Pix[i+1])
			lo, hi = min(lo, v), max(hi, v)
		}
		return hi - lo
	}
	if d := spread(img); d < 8 {
		t.Errorf("the default ambience spans %d levels; its facets would not show", d)
	}
	if b.drift != nil {
		t.Error("drift is on by default")
	}

	s.SetSelection(theme.Selection{PaletteID: "ink-paper", AccentID: "amber"})
	q.pumpUntil(t, "the backdrop for Ink & Paper", s.BackdropDrawn)
	if b.drawnFor != theme.Current().Surface.Base {
		t.Errorf("the backdrop was drawn for %v after a change to Ink & Paper", b.drawnFor)
	}

	s.app.Preferences().SetString(prefAmbience, "none")
	b.redraw()
	q.pumpUntil(t, "the plain backdrop", s.BackdropDrawn)
	if d := spread(b.img.Image.(*image.NRGBA)); d != 0 {
		t.Errorf("None spans %d levels, want the base alone", d)
	}

	s.setMaterial(false, 0)
	if !b.img.Hidden {
		t.Error("Flat left the ambience showing")
	}
	s.setMaterial(true, 0)

	b.setDrift(true)
	if b.drift == nil && !ReduceMotion(s.app) {
		t.Error("drift did not start")
	}
	b.setDrift(false)
	if b.drift != nil {
		t.Error("drift did not stop")
	}
}
