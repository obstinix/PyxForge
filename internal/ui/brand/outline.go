package brand

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"regexp"
	"strconv"
	"sync"

	"golang.org/x/image/vector"
)

// The start-up screen is drawn before there is a window toolkit to draw an SVG, so the name's
// outlines are read from its file here.

// shape is one colour of a drawing: its outline as commands and their numbers.
type shape struct {
	ink   color.NRGBA
	steps []step
}

type step struct {
	do byte // M, L, Q or Z, as in an SVG path
	at [4]float32
}

var (
	pathRE = regexp.MustCompile(`<path fill="#([0-9a-f]{6})" d="([^"]+)"`)
	stepRE = regexp.MustCompile(`([MLHVQZ])([^MLHVQZ]*)`)
	numRE  = regexp.MustCompile(`-?[0-9.]+`)
)

// readShapes reads the paths of one of tools/appicon's files. They use M, L, H, V, Q and Z with
// absolute numbers and nothing else.
func readShapes(svg []byte) ([]shape, error) {
	var out []shape
	for _, m := range pathRE.FindAllSubmatch(svg, -1) {
		rgb, err := strconv.ParseUint(string(m[1]), 16, 32)
		if err != nil {
			return nil, err
		}
		s := shape{ink: color.NRGBA{R: uint8(rgb >> 16), G: uint8(rgb >> 8), B: uint8(rgb), A: 0xff}}
		var x, y float32
		for _, c := range stepRE.FindAllSubmatch(m[2], -1) {
			var n []float32
			for _, t := range numRE.FindAll(c[2], -1) {
				v, err := strconv.ParseFloat(string(t), 32)
				if err != nil {
					return nil, err
				}
				n = append(n, float32(v))
			}
			do := c[1][0]
			switch {
			case do == 'Z':
				s.steps = append(s.steps, step{do: 'Z'})
				continue
			case do == 'H' && len(n) == 1:
				x = n[0]
			case do == 'V' && len(n) == 1:
				y = n[0]
			case (do == 'M' || do == 'L') && len(n) == 2:
				x, y = n[0], n[1]
			case do == 'Q' && len(n) == 4:
				s.steps = append(s.steps, step{do: 'Q', at: [4]float32(n)})
				x, y = n[2], n[3]
				continue
			default:
				return nil, fmt.Errorf("brand: cannot read %q", c[0])
			}
			if do != 'M' {
				do = 'L'
			}
			s.steps = append(s.steps, step{do: do, at: [4]float32{x, y}})
		}
		out = append(out, s)
	}
	return out, nil
}

var words = [2]func() []shape{
	sync.OnceValue(func() []shape { s, _ := readShapes(wordSVG); return s }),
	sync.OnceValue(func() []shape { s, _ := readShapes(wordLightSVG); return s }),
}

// The name's frame, as tools/appicon draws it: 145 units high, the outlines ten units down.
const (
	wordFrame = 145
	wordDown  = 10
)

// DrawWord draws the name with its frame's corner at x, y in dst, high pixels high; alpha is how
// solid it is, 0…1.
func DrawWord(dst *image.RGBA, light bool, x, y, high, alpha float64) {
	shapes := words[0]()
	if light {
		shapes = words[1]()
	}
	k := float32(high / wordFrame)
	b := dst.Rect
	for _, s := range shapes {
		r := vector.NewRasterizer(b.Dx(), b.Dy())
		px := func(i int, at [4]float32) (float32, float32) {
			return float32(x) + at[i]*k - float32(b.Min.X), float32(y) + (at[i+1]+wordDown)*k - float32(b.Min.Y)
		}
		for _, st := range s.steps {
			switch st.do {
			case 'M':
				r.MoveTo(px(0, st.at))
			case 'L':
				r.LineTo(px(0, st.at))
			case 'Q':
				bx, by := px(0, st.at)
				cx, cy := px(2, st.at)
				r.QuadTo(bx, by, cx, cy)
			case 'Z':
				r.ClosePath()
			}
		}
		c := s.ink
		c.A = uint8(min(max(alpha, 0), 1)*255 + 0.5)
		r.DrawOp = draw.Over
		r.Draw(dst, b, image.NewUniform(c), image.Point{})
	}
}
