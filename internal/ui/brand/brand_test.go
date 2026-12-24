package brand

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

var svgSize = regexp.MustCompile(`<svg[^>]* width="(\d+)" height="(\d+)" viewBox="([^"]+)"`)

// TestAssets: the files are there, and the name's stated proportion is its files' own.
func TestAssets(t *testing.T) {
	for _, light := range []bool{false, true} {
		m := svgSize.FindSubmatch(Word(light).Content())
		if m == nil {
			t.Fatal("the name is not an SVG with a size")
		}
		w, _ := strconv.ParseFloat(string(m[1]), 64)
		h, _ := strconv.ParseFloat(string(m[2]), 64)
		if got := w / h; math.Abs(got-WordAspect) > 0.001 {
			t.Errorf("the name is %v by %v (%.3f), stated as %.3f", w, h, got, WordAspect)
		}
		if m := svgSize.FindSubmatch(Mark(light).Content()); m == nil || string(m[1]) != string(m[2]) {
			t.Error("the mark is not an SVG in a square frame")
		}
	}
	if len(Icon.Content()) < 1000 {
		t.Error("the icon is empty")
	}
}

// TestInks: the solid's colours are the ones of the mark's files.
func TestInks(t *testing.T) {
	for _, light := range []bool{false, true} {
		for i, s := range []Side{SideTop, SideF, SideP} {
			c := MarkInks(light).Ink(s)
			want := fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
			if got := regexp.MustCompile(`<path fill="(#[0-9a-f]{6})"`).FindAllSubmatch(Mark(light).Content(), -1); len(got) != 3 || string(got[i][1]) != want {
				t.Errorf("light %v, side %d: %s is not the file's %s", light, s, want, got)
			}
		}
	}
}

// TestSolidIsTheLogo: turned as in the logo, the solid is the logo: drawn at the same size, the
// two pictures are the same but for the smoothing of the edges, and but for the P's eye, which the
// logo leaves open and the solid looks into.
func TestSolidIsTheLogo(t *testing.T) {
	const side = 320
	for _, light := range []bool{false, true} {
		icon, err := oksvg.ReadIconStream(bytes.NewReader(Mark(light).Content()), oksvg.IgnoreErrorMode)
		if err != nil {
			t.Fatal(err)
		}
		icon.SetTarget(0, 0, side, side)
		want := image.NewRGBA(image.Rect(0, 0, side, side))
		icon.Draw(rasterx.NewDasher(side, side, rasterx.NewScannerGV(side, side, want, want.Rect)), 1)

		got := image.NewRGBA(want.Rect)
		inks := MarkInks(light)
		// The logo's frame is sixteen units wide; the block's middle is six units below the P's
		// corner, which is 2.75 below the frame's top.
		Draw(got, Faces(LogoYaw, nil), side, side/2, (6+2.75)*side/16, func(f Face) color.NRGBA { return inks.Ink(f.Side) })
		var off, n int
		inEye := func(i int) bool { // between 2 and 6 across, its edges falling by a quarter from 2.5 and 6.5
			x, y := float64(i/4%side)*16/side, float64(i/4/side)*16/side-2.75
			return x > 1.9 && x < 6.1 && y > 2+x/4-0.1 && y < 6+x/4+0.1
		}
		for i := range got.Pix {
			if inEye(i) {
				continue
			}
			if d := int(got.Pix[i]) - int(want.Pix[i]); d > 24 || d < -24 {
				off++
			}
			if want.Pix[i] != 0 {
				n++
			}
		}
		if n < side*side/4 || off > n/50 {
			t.Errorf("light %v: %d of %d values differ", light, off, n)
			if dir := os.Getenv("PYXFORGE_BRAND_PICTURES"); dir != "" {
				for name, img := range map[string]image.Image{"want": want, "got": got} {
					f, _ := os.Create(filepath.Join(dir, fmt.Sprintf("logo-%v-%s.png", light, name)))
					_ = png.Encode(f, img)
					f.Close()
				}
			}
		}
	}
}
