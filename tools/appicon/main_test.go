package main

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"testing"
)

// TestIconsAreCurrent: the brand files in the repository are what brand.go draws, so it stays the
// one source. After editing it, run go run ./tools/appicon.
func TestIconsAreCurrent(t *testing.T) {
	t.Chdir("../..")
	files, err := render()
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range files {
		got, err := os.ReadFile(filepath.FromSlash(path))
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s is out of date (%v): run go run ./tools/appicon", path, err)
		}
	}
	ico := files[winICO]
	if len(ico) < 6 || ico[2] != 1 || int(ico[4]) != len(fits) {
		t.Errorf("not an icon with %d images: % x", len(fits), ico[:6])
	}
}

// TestSmallIcons: at 16 pixels the block is the website's favicon, point for point, and at every
// size the letters' upright edges stand on whole pixels, inside the tile.
func TestSmallIcons(t *testing.T) {
	const favicon = "M1 14.517L3 15L3 11.138L8 12.586L8 4.862L1 2.931ZM3 5.345L6 6.31L6 10.172L3 9.207Z"
	if got := fits[0].place(pShape); got != favicon {
		t.Errorf("the P at 16 pixels is\n%s, the favicon's\n%s", got, favicon)
	}
	for _, f := range fits {
		for _, shape := range []string{pShape, fShape} {
			remap(f.place(shape), func(x, y float64) (float64, float64) {
				if x != math.Trunc(x) && x != f.x+f.stem+f.gap/2 { // the inner side of the P's stem is half a gap deep
					t.Errorf("at %g pixels an edge stands at %g", f.size, x)
				}
				if x < 1 || y < 1 || x > f.size-1 || y > f.size-1 {
					t.Errorf("at %g pixels the block leaves the tile at %g, %g", f.size, x, y)
				}
				return x, y
			})
		}
	}
}
