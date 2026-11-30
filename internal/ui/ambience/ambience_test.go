package ambience

import (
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
	s := Spec{Preset: ByID("dusk"), Base: color.NRGBA{R: 30, G: 30, B: 30, A: 255},
		Limit: color.NRGBA{R: 44, G: 44, B: 44, A: 255}, W: 64, H: 40, Seed: 3, Blur: 2}
	a, b := Render(s), Render(s)
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			t.Fatal("the same spec drew two backdrops")
		}
	}
}
