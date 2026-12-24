package splash

import (
	"image"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// toolkitPace is how much faster the entrance plays in a window of the toolkit, where the main
// window cannot be built until it is over: start-up takes no longer than it did.
const (
	toolkitPace  = 1.7
	toolkitIntro = introMillis * 10 / 17 * time.Millisecond
)

// toolkit is the start-up screen in a borderless window of the toolkit.
type toolkit struct {
	win      fyne.Window
	pic      *picture
	prog     progress
	raster   *canvas.Raster
	began    time.Time
	still    bool
	skipped  bool          // a click or a key ended the entrance
	entered  chan struct{} // closed when it has played (at once with motion reduced)
	inDone   bool
	closed   bool
	t        theme.Tokens
	plain    bool
	anim     *fyne.Animation
	drawn    *image.RGBA
	drawnFor float32
}

func toolkitWindow(w fyne.Window, t theme.Tokens, o Options) *toolkit {
	k := &toolkit{win: w, t: t, plain: o.Plain, still: o.ReduceMotion, entered: make(chan struct{})}
	k.prog.still, k.prog.label = o.ReduceMotion, "Starting"
	k.raster = canvas.NewRaster(k.draw)
	k.raster.Resize(size)
	tap := &catcher{on: k.skip}
	tap.ExtendBaseWidget(tap)
	w.SetPadded(false) // the drawing fills the window edge to edge
	w.SetContent(container.NewStack(k.raster, tap))
	w.Resize(size)
	w.SetFixedSize(true)
	w.CenterOnScreen()
	w.Canvas().SetOnTypedKey(func(*fyne.KeyEvent) { k.skip() })
	w.Canvas().SetOnTypedRune(func(rune) { k.skip() })
	w.Show()
	k.began = time.Now()
	if k.still {
		k.introPlayed()
		return k
	}
	k.anim = fyne.NewAnimation(toolkitIntro+barTime, func(float32) {
		k.raster.Refresh()
		if k.millis() >= introMillis {
			k.introPlayed()
		}
	})
	k.anim.Curve = fyne.AnimationLinear
	k.anim.Start()
	return k
}

// millis is how far the entrance is.
func (k *toolkit) millis() float64 {
	if k.still || k.skipped {
		return introMillis
	}
	return min(float64(time.Since(k.began))/float64(time.Millisecond)*toolkitPace, introMillis)
}

// draw is a frame, at the size the window has on this screen.
func (k *toolkit) draw(w, _ int) image.Image {
	scale := float32(w) / size.Width
	if k.pic == nil || scale != k.drawnFor {
		k.pic, k.drawnFor = newPicture(k.t, float64(scale), !k.plain, true), scale
		k.drawn = image.NewRGBA(image.Rect(0, 0, k.pic.w, k.pic.h))
	}
	st, _ := k.prog.now()
	k.pic.frame(k.drawn, k.millis(), st)
	return k.drawn
}

// introPlayed marks the entrance as played. It runs on the UI thread.
func (k *toolkit) introPlayed() {
	if !k.inDone {
		k.inDone = true
		close(k.entered)
	}
}

// skip ends the entrance: the finished picture stands.
func (k *toolkit) skip() {
	k.skipped = true
	k.raster.Refresh()
	k.introPlayed()
}

func (k *toolkit) status(label string, done float64) {
	k.prog.set(label, done)
	fyne.Do(func() {
		if !k.closed {
			k.raster.Refresh()
		}
	})
}

// free waits for the entrance; a stuck animation does not hold the start.
func (k *toolkit) free() {
	select {
	case <-k.entered:
	case <-time.After(introMillis*time.Millisecond + 500*time.Millisecond):
	}
}

func (k *toolkit) close() {
	k.closed = true
	if k.anim != nil {
		k.anim.Stop()
	}
	// Hidden, not closed: a closing window stays in Fyne's list without a native handle until the
	// loop destroys it, and Fyne's theme reapplication (on any change in its settings folder)
	// crashes on such a window. A hidden one keeps its handle.
	k.win.Hide()
}

// catcher takes a click anywhere on the screen.
type catcher struct {
	widget.BaseWidget
	on func()
}

func (c *catcher) MouseDown(*desktop.MouseEvent) { c.on() }
func (c *catcher) MouseUp(*desktop.MouseEvent)   {}
func (c *catcher) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewWithoutLayout())
}
