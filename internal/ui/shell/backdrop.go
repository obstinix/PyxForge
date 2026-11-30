package shell

import (
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg" // a custom ambience may be a JPEG
	_ "image/png"
	"os"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/crash"
	"github.com/obstinix/PyxForge/internal/ui/ambience"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// The backdrop under the workbench (D26, Phase 9): the theme's base, which the glass panes show
// through their tint. With Settings › Appearance › Low-Poly Background on (off by default, the
// owner's review of 2026-11-30), and glass on, it is the low-poly ambience instead, blurred: drawn
// on a worker at a quarter of the window's size, cached for that size, and drawn again 150 ms
// after a resize stops, the last one stretched meanwhile. Off, nothing of it is drawn, kept or
// timed.
const (
	prefLowPoly       = "appearance.lowPoly"       // the low-poly background; absent means off
	prefAmbience      = "appearance.ambience"      // a preset ID
	prefAmbienceImage = "appearance.ambienceImage" // a picture's path, or ""
	prefAmbienceDrift = "appearance.ambienceDrift" // the field drifts slowly
	prefGlassTint     = "appearance.glassIntensity"
	prefGlassEdge     = "appearance.glassHighlight"
)

// ambienceScale is how much smaller than the window the ambience is drawn.
const ambienceScale = 4

// ambienceBlur is the backdrop's blur, in its quarter-size pixels, for Subtle to Strong.
var ambienceBlur = []int{1, 2, 4}

type backdrop struct {
	widget.BaseWidget
	s        *Shell
	base     *canvas.Rectangle
	img      *canvas.Image
	drawn    fyne.Size   // the size the image was drawn for
	drawnFor color.NRGBA // and the theme's base
	key      string      // what the image on screen, or the one being drawn, was drawn from
	shown    int64       // the generation on screen
	timer    *time.Timer
	gen      atomic.Int64
	phase    float64       // drift
	drift    chan struct{} // closed to stop the drift
}

func newBackdrop(s *Shell) *backdrop {
	b := &backdrop{s: s, base: canvas.NewRectangle(theme.Current().Surface.Base), img: canvas.NewImageFromImage(nil)}
	b.img.Hidden = true // until the low-poly background is on and drawn
	b.img.FillMode = canvas.ImageFillStretch
	b.img.ScaleMode = canvas.ImageScaleSmooth
	b.ExtendBaseWidget(b)
	s.onWindowAppearance(b.redraw)
	return b
}

func (b *backdrop) CreateRenderer() fyne.WidgetRenderer { return &backdropRenderer{b: b} }

type backdropRenderer struct{ b *backdrop }

func (r *backdropRenderer) Layout(s fyne.Size) {
	r.b.base.Resize(s)
	r.b.img.Resize(s)
	if s != r.b.drawn && s.Width > 0 {
		r.b.soon()
	}
}
func (r *backdropRenderer) MinSize() fyne.Size { return fyne.Size{} }
func (r *backdropRenderer) Refresh() {
	r.b.base.FillColor = theme.Current().Surface.Base
	r.b.base.Refresh()
	r.b.img.Hidden = !r.b.on()
	r.b.img.Refresh()
}
func (r *backdropRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.b.base, r.b.img}
}
func (r *backdropRenderer) Destroy() {}

// SetLowPoly turns the low-poly background on or off and saves the choice, as Settings ›
// Appearance › Low-Poly Background does.
func (s *Shell) SetLowPoly(on bool) {
	p := s.app.Preferences()
	p.SetBool(prefLowPoly, on)
	s.backdrop.redraw()
	s.backdrop.setDrift(on && p.Bool(prefAmbienceDrift))
}

// BackdropDrawn says the glass's backdrop is up to date: drawn for the window's size and the
// current theme, or not needed. The snapshot tool waits for it before a capture.
func (s *Shell) BackdropDrawn() bool {
	b := s.backdrop
	return !b.on() || b.Size().Width <= 0 || (b.drawn == b.Size() && b.drawnFor == theme.Current().Surface.Base &&
		b.gen.Load() == b.shown)
}

// soon draws the backdrop again 150 ms after the last call: a resize draws it once, at its end.
func (b *backdrop) soon() {
	if !b.drawing() || !b.on() {
		return
	}
	if b.timer != nil {
		b.timer.Stop()
	}
	b.timer = time.AfterFunc(150*time.Millisecond, func() { b.s.dispatch(b.redraw) })
}

// backdropNeedsQueue is set by the tests: Fyne's test driver runs fyne.Do on the goroutine
// that calls it, so the backdrop's timer and worker would set its image off the test's own
// goroutine. A test shell then draws the backdrop only when it has a queue to post through
// (Options.Dispatch), as TestBackdrop's does; the others show the base colour.
var backdropNeedsQueue bool

func (b *backdrop) drawing() bool { return !backdropNeedsQueue || b.s.opts.Dispatch != nil }

// on says the low-poly background is to be drawn: chosen, and glass on to show it.
func (b *backdrop) on() bool {
	return theme.GlassOn() && b.s.app.Preferences().BoolWithFallback(prefLowPoly, false)
}

// redraw draws the backdrop for the current size, theme and preferences, on a worker.
func (b *backdrop) redraw() {
	if !b.on() {
		b.gen.Add(1) // a render still under way is not shown
		b.img.Image, b.drawn, b.key = nil, fyne.Size{}, ""
		b.Refresh()
		return
	}
	b.Refresh()
	if !b.drawing() {
		return
	}
	size := b.Size()
	if size.Width <= 0 {
		return
	}
	p := b.s.app.Preferences()
	t := theme.Current()
	spec := ambience.Spec{Preset: ambience.ByID(p.StringWithFallback(prefAmbience, ambience.Default)),
		Base: t.Surface.Base, Limit: ambience.Room(t, t.Polarity == theme.Light), Light: t.Polarity == theme.Light,
		W: int(size.Width) / ambienceScale, H: int(size.Height) / ambienceScale, Seed: 42,
		Phase: b.phase, Blur: ambienceBlur[glassBlurStep(p)]}
	custom := p.String(prefAmbienceImage)
	// The same backdrop again costs a render and a window-sized rescale for nothing: the
	// theme's hooks, a layout and a resize can each ask at start-up.
	key := fmt.Sprint(size, spec.Base, spec.Limit, spec.Preset.ID, custom, spec.Blur, spec.Phase)
	if key == b.key {
		return
	}
	b.key = key
	gen := b.gen.Add(1)
	crash.Go("Ambience", func() {
		var img image.Image
		if custom != "" {
			if f, err := os.Open(custom); err == nil {
				if src, _, err := image.Decode(f); err == nil {
					img = ambience.FromImage(src, spec.Base, spec.Limit, spec.Light, spec.W, spec.H, spec.Blur*2)
				}
				f.Close()
			}
		}
		if img == nil {
			img = ambience.Render(spec)
		}
		b.s.dispatch(func() {
			if gen != b.gen.Load() {
				return // a newer one is on its way
			}
			b.drawn, b.drawnFor, b.shown = size, spec.Base, gen
			b.img.Image = img
			b.img.Refresh()
		})
	})
}

// setDrift starts or stops the slow drift: at most 10 frames a second, and none while the
// window is in the background or Reduce Motion is on.
func (b *backdrop) setDrift(on bool) {
	if b.drift != nil {
		close(b.drift)
		b.drift = nil
	}
	if !on || ReduceMotion(b.s.app) || !b.drawing() || !b.on() {
		return
	}
	stop := make(chan struct{})
	b.drift = stop
	go func() {
		t := time.NewTicker(100 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
			}
			if b.s.closed.Load() {
				return
			}
			b.s.dispatch(func() {
				if !b.s.focusedWindow || b.drift != stop {
					return
				}
				b.phase += 0.002
				b.redraw()
			})
		}
	}()
}

// loadGlassLook puts the saved intensity and highlight in force.
func loadGlassLook(p fyne.Preferences) {
	theme.SetGlassLook(float32(p.FloatWithFallback(prefGlassTint, float64(theme.GlassIntensityDefault))),
		float32(p.FloatWithFallback(prefGlassEdge, float64(theme.GlassHighlightDefault))))
}
