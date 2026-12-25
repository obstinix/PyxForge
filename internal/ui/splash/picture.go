package splash

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"math/rand/v2"

	"fyne.io/fyne/v2"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/obstinix/PyxForge/internal/buildinfo"
	"github.com/obstinix/PyxForge/internal/ui/asciiart"
	"github.com/obstinix/PyxForge/internal/ui/brand"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// The start-up screen's picture, drawn frame by frame into an image. It needs no window toolkit,
// so it can be on the screen while the toolkit is still starting.

// Size of the screen, in Fyne units, and where things are on it.
var size = fyne.NewSize(560, 340)

const (
	blockSize = 122 // the logo's width
	blockY    = 124 // its middle
	nameHigh  = 32  // the name's frame
	nameY     = 200
	versionY  = 249 // baselines from here on
	stepY     = 300
	barY      = 314
	barHigh   = 2
	margin    = 36
	corner    = theme.RadiusOverlay
)

// The entrance, in milliseconds from its start. Characters gather where a brick is to be, become
// the brick, and it drops into place; the block stands so that its P is read, turns until its F
// is, and settles as the logo has it.
const (
	introMillis = 1060

	fieldIn     = 260
	brickFirst  = 10
	brickSpread = 270 // from the first brick's start to the last one's
	brickGather = 170
	brickDrop   = 130
	turnFrom    = 610
	turnTo      = 870
	nameFrom    = 400
	versionFrom = 520
	riseTime    = 240
)

// The angles the block is seen at, and how high above its place a brick is made, in cells.
const (
	yawP     = 0.17
	yawF     = 1.36
	dropFrom = 3.4
)

// picture draws the screen at one scale.
type picture struct {
	t      theme.Tokens
	light  bool
	art    bool
	square bool // the window has corners of its own
	film   bool // only the logo (Film)

	w, h  int
	scale float64
	page  *asciiart.Page // the compass
	ink   asciiart.Ink
	under *image.RGBA            // the surface, without the compass
	still *image.RGBA            // and with it
	word  *image.RGBA            // the name
	lines map[string]*image.RGBA // the lines of text drawn so far
	from  [][]glint              // the characters each brick is made of
}

// glint is a character on its way into a brick.
type glint struct {
	char   byte
	x, y   float64 // where it comes from, in units from the brick's middle
	dx, dy float64 // where it goes
	bend   float64
}

// newPicture prepares the screen for scale pixels in a unit.
func newPicture(t theme.Tokens, scale float64, art, square bool) *picture {
	p := &picture{t: t, light: t.Polarity == theme.Light, art: art, square: square, scale: scale,
		w: int(math.Round(float64(size.Width) * scale)), h: int(math.Round(float64(size.Height) * scale)), lines: map[string]*image.RGBA{}}
	p.under = p.surface()
	p.still = image.NewRGBA(p.under.Rect)
	copy(p.still.Pix, p.under.Pix)
	if art {
		cw, ch := max(3, int(math.Round(5.4*scale))), max(6, int(math.Round(9.6*scale)))
		p.page = asciiart.NewCompass(p.w, p.h, cw, ch, asciiart.View{X: 0.5, Y: blockY / float64(size.Height), Tall: 1.1, Fade: quiet})
		p.ink = asciiart.InkFor(t, t.Surface.Sunken)
		p.page.Draw(p.still, 0, 0, p.ink)
		p.trim(p.still)
	}
	r := rand.New(rand.NewPCG(30, 64))
	const set = "#%&@$MWH0XZ8"
	for range brand.Bricks {
		var g []glint
		for i := range 9 {
			a, far := r.Float64()*2*math.Pi, 70+r.Float64()*110
			g = append(g, glint{char: set[r.IntN(len(set))], x: math.Cos(a) * far, y: math.Sin(a)*far*0.7 + 20,
				dx: float64(i%3-1) * 7, dy: float64(i/3-1) * 5, bend: (r.Float64() - 0.5) * 50})
		}
		p.from = append(p.from, g)
	}
	return p
}

// quiet keeps the compass back behind the block, which stands where its rose is, and clear of the
// words under it.
func quiet(x, y float64) float64 {
	px, py := x*float64(size.Width), y*float64(size.Height)
	off := func(cx, cy, w, h float64) float64 { // how far a place is from a box
		return math.Hypot(max(math.Abs(px-cx)-w/2, 0), max(math.Abs(py-cy)-h/2, 0))
	}
	middle := float64(size.Width) / 2
	block := 0.45 + 0.55*smooth(math.Hypot(px-middle, py-blockY)/95)
	words := 0.1 + 0.9*smooth(off(middle, 228, 170, 46)/34)
	foot := 0.1 + 0.9*smooth(off(middle, 306, 2*middle, 30)/36)
	return block * words * foot
}

// surface is the screen's ground: the theme's, with an even edge.
func (p *picture) surface() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, p.w, p.h))
	bg := p.t.Surface.Sunken
	rim := theme.Over(p.t.Border.Strong, bg)
	line := max(1, math.Round(p.scale))
	for y := range p.h {
		for x := range p.w {
			c, a := bg, 1.0
			d := p.edge(x, y) // how far inside
			if d < line {
				c = rim
			}
			if !p.square {
				a = min(max(d+0.5, 0), 1)
			}
			i := y*img.Stride + x*4
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = uint8(float64(c.R)*a), uint8(float64(c.G)*a), uint8(float64(c.B)*a), uint8(255*a)
		}
	}
	return img
}

// edge is how far inside the screen's outline a pixel's middle is, in pixels.
func (p *picture) edge(x, y int) float64 {
	r := float64(corner) * p.scale
	if p.square {
		r = 0
	}
	px, py := float64(x)+0.5, float64(y)+0.5
	qx, qy := math.Abs(px-float64(p.w)/2)-(float64(p.w)/2-r), math.Abs(py-float64(p.h)/2)-(float64(p.h)/2-r)
	if qx > 0 && qy > 0 {
		return r - math.Hypot(qx, qy)
	}
	return r - max(qx, qy)
}

// trim gives the edge and the corners back after something was drawn over them.
func (p *picture) trim(img *image.RGBA) {
	band := int(math.Ceil(float64(corner)*p.scale)) + 1
	for y := range p.h {
		for x := range p.w {
			if x == band && y >= band && y < p.h-band {
				x = p.w - band
			}
			if x >= p.w || p.edge(x, y) >= max(1, math.Round(p.scale)) {
				continue
			}
			i := y*img.Stride + x*4
			copy(img.Pix[i:i+4], p.under.Pix[i:i+4])
		}
	}
}

// state is what the screen says about the work.
type state struct {
	label string  // the step that is running
	done  float64 // how much is done, 0…1
}

// frame draws the screen at ms milliseconds into the entrance; from introMillis on it is
// finished. dst has the picture's size.
func (p *picture) frame(dst *image.RGBA, ms float64, st state) {
	in := out(ms / fieldIn)
	copy(dst.Pix, p.still.Pix)
	if in < 1 && p.art && !p.film {
		mix(dst, p.under, p.still, in)
	}
	p.block(dst, ms)
	if name := out((ms - nameFrom) / riseTime); name > 0 {
		if p.word == nil {
			high := nameHigh * p.scale
			p.word = image.NewRGBA(image.Rect(0, 0, int(high*brand.WordAspect)+1, int(high)+1))
			brand.DrawWord(p.word, p.light, 0, 0, high, 1)
		}
		lay(dst, p.word, (p.w-p.word.Rect.Dx())/2, int(math.Round((nameY+(1-name)*8)*p.scale)), name)
	}
	if p.film {
		return
	}
	if v := out((ms - versionFrom) / riseTime); v > 0 {
		p.text(dst, theme.Inter.Medium, 12.5, buildinfo.Friendly(), true, versionY+(1-v)*6, p.t.Text.Secondary, v)
	}
	p.text(dst, theme.Inter.Regular, 11.5, st.label, false, stepY, p.t.Text.Tertiary, 1)
	p.fill(dst, margin, barY, float64(size.Width)-margin, p.t.Border.Hairline)
	if st.done > 0 {
		p.fill(dst, margin, barY, margin+(float64(size.Width)-2*margin)*st.done, p.t.Accent.Primary)
	}
}

// block draws the bricks: those still gathering as characters, those falling, and those in place.
func (p *picture) block(dst *image.RGBA, ms float64) {
	yaw := yawP + 0.06*smooth(ms/turnFrom)
	switch {
	case ms >= introMillis:
		yaw = brand.LogoYaw
	case ms > turnTo:
		yaw = yawF + (brand.LogoYaw-yawF)*smooth((ms-turnTo)/(introMillis-turnTo))
	case ms > turnFrom:
		yaw = yawP + 0.06 + (yawF-yawP-0.06)*smooth((ms-turnFrom)/(turnTo-turnFrom))
	}
	s := p.scale
	unit := blockSize * s / 16
	cx, cy := float64(p.w)/2, (blockY+3)*s
	inks := brand.MarkInks(p.light)
	solid := make([]float64, len(brand.Bricks)) // how far a brick is there as a brick
	lift := make([]float64, len(brand.Bricks))
	for i := range brand.Bricks {
		at := ms - brickFirst - brickSpread*float64(i)/float64(len(brand.Bricks)-1)
		solid[i] = min(max((at-brickGather*0.6)/(brickGather*0.4), 0), 1)
		fall := min(max((at-brickGather)/brickDrop, 0), 1)
		lift[i] = dropFrom * (1 - fall*fall)
	}
	faces := brand.Faces(yaw, func(i int) (float64, bool) { return lift[i], solid[i] > 0 })
	brand.Draw(dst, faces, blockSize*s, cx, cy, func(f brand.Face) color.NRGBA {
		c := inks.Ink(f.Side)
		if f.Inside {
			c = shade(c, p.t.Surface.Sunken)
		}
		c.A = uint8(solid[f.Brick] * 255)
		return c
	})
	if !p.art {
		return
	}
	letters := asciiart.NewLetters(max(4, int(math.Round(7*s))), max(7, int(math.Round(12*s))))
	for i, b := range brand.Bricks {
		at := ms - brickFirst - brickSpread*float64(i)/float64(len(brand.Bricks)-1)
		g := at / brickGather
		if g <= 0 || solid[i] >= 1 {
			continue
		}
		mid := b.Middle(yaw, lift[i])
		x, y := cx+mid.X*unit, cy+mid.Y*unit
		e := smooth(g)
		for j, k := range p.from[i] {
			c := inks.Ink(brand.Side(1 + j%3))
			c.A = uint8(255 * min(1, 2.5*g) * (1 - solid[i]))
			swing := math.Sin(e*math.Pi) * k.bend
			letters.Print(dst, k.char,
				x+((k.x+swing)*(1-e)+k.dx*e)*s-float64(letters.W)/2, y+(k.y*(1-e)+k.dy*e)*s-float64(letters.H)/2, c)
		}
	}
}

// shade is a colour in the block's shadow.
func shade(c, ground color.NRGBA) color.NRGBA {
	c.A = 0x73
	return theme.Over(c, ground)
}

// text writes a line with its baseline at y, from the left margin or in the middle.
func (p *picture) text(dst *image.RGBA, face fyne.Resource, points float64, s string, middle bool, y float64, c color.NRGBA, alpha float64) {
	if s == "" {
		return
	}
	line := p.lines[s]
	if line == nil {
		line = p.line(face, points, s, c)
		p.lines[s] = line
	}
	x := int(math.Round(margin * p.scale))
	if middle {
		x = (p.w - line.Rect.Dx()) / 2
	}
	lay(dst, line, x, int(math.Round((y-points)*p.scale)), alpha)
}

// line is a line of text on its own picture, its baseline points below the top.
func (p *picture) line(typeface fyne.Resource, points float64, s string, c color.NRGBA) *image.RGBA {
	none := image.NewRGBA(image.Rect(0, 0, 1, 1))
	f, err := opentype.Parse(typeface.Content())
	if err != nil {
		return none
	}
	size := points * p.scale
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		return none
	}
	defer face.Close()
	img := image.NewRGBA(image.Rect(0, 0, font.MeasureString(face, s).Ceil()+1, int(size*1.4)+1))
	d := font.Drawer{Dst: img, Src: image.NewUniform(c), Face: face, Dot: fixed.Point26_6{Y: fixed.Int26_6(size * 64)}}
	d.DrawString(s)
	return img
}

// lay puts a picture over dst with its corner at x, y; alpha is how solid it is, 0…1.
func lay(dst, src *image.RGBA, x, y int, alpha float64) {
	at := src.Rect.Add(image.Pt(x, y))
	if alpha >= 1 {
		draw.Draw(dst, at, src, image.Point{}, draw.Over)
		return
	}
	draw.DrawMask(dst, at, src, image.Point{}, image.NewUniform(color.Alpha{A: uint8(alpha * 255)}), image.Point{}, draw.Over)
}

// fill draws a bar from x to right with its top at y, in units.
func (p *picture) fill(dst *image.RGBA, x, y, right float64, c color.NRGBA) {
	r := image.Rect(int(math.Round(x*p.scale)), int(math.Round(y*p.scale)), int(math.Round(right*p.scale)), int(math.Round((y+barHigh)*p.scale)))
	draw.Draw(dst, r, image.NewUniform(c), image.Point{}, draw.Over)
}

// mix is a at 0 and b at 1.
func mix(dst, a, b *image.RGBA, f float64) {
	k := uint32(f*256 + 0.5)
	for i := range dst.Pix {
		if a.Pix[i] != b.Pix[i] {
			dst.Pix[i] = uint8((uint32(a.Pix[i])*(256-k) + uint32(b.Pix[i])*k) >> 8)
		}
	}
}

// smooth goes from 0 to 1 without a corner at either end; out starts fast and slows down.
func smooth(x float64) float64 {
	x = min(max(x, 0), 1)
	return x * x * (3 - 2*x)
}

func out(x float64) float64 {
	x = 1 - min(max(x, 0), 1)
	return 1 - x*x*x
}
