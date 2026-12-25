package asciiart

import (
	"image"
	"image/color"
	"math"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// The light that follows the pointer: how far it reaches, how long what it leaves behind stays,
// how many places of the way it came are kept, and how often it is drawn at most.
const (
	reach     = 150.0
	fadeTime  = 700 * time.Millisecond
	trailMost = 20
	frameTime = time.Second / 30
	litSteps  = 12 // a cell is printed again only when its light changes by a step
)

// The page is printed on tiles, so a change under the pointer sends a few small pictures to the
// graphics card and not one as large as the window.
const tileCols, tileRows = 16, 10

// Box is a part of a page, in Fyne units.
type Box struct{ X, Y, W, H float32 }

// Backdrop is the compass filling a page behind its content. The pointer lights the characters
// near it and leaves a short trail that fades. It is drawn on a worker, and only the cells that
// change are; while nothing happens, nothing runs.
type Backdrop struct {
	widget.BaseWidget
	View View
	// Grounds are the colours the page may lie on, for the ink's contrast; nil is the theme's base.
	Grounds func(theme.Tokens) []color.NRGBA
	// Words are the places with text straight on the page: it is fainter there, and dark to the
	// pointer. It is asked on the UI thread when the page is laid out.
	Words func() []Box
	// Dispatch runs work on the UI thread; nil means fyne.Do.
	Dispatch func(func())
	// Moves says whether the light may follow the pointer now: not with motion reduced, nor while
	// the window is in the background. Nil means it may.
	Moves func() bool

	// Used on the UI thread only.
	sheet *sheet // on view
	gen   int    // counts the sheets asked for: a late one is dropped
	asked request

	mu      sync.Mutex
	trail   []spot // where the pointer was, the newest first
	running bool   // the worker that draws the light is up
}

// spot is a place the pointer was at. While stays is set the pointer is still there.
type spot struct {
	x, y  float64
	at    time.Time
	stays bool
}

// request is what a sheet is made from; the same one again costs nothing.
type request struct {
	w, h  int // pixels
	scale float32
	ink   Ink
}

// NewBackdrop is the compass behind a page, seen as v says.
func NewBackdrop(v View) *Backdrop {
	b := &Backdrop{View: v}
	b.ExtendBaseWidget(b)
	return b
}

var _ desktop.Hoverable = (*Backdrop)(nil)

func (b *Backdrop) dispatch(f func()) {
	if b.Dispatch != nil {
		b.Dispatch(f)
		return
	}
	fyne.Do(f)
}

// Drawn says the page on view is up to date. The snapshot tool waits for it.
func (b *Backdrop) Drawn() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.Size().Width <= 0 || b.sheet != nil && b.sheet.gen == b.gen && !b.running
}

// CreateRenderer implements fyne.Widget.
func (b *Backdrop) CreateRenderer() fyne.WidgetRenderer { return &backdropRenderer{b: b} }

type backdropRenderer struct{ b *Backdrop }

func (r *backdropRenderer) Layout(fyne.Size)   { r.b.ask() }
func (r *backdropRenderer) MinSize() fyne.Size { return fyne.Size{} }
func (r *backdropRenderer) Refresh()           { r.b.ask() }
func (r *backdropRenderer) Objects() []fyne.CanvasObject {
	// A page that was laid out before its window had it could not be printed then: its scale was not
	// known. It is asked for here, where the window draws it.
	if r.b.asked == (request{}) {
		r.b.ask()
	}
	if r.b.sheet == nil {
		return nil
	}
	return r.b.sheet.objects
}
func (r *backdropRenderer) Destroy() {}

// inkFor is the theme's ink over what the page lies on.
func (b *Backdrop) inkFor() Ink {
	t := theme.Current()
	if b.Grounds != nil {
		return InkFor(t, b.Grounds(t)...)
	}
	return InkFor(t, t.Surface.Base)
}

// ask has the page printed again on a worker if its size, its scale or the theme changed.
func (b *Backdrop) ask() {
	if b.Hidden { // switched off: nothing is printed for it
		return
	}
	size := b.Size()
	c := fyne.CurrentApp().Driver().CanvasForObject(b)
	if size.Width <= 0 || size.Height <= 0 || c == nil {
		return
	}
	s := c.Scale()
	want := request{w: int(math.Round(float64(size.Width * s))), h: int(math.Round(float64(size.Height * s))), scale: s, ink: b.inkFor()}
	if want == b.asked {
		return
	}
	b.asked = want
	b.gen++
	gen, v := b.gen, b.View
	var words []Box
	if b.Words != nil {
		words = b.Words()
	}
	go func() {
		sh := newSheet(want, v, words)
		sh.gen = gen
		b.dispatch(func() {
			if gen == b.gen {
				b.install(sh)
			}
		})
	}()
}

// install puts a new sheet on view.
func (b *Backdrop) install(sh *sheet) {
	b.mu.Lock()
	b.sheet = sh
	b.mu.Unlock()
	canvas.Refresh(b)
	b.wake() // the light goes on where the pointer is
}

// Again has the page printed again although nothing it knows of changed: its words moved.
func (b *Backdrop) Again() {
	b.asked = request{}
	b.ask()
}

// MouseIn, MouseMoved and MouseOut implement desktop.Hoverable.
func (b *Backdrop) MouseIn(e *desktop.MouseEvent) { b.MouseMoved(e) }

// MouseMoved carries the light along.
func (b *Backdrop) MouseMoved(e *desktop.MouseEvent) {
	if b.Moves != nil && !b.Moves() {
		return
	}
	now := time.Now()
	x, y := float64(e.Position.X), float64(e.Position.Y)
	b.mu.Lock()
	if len(b.trail) > 0 {
		b.trail[0].stays, b.trail[0].at = false, now
	}
	next := spot{x: x, y: y, at: now, stays: true}
	// Several moves within a cell are one.
	if len(b.trail) > 1 && math.Hypot(b.trail[1].x-x, b.trail[1].y-y) < float64(PageCellW) && now.Sub(b.trail[1].at) < 60*time.Millisecond {
		b.trail[0] = next
	} else {
		b.trail = append([]spot{next}, b.trail[:min(len(b.trail), trailMost-1)]...)
	}
	b.mu.Unlock()
	b.wake()
}

// MouseOut lets the light fade.
func (b *Backdrop) MouseOut() {
	b.mu.Lock()
	for i := range b.trail {
		if b.trail[i].stays {
			b.trail[i].stays, b.trail[i].at = false, time.Now()
		}
	}
	b.mu.Unlock()
	b.wake()
}

// wake starts the worker that draws the light, unless it is up or there is nothing to draw.
func (b *Backdrop) wake() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.running || b.sheet == nil || len(b.trail) == 0 {
		return
	}
	b.running = true
	go b.shine()
}

// shine draws the light, a frame at a time, until it has faded or the pointer rests.
func (b *Backdrop) shine() {
	for {
		began := time.Now()
		moves := make(chan bool, 1)
		b.dispatch(func() { moves <- b.Visible() && (b.Moves == nil || b.Moves()) })
		if !<-moves {
			b.mu.Lock()
			b.trail = nil // the light goes out at once
			b.mu.Unlock()
		}
		b.mu.Lock()
		sh := b.sheet
		b.trail = alive(b.trail, began)
		trail := append([]spot(nil), b.trail...)
		b.mu.Unlock()
		if changed := sh.light(trail, began); len(changed) > 0 {
			shown := make(chan struct{})
			b.dispatch(func() {
				for _, t := range changed {
					t.front, t.back = t.back, t.front
					if b.sheet == sh {
						t.raster.Refresh()
					}
				}
				close(shown)
			})
			<-shown // what was on view is free to be printed on again
		}
		b.mu.Lock()
		// Done when only the resting pointer's own light is left, and it is drawn.
		if len(b.trail) == 0 || len(b.trail) == 1 && b.trail[0].stays && trail[0] == b.trail[0] && b.sheet == sh {
			b.running = false
			b.mu.Unlock()
			return
		}
		b.mu.Unlock()
		time.Sleep(frameTime - time.Since(began))
	}
}

// alive are the spots with light left in them.
func alive(trail []spot, now time.Time) []spot {
	out := trail[:0]
	for _, s := range trail {
		if s.stays || now.Sub(s.at) < fadeTime {
			out = append(out, s)
		}
	}
	return out
}

// sheet is a printed page: its cells, and the tiles that show them.
type sheet struct {
	*Page
	gen   int
	scale float32
	ink   Ink
	dark  []uint8 // how much light may fall on a cell, 0…255: none on words
	lit   []uint8 // how much does, in steps
	tiles []*tile
	on    bool // some cell is lit

	objects []fyne.CanvasObject // the tiles, as the widget shows them
}

// tile is a part of the page. front is on view; back is printed on, and then the two change places.
type tile struct {
	col, row, cols, rows int // its cells
	front, back          *image.RGBA
	raster               *canvas.Raster
}

func newSheet(q request, v View, words []Box) *sheet {
	cw, ch := max(4, int(math.Round(float64(PageCellW*q.scale)))), max(7, int(math.Round(float64(PageCellH*q.scale))))
	sc := float64(q.scale)
	off := func(px, py float64) float64 { // how far a place is from the nearest word, in units
		far := math.Inf(1)
		for _, w := range words {
			dx := max(float64(w.X)-px, px-float64(w.X+w.W), 0)
			dy := max(float64(w.Y)-py, py-float64(w.Y+w.H), 0)
			far = min(far, math.Hypot(dx, dy))
		}
		return far
	}
	page := v
	page.Fade = func(x, y float64) float64 {
		f := 1.0
		if v.Fade != nil {
			f = v.Fade(x, y)
		}
		if len(words) > 0 {
			f *= underAt + (1-underAt)*smooth(0, 36, off(x*float64(q.w)/sc, y*float64(q.h)/sc))
		}
		return f
	}
	s := &sheet{Page: NewCompass(q.w, q.h, cw, ch, page), scale: q.scale, ink: q.ink}
	s.lit, s.dark = make([]uint8, s.Cols*s.Rows), make([]uint8, s.Cols*s.Rows)
	for i := range s.dark {
		s.dark[i] = 255
		if len(words) > 0 {
			x, y := (float64(i%s.Cols)+0.5)*float64(cw)/sc, (float64(i/s.Cols)+0.5)*float64(ch)/sc
			s.dark[i] = uint8(255 * smooth(4, 48, off(x, y)))
		}
	}
	for row := 0; row < s.Rows; row += tileRows {
		for col := 0; col < s.Cols; col += tileCols {
			s.tiles = append(s.tiles, &tile{col: col, row: row, cols: min(tileCols, s.Cols-col), rows: min(tileRows, s.Rows-row)})
		}
	}
	parallel(len(s.tiles), func(i int) {
		t := s.tiles[i]
		// The last tiles end with the page.
		r := image.Rect(0, 0, min(t.cols*cw, q.w-t.col*cw), min(t.rows*ch, q.h-t.row*ch))
		t.front, t.back = image.NewRGBA(r), image.NewRGBA(r)
		for y := range t.rows {
			for x := range t.cols {
				s.cell(t.front, -t.col*cw, -t.row*ch, t.col+x, t.row+y, s.ink, 0)
			}
		}
	})
	for _, t := range s.tiles {
		t.raster = canvas.NewRaster(func(_, _ int) image.Image { return t.front })
		t.raster.ScaleMode = canvas.ImageScalePixels
		t.raster.Resize(fyne.NewSize(float32(t.front.Rect.Dx())/q.scale, float32(t.front.Rect.Dy())/q.scale))
		t.raster.Move(fyne.NewPos(float32(t.col*cw)/q.scale, float32(t.row*ch)/q.scale))
		s.objects = append(s.objects, t.raster)
	}
	return s
}

// light works out how much light falls on each cell and prints the tiles on which that changed on
// their backs. It returns them.
func (s *sheet) light(trail []spot, now time.Time) []*tile {
	left := make([]float64, len(trail)) // what is left of the light at each spot
	for i, p := range trail {
		left[i] = 1
		if !p.stays {
			left[i] = max(0, 1-float64(now.Sub(p.at))/float64(fadeTime))
		}
	}
	if len(trail) == 0 && !s.on {
		return nil
	}
	cw, ch := float64(s.letters.w)/float64(s.scale), float64(s.letters.h)/float64(s.scale)
	at := func(x, y float64) float64 {
		lit := 0.0
		for i, p := range trail {
			// Along the way from this spot to the next newer one.
			q, ql := p, left[i]
			if i > 0 {
				q, ql = trail[i-1], left[i-1]
			}
			wx, wy := q.x-p.x, q.y-p.y
			t := min(max(((x-p.x)*wx+(y-p.y)*wy)/max(1, wx*wx+wy*wy), 0), 1)
			d := math.Hypot(x-p.x-wx*t, y-p.y-wy*t)
			if d < reach {
				lit = max(lit, (1-smooth(reach*0.25, reach, d))*(left[i]+(ql-left[i])*t))
			}
		}
		return lit
	}
	near := func(t *tile) bool {
		x0, y0 := float64(t.col)*cw-reach, float64(t.row)*ch-reach
		x1, y1 := float64(t.col+t.cols)*cw+reach, float64(t.row+t.rows)*ch+reach
		for i, p := range trail {
			q := p
			if i > 0 {
				q = trail[i-1]
			}
			if max(p.x, q.x) > x0 && min(p.x, q.x) < x1 && max(p.y, q.y) > y0 && min(p.y, q.y) < y1 {
				return true
			}
		}
		return false
	}
	var out []*tile
	s.on = false
	for _, t := range s.tiles {
		n := near(t)
		var change []int
		for y := t.row; y < t.row+t.rows; y++ {
			for x := t.col; x < t.col+t.cols; x++ {
				i := y*s.Cols + x
				l := uint8(0)
				if n && s.fade[i] > 0 && s.dark[i] > 0 {
					l = uint8(at((float64(x)+0.5)*cw, (float64(y)+0.5)*ch)*float64(s.dark[i])/255*litSteps + 0.5)
				}
				if l != s.lit[i] {
					s.lit[i] = l
					change = append(change, i)
				}
				s.on = s.on || l > 0
			}
		}
		if len(change) == 0 {
			continue
		}
		copy(t.back.Pix, t.front.Pix)
		for _, i := range change {
			x, y := i%s.Cols, i/s.Cols
			px, py := (x-t.col)*s.letters.w, (y-t.row)*s.letters.h
			clearRect(t.back, image.Rect(px, py, px+s.letters.w, py+s.letters.h))
			s.cell(t.back, -t.col*s.letters.w, -t.row*s.letters.h, x, y, s.ink, float32(s.lit[i])/litSteps)
		}
		out = append(out, t)
	}
	return out
}

// smooth goes from 0 at a to 1 at b, without a corner at either.
func smooth(a, b, x float64) float64 {
	t := min(max((x-a)/(b-a), 0), 1)
	return t * t * (3 - 2*t)
}
