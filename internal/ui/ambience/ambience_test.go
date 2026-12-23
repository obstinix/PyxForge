package ambience

import (
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/obstinix/PyxForge/internal/ui/theme"
)

func TestRenderIsQuickAndWithinItsLimit(t *testing.T) {
	tk := theme.Resolve(theme.SmokedKraft, theme.Crimson)
	base, limit := tk.Surface.Base, Room(tk, false)
	if limit == base {
		t.Fatal("Smoked Kraft's backdrop has no room to show")
	}
	for _, p := range Presets {
		start := time.Now()
		img := Render(Spec{Preset: p, Base: base, Limit: limit, W: 360, H: 225, Seed: 7, Blur: 6})
		took := time.Since(start)
		for i := 0; i < len(img.Pix); i += 4 {
			c := color.NRGBA{R: img.Pix[i], G: img.Pix[i+1], B: img.Pix[i+2], A: 0xff}
			if theme.Luminance(c) > theme.Luminance(limit)+0.0005 {
				t.Fatalf("%s: pixel %v is lighter than the limit %v", p.Name, c, limit)
			}
		}
		if took > 80*time.Millisecond && !raceEnabled { // the race detector slows it several times
			t.Errorf("%s took %v at a quarter of 1440×900", p.Name, took)
		}
	}
}

// TestFacetsShow: the field is a texture, not a flat fill. Through the glass at its default
// tint, neighbouring facets differ by a few grey levels at least, in a dark and a light theme.
func TestFacetsShow(t *testing.T) {
	for _, pal := range []theme.Palette{theme.SmokedKraft, theme.InkPaper} {
		tk := theme.Resolve(pal, theme.Crimson)
		light := pal.Polarity == theme.Light
		img := Render(Spec{Preset: ByID(Default), Base: tk.Surface.Base, Limit: Room(tk, light), Light: light,
			W: 360, H: 225, Seed: 42, Blur: 2})
		pane := tk.Surface.Base
		pane.A = uint8(math.Round(float64(theme.GlassIntensityDefault) * 255))
		lo, hi := 255, 0
		for i := 0; i < len(img.Pix); i += 4 {
			c := theme.Over(pane, color.NRGBA{R: img.Pix[i], G: img.Pix[i+1], B: img.Pix[i+2], A: 0xff})
			g := greyLevel(c)
			lo, hi = min(lo, g), max(hi, g)
		}
		if hi-lo < 6 {
			t.Errorf("%s: the glass over Aurora spans only %d grey levels", pal.Name, hi-lo)
		}
	}
}

func TestRenderIsDeterministic(t *testing.T) {
	s := Spec{Preset: ByID("facets"), Base: color.NRGBA{R: 30, G: 30, B: 30, A: 255},
		Limit: color.NRGBA{R: 44, G: 44, B: 44, A: 255}, W: 64, H: 40, Seed: 3, Blur: 2}
	a, b := Render(s), Render(s)
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			t.Fatal("the same spec drew two backdrops")
		}
	}
}

// TestBackdropsAreNeutral (the owner's review, 2026-11-30: neutral frosted glass, no coloured
// light): a picture behind the glass, however coloured, and the low-poly field only make the
// theme's base lighter or darker. Over Monochrome's grey base every pixel stays grey; over Smoked
// Kraft's warm base every pixel keeps the base's order of red, green and blue.
func TestBackdropsAreNeutral(t *testing.T) {
	sky := image.NewNRGBA(image.Rect(0, 0, 40, 30))
	for y := 0; y < 30; y++ {
		for x := 0; x < 40; x++ {
			c := color.NRGBA{R: 40, G: 120, B: 240, A: 255}
			if y > 15 {
				c = color.NRGBA{R: 30, G: 200, B: 60, A: 255}
			}
			sky.SetNRGBA(x, y, c)
		}
	}
	for _, p := range []theme.Palette{theme.Monochrome, theme.SmokedKraft, theme.InkPaper} {
		tk := theme.Resolve(p, theme.ThemeAccent)
		light := p.Polarity == theme.Light
		base := tk.Surface.Base
		imgs := map[string]*image.NRGBA{
			"wallpaper": Wallpaper(sky, base, WallpaperRoom(tk, light), light, 40, 30, 0),
			"facets":    Render(Spec{Preset: ByID(Default), Base: base, Limit: Room(tk, light), Light: light, W: 80, H: 50, Seed: 1}),
		}
		for name, img := range imgs {
			for i := 0; i < len(img.Pix); i += 4 {
				r, g, b := int(img.Pix[i]), int(img.Pix[i+1]), int(img.Pix[i+2])
				if base.R == base.G && base.G == base.B && (abs(r-g) > 1 || abs(g-b) > 1) {
					t.Fatalf("%s %s: (%d,%d,%d) over a grey base is not grey", p.Name, name, r, g, b)
				}
				if base.R > base.B+3 && b > r+1 {
					t.Fatalf("%s %s: (%d,%d,%d) turned blue over a warm base", p.Name, name, r, g, b)
				}
			}
		}
	}
}

// TestBlurIsAMean: each pass is the mean of the 2r+1 pixels around, the edges repeated, on every
// channel, in pictures narrower than the radius too.
func TestBlurIsAMean(t *testing.T) {
	for _, size := range [][3]int{{37, 23, 4}, {5, 40, 9}, {1, 1, 3}, {40, 3, 8}} {
		w, h, r := size[0], size[1], size[2]
		stride := w*4 + 8 // a picture may be part of a larger one
		src := make([]uint8, stride*h)
		for i := range src {
			src[i] = uint8(i * 7919 >> 3)
		}
		mean := func(x, y, dx, dy, ch int) uint8 {
			sum := 0
			for k := -r; k <= r; k++ {
				sum += int(src[min(max(y+k*dy, 0), h-1)*stride+min(max(x+k*dx, 0), w-1)*4+ch])
			}
			return uint8(sum / (2*r + 1))
		}
		across, down := make([]uint8, len(src)), make([]uint8, len(src))
		boxH(src, across, w, h, stride, r)
		boxV(src, down, w, h, stride, r)
		for y := range h {
			for x := range w {
				for ch := range 4 {
					i := y*stride + x*4 + ch
					if a, d := mean(x, y, 1, 0, ch), mean(x, y, 0, 1, ch); across[i] != a || down[i] != d {
						t.Fatalf("%v at %d,%d channel %d: %d and %d, want %d and %d", size, x, y, ch, across[i], down[i], a, d)
					}
				}
			}
		}
	}
}

func TestInverseDividesExactly(t *testing.T) {
	for n := 1; n <= 801; n += 2 {
		for sum := 0; sum <= 255*n; sum++ {
			if got := sum * inverse(n) >> 32; got != sum/n {
				t.Fatalf("%d/%d = %d", sum, n, got)
			}
		}
	}
}
