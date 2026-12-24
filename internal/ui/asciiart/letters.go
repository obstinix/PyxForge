package asciiart

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// The characters a picture is made of. Where there is an edge in a cell it takes the character
// that is shaped like it; where it is even, the one with as much ink.
const (
	shapes = " .'`,:;-_~=+*^\"/\\()<>[]{}ivxzcosnuXYZVLJ7OT0#%&8@$MWH"
	ramp   = " .:-~=+*xo%#&@"
	all    = shapes + ramp
)

// typed is everything that can be typed, for text that is printed as it is. A strike has it after all.
var typed = func() string {
	var b strings.Builder
	for c := '!'; c <= '~'; c++ {
		b.WriteRune(c)
	}
	return b.String()
}()

// How a character sits in its cell, as shares of the cell's height: its size and its baseline.
const (
	fontShare = 0.86
	baseShare = 0.77
)

// six is how much of each sixth of a cell is covered: the left column from the top down, then the
// right one.
type six [6]float32

// face is the terminal's own typeface, parsed once.
var face = sync.OnceValue(func() *opentype.Font {
	f, err := opentype.Parse(theme.JetBrainsMono.Regular.Content())
	if err != nil {
		panic("asciiart: the bundled typeface cannot be read: " + err.Error())
	}
	return f
})

// strike draws every character of text in cells w by h pixels, one after the other.
func strike(text string, w, h int) *image.Alpha {
	img := image.NewAlpha(image.Rect(0, 0, w*len(text), h))
	size := min(float64(h)*fontShare, float64(w)/0.6) // the typeface is six tenths as wide as it is high
	f, err := opentype.NewFace(face(), &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		return img
	}
	defer f.Close()
	for i := range len(text) {
		adv, _ := f.GlyphAdvance(rune(text[i]))
		cell := image.Rect(i*w, 0, (i+1)*w, h)
		d := font.Drawer{Dst: img.SubImage(cell).(*image.Alpha), Src: image.Opaque, Face: f,
			Dot: fixed.Point26_6{X: fixed.I(i*w) + (fixed.I(w)-adv)/2, Y: fixed.Int26_6(float64(h) * baseShare * 64)}}
		d.DrawString(text[i : i+1])
	}
	return img
}

// measured is each character's shape and, for the ramp, its ink, both as shares of the most there
// is. It does not depend on the size they are drawn at.
var measured = sync.OnceValues(func() (shape []six, ink []float32) {
	const w, h = 36, 63
	img := strike(all, w, h)
	cover := make([]six, len(all))
	for i := range cover {
		for y := range h {
			for x := range w {
				k := y * 3 / h
				if x*2 >= w {
					k += 3
				}
				cover[i][k] += float32(img.Pix[y*img.Stride+i*w+x])
			}
		}
	}
	var most six
	for _, c := range cover[:len(shapes)] {
		for k, v := range c {
			most[k] = max(most[k], v)
		}
	}
	shape = make([]six, len(shapes))
	for i, c := range cover[:len(shapes)] {
		for k, v := range c {
			shape[i][k] = v / most[k]
		}
	}
	ink = make([]float32, len(ramp))
	var full float32
	for i, c := range cover[len(shapes):] {
		for _, v := range c {
			ink[i] += v
		}
		full = max(full, ink[i])
	}
	for i := range ink {
		ink[i] /= full
	}
	return shape, ink
})

// night is how bright a cell must be for anything to stand in it.
const night = 0.07

// choose is the character for a cell with this much light in each sixth of it, by its place in
// all, and how strong the light is. grain is a number that belongs to the cell, 0…1: it breaks up
// even areas.
func choose(c six, grain float32) (char uint8, strong float32) {
	shape, ink := measured()
	top, low, tone := c[0], c[0], float32(0)
	for _, v := range c {
		top, low, tone = max(top, v), min(low, v), tone+v/6
	}
	strong = min(top*0.6+tone*0.4, 1)
	if top < night {
		return 0, strong // the night sky stays empty
	}
	best, least := 0, float32(9)
	if top-low >= 0.16*(0.35+0.65*top) {
		// The contrast in the cell is raised first.
		lift := float32(math.Pow(float64(top), 0.9))
		for k, v := range c {
			r := v / (top + 1e-4)
			c[k] = float32(math.Pow(float64(r), 2.2)) * lift
		}
		for i := range shape {
			var d float32
			for k, v := range c {
				e := v - shape[i][k]
				d += e * e
			}
			if d < least {
				least, best = d, i
			}
		}
		return uint8(best), strong
	}
	tone = min(max(tone+(grain-0.5)*0.05, 0), 1)
	for i, v := range ink {
		if d := max(tone-v, v-tone); d < least {
			least, best = d, i+len(shapes)
		}
	}
	return uint8(best), strong
}

// letters are the characters at one size, ready to be printed.
type letters struct {
	w, h int // a cell, in pixels
	mask *image.Alpha
}

var (
	lettersMu sync.Mutex
	kept      []*letters // the sizes in use, the last used first
)

// lettersOf is the characters for cells w by h pixels.
func lettersOf(w, h int) *letters {
	lettersMu.Lock()
	defer lettersMu.Unlock()
	for i, l := range kept {
		if l.w == w && l.h == h {
			copy(kept[1:i+1], kept[:i])
			kept[0] = l
			return l
		}
	}
	l := &letters{w: w, h: h, mask: strike(all+typed, w, h)}
	kept = append([]*letters{l}, kept[:min(len(kept), 3)]...)
	return l
}

// print puts a character into dst with its cell's corner at x, y, over what is there. ink's alpha
// is how strong it is.
func (l *letters) print(dst *image.RGBA, x, y int, char uint8, ink color.NRGBA) {
	r := image.Rect(x, y, x+l.w, y+l.h).Intersect(dst.Rect)
	if r.Empty() || ink.A == 0 {
		return
	}
	cr, cg, cb, ca := uint32(ink.R), uint32(ink.G), uint32(ink.B), uint32(ink.A)
	for py := r.Min.Y; py < r.Max.Y; py++ {
		m := l.mask.Pix[(py-y)*l.mask.Stride+int(char)*l.w+r.Min.X-x:][:r.Dx()]
		d := dst.Pix[dst.PixOffset(r.Min.X, py):][:4*r.Dx()]
		for i, v := range m {
			if v == 0 {
				continue
			}
			a := (uint32(v)*ca + 127) / 255
			k := 255 - a
			p := d[i*4 : i*4+4 : i*4+4]
			p[0] = uint8((cr*a + uint32(p[0])*k + 127) / 255)
			p[1] = uint8((cg*a + uint32(p[1])*k + 127) / 255)
			p[2] = uint8((cb*a + uint32(p[2])*k + 127) / 255)
			p[3] = uint8((255*a + uint32(p[3])*k + 127) / 255)
		}
	}
}

// clear empties a rectangle of a picture.
func clearRect(dst *image.RGBA, r image.Rectangle) {
	draw.Draw(dst, r, image.Transparent, image.Point{}, draw.Src)
}

// Letters are the characters at one size, for a drawing that puts them where it likes.
type Letters struct {
	W, H int // a cell, in pixels
	l    *letters
}

// NewLetters is the characters for cells w by h pixels.
func NewLetters(w, h int) Letters { return Letters{W: w, H: h, l: lettersOf(w, h)} }

// Print puts a character that can be typed into dst, its cell's corner at x, y.
func (l Letters) Print(dst *image.RGBA, char byte, x, y float64, ink color.NRGBA) {
	l.l.print(dst, int(math.Round(x)), int(math.Round(y)), place(char), ink)
}
