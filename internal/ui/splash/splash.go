// Package splash is PyxForge's start-up screen: a small window in the user's theme in which the
// logo is built from its thirty bricks, over the compass in characters, while the program starts.
// It shows the work start-up really does (each step's name, a bar that advances as steps finish)
// while that work runs off the UI thread, then hands over to the main window. Nothing in it waits
// for show: a step that fails is reported and start-up goes on, and the screen closes whatever
// happens. With reduced motion the finished picture is drawn at once.
//
// On Windows the screen is a window of its own on a thread of its own (window_windows.go): it is
// there before the window toolkit and the graphics driver have started, and it moves while they do
// and while the main window is built. Elsewhere it is a window of the toolkit (window.go), and the
// main window is built once the entrance has played.
package splash

import (
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// Step is one piece of start-up work.
type Step struct {
	Label string       // shown while it runs, such as "Locating toolchains"
	Run   func() error // runs off the UI thread
}

// Options adjust the screen.
type Options struct {
	ReduceMotion bool // draw it still: the user or the system asked for less motion
	Plain        bool // without the characters: the user turned ASCII artwork off
	// Prepare, when set, runs on the UI thread once the steps are done: the main window is built
	// and shown there. It never waits for the entrance where the screen has its own thread.
	Prepare func()
	// PrepareLabel is what the screen says meanwhile.
	PrepareLabel string
}

// screen is a start-up screen that is up.
type screen interface {
	// status says which step is running and how much is done, 0…1.
	status(label string, done float64)
	// free returns once the UI thread can be taken without stopping the entrance.
	free()
	// close takes the screen away once the entrance has played. It does not wait for that, and it
	// runs on the UI thread.
	close()
}

// Run shows the screen, runs steps in order off the UI thread and then, on the UI thread, takes it
// away and calls done with the errors of the steps that failed (nil when none did). When there can
// be no screen (tests, mobile), the steps still run and done is called.
func Run(a fyne.App, t theme.Tokens, steps []Step, o Options, done func(errs []error)) {
	var sc screen
	if drv, ok := a.Driver().(desktop.Driver); ok {
		if sc = ownWindow(t, o); sc == nil {
			sc = toolkitWindow(drv.CreateSplashWindow(), t, o)
		}
	}
	say := func(label string, step float64) {
		if sc != nil {
			sc.status(label, step/float64(len(steps)+1))
		}
	}
	go func() {
		var errs []error
		for i, st := range steps {
			say(st.Label, float64(i))
			if err := st.Run(); err != nil {
				errs = append(errs, err)
			}
		}
		say(o.PrepareLabel, float64(len(steps)))
		if o.Prepare != nil {
			if sc != nil {
				sc.free()
			}
			fyne.DoAndWait(o.Prepare)
		}
		say(o.PrepareLabel, float64(len(steps)+1))
		fyne.Do(func() {
			done(errs)
			if sc != nil {
				sc.close()
			}
		})
	}()
}

// barTime is how long the bar takes to follow a step that is done.
const barTime = 180 * time.Millisecond

// progress is what the screen says, and the bar on its way to where it should be.
type progress struct {
	mu       sync.Mutex
	label    string
	from, to float64
	at       time.Time
	still    bool // the bar jumps
}

func (p *progress) set(label string, done float64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.from, p.to, p.at, p.label = p.barAt(time.Now()), done, time.Now(), label
}

func (p *progress) barAt(now time.Time) float64 {
	if p.still || p.at.IsZero() {
		return p.to
	}
	return p.from + (p.to-p.from)*out(float64(now.Sub(p.at))/float64(barTime))
}

// now is the state to draw, and whether the bar is still on its way.
func (p *progress) now() (state, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := time.Now()
	return state{label: p.label, done: p.barAt(now)}, !p.still && now.Sub(p.at) < barTime
}
