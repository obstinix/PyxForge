package shell

import (
	"image"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// TestBackdrop (D26, revised 2026-11-30): the low-poly background is off on a fresh install and
// nothing of it is drawn, kept or timed. Switched on in Settings it shows at once: drawn on a
// worker at a quarter of the window's size, with facets that show; a theme change draws it again
// for that theme; None is the base alone; Flat hides it; drift is off by default and starts and
// stops cleanly. Switched off, its image is let go. The choice is saved.
func TestBackdrop(t *testing.T) {
	s, _, q := newEditorShell(t)
	b := s.backdrop
	s.win.Resize(fyne.NewSize(1024, 640))
	drainQueue(q)
	if b.on() || b.img.Image != nil || !b.img.Hidden || b.timer != nil {
		t.Fatalf("the low-poly background is on by default: on %v, image %v, timer %v", b.on(), b.img.Image != nil, b.timer != nil)
	}
	b.setDrift(true)
	if b.drift != nil {
		t.Error("drift started while the low-poly background is off")
	}

	s.openSettingsAt("appearance")
	sw := s.settingsUI.rows[prefLowPoly].Control.(*kit.Switch)
	amb := s.settingsUI.rows[prefAmbience].Control.(*kit.Dropdown)
	if sw.On || !amb.Disabled() {
		t.Errorf("Settings shows the switch on %v, Ambience enabled %v", sw.On, !amb.Disabled())
	}
	test.Tap(sw)
	if !s.app.Preferences().Bool(prefLowPoly) || amb.Disabled() {
		t.Error("turning Low-Poly Background on did not save it and enable Ambience")
	}
	s.closeSettings()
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

	s.app.Preferences().SetBool(prefLowPoly, false)
	b.redraw()
	if b.img.Image != nil || !b.img.Hidden {
		t.Error("turning the low-poly background off kept its image")
	}
}
