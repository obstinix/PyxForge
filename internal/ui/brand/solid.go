package brand

import (
	"image"
	"image/color"
	"math"
	"slices"
	"sync"
)

// The mark is a solid. A letter is drawn on a grid four cells wide and six high; the P faces the
// front and the F the right, and there is a brick wherever both have a cell. That makes thirty.
var (
	letterP = [6]string{"####", "#..#", "#..#", "####", "#...", "#..."}
	letterF = [6]string{"####", "#...", "###.", "#...", "#...", "#..."}
)

// Brick is one brick's place: X cells to the right along the P, Y down, Z back along the F.
type Brick struct{ X, Y, Z int }

// Bricks are the block's thirty bricks in the order they are laid: from the ground up, and in a
// layer from the back to the front.
var Bricks = func() (bs []Brick) {
	for y := 5; y >= 0; y-- {
		for z := 3; z >= 0; z-- {
			for x := 0; x < 4; x++ {
				if letterP[y][x] == '#' && letterF[y][z] == '#' {
					bs = append(bs, Brick{x, y, z})
				}
			}
		}
	}
	return bs
}()

// Side is the way a face looks, which gives it its colour.
type Side uint8

const (
	SideP   Side = iota + 1 // the front, and the back
	SideF                   // the right, and the left
	SideTop                 // up
)

// Inks are the mark's colours: the P's, the F's and the top's.
type Inks struct{ P, F, Top color.NRGBA }

// Ink is a side's colour.
func (k Inks) Ink(s Side) color.NRGBA {
	switch s {
	case SideP:
		return k.P
	case SideF:
		return k.F
	}
	return k.Top
}

// MarkInks are the mark's colours on a dark surface or, with light, on a light one: those of
// tools/appicon (TestInks).
func MarkInks(light bool) Inks {
	if light {
		return Inks{P: color.NRGBA{0x1b, 0x18, 0x15, 0xff}, F: color.NRGBA{0xd1, 0x3a, 0x55, 0xff}, Top: color.NRGBA{0xeb, 0x9a, 0xa6, 0xff}}
	}
	return Inks{P: color.NRGBA{0xf3, 0xec, 0xdf, 0xff}, F: color.NRGBA{0xec, 0x5f, 0x74, 0xff}, Top: color.NRGBA{0x7a, 0x27, 0x34, 0xff}}
}

// Point is a place in the mark's own units: the logo is sixteen wide, and its middle is at 0, 0.
type Point struct{ X, Y float64 }

// Face is one side of a brick as it is seen.
type Face struct {
	Brick  int // its place in Bricks
	Side   Side
	Inside bool // it is seen only through the P's eye, or behind another part: it lies in shadow
	Corner [4]Point
}

// LogoYaw is how far the block is turned in the logo: halfway between its letters. At 0 the P is
// seen square on, at a quarter turn the F.
const LogoYaw = math.Pi / 4

// reach is how far a cell goes along a letter when that letter is seen square on; tilt is how much
// higher a place stands on the picture for each unit it is farther away. Both are the logo's.
const (
	reach = 2 * math.Sqrt2
	tilt  = 0.25
)

// project is where a corner of the grid is on the picture, and how far away it is.
func project(x, y, z, sin, cos float64) (Point, float64) {
	u, w := x-2, z-2
	away := reach * (w*cos - u*sin)
	return Point{reach * (u*cos + w*sin), 2*(y-3) - away*tilt}, away
}

// Middle is where the middle of a brick is on the picture, lift cells above its place, with the
// block turned by yaw.
func (b Brick) Middle(yaw, lift float64) Point {
	sin, cos := math.Sincos(yaw)
	p, _ := project(float64(b.X)+0.5, float64(b.Y)+0.5-lift, float64(b.Z)+0.5, sin, cos)
	return p
}

// Faces are the faces that look toward the viewer with the block turned by yaw, those farthest
// away first, so that drawing them in order hides what is hidden. lift says how high above its
// place a brick stands, in cells, and whether it is there at all; nil means all are in place.
func Faces(yaw float64, lift func(brick int) (float64, bool)) []Face {
	sin, cos := math.Sincos(yaw)
	at := func(i int) (float64, bool) {
		if lift == nil {
			return 0, true
		}
		return lift(i)
	}
	order := make([]int, len(Bricks))
	away := make([]float64, len(Bricks))
	for i, b := range Bricks {
		order[i] = i
		_, away[i] = project(float64(b.X)+0.5, 0, float64(b.Z)+0.5, sin, cos)
	}
	slices.SortStableFunc(order, func(a, b int) int {
		if d := away[b] - away[a]; math.Abs(d) > 1e-9 {
			return int(math.Copysign(1, d))
		}
		return Bricks[b].Y - Bricks[a].Y // in a column, from the ground up
	})
	resting := map[Brick]bool{}
	for i, b := range Bricks {
		if h, ok := at(i); ok && h == 0 {
			resting[b] = true
		}
	}
	// Whether the block has a brick in a row that stands farther out to one side.
	beyond := func(b Brick, farther func(o Brick) bool) bool {
		return slices.ContainsFunc(Bricks, func(o Brick) bool { return o.Y == b.Y && farther(o) })
	}
	const edge = 1e-6 // a side seen edge on is not seen
	out := make([]Face, 0, 3*len(Bricks))
	for _, i := range order {
		h, ok := at(i)
		if !ok {
			continue
		}
		b := Bricks[i]
		face := func(s Side, next Brick, inside bool, c [4][3]int) {
			if h == 0 && resting[next] {
				return // it stands against another brick
			}
			f := Face{Brick: i, Side: s, Inside: inside}
			for j, p := range c {
				f.Corner[j], _ = project(float64(b.X+p[0]), float64(b.Y+p[1])-h, float64(b.Z+p[2]), sin, cos)
			}
			out = append(out, f)
		}
		if cos > edge {
			face(SideP, Brick{b.X, b.Y, b.Z - 1}, beyond(b, func(o Brick) bool { return o.Z < b.Z }), [4][3]int{{0, 0, 0}, {1, 0, 0}, {1, 1, 0}, {0, 1, 0}})
		} else if cos < -edge {
			face(SideP, Brick{b.X, b.Y, b.Z + 1}, beyond(b, func(o Brick) bool { return o.Z > b.Z }), [4][3]int{{1, 0, 1}, {0, 0, 1}, {0, 1, 1}, {1, 1, 1}})
		}
		if sin > edge {
			face(SideF, Brick{b.X + 1, b.Y, b.Z}, beyond(b, func(o Brick) bool { return o.X > b.X }), [4][3]int{{1, 0, 0}, {1, 0, 1}, {1, 1, 1}, {1, 1, 0}})
		} else if sin < -edge {
			face(SideF, Brick{b.X - 1, b.Y, b.Z}, beyond(b, func(o Brick) bool { return o.X < b.X }), [4][3]int{{0, 0, 1}, {0, 0, 0}, {0, 1, 0}, {0, 1, 1}})
		}
		face(SideTop, Brick{b.X, b.Y - 1, b.Z}, b.Y == 3, [4][3]int{{0, 0, 0}, {0, 0, 1}, {1, 0, 1}, {1, 0, 0}})
	}
	return out
}

// Seen says which face is seen at every point of a grid w wide and h high: its place in faces
// plus one, or 0 for none. unit is a unit's size in points, across and down, and middle is where
// the block's middle is.
func Seen(faces []Face, w, h int, unit, middle Point) []uint8 {
	px := make([]uint8, w*h)
	for n, f := range faces {
		var c [4]Point
		for i, p := range f.Corner {
			c[i] = Point{middle.X + p.X*unit.X, middle.Y + p.Y*unit.Y}
		}
		fillQuad(c, w, h, func(from, to int) {
			for i := from; i < to; i++ {
				px[i] = uint8(n + 1)
			}
		})
	}
	return px
}

// fillQuad runs span over the pixels whose middle is inside a convex four-cornered shape, row by
// row, as positions in a picture w wide and h high.
func fillQuad(c [4]Point, w, h int, span func(from, to int)) {
	top, foot := math.Inf(1), math.Inf(-1)
	for _, p := range c {
		top, foot = min(top, p.Y), max(foot, p.Y)
	}
	for row := max(0, int(math.Ceil(top-0.5))); row < min(h, int(math.Ceil(foot-0.5))); row++ {
		y := float64(row) + 0.5
		left, right := math.Inf(1), math.Inf(-1)
		for i := range c {
			a, b := c[i], c[(i+1)%4]
			if (a.Y <= y) == (b.Y <= y) {
				continue
			}
			x := a.X + (b.X-a.X)*(y-a.Y)/(b.Y-a.Y)
			left, right = min(left, x), max(right, x)
		}
		from, to := max(0, int(math.Ceil(left-0.5))), min(w, int(math.Ceil(right-0.5)))
		if from < to {
			span(row*w+from, row*w+to)
		}
	}
}

// fine is how many times finer than the picture the solid is drawn, across and down, to smooth its
// edges: it has no seams between bricks, as it would with every face smoothed on its own.
const fine = 4

// scratch is the finer picture, kept from one drawing to the next.
var scratch = sync.Pool{New: func() any { return new([]uint32) }}

// Draw draws the solid into dst, over what is there: size is the logo's width in pixels, x and y
// where its middle is, and ink the colour of a face, with how solid it is.
func Draw(dst *image.RGBA, faces []Face, size, x, y float64, ink func(Face) color.NRGBA) {
	lo, hi := Point{math.Inf(1), math.Inf(1)}, Point{math.Inf(-1), math.Inf(-1)}
	scale := size / 16
	for _, f := range faces {
		for _, p := range f.Corner {
			lo = Point{min(lo.X, x+p.X*scale), min(lo.Y, y+p.Y*scale)}
			hi = Point{max(hi.X, x+p.X*scale), max(hi.Y, y+p.Y*scale)}
		}
	}
	if len(faces) == 0 {
		return
	}
	// Only the part the faces cover is drawn.
	r := image.Rect(int(math.Floor(lo.X)), int(math.Floor(lo.Y)), int(math.Ceil(hi.X)), int(math.Ceil(hi.Y))).Intersect(dst.Rect)
	if r.Empty() {
		return
	}
	w, h := r.Dx()*fine, r.Dy()*fine
	kept := scratch.Get().(*[]uint32)
	defer scratch.Put(kept)
	if cap(*kept) < w*h {
		*kept = make([]uint32, w*h)
	}
	buf := (*kept)[:w*h] // premultiplied: alpha, red, green, blue from the top byte down
	clear(buf)
	for _, f := range faces {
		c := ink(f)
		if c.A == 0 {
			continue
		}
		a := uint32(c.A)
		p := a<<24 | uint32(c.R)*a/255<<16 | uint32(c.G)*a/255<<8 | uint32(c.B)*a/255
		var q [4]Point
		for i, k := range f.Corner {
			q[i] = Point{(x + k.X*scale - float64(r.Min.X)) * fine, (y + k.Y*scale - float64(r.Min.Y)) * fine}
		}
		fillQuad(q, w, h, func(from, to int) {
			row := buf[from:to]
			if a == 255 {
				for i := range row {
					row[i] = p
				}
				return
			}
			k := 256 - a
			for i, o := range row {
				row[i] = p + (o>>8&0xff00ff*k&0xff00ff00 | o&0xff00ff*k>>8&0xff00ff)
			}
		})
	}
	for py := range r.Dy() {
		out := dst.Pix[dst.PixOffset(r.Min.X, r.Min.Y+py):][:4*r.Dx()]
		for px := range r.Dx() {
			// Two channels are summed at a time.
			var ag, rb uint64
			for j := range fine {
				for _, o := range buf[(py*fine+j)*w+px*fine:][:fine] {
					ag += uint64(o&0xff000000)<<8 | uint64(o&0xff00)>>8
					rb += uint64(o&0xff0000)<<16 | uint64(o&0xff)
				}
			}
			const n = fine * fine
			sa := uint32(ag>>32) / n
			if sa == 0 {
				continue
			}
			d, k := out[px*4:px*4+4:px*4+4], 255-sa
			d[0] = uint8(uint32(rb>>32)/n + uint32(d[0])*k/255)
			d[1] = uint8(uint32(ag&0xffffffff)/n + uint32(d[1])*k/255)
			d[2] = uint8(uint32(rb&0xffffffff)/n + uint32(d[2])*k/255)
			d[3] = uint8(sa + uint32(d[3])*k/255)
		}
	}
}
