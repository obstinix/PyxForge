// Package ambience draws the backdrop behind PyxForge's glass: a neutral, procedural low-poly
// field of flat-shaded facets, or a picture (the desktop's, or one the user chose), in the
// theme's own base colour made lighter or darker, never tinted, and blurred, so the glass over it
// reads as frosted. It is drawn at a quarter of the window's size (the blur hides the difference)
// on a worker. No images are bundled.
package ambience

import (
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"sort"

	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// Preset is a kind of low-poly backdrop. Facets draws the field; None draws the theme's base
// alone. Both are neutral: a saved preset that tinted the field, as earlier versions
// had, draws Facets.
type Preset struct {
	ID, Name string
}

// Presets, in menu order.
var Presets = []Preset{{"facets", "Facets"}, {"none", "None"}}

// Default is the low-poly background's preset when it is turned on.
const Default = "facets"

// ByID is a preset by ID, or Facets.
func ByID(id string) Preset {
	for _, p := range Presets {
		if p.ID == id {
			return p
		}
	}
	return Presets[0]
}

// Spec is what one backdrop is drawn from.
type Spec struct {
	Preset Preset
	Base   color.NRGBA // the theme's base surface
	Limit  color.NRGBA // the furthest toward the text a facet may go (Room)
	Light  bool        // a light theme: the text is dark, so facets toward it darken
	W, H   int         // the image's size (a quarter of the window's)
	Seed   uint64
	Phase  float64 // drift: 0 when still
	Blur   int     // the blur radius, in the image's pixels
}

// Room is the grey a theme's backdrop may come to before text on the glass over it would lose
// contrast: every text colour, on every pane at its most transparent, keeps 4.6:1 over a grey
// of that luminance (4.5:1 is the rule; the margin covers hue). It goes half of the
// way there, at most 12 grey levels from the base on a dark theme and 20 on a light one.
func Room(tk theme.Tokens, light bool) color.NRGBA { return room(tk, light, 0.5, 12, 20) }

// WallpaperRoom is the limit for the desktop picture behind the glass (Mica's treatment): most
// of the way to where text would lose contrast, so its colour shows through the panes.
func WallpaperRoom(tk theme.Tokens, light bool) color.NRGBA { return room(tk, light, 0.8, 48, 70) }

// Grounds are the colours a pane of a surface can come to: the surface itself, and with the glass
// on, the surface over the darkest and the lightest backdrop there can be. What is drawn on a pane
// is checked against each of them.
func Grounds(tk theme.Tokens, surface color.NRGBA) []color.NRGBA {
	if !theme.GlassOn() {
		return []color.NRGBA{surface}
	}
	light := tk.Polarity == theme.Light
	limit := WallpaperRoom(tk, light)
	other := grey(max(0, greyLevel(tk.Surface.Base)-48)) // a shaded part of the picture
	if light {
		other = grey(min(255, greyLevel(tk.Surface.Base)+70))
	}
	pane := theme.Pane(surface)
	return []color.NRGBA{theme.Over(pane, limit), theme.Over(pane, other)}
}

// room goes frac of the way from the base to where text would lose contrast, at most mostDark
// grey levels on a dark theme and mostLight on a light one.
func room(tk theme.Tokens, light bool, frac float64, mostDark, mostLight int) color.NRGBA {
	s := tk.Surface
	alpha := uint8(math.Round(float64(theme.GlassIntensityMin) * 255))
	ok := func(g int) bool {
		bg := grey(g)
		for _, p := range []color.NRGBA{s.Base, s.Raised, s.Sunken} {
			p.A = alpha
			over := theme.Over(p, bg)
			for _, fg := range []color.NRGBA{tk.Text.Primary, tk.Text.Secondary, tk.Text.Tertiary} {
				if theme.Contrast(fg, over) < 4.6 {
					return false
				}
			}
		}
		return true
	}
	from := greyLevel(s.Base)
	step, most := 1, mostDark
	if light {
		step, most = -1, mostLight
	}
	g := from
	for n := g + step; n >= 0 && n <= 255 && ok(n); n += step {
		g = n
	}
	span := min(int(float64(abs(g-from))*frac), most)
	return grey(from + step*span)
}

func grey(g int) color.NRGBA { return color.NRGBA{R: uint8(g), G: uint8(g), B: uint8(g), A: 0xff} }

// greyLevel is the grey of c's luminance.
func greyLevel(c color.NRGBA) int {
	if c.R == c.G && c.G == c.B {
		return int(c.R)
	}
	l := theme.Luminance(c)
	return min(sort.Search(256, func(i int) bool { return theme.Luminance(grey(i)) >= l }), 255)
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// Render draws the backdrop: a jittered grid split into triangles, each filled with the theme's
// base shaded by its tilt, then
// blurred. A facet lit from the top left moves toward the Limit; a shaded one moves away from
// the text, which only adds contrast.
func Render(s Spec) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, max(s.W, 1), max(s.H, 1)))
	if s.Preset.ID == "none" {
		fill(img, s.Base)
		return img
	}
	r := rand.New(rand.NewPCG(s.Seed, 0x9e3779b97f4a7c15))
	cell := max(float64(max(s.W, s.H))/5, 12) // few, large facets: a surface, not a pattern
	cols, rows := int(float64(s.W)/cell)+3, int(float64(s.H)/cell)+3
	pts := make([][2]float64, cols*rows)
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			jx, jy := (r.Float64()-0.5)*0.6*cell, (r.Float64()-0.5)*0.6*cell
			// Drift moves each point round a small circle of its own.
			a := s.Phase*2*math.Pi + r.Float64()*2*math.Pi
			jx += math.Cos(a) * 0.12 * cell * boolf(s.Phase != 0)
			jy += math.Sin(a) * 0.12 * cell * boolf(s.Phase != 0)
			pts[y*cols+x] = [2]float64{(float64(x)-1)*cell + jx, (float64(y)-1)*cell + jy}
		}
	}
	span := float64(abs(greyLevel(s.Limit) - greyLevel(s.Base)))
	tri := func(a, b, c [2]float64) {
		cx, cy := (a[0]+b[0]+c[0])/3, (a[1]+b[1]+c[1])/3
		t := (cx/float64(s.W) + cy/float64(s.H)) / 2 // across the field, A to B
		// Neutral (no coloured ambient light): every facet is
		// the theme's own base, lighter or darker by its tilt; no hue is added.
		col := s.Base
		// The facet's tilt: a pseudo-normal from its corners and a little of its own, less the
		// field's slow fall from the top left.
		lean := ((b[0]-a[0])*(c[1]-a[1]) - (b[1]-a[1])*(c[0]-a[0])) / (cell * cell)
		// Light changes smoothly from facet to facet across the field, never as noise.
		fx, fy := cx/float64(max(s.W, 1)), cy/float64(max(s.H, 1))
		tilt := 0.8*math.Tanh(1.4*math.Sin(lean*2+fx*3.1+fy*2.3)) - 0.4*(t-0.5)
		fillTriangle(img, a, b, c, keep(lift(col, clamp(tilt, -1, 1), span, s.Light), s.Limit, s.Light))
	}
	for y := 0; y+1 < rows; y++ {
		for x := 0; x+1 < cols; x++ {
			p00, p10 := pts[y*cols+x], pts[y*cols+x+1]
			p01, p11 := pts[(y+1)*cols+x], pts[(y+1)*cols+x+1]
			if (x+y)%2 == 0 {
				tri(p00, p10, p11)
				tri(p00, p11, p01)
			} else {
				tri(p00, p10, p01)
				tri(p10, p11, p01)
			}
		}
	}
	if s.Blur > 0 {
		Blur(img, s.Blur)
	}
	return img
}

// lift moves c by v in -1..1: toward the text by up to span grey levels when v > 0, away from
// it (darker on a dark theme, lighter on a light one) by up to half the distance otherwise.
func lift(c color.NRGBA, v, span float64, light bool) color.NRGBA {
	ch := func(x uint8) uint8 {
		f := float64(x)
		switch {
		case v > 0 && !light:
			f += v * span
		case v > 0:
			f -= v * span
		case !light:
			f *= 1 + 0.5*v
		default:
			f += -v * 0.5 * (255 - f)
		}
		return uint8(math.Round(min(max(f, 0), 255)))
	}
	return color.NRGBA{R: ch(c.R), G: ch(c.G), B: ch(c.B), A: 0xff}
}

func clamp(v, lo, hi float64) float64 { return min(max(v, lo), hi) }

func boolf(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// keep holds c no further toward the text than limit: on a dark theme no lighter, on a light
// one no darker, scaling it toward black or white until its luminance is the limit's.
func keep(c, limit color.NRGBA, light bool) color.NRGBA {
	l := theme.Luminance(limit)
	within := func(x color.NRGBA) bool {
		if light {
			return theme.Luminance(x) >= l
		}
		return theme.Luminance(x) <= l
	}
	if within(c) {
		return c
	}
	at := func(f float64) color.NRGBA {
		ch := func(x uint8) uint8 {
			if light {
				return uint8(math.Round(255 - (255-float64(x))*f))
			}
			return uint8(math.Round(float64(x) * f))
		}
		return color.NRGBA{R: ch(c.R), G: ch(c.G), B: ch(c.B), A: 0xff}
	}
	lo, hi := 0.0, 1.0
	for range 16 {
		if m := (lo + hi) / 2; within(at(m)) {
			lo = m
		} else {
			hi = m
		}
	}
	return at(lo)
}

func fill(img *image.NRGBA, c color.NRGBA) {
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, c.A
	}
}

// fillTriangle fills a triangle by scanlines: every pixel whose centre is inside, once.
func fillTriangle(img *image.NRGBA, a, b, c [2]float64, col color.NRGBA) {
	if a[1] > b[1] {
		a, b = b, a
	}
	if a[1] > c[1] {
		a, c = c, a
	}
	if b[1] > c[1] {
		b, c = c, b
	}
	w, h := img.Rect.Dx(), img.Rect.Dy()
	edgeX := func(p, q [2]float64, y float64) float64 {
		if q[1] == p[1] {
			return p[0]
		}
		return p[0] + (q[0]-p[0])*(y-p[1])/(q[1]-p[1])
	}
	for y := max(int(math.Ceil(a[1]-0.5)), 0); y <= min(int(math.Floor(c[1]-0.5)), h-1); y++ {
		fy := float64(y) + 0.5
		x1 := edgeX(a, c, fy)
		var x2 float64
		if fy < b[1] {
			x2 = edgeX(a, b, fy)
		} else {
			x2 = edgeX(b, c, fy)
		}
		if x1 > x2 {
			x1, x2 = x2, x1
		}
		row := y * img.Stride
		for x := max(int(math.Ceil(x1-0.5)), 0); x <= min(int(math.Floor(x2-0.5)), w-1); x++ {
			i := row + x*4
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = col.R, col.G, col.B, 0xff
		}
	}
}

// Blur blurs img in place: three box blurs each way, close to a Gaussian of the same radius,
// in time proportional to the pixels whatever the radius.
func Blur(img *image.NRGBA, radius int) {
	if radius < 1 {
		return
	}
	w, h := img.Rect.Dx(), img.Rect.Dy()
	tmp := make([]uint8, len(img.Pix))
	for range 3 {
		boxH(img.Pix, tmp, w, h, img.Stride, radius)
		boxV(tmp, img.Pix, w, h, img.Stride, radius)
	}
}

// inverse is n's reciprocal in 32-bit fixed point, rounded up: sum*inverse(n)>>32 is sum/n exactly
// for a sum of n bytes, n being far below 65,536, and costs a fraction of a division.
func inverse(n int) int { return (1<<32)/n + 1 }

// boxH is a running mean of 2r+1 pixels along each row, the edges repeated; boxV down each column.
func boxH(src, dst []uint8, w, h, stride, r int) {
	inv := inverse(2*r + 1)
	for y := 0; y < h; y++ {
		in, out := src[y*stride:y*stride+w*4], dst[y*stride:y*stride+w*4]
		var s0, s1, s2, s3 int
		for x := -r; x <= r; x++ {
			p := in[min(max(x, 0), w-1)*4:]
			s0, s1, s2, s3 = s0+int(p[0]), s1+int(p[1]), s2+int(p[2]), s3+int(p[3])
		}
		for x := 0; x < w; x++ {
			q := out[x*4 : x*4+4 : x*4+4]
			q[0], q[1], q[2], q[3] = uint8(s0*inv>>32), uint8(s1*inv>>32), uint8(s2*inv>>32), uint8(s3*inv>>32)
			a, b := min(x+r+1, w-1)*4, max(x-r, 0)*4
			add, sub := in[a:a+4:a+4], in[b:b+4:b+4]
			s0 += int(add[0]) - int(sub[0])
			s1 += int(add[1]) - int(sub[1])
			s2 += int(add[2]) - int(sub[2])
			s3 += int(add[3]) - int(sub[3])
		}
	}
}

// boxV goes row by row with a sum for each column, so memory is read in order.
func boxV(src, dst []uint8, w, h, stride, r int) {
	inv := inverse(2*r + 1)
	row := func(b []uint8, y int) []uint8 { return b[min(max(y, 0), h-1)*stride:][:w*4] }
	sums := make([]int, w*4)
	for y := -r; y <= r; y++ {
		for i, v := range row(src, y) {
			sums[i] += int(v)
		}
	}
	for y := 0; y < h; y++ {
		out, add, sub := row(dst, y), row(src, y+r+1), row(src, y-r)
		for i := range sums {
			out[i] = uint8(sums[i] * inv >> 32)
			sums[i] += int(add[i]) - int(sub[i])
		}
	}
}

// FromImage fits a user's picture to w×h (covering it, centred), tints it toward base like a
// preset, holds it within limit, and blurs it: a custom ambience gets the same treatment.
func FromImage(src image.Image, base, limit color.NRGBA, light bool, w, h, blur int) *image.NRGBA {
	return fromImage(src, base, limit, light, w, h, blur, 0.6)
}

func fromImage(src image.Image, base, limit color.NRGBA, light bool, w, h, blur int, strength float64) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, max(w, 1), max(h, 1)))
	span := float64(abs(greyLevel(limit) - greyLevel(base)))
	b := src.Bounds()
	scale := math.Max(float64(w)/float64(b.Dx()), float64(h)/float64(b.Dy()))
	ox := (float64(b.Dx())*scale - float64(w)) / 2
	oy := (float64(b.Dy())*scale - float64(h)) / 2
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sx := b.Min.X + min(int((float64(x)+ox)/scale), b.Dx()-1)
			sy := b.Min.Y + min(int((float64(y)+oy)/scale), b.Dy()-1)
			c := color.NRGBAModel.Convert(src.At(sx, sy)).(color.NRGBA)
			c.A = 0xff
			// Neutral: the picture's lightness only moves the theme's base lighter or darker by
			// the same amount on every channel, so the base keeps its hue and nothing is tinted.
			v := (float64(greyLevel(c)) - 128) / 128 * strength
			if light {
				v = -v // a bright part of the picture is a lighter glass on a light theme too
			}
			m := keep(lift(base, clamp(v, -1, 1), span, light), limit, light)
			i := y*img.Stride + x*4
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = m.R, m.G, m.B, 0xff
		}
	}
	Blur(img, blur)
	return img
}

// Wallpaper is the desktop's picture behind the glass (the docked
// glass looked opaque over a flat backdrop), neutral as a frosted panel shows what is behind it:
// fitted to w×h, its light and dark only moving the theme's base lighter or darker, held within
// limit (WallpaperRoom) so text on the panes keeps its contrast, and blurred past recognition.
// No colour of the picture reaches the window.
func Wallpaper(src image.Image, base, limit color.NRGBA, light bool, w, h, blur int) *image.NRGBA {
	return fromImage(src, base, limit, light, w, h, blur, 1)
}
