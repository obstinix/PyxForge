package splash

import (
	"image"
	"math"
	"time"

	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// Film is the entrance as pictures, one every step, for the README's logo: the block is built over the
// compass, the name appears, and it fades away again so that the last picture leads back to the first.
// The foot of the start-up screen, where it says what it does, is cut off. rest is the picture to stay on for
// a while.
func Film(t theme.Tokens, scale float64, step time.Duration) (frames []*image.RGBA, rest int) {
	p := newPicture(t, scale, true, false)
	p.film = true
	draw := func(ms float64) *image.RGBA {
		img := image.NewRGBA(p.still.Rect)
		p.frame(img, ms, state{})
		return p.cut(img)
	}
	empty := p.cut(p.still)
	ms := float64(step) / float64(time.Millisecond)
	for at := ms; at < introMillis; at += ms {
		frames = append(frames, draw(at))
	}
	end := draw(introMillis)
	rest = len(frames)
	frames = append(frames, end)
	const fade = 9
	for i := 1; i <= fade; i++ {
		img := image.NewRGBA(end.Rect)
		copy(img.Pix, end.Pix)
		mix(img, end, empty, smooth(float64(i)/fade))
		frames = append(frames, img)
	}
	return frames, rest
}

// filmHigh leaves as much room under the name as there is over the block.
const filmHigh = 292

// cut is the upper part of a picture, with the edge and the corners it has at the top at its foot too.
func (p *picture) cut(img *image.RGBA) *image.RGBA {
	h := int(math.Round(filmHigh * p.scale))
	out := image.NewRGBA(image.Rect(0, 0, p.w, h))
	copy(out.Pix, img.Pix)
	line := max(1, math.Round(p.scale))
	for y := range int(math.Ceil(float64(corner)*p.scale)) + 1 {
		for x := range p.w {
			if p.edge(x, y) < line {
				copy(out.Pix[(h-1-y)*out.Stride+4*x:][:4], p.under.Pix[y*p.under.Stride+4*x:][:4])
			}
		}
	}
	return out
}
