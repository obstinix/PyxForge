package marks

import (
	"image"
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// seen is how much of an area is drawn on, and the colours that are.
func seen(img image.Image, area image.Rectangle) (float64, map[color.NRGBA]int) {
	n, colours := 0, map[color.NRGBA]int{}
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			if c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA); c.A == 255 {
				n++
				colours[c]++
			}
		}
	}
	return float64(n) / float64(area.Dx()*area.Dy()), colours
}

// TestMarksStandAsPublished: once they have come together the logos are whole, inside their own box and
// in their published colours; before that, some of their parts are on the way.
func TestMarksStandAsPublished(t *testing.T) {
	for name, draw := range map[string]func(float64, *image.NRGBA, image.Rectangle){"Go": drawGo, "Fyne": drawFyne} {
		logo := image.Rect(40, 40, 40+262, 140)
		if name == "Fyne" {
			logo = image.Rect(40, 40, 140, 140)
		}
		whole := image.NewNRGBA(image.Rect(0, 0, 340, 180))
		draw(9, whole, logo)
		share, colours := seen(whole, logo)
		if share < 0.1 || share > 0.7 {
			t.Errorf("%s covers %.0f %% of its box", name, 100*share)
		}
		for y := range 180 {
			for x := range 340 {
				if !image.Pt(x, y).In(logo) && whole.NRGBAAt(x, y).A > 0 {
					t.Fatalf("%s stands outside its box at %d,%d", name, x, y)
				}
			}
		}
		if name == "Go" && len(colours) != 1 || name == "Go" && colours[goBlue] == 0 {
			t.Errorf("Go is drawn in %v", colours)
		}
		early := image.NewNRGBA(whole.Rect)
		draw(0.3, early, logo)
		if s, _ := seen(early, logo); s == share {
			t.Errorf("%s stands from the start", name)
		}
	}
}

// TestMarkMovesOnce: a logo comes together when it is first shown, not when motion is reduced, and it
// opens its project's page.
func TestMarkMovesOnce(t *testing.T) {
	test.NewTempApp(t)
	for _, moves := range []bool{true, false} {
		opened := 0
		m := NewGo(40, Stage{Left: 20, Right: 20})
		m.Moves, m.OnTapped = func() bool { return moves }, func() { opened++ }
		test.NewTempWindow(t, m)
		if m.moved != moves {
			t.Errorf("motion %v: the logo moved %v when it was shown", moves, m.moved)
		}
		if m.at < m.life.Seconds() {
			t.Errorf("the logo stops at %v of %v", m.at, m.life)
		}
		test.TapAt(m, fyne.NewPos(10, 10))
		if opened != 1 {
			t.Errorf("a click opened %d pages", opened)
		}
	}
}
