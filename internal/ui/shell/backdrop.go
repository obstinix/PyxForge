package shell

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg" // a custom ambience may be a JPEG
	_ "image/png"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/crash"
	"github.com/obstinix/PyxForge/internal/ui/ambience"
	"github.com/obstinix/PyxForge/internal/ui/theme"
	"github.com/obstinix/PyxForge/internal/wallpaper"
)

// The backdrop under the workbench (D26, Phase 9): the theme's base, which the glass panes show
// through their tint. With Settings › Appearance › Low-Poly Background on (off by default, the
// owner's review of 2026-11-30), and glass on, it is the low-poly ambience instead, blurred: drawn
// on a worker at a quarter of the window's size, cached for that size, and drawn again 150 ms
// after a resize stops, the last one stretched meanwhile. Off, nothing of it is drawn, kept or
// timed.
const (
	prefLowPoly       = "appearance.lowPoly"       // the low-poly background; absent means off
	prefWallpaper     = "appearance.wallpaper"     // the desktop's picture behind the glass; absent means on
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

	// The desktop's picture, for the glass when the low-poly background is off: its path, looked
	// up on a worker (gsettings is a process on Linux), and the picture decoded once.
	wallPath atomic.Value // string
	wallMu   sync.Mutex
	wallKey  string // the path and modification time decoded
	wallSrc  image.Image
}

// WallpaperPath finds the desktop's picture; the snapshot tool and tests replace it, so renders
// never show the machine's own wallpaper.
var WallpaperPath = wallpaper.Path

func newBackdrop(s *Shell) *backdrop {
	b := &backdrop{s: s, base: canvas.NewRectangle(theme.Current().Surface.Base), img: canvas.NewImageFromImage(nil)}
	b.img.Hidden = true // until the low-poly background is on and drawn
	b.img.FillMode = canvas.ImageFillStretch
	b.img.ScaleMode = canvas.ImageScaleSmooth
	b.ExtendBaseWidget(b)
	s.onWindowAppearance(b.redraw)
	b.wallPath.Store("")
	b.lookForWallpaper()
	return b
}

// lookForWallpaper looks the desktop's picture up on a worker, and draws the backdrop again if
// it changed. It runs at start and whenever the window comes back to the front.
func (b *backdrop) lookForWallpaper() {
	if !b.drawing() {
		return
	}
	crash.Go("Wallpaper", func() {
		p := WallpaperPath()
		if p == b.wallPath.Load().(string) {
			return
		}
		b.wallPath.Store(p)
		b.s.dispatch(b.redraw)
	})
}

// RefreshWallpaper looks the desktop's picture up again (WallpaperPath) and draws it.
func (s *Shell) RefreshWallpaper() { s.backdrop.lookForWallpaper() }

// lowPoly says the low-poly background is chosen; it goes before the wallpaper.
func (b *backdrop) lowPoly() bool { return b.s.app.Preferences().BoolWithFallback(prefLowPoly, false) }

// wallpaper is the desktop picture to show behind the glass, or "".
func (b *backdrop) wallpaper() string {
	if !b.s.app.Preferences().BoolWithFallback(prefWallpaper, true) {
		return ""
	}
	return b.wallPath.Load().(string)
}

// decodeWallpaper is the desktop picture, decoded once a file (and again when it changes).
func (b *backdrop) decodeWallpaper(path string) image.Image {
	fi, err := os.Stat(path)
	if err != nil {
		return nil
	}
	key := path + "|" + fi.ModTime().String()
	b.wallMu.Lock()
	defer b.wallMu.Unlock()
	if key == b.wallKey {
		return b.wallSrc
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	src, _, err := image.Decode(f)
	if err != nil {
		return nil
	}
	b.wallKey, b.wallSrc = key, src
	return src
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

// SetAmbience chooses the low-poly background's preset and saves it, as Settings does.
func (s *Shell) SetAmbience(id string) {
	s.app.Preferences().SetString(prefAmbience, id)
	s.app.Preferences().SetString(prefAmbienceImage, "")
	s.backdrop.redraw()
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

func (b *backdrop) drawing() bool { return b.s.timersAllowed() }

// on says there is something to draw behind the glass: the low-poly background, or the
// desktop's picture (the owner's review, 2026-11-30: over a flat backdrop the docked glass looked
// opaque). Without glass, nothing.
func (b *backdrop) on() bool {
	return theme.GlassOn() && (b.lowPoly() || b.wallpaper() != "")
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
	wall := ""
	if !b.lowPoly() {
		wall, custom = b.wallpaper(), ""
		spec.Limit = ambience.WallpaperRoom(t, spec.Light)
	}
	// The same backdrop again costs a render and a window-sized rescale for nothing: the
	// theme's hooks, a layout and a resize can each ask at start-up.
	key := fmt.Sprint(size, spec.Base, spec.Limit, spec.Preset.ID, custom, wall, spec.Blur, spec.Phase)
	if key == b.key {
		return
	}
	b.key = key
	gen := b.gen.Add(1)
	crash.Go("Ambience", func() {
		var img image.Image
		if wall != "" {
			// Blurred past recognition: the glass shows its colour and light, not the picture.
			if src := b.decodeWallpaper(wall); src != nil {
				img = ambience.Wallpaper(src, spec.Base, spec.Limit, spec.Light, spec.W, spec.H, spec.Blur*2+3)
			} else { // unreadable: the base, at the size drawn (image.Uniform's bounds are infinite)
				flat := image.NewNRGBA(image.Rect(0, 0, max(spec.W, 1), max(spec.H, 1)))
				draw.Draw(flat, flat.Bounds(), image.NewUniform(spec.Base), image.Point{}, draw.Src)
				img = flat
			}
		}
		if img == nil && custom != "" {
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
	if !on || ReduceMotion(b.s.app) || !b.drawing() || !b.on() || !b.lowPoly() {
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
