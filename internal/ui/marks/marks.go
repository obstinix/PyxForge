// Package marks draws the logos of Go and Fyne, which come together once when they are first shown, as
// they do on PyxForge's website.
package marks

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	_ "image/png" // Fyne's logo
	"math"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
	xdraw "golang.org/x/image/draw"
)

var (
	//go:embed go.svg
	goSVG []byte
	//go:embed fyne.png
	fynePNG []byte
	//go:embed fyne-parts.json
	fyneParts []byte
)

// Mark is a logo in the colours it was published in. It moves once, when it is first shown.
type Mark struct {
	widget.BaseWidget
	Name     string
	OnTapped func()
	// Moves says whether it may move: not with motion reduced. Nil means it may.
	Moves func() bool

	size   fyne.Size
	stage  Stage
	life   time.Duration // how long it takes to come together
	draw   func(at float64, img *image.NRGBA, logo image.Rectangle)
	at     float64 // seconds since it began; past life, it stands
	shown  bool
	moved  bool         // it came together when it was shown
	still  *image.NRGBA // as it stands, for the size below
	raster *canvas.Raster
}

// Stage is the room around a logo that its parts move in, on each side. What is there is drawn over
// while they move.
type Stage struct{ Left, Right, Top, Bottom float32 }

// NewGo is the Go logo, so many units high. Its parts come from the left.
func NewGo(height float32, stage Stage) *Mark {
	return newMark("Go", fyne.NewSize(height*goBox.w/goBox.h, height), stage, 1300*time.Millisecond, drawGo)
}

// NewFyne is the Fyne logo, so many units high. Its parts come from all sides.
func NewFyne(height float32, stage Stage) *Mark {
	return newMark("Fyne", fyne.NewSquareSize(height), stage, 1450*time.Millisecond, drawFyne)
}

func newMark(name string, size fyne.Size, stage Stage, life time.Duration, draw func(float64, *image.NRGBA, image.Rectangle)) *Mark {
	m := &Mark{Name: name, size: size, stage: stage, life: life, draw: draw, at: life.Seconds()}
	m.raster = canvas.NewRaster(m.picture)
	m.ExtendBaseWidget(m)
	return m
}

var (
	_ fyne.Tappable      = (*Mark)(nil)
	_ desktop.Cursorable = (*Mark)(nil)
)

// Tapped opens the project's page.
func (m *Mark) Tapped(*fyne.PointEvent) {
	if m.OnTapped != nil {
		m.OnTapped()
	}
}

// Cursor shows that it can be clicked.
func (m *Mark) Cursor() desktop.Cursor { return desktop.PointerCursor }

// AccessibilityLabel names it for a screen reader.
func (m *Mark) AccessibilityLabel() string { return "The logo of " + m.Name }

// MinSize is the logo's own size.
func (m *Mark) MinSize() fyne.Size { return m.size }

// CreateRenderer implements fyne.Widget. The logo comes together when it is first on a window.
func (m *Mark) CreateRenderer() fyne.WidgetRenderer {
	if !m.shown {
		m.shown = true
		m.begin()
	}
	return &renderer{m}
}

type renderer struct{ m *Mark }

func (r *renderer) Layout(fyne.Size) {
	m := r.m
	m.raster.Move(fyne.NewPos(-m.stage.Left, -m.stage.Top))
	m.raster.Resize(m.size.Add(fyne.NewSize(m.stage.Left+m.stage.Right, m.stage.Top+m.stage.Bottom)))
}
func (r *renderer) MinSize() fyne.Size           { return r.m.size }
func (r *renderer) Refresh()                     { r.m.raster.Refresh() }
func (r *renderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.m.raster} }
func (r *renderer) Destroy()                     {}

func (m *Mark) begin() {
	if m.Moves != nil && !m.Moves() {
		return
	}
	m.at, m.moved = 0, true
	a := fyne.NewAnimation(m.life, func(p float32) {
		m.at = float64(p) * m.life.Seconds()
		m.raster.Refresh()
	})
	a.Curve = fyne.AnimationLinear // each part has its own
	a.Start()
}

func (m *Mark) picture(w, h int) image.Image {
	k := float32(w) / max(m.raster.Size().Width, 1)
	px := func(v float32) int { return int(math.Round(float64(v * k))) }
	at := image.Pt(px(m.stage.Left), px(m.stage.Top))
	logo := image.Rectangle{Min: at, Max: at.Add(image.Pt(px(m.size.Width), px(m.size.Height)))}
	if m.at < m.life.Seconds() {
		img := image.NewNRGBA(image.Rect(0, 0, w, h))
		m.draw(m.at, img, logo)
		return img
	}
	if m.still == nil || m.still.Rect.Dx() != w || m.still.Rect.Dy() != h {
		m.still = image.NewNRGBA(image.Rect(0, 0, w, h))
		m.draw(m.life.Seconds(), m.still, logo)
	}
	return m.still
}

// Curves

// key is a moment of a movement: how far through it is, and what the values are then.
type key struct {
	at float64
	v  [4]float64
}

// between is the values at p, 0 to 1, each stretch from one key to the next eased by bezier.
func between(keys []key, p float64, ease func(float64) float64) [4]float64 {
	p = math.Min(math.Max(p, 0), 1)
	for i := 1; i < len(keys); i++ {
		a, b := keys[i-1], keys[i]
		if p > b.at {
			continue
		}
		f := ease((p - a.at) / (b.at - a.at))
		var out [4]float64
		for k := range out {
			out[k] = a.v[k] + (b.v[k]-a.v[k])*f
		}
		return out
	}
	return keys[len(keys)-1].v
}

// bezier is CSS's cubic-bezier.
func bezier(x1, y1, x2, y2 float64) func(float64) float64 {
	c := func(a, b, t float64) float64 { return 3*a*t*(1-t)*(1-t) + 3*b*t*t*(1-t) + t*t*t }
	return func(x float64) float64 {
		lo, hi := 0.0, 1.0
		for range 24 {
			if mid := (lo + hi) / 2; c(x1, x2, mid) < x {
				lo = mid
			} else {
				hi = mid
			}
		}
		return c(y1, y2, (lo+hi)/2)
	}
}

// Go: three lines shoot in and past their place; the letters come after them and take the lead.

// goBox is where the logo stands in its file, which has much space around it.
var goBox = struct{ x, y, w, h float32 }{24, 77, 207, 79}

var goPaths = sync.OnceValue(func() []oksvg.SvgPath {
	icon, err := oksvg.ReadIconStream(bytes.NewReader(goSVG))
	if err != nil || len(icon.SVGPaths) != 5 {
		panic("marks: go.svg is not the file it was")
	}
	return icon.SVGPaths
})

var goBlue = color.NRGBA{R: 0x00, G: 0xac, B: 0xd7, A: 0xff}

// The values: moved to the right, in logo widths; stretched; leaning, as a tangent; seen.
var (
	streak = []key{{0, [4]float64{-1.03, 4, 0, 0}}, {0.12, [4]float64{-0.6, 3.3, 0, 1}}, {0.46, [4]float64{0.26, 1.7, 0, 1}}, {1, [4]float64{0, 1, 0, 1}}}
	catch  = []key{{0, [4]float64{-1.1, 1, 0.445, 0}}, {0.15, [4]float64{-0.7, 1, 0.38, 1}}, {0.52, [4]float64{0.048, 1, 0.194, 1}},
		{0.76, [4]float64{-0.012, 1, -0.052, 1}}, {1, [4]float64{0, 1, 0, 1}}}
	streakEase, catchEase = bezier(0.2, 0.75, 0.2, 1), bezier(0.22, 0.8, 0.25, 1)
)

func drawGo(at float64, out *image.NRGBA, logo image.Rectangle) {
	w, h := out.Rect.Dx(), out.Rect.Dy()
	img := image.NewRGBA(out.Rect)
	k := float64(logo.Dy()) / float64(goBox.h)
	scan := rasterx.NewScannerGV(w, h, img, img.Bounds())
	for i, p := range goPaths() {
		var v [4]float64
		if i < 3 {
			v = between(streak, (at-float64(i)*0.055)/1.05, streakEase)
		} else {
			v = between(catch, (at-0.2-float64(4-i)*0.045)/0.95, catchEase)
		}
		if v[3] <= 0 {
			continue
		}
		box := goParts()[i]
		// About the part's lower left corner, as on the website.
		m := rasterx.Identity.Translate(float64(logo.Min.X), float64(logo.Min.Y)).Scale(k, k).Translate(-float64(goBox.x)+v[0]*float64(goBox.w), -float64(goBox.y)).
			Translate(box[0], box[1]).Mult(rasterx.Matrix2D{A: v[1], C: -v[2], D: 1}).Translate(-box[0], -box[1])
		f := rasterx.NewFiller(w, h, scan)
		p.Path.AddTo(&rasterx.MatrixAdder{Adder: f, M: m})
		c := goBlue
		c.A = uint8(255 * math.Min(v[3], 1))
		f.SetColor(c)
		f.Draw()
	}
	draw.Draw(out, out.Rect, img, image.Point{}, draw.Src)
}

// goParts is the lower left corner of each part.
var goParts = sync.OnceValue(func() [][2]float64 {
	var out [][2]float64
	for _, p := range goPaths() {
		b := &bounds{x0: math.Inf(1), y1: math.Inf(-1)}
		p.Path.AddTo(b)
		out = append(out, [2]float64{b.x0, b.y1})
	}
	return out
})

// Fyne: its thirty-six parts fly in on three rings that turn against each other.

type fynePart struct {
	Ring    int          `json:"ring"`
	Place   int          `json:"place"`
	Outline [][2]float64 `json:"outline"`
}

type fyneLogo struct {
	whole  image.Image
	middle [2]float64
	parts  []fynePart
	cut    []*image.NRGBA // the parts, each alone, where it is in the picture
}

var fyneOnce = sync.OnceValue(func() fyneLogo {
	whole, _, err := image.Decode(bytes.NewReader(fynePNG))
	var j struct {
		Middle [2]float64 `json:"middle"`
		Parts  []fynePart `json:"parts"`
	}
	if err != nil || json.Unmarshal(fyneParts, &j) != nil || len(j.Parts) != 36 {
		panic("marks: Fyne's logo or its parts are not the files they were")
	}
	l := fyneLogo{whole: whole, middle: j.Middle, parts: j.Parts}
	n := whole.Bounds().Dx()
	for _, p := range j.Parts {
		scale := func(v float64) float64 { return v * float64(n) / 1000 }
		box := image.Rectangle{Min: image.Pt(n, n)}
		for _, q := range p.Outline {
			x, y := int(scale(q[0])), int(scale(q[1]))
			box.Min, box.Max = image.Pt(min(box.Min.X, x-1), min(box.Min.Y, y-1)), image.Pt(max(box.Max.X, x+3), max(box.Max.Y, y+3))
		}
		box = box.Intersect(whole.Bounds())
		mask := image.NewRGBA(image.Rect(0, 0, box.Dx(), box.Dy()))
		f := rasterx.NewFiller(box.Dx(), box.Dy(), rasterx.NewScannerGV(box.Dx(), box.Dy(), mask, mask.Rect))
		for i, q := range p.Outline {
			at := rasterx.ToFixedP(scale(q[0])-float64(box.Min.X), scale(q[1])-float64(box.Min.Y))
			if i == 0 {
				f.Start(at)
			} else {
				f.Line(at)
			}
		}
		f.Stop(true)
		f.SetColor(color.White)
		f.Draw()
		part := image.NewNRGBA(box)
		draw.DrawMask(part, box, whole, box.Min, mask, image.Point{}, draw.Src)
		l.cut = append(l.cut, part)
	}
	return l
})

// The values: turned, in degrees; stretched; seen.
var (
	gather     = []key{{0, [4]float64{200, 1.8, 0}}, {0.25, [4]float64{120, 1.46, 1}}, {0.78, [4]float64{-5, 0.985, 1}}, {1, [4]float64{0, 1, 1}}}
	gatherEase = bezier(0.2, 0.85, 0.25, 1)
)

func drawFyne(at float64, out *image.NRGBA, logo image.Rectangle) {
	l := fyneOnce()
	if at >= 1.45 {
		xdraw.CatmullRom.Scale(out, logo, l.whole, l.whole.Bounds(), xdraw.Src, nil)
		return
	}
	n := float64(l.whole.Bounds().Dx())
	k := float64(logo.Dx()) / n
	x, y := float64(logo.Min.X), float64(logo.Min.Y)
	mx, my := l.middle[0]*n/1000, l.middle[1]*n/1000
	for i, p := range l.parts {
		v := between(gather, at-float64(p.Ring)*0.11-float64(p.Place)*0.018, gatherEase)
		if v[2] <= 0 {
			continue
		}
		way := 1.0
		if p.Ring == 1 {
			way = -1
		}
		sin, cos := math.Sincos(way * v[0] * math.Pi / 180)
		a, b := cos*v[1]*k, sin*v[1]*k
		m := [6]float64{a, -b, x + mx*k - a*mx + b*my, b, a, y + my*k - b*mx - a*my}
		var o *xdraw.Options
		if v[2] < 1 {
			o = &xdraw.Options{SrcMask: image.NewUniform(color.Alpha{A: uint8(255 * v[2])})}
		}
		xdraw.ApproxBiLinear.Transform(out, m, l.cut[i], l.cut[i].Rect, xdraw.Over, o)
	}
}
