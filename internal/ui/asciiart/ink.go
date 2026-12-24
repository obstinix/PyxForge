package asciiart

import (
	"image/color"

	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// Ink is what a page is printed with: a colour, and how strong the brightest character is at rest
// and in the light, 0…1.
type Ink struct {
	Color     color.NRGBA
	Rest, Lit float32
}

// The dark parts of the picture are faint and the bright ones as strong as they may be, so that it
// stands out from its ground; in the light everything comes nearer.
func (k Ink) level(strong, lit float32) float32 {
	rest := k.Rest * (0.16 + 0.84*strong)
	light := k.Lit * (0.42 + 0.58*strong)
	return rest + (light-rest)*lit
}

const (
	mostRest = 0.35 // never stronger at rest than on the website
	mostLit  = 0.92
	underAt  = 0.12 // how much of the page is left under words
	textAA   = 4.5
)

// InkFor is the ink for pages in a theme: the text's own colour, and at rest so faint that text
// keeps 4.5:1 over it: the primary text anywhere on the page, the secondary where the page makes
// room for words (Backdrop.Words). Fainter text belongs on a plate. grounds are the colours the
// page may lie on (ambience.Grounds).
func InkFor(t theme.Tokens, grounds ...color.NRGBA) Ink {
	k := Ink{Color: t.Text.Primary, Lit: mostLit}
	reads := func(rest float32) bool {
		at := func(strength float32) color.NRGBA {
			c := k.Color
			c.A = uint8(strength*255 + 1)
			return c
		}
		for _, bg := range grounds {
			if theme.Contrast(t.Text.Primary, theme.Over(at(rest), bg)) < textAA+0.02 ||
				theme.Contrast(t.Text.Secondary, theme.Over(at(rest*underAt), bg)) < textAA+0.02 {
				return false
			}
		}
		return true
	}
	for n := 1; n <= mostRest*100 && reads(float32(n)/100); n++ {
		k.Rest = float32(n) / 100
	}
	return k
}
