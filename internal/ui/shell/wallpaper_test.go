package shell

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
)

// TestWallpaperBehindGlass (the owner's review, 2026-11-30): with glass on and the low-poly
// background off, the desktop's picture is drawn behind the docked glass as frosted glass shows
// it: its light and dark, blurred, never its colour (a blue sky does not turn Smoked Kraft blue);
// Settings turns it off; with no picture, or with the low-poly background chosen, it is not used.
func TestWallpaperBehindGlass(t *testing.T) {
	pic := filepath.Join(t.TempDir(), "wall.png")
	img := image.NewNRGBA(image.Rect(0, 0, 64, 40))
	for y := 0; y < 40; y++ {
		for x := 0; x < 64; x++ {
			c := color.NRGBA{R: 140, G: 190, B: 250, A: 255} // a bright blue sky over dark ground
			if y > 20 {
				c = color.NRGBA{R: 20, G: 50, B: 30, A: 255}
			}
			img.SetNRGBA(x, y, c)
		}
	}
	f, _ := os.Create(pic)
	png.Encode(f, img)
	f.Close()
	old := WallpaperPath
	t.Cleanup(func() { WallpaperPath = old })
	WallpaperPath = func() string { return pic }

	s, _, q := newEditorShell(t)
	b := s.backdrop
	s.win.Resize(fyne.NewSize(1024, 640))
	q.pumpUntil(t, "the wallpaper behind the glass", func() bool { return b.img.Image != nil && s.BackdropDrawn() })
	got, ok := b.img.Image.(*image.NRGBA)
	if !ok || b.img.Hidden {
		t.Fatalf("no wallpaper on screen: %T, hidden %v", b.img.Image, b.img.Hidden)
	}
	top := int(got.Pix[(2*got.Stride)+4*(got.Rect.Dx()/2)+1])
	bottom := int(got.Pix[((got.Rect.Dy()-3)*got.Stride)+4*(got.Rect.Dx()/2)+1])
	if top-bottom < 6 {
		t.Errorf("the sky and the ground read alike through the glass: %d against %d", top, bottom)
	}
	for i := 0; i < len(got.Pix); i += 4 {
		if r, bl := int(got.Pix[i]), int(got.Pix[i+2]); bl > r+1 {
			t.Fatalf("the picture's blue reached Smoked Kraft's warm base: %v", got.Pix[i:i+3])
		}
	}

	s.app.Preferences().SetBool(prefWallpaper, false)
	b.redraw()
	if b.img.Image != nil || !b.img.Hidden {
		t.Error("turned off, the wallpaper is still drawn")
	}
	s.app.Preferences().SetBool(prefWallpaper, true)
	s.SetLowPoly(true)
	q.pumpUntil(t, "the low-poly background", s.BackdropDrawn)
	if b.wallpaper() == "" || !b.lowPoly() {
		t.Fatal("the switches did not take")
	}
	WallpaperPath = func() string { return "" }
	s.SetLowPoly(false)
	b.wallPath.Store("")
	b.redraw()
	if b.img.Image != nil {
		t.Error("with no picture and no low-poly background, something is drawn")
	}
}
