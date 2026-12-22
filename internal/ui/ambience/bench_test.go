package ambience

import (
	"image"
	"image/color"
	"testing"

	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// The backdrop of a 2560x1440 window, drawn at a quarter of its size.

func BenchmarkFacets(b *testing.B) {
	t := theme.Resolve(theme.SmokedKraft, theme.Crimson)
	b.ReportAllocs()
	for b.Loop() {
		Render(Spec{Preset: ByID(Default), Base: t.Surface.Base, Limit: Room(t, false), W: 640, H: 360, Seed: 1, Blur: 6})
	}
}

func BenchmarkWallpaper(b *testing.B) {
	t := theme.Resolve(theme.SmokedKraft, theme.Crimson)
	src := image.NewNRGBA(image.Rect(0, 0, 3840, 2160))
	for y := range 2160 {
		for x := range 3840 {
			src.SetNRGBA(x, y, color.NRGBA{R: uint8(x), G: uint8(y), B: uint8(x + y), A: 255})
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		Wallpaper(src, t.Surface.Base, WallpaperRoom(t, false), false, 640, 360, 15)
	}
}
