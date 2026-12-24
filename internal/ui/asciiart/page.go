// Package asciiart draws with characters, as PyxForge's website does: a ship's compass in a heavy
// sea behind the Welcome page, dimmer behind the start-up screen, and small and still where there
// is nothing else to show; and the logo's block in About. The characters are in the theme's own
// text colour, so they suit every theme, and at rest so faint that text over them keeps its
// contrast (InkFor). Nothing is drawn while nothing happens.
package asciiart

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/png"
	"math"
	"sync"
)

// compassPNG is how bright each part of the picture is. tools/compassgrid makes it.
//
//go:embed compass.png
var compassPNG []byte

// The picture as the website has it: its size, and where the middle of the compass is on it.
const (
	pictureW, pictureH = 1440.0, 900.0
	middleX, middleY   = 0.67, 0.4695
)

// picture is the grid, as sums from its corner, so the light in any part of it takes four lookups.
type picture struct {
	w, h int
	sum  []uint32 // (w+1) by (h+1)
}

var compass = sync.OnceValue(func() *picture {
	img, err := png.Decode(bytes.NewReader(compassPNG))
	if err != nil {
		panic("asciiart: the compass cannot be read: " + err.Error())
	}
	b := img.Bounds()
	p := &picture{w: b.Dx(), h: b.Dy()}
	p.sum = make([]uint32, (p.w+1)*(p.h+1))
	for y := range p.h {
		row := uint32(0)
		for x := range p.w {
			row += uint32(color.GrayModel.Convert(img.At(b.Min.X+x, b.Min.Y+y)).(color.Gray).Y)
			p.sum[(y+1)*(p.w+1)+x+1] = p.sum[y*(p.w+1)+x+1] + row
		}
	}
	return p
})

// upTo is the light from the corner to x, y, in points of the grid.
func (p *picture) upTo(x, y float64) float64 {
	x, y = min(max(x, 0), float64(p.w)), min(max(y, 0), float64(p.h))
	i, j := min(int(x), p.w-1), min(int(y), p.h-1)
	fx, fy := x-float64(i), y-float64(j)
	at := func(i, j int) float64 { return float64(p.sum[j*(p.w+1)+i]) }
	return (at(i, j)*(1-fx)+at(i+1, j)*fx)*(1-fy) + (at(i, j+1)*(1-fx)+at(i+1, j+1)*fx)*fy
}

// light is the mean brightness of a part of the picture, 0…1; parts beyond it are dark.
func (p *picture) light(x0, y0, x1, y1 float64) float32 {
	area := (x1 - x0) * (y1 - y0) * 255
	return float32((p.upTo(x1, y1) - p.upTo(x0, y1) - p.upTo(x1, y0) + p.upTo(x0, y0)) / area)
}

// View is what a page shows of the compass.
type View struct {
	X, Y float64 // where the compass's middle is, as shares of the page's width and height
	// Tall is how high the whole picture is, as a share of the page's height; it is made larger
	// where it would not cover the page. 0 leaves it just covering.
	Tall float64
	// Fade is how strong the drawing is at a place, 0…1, as shares of the page; nil means 1.
	Fade func(x, y float64) float64
}

// mark is what stands in a cell: a character, by its place in all, and how strong it is.
type mark struct{ char, strong uint8 }

// Page is a picture made of characters, at one size.
type Page struct {
	W, H       int // pixels
	Cols, Rows int
	letters    *letters
	rest       []mark  // at rest
	lit        []mark  // in the light, which shows more of the dark parts
	fade       []uint8 // how strong it is there
}

// The size of a cell in Fyne units: on a page as large as a window, and in a small piece.
const (
	PageCellW, PageCellH   float32 = 8, 14
	SmallCellW, SmallCellH float32 = 5, 9
)

// NewCompass makes a page of the compass w by h pixels, with cells cw by ch pixels.
func NewCompass(w, h, cw, ch int, v View) *Page {
	pic := compass()
	fw, fh := float64(w), float64(h)
	x, y := v.X*fw, v.Y*fh
	// As large as it must be to cover the page with its middle there.
	k := max(fw/pictureW, fh/pictureH, x/(middleX*pictureW), (fw-x)/((1-middleX)*pictureW),
		y/(middleY*pictureH), (fh-y)/((1-middleY)*pictureH), v.Tall*fh/pictureH)
	left, top := x-middleX*pictureW*k, y-middleY*pictureH*k
	toX, toY := float64(pic.w)/(pictureW*k), float64(pic.h)/(pictureH*k)
	return newPage(w, h, cw, ch, v.Fade, func(x0, y0, x1, y1 float64) float32 {
		return pic.light((x0-left)*toX, (y0-top)*toY, (x1-left)*toX, (y1-top)*toY)
	})
}

// newPage makes a page from the light in each part of it.
func newPage(w, h, cw, ch int, fade func(x, y float64) float64, light func(x0, y0, x1, y1 float64) float32) *Page {
	p := &Page{W: w, H: h, Cols: (w + cw - 1) / cw, Rows: (h + ch - 1) / ch, letters: lettersOf(cw, ch)}
	n := p.Cols * p.Rows
	p.rest, p.lit, p.fade = make([]mark, n), make([]mark, n), make([]uint8, n)
	parallel(p.Rows, func(row int) {
		for col := range p.Cols {
			i := row*p.Cols + col
			x, y := float64(col*cw), float64(row*ch)
			f := 1.0
			if fade != nil {
				f = min(max(fade((x+float64(cw)/2)/float64(w), (y+float64(ch)/2)/float64(h)), 0), 1)
			}
			if p.fade[i] = uint8(f*255 + 0.5); p.fade[i] == 0 {
				continue
			}
			var c, l six
			for k := range c {
				x0, y0 := x+float64(k/3)*float64(cw)/2, y+float64(k%3)*float64(ch)/3
				c[k] = light(x0, y0, x0+float64(cw)/2, y0+float64(ch)/3)
				l[k] = float32(math.Pow(float64(c[k]), 0.6))
			}
			g := grain(col, row)
			char, strong := choose(c, g)
			p.rest[i] = mark{char, uint8(strong*255 + 0.5)}
			char, strong = choose(l, g)
			p.lit[i] = mark{char, uint8(strong*255 + 0.5)}
		}
	})
	return p
}

// grain is a number that belongs to a cell, 0…1.
func grain(x, y int) float32 {
	_, f := math.Modf(math.Abs(math.Sin(float64(x)*12.9898+float64(y)*78.233) * 43758.5453))
	return float32(f)
}

// parallel runs f for each row on a few workers.
func parallel(rows int, f func(row int)) {
	const workers = 4
	if rows < 2*workers {
		for y := range rows {
			f(y)
		}
		return
	}
	var wg sync.WaitGroup
	for w := range workers {
		wg.Go(func() {
			for y := w; y < rows; y += workers {
				f(y)
			}
		})
	}
	wg.Wait()
}

// cell prints a cell: lit is how much light falls on it, 0…1. x and y are where the page's corner
// is in dst.
func (p *Page) cell(dst *image.RGBA, x, y, col, row int, ink Ink, lit float32) {
	i := row*p.Cols + col
	m := p.rest[i]
	if lit >= 0.5 {
		m = p.lit[i]
	}
	if p.fade[i] == 0 || all[m.char] == ' ' {
		return
	}
	c := ink.Color
	c.A = uint8(ink.level(float32(m.strong)/255, lit)*float32(p.fade[i]) + 0.5)
	p.letters.print(dst, x+col*p.letters.w, y+row*p.letters.h, m.char, c)
}

// Draw prints the whole page at rest, with its corner at x, y in dst.
func (p *Page) Draw(dst *image.RGBA, x, y int, ink Ink) {
	for row := range p.Rows {
		for col := range p.Cols {
			p.cell(dst, x, y, col, row, ink, 0)
		}
	}
}
