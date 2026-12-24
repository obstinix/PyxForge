// Command compassgrid reduces the picture on PyxForge's website, a ship's compass in a heavy sea,
// to the small grid of brightness the app draws it from with characters (internal/ui/asciiart).
// The picture is obstinix's own; it is in the website's repository, not in this one.
//
//	go run ./tools/compassgrid -src ../pyxforge-distribution/src/assets/art/compass-wide.webp
package main

import (
	"bytes"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"

	"golang.org/x/image/webp"
)

// The grid: a third of the picture each way, in 64 greys. A character's cell on a page as wide as
// a large screen still covers more than one of its points.
const (
	wide, high = 480, 300
	greys      = 64
)

func main() {
	src := flag.String("src", filepath.Join("..", "pyxforge-distribution", "src", "assets", "art", "compass-wide.webp"), "the picture")
	out := flag.String("out", filepath.Join("internal", "ui", "asciiart", "compass.png"), "the grid")
	flag.Parse()
	n, err := run(*src, *out)
	if err != nil {
		fmt.Fprintln(os.Stderr, "compassgrid:", err)
		os.Exit(1)
	}
	fmt.Printf("%s: %d by %d, %d bytes\n", *out, wide, high, n)
}

func run(src, out string) (int, error) {
	f, err := os.Open(src)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	img, err := webp.Decode(f)
	if err != nil {
		return 0, err
	}
	if r := img.Bounds(); r.Dx() < wide || r.Dy() < high {
		return 0, fmt.Errorf("%s is %d by %d, smaller than the grid", src, r.Dx(), r.Dy())
	}
	var b bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&b, reduce(img)); err != nil {
		return 0, err
	}
	return b.Len(), os.WriteFile(out, b.Bytes(), 0o644)
}

// reduce averages the picture's brightness over each point of the grid.
func reduce(img image.Image) *image.Gray {
	r := img.Bounds()
	g := image.NewGray(image.Rect(0, 0, wide, high))
	for y := range high {
		for x := range wide {
			var sum, n int
			for sy := r.Min.Y + y*r.Dy()/high; sy < r.Min.Y+(y+1)*r.Dy()/high; sy++ {
				for sx := r.Min.X + x*r.Dx()/wide; sx < r.Min.X+(x+1)*r.Dx()/wide; sx++ {
					sum += int(color.GrayModel.Convert(img.At(sx, sy)).(color.Gray).Y)
					n++
				}
			}
			level := (sum*(greys-1)*2/n + 255) / 510
			g.SetGray(x, y, color.Gray{Y: uint8(level * 255 / (greys - 1))})
		}
	}
	return g
}
