package brand

import (
	"image"
	"image/color"
	"testing"
)

// TestBricks: there are thirty, none twice, each layer is laid after the one below it, and each
// letter shows from its side.
func TestBricks(t *testing.T) {
	if len(Bricks) != 30 {
		t.Fatalf("%d bricks", len(Bricks))
	}
	seen, p, f := map[Brick]bool{}, map[[2]int]bool{}, map[[2]int]bool{}
	for i, b := range Bricks {
		if seen[b] {
			t.Errorf("%v is there twice", b)
		}
		if i > 0 && b.Y > Bricks[i-1].Y {
			t.Errorf("%v is laid after %v, which is above it", b, Bricks[i-1])
		}
		seen[b], p[[2]int{b.X, b.Y}], f[[2]int{b.Z, b.Y}] = true, true, true
	}
	for y := range 6 {
		for x := range 4 {
			if p[[2]int{x, y}] != (letterP[y][x] == '#') || f[[2]int{x, y}] != (letterF[y][x] == '#') {
				t.Errorf("column %d, row %d is not the letters'", x, y)
			}
		}
	}
}

// BenchmarkSolid draws the block as large as the start-up screen has it at 150 %.
func BenchmarkSolid(b *testing.B) {
	img := image.NewRGBA(image.Rect(0, 0, 260, 260))
	inks := MarkInks(false)
	for b.Loop() {
		Draw(img, Faces(0.6, nil), 220, 130, 130, func(f Face) color.NRGBA { return inks.Ink(f.Side) })
	}
}
