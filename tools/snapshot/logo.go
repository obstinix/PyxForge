package main

import (
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"math"
	"os"
	"time"

	"github.com/obstinix/PyxForge/internal/ui/brand"
	"github.com/obstinix/PyxForge/internal/ui/splash"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// logoGIF writes the README's logo: the start-up screen's entrance, in Pyxis, over and over with a long
// rest in between.
func logoGIF(to string) error {
	const (
		scale = 1.25 // the README shows it 560 wide; screens with small pixels have more to show
		step  = 30 * time.Millisecond
		rest  = 6 * time.Second
	)
	frames, stay := splash.Film(theme.Resolve(theme.Pyxis, theme.ThemeAccent), scale, step)
	pal, none := logoPalette()
	near := map[color.RGBA]uint8{}
	index := func(c color.RGBA) uint8 {
		if c.A < 128 {
			return none
		}
		i, ok := near[c]
		if !ok {
			c.A = 255
			i = uint8(pal[1:].Index(c)) + 1
			near[c] = i
		}
		return i
	}
	g := &gif.GIF{Config: image.Config{ColorModel: pal, Width: frames[0].Rect.Dx(), Height: frames[0].Rect.Dy()}}
	shown := make([]uint8, len(frames[0].Pix)/4)
	for n, f := range frames {
		w, now, part := f.Rect.Dx(), make([]uint8, len(shown)), image.Rectangle{}
		for i := range now {
			now[i] = index(color.RGBA{f.Pix[4*i], f.Pix[4*i+1], f.Pix[4*i+2], f.Pix[4*i+3]})
			if now[i] != shown[i] || n == 0 {
				part = part.Union(image.Rect(i%w, i/w, i%w+1, i/w+1))
			}
		}
		if part.Empty() {
			part = image.Rect(0, 0, 1, 1)
		}
		// Only what changed: the rest of the part lets the picture before it through.
		p := image.NewPaletted(part, pal)
		for y := part.Min.Y; y < part.Max.Y; y++ {
			for x := part.Min.X; x < part.Max.X; x++ {
				if i := y*w + x; n == 0 || now[i] != shown[i] {
					p.SetColorIndex(x, y, now[i])
				}
			}
		}
		delay := int(step / (10 * time.Millisecond))
		if n == stay {
			delay = int(rest / (10 * time.Millisecond))
		}
		g.Image, g.Delay, g.Disposal = append(g.Image, p), append(g.Delay, delay), append(g.Disposal, gif.DisposalNone)
		shown = now
	}
	w, err := os.Create(to)
	if err != nil {
		return err
	}
	if err := gif.EncodeAll(w, g); err != nil {
		w.Close()
		return err
	}
	fmt.Println(to)
	return w.Close()
}

// logoPalette holds the colours of the logo, darker and darker toward the ground, and those between two
// of them where they meet. The first is none, which lets what is under it through.
func logoPalette() (color.Palette, uint8) {
	t := theme.Resolve(theme.Pyxis, theme.ThemeAccent)
	k := brand.MarkInks(false)
	pal := color.Palette{color.RGBA{}}
	ramp := func(a, b color.NRGBA, n int) {
		for i := range n {
			f := float64(i) / float64(n-1)
			at := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*f)) }
			pal = append(pal, color.RGBA{at(a.R, b.R), at(a.G, b.G), at(a.B, b.B), 255})
		}
	}
	ground := t.Surface.Sunken
	ramp(ground, k.P, 80)
	ramp(ground, k.F, 62)
	ramp(ground, k.Top, 34)
	ramp(k.F, k.P, 26)
	ramp(k.Top, k.P, 26)
	ramp(k.Top, k.F, 20)
	pal = append(pal, theme.Over(t.Border.Strong, ground))
	return pal, 0
}
