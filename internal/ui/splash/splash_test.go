package splash

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"github.com/obstinix/PyxForge/internal/ui/brand"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// TestRunsEveryStep: the steps run in order, off the UI thread; one that fails is reported and
// the rest still run; done is called once, after all of them.
func TestRunsEveryStep(t *testing.T) {
	a := test.NewTempApp(t)
	var mu sync.Mutex
	var ran []string
	step := func(name string, err error) Step {
		return Step{Label: name, Run: func() error {
			mu.Lock()
			ran = append(ran, name)
			mu.Unlock()
			return err
		}}
	}
	broken := errors.New("the editor's configuration could not be prepared")
	got := make(chan []error, 2)
	Run(a, theme.Current(), []Step{step("one", nil), step("two", broken), step("three", nil)}, Options{}, func(errs []error) { got <- errs })
	select {
	case errs := <-got:
		if len(errs) != 1 || !errors.Is(errs[0], broken) {
			t.Errorf("errors %v", errs)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("done was not called")
	}
	mu.Lock()
	defer mu.Unlock()
	if !slices.Equal(ran, []string{"one", "two", "three"}) {
		t.Errorf("ran %v", ran)
	}
	select {
	case <-got:
		t.Error("done was called twice")
	case <-time.After(100 * time.Millisecond):
	}
}

// TestPrepareRunsBeforeDone: Prepare (the main window's building) runs once, after the steps and
// before done.
func TestPrepareRunsBeforeDone(t *testing.T) {
	a := test.NewTempApp(t)
	var mu sync.Mutex
	var order []string
	note := func(s string) { mu.Lock(); order = append(order, s); mu.Unlock() }
	got := make(chan struct{})
	Run(a, theme.Current(), []Step{{Label: "step", Run: func() error { note("step"); return nil }}},
		Options{Prepare: func() { note("prepare") }}, func([]error) { note("done"); close(got) })
	select {
	case <-got:
	case <-time.After(5 * time.Second):
		t.Fatal("done was not called")
	}
	mu.Lock()
	defer mu.Unlock()
	if !slices.Equal(order, []string{"step", "prepare", "done"}) {
		t.Errorf("order %v", order)
	}
}

func drawn(p *picture, ms float64) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, p.w, p.h))
	p.frame(img, ms, state{label: "Locating toolchains", done: 0.5})
	return img
}

// near counts the points of a picture whose colour is about c.
func near(img *image.RGBA, r image.Rectangle, c color.NRGBA) (n int) {
	off := func(a, b uint8) bool { return max(a, b)-min(a, b) > 10 }
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if p := img.RGBAAt(x, y); !off(p.R, c.R) && !off(p.G, c.G) && !off(p.B, c.B) {
				n++
			}
		}
	}
	return n
}

// TestEntrance follows the entrance: it is no longer than it may be; at first there is no block;
// when it has been built the P is read, then the F; the name comes after the first bricks; and it
// ends as the logo stands, for good.
func TestEntrance(t *testing.T) {
	if introMillis > 1100 {
		t.Errorf("the entrance takes %d ms", introMillis)
	}
	if last := brickFirst + brickSpread + brickGather + brickDrop; last > turnFrom {
		t.Errorf("the last brick lands at %d ms, after the block starts to turn", last)
	}
	for _, p := range []theme.Palette{theme.SmokedKraft, theme.InkPaper} {
		pic := newPicture(theme.Resolve(p, theme.ThemeAccent), 1, true, false)
		block := image.Rect(180, 50, 380, 196)
		inks := brand.MarkInks(pic.light)
		if n := near(drawn(pic, 0), block, inks.F); n > 0 {
			t.Errorf("%s: %d points of the F at the very start", p.Name, n)
		}
		at := drawn(pic, turnFrom)
		if n, f := near(at, block, inks.P), near(at, block, inks.F); n < 3*f || n < 2000 {
			t.Errorf("%s: before it turns %d points are the P's and %d the F's", p.Name, n, f)
		}
		at = drawn(pic, turnTo)
		if n, f := near(at, block, inks.P), near(at, block, inks.F); f < 2*n || f < 2000 {
			t.Errorf("%s: turned, %d points are the P's and %d the F's", p.Name, n, f)
		}
		end := drawn(pic, introMillis)
		if !bytes.Equal(end.Pix, drawn(pic, introMillis+500).Pix) {
			t.Errorf("%s: the picture goes on moving after the entrance", p.Name)
		}
		want := image.NewRGBA(end.Rect)
		brand.Draw(want, brand.Faces(brand.LogoYaw, nil), blockSize, float64(size.Width)/2, blockY+3, func(f brand.Face) color.NRGBA {
			if f.Inside {
				return color.NRGBA{}
			}
			return inks.Ink(f.Side)
		})
		for _, side := range []brand.Side{brand.SideP, brand.SideF} { // its edges are smoothed over another ground
			if n, w := near(end, block, inks.Ink(side)), near(want, block, inks.Ink(side)); n < w-w/20 || n > w+w/20 {
				t.Errorf("%s: side %d has %d points at the end, in the logo %d", p.Name, side, n, w)
			}
		}
		word := image.Rect(200, 205, 360, 235)
		if n := near(drawn(pic, nameFrom), word, inks.P); n > 0 {
			t.Errorf("%s: the name is there from the start", p.Name)
		}
		if n := near(end, word, inks.P); n < 200 {
			t.Errorf("%s: the name is not there at the end (%d points)", p.Name, n)
		}
	}
}

// TestWordsAreReadable: in every theme, what the screen says keeps 4.5:1 over the compass.
func TestWordsAreReadable(t *testing.T) {
	for _, p := range theme.Palettes {
		tk := theme.Resolve(p, theme.ThemeAccent)
		pic := newPicture(tk, 1, true, false)
		for name, c := range map[string]struct {
			r  image.Rectangle
			fg color.NRGBA
		}{
			"the step":    {image.Rect(margin, stepY-12, 300, stepY+4), tk.Text.Tertiary},
			"the version": {image.Rect(240, versionY-12, 320, versionY+4), tk.Text.Secondary},
		} {
			worst := 99.0
			for y := c.r.Min.Y; y < c.r.Max.Y; y++ {
				for x := c.r.Min.X; x < c.r.Max.X; x++ {
					q := pic.still.RGBAAt(x, y)
					worst = min(worst, theme.Contrast(c.fg, color.NRGBA{R: q.R, G: q.G, B: q.B, A: 0xff}))
				}
			}
			if worst < 4.5 {
				t.Errorf("%s: %s is %.2f:1", p.Name, name, worst)
			}
		}
	}
}

// TestPlain: without the characters there is the surface, the block and the words.
func TestPlain(t *testing.T) {
	tk := theme.Resolve(theme.SmokedKraft, theme.ThemeAccent)
	pic := newPicture(tk, 1, false, false)
	if !bytes.Equal(pic.still.Pix, pic.under.Pix) {
		t.Error("the compass is there with ASCII artwork off")
	}
	if n := near(drawn(pic, introMillis), image.Rect(180, 50, 380, 196), brand.MarkInks(false).P); n < 1500 {
		t.Errorf("the block is not there (%d points)", n)
	}
}

// TestProgress: the bar goes to a step's end quickly and without a jump; with motion reduced it is
// there at once.
func TestProgress(t *testing.T) {
	var p progress
	p.set("one", 0)
	p.set("two", 0.5)
	if s, moving := p.now(); s.label != "two" || s.done >= 0.5 || !moving {
		t.Errorf("just after a step: %+v, moving %v", s, moving)
	}
	p.at = p.at.Add(-barTime)
	if s, moving := p.now(); s.done != 0.5 || moving {
		t.Errorf("later: %+v, moving %v", s, moving)
	}
	still := progress{still: true}
	still.set("one", 0.5)
	if s, moving := still.now(); s.done != 0.5 || moving {
		t.Errorf("with motion reduced: %+v, moving %v", s, moving)
	}
}

func played(k *toolkit) bool {
	select {
	case <-k.entered:
		return true
	default:
		return false
	}
}

// TestToolkitWindow: in a window of the toolkit, a click and a key end the entrance, and with motion
// reduced it counts as played at once and the finished picture is drawn, so the main window's
// building never waits for an animation that does not run.
func TestToolkitWindow(t *testing.T) {
	test.NewTempApp(t)
	tk := theme.Current()
	still := toolkitWindow(test.NewWindow(nil), tk, Options{ReduceMotion: true})
	if !played(still) || still.millis() != introMillis || still.anim != nil {
		t.Error("with motion reduced the entrance plays")
	}
	still.close()
	for name, end := range map[string]func(k *toolkit){
		"a click": func(k *toolkit) {
			k.win.Content().(*fyne.Container).Objects[1].(desktop.Mouseable).MouseDown(&desktop.MouseEvent{})
		},
		"a key": func(k *toolkit) { k.win.Canvas().OnTypedKey()(&fyne.KeyEvent{Name: fyne.KeySpace}) },
	} {
		k := toolkitWindow(test.NewWindow(nil), tk, Options{})
		k.anim.Stop()
		if played(k) || k.millis() >= introMillis {
			t.Fatalf("%s: over before it began", name)
		}
		end(k)
		if !played(k) || k.millis() != introMillis {
			t.Errorf("%s does not end the entrance", name)
		}
		k.introPlayed() // twice is harmless
		k.close()
	}
}

// TestFrames writes the entrance's frames as PNGs when PYXFORGE_SPLASH_FRAMES names a folder,
// for looking at; it checks nothing.
func TestFrames(t *testing.T) {
	dir := os.Getenv("PYXFORGE_SPLASH_FRAMES")
	if dir == "" {
		t.Skip("set PYXFORGE_SPLASH_FRAMES to a folder to write the frames")
	}
	for _, p := range []theme.Palette{theme.SmokedKraft, theme.InkPaper} {
		pic := newPicture(theme.Resolve(p, theme.ThemeAccent), 2, true, false)
		for _, ms := range []float64{0, 120, 240, 340, 440, turnFrom, 740, turnTo, 960, introMillis} {
			out, err := os.Create(filepath.Join(dir, fmt.Sprintf("%s-%04.0f.png", p.ID, ms)))
			if err != nil {
				t.Fatal(err)
			}
			_ = png.Encode(out, drawn(pic, ms))
			out.Close()
		}
	}
}

// BenchmarkFrame: at 150 %, a frame has to be drawn in well under the sixtieth of a second it
// is on view.
func BenchmarkFrame(b *testing.B) {
	pic := newPicture(theme.Resolve(theme.SmokedKraft, theme.ThemeAccent), 1.5, true, false)
	img := image.NewRGBA(image.Rect(0, 0, pic.w, pic.h))
	ms := 0.0
	for b.Loop() {
		pic.frame(img, ms, state{label: "Locating toolchains", done: 0.5})
		if ms += 16; ms > introMillis {
			ms = 0
		}
	}
}
