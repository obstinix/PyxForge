package brand

import (
	"bytes"
	"image/png"
	"testing"
)

// TestFrame: every size Windows shows an icon at, from 100 to 200 %, has a picture of its own.
func TestFrame(t *testing.T) {
	for _, side := range []int{16, 20, 24, 32, 40, 48, 64, 256} {
		img, err := png.Decode(bytes.NewReader(frame(iconICO, side)))
		if err != nil || img.Bounds().Dx() != side {
			t.Errorf("for %d pixels: %v, %v", side, img.Bounds(), err)
		}
	}
	if img, _ := png.Decode(bytes.NewReader(frame(iconICO, 36))); img.Bounds().Dx() != 40 {
		t.Errorf("for 36 pixels the picture is %d wide", img.Bounds().Dx())
	}
}
