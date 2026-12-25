package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"

	"github.com/obstinix/PyxForge/internal/ui/asciiart"
	"github.com/obstinix/PyxForge/internal/ui/brand"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// The Windows installer's own pictures: the tall one beside its first and its last page, and the small
// one at the top of the pages between them. Inno Setup takes the one that fits the screen, so each is
// drawn for the pixels that a screen of its size gives it (WizardImageFile and WizardSmallImageFile in
// Inno Setup's help).
const wizardFolder = "packaging/windows/wizard/"

var wizardSizes = []struct{ percent, w, h, small int }{
	{100, 202, 386, 58}, {125, 269, 515, 77}, {150, 336, 643, 97}, {175, 403, 772, 116}, {200, 430, 824, 124}, {250, 534, 1022, 159},
}

// Where things are on the tall picture, in its pixels at 100 %.
const (
	tallW, tallH      = 202.0, 386.0
	tallBlock, tallAt = 96.0, 158.0 // the block's width, and its middle
	tallName, nameAt  = 26.0, 222.0 // the name's frame: its height, and its top
)

// wizardPictures draws the installer's pictures, by path.
func wizardPictures() (map[string][]byte, error) {
	files := map[string][]byte{}
	for _, z := range wizardSizes {
		var b bytes.Buffer
		if err := (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&b, tallPicture(z.w, z.h)); err != nil {
			return nil, err
		}
		files[fmt.Sprintf("%stall-%d.png", wizardFolder, z.percent)] = b.Bytes()
		small, err := smallPicture(z.small)
		if err != nil {
			return nil, err
		}
		files[fmt.Sprintf("%ssmall-%d.png", wizardFolder, z.percent)] = small
	}
	return files, nil
}

// smallPicture is the application's icon with room around it: it stands in the window's corner.
func smallPicture(side int) ([]byte, error) {
	icon, err := rasterize(iconSVG(fits[len(fits)-1]), int(math.Round(float64(side)*0.72)))
	if err != nil {
		return nil, err
	}
	tile, err := png.Decode(bytes.NewReader(icon))
	if err != nil {
		return nil, err
	}
	img := image.NewNRGBA(image.Rect(0, 0, side, side))
	at := (side - tile.Bounds().Dx()) / 2
	draw.Draw(img, tile.Bounds().Add(image.Pt(at, at)), tile, image.Point{}, draw.Src)
	var b bytes.Buffer
	err = (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&b, img)
	return b.Bytes(), err
}

// tallPicture is the block and the name over the compass in characters, as on the start-up screen, in
// the colours of Pyxis.
func tallPicture(w, h int) image.Image {
	t := theme.Resolve(theme.Pyxis, theme.ThemeAccent)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Rect, image.NewUniform(t.Surface.Base), image.Point{}, draw.Src)
	s := float64(w) / tallW
	cw, ch := int(math.Round(float64(asciiart.SmallCellW)*s)), int(math.Round(float64(asciiart.SmallCellH)*s))
	page := asciiart.NewCompass(w, h, cw, ch, asciiart.View{X: 0.5, Y: tallAt / tallH, Tall: 1.12, Fade: tallFade})
	page.Draw(img, 0, 0, asciiart.InkFor(t, t.Surface.Base))
	inks := brand.MarkInks(false)
	brand.Draw(img, brand.Faces(brand.LogoYaw, nil), tallBlock*s, float64(w)/2, tallAt*s, func(f brand.Face) color.NRGBA {
		c := inks.Ink(f.Side)
		if f.Inside { // in shadow, as in the logo: the ground shows
			c = t.Surface.Base
		}
		return c
	})
	brand.DrawWord(img, false, (float64(w)-tallName*s*brand.WordAspect)/2, nameAt*s, tallName*s, 1)
	return img
}

// tallFade keeps the compass back behind the block and the name.
func tallFade(x, y float64) float64 {
	px, py := (x-0.5)*tallW, y*tallH
	ease := func(v float64) float64 {
		v = min(max(v, 0), 1)
		return v * v * (3 - 2*v)
	}
	block := 0.25 + 0.75*ease(math.Hypot(px, py-tallAt)/92)
	name := 0.05 + 0.95*ease(math.Hypot(max(math.Abs(px)-tallName*brand.WordAspect/2, 0), max(math.Abs(py-nameAt-tallName/2)-tallName/2, 0))/26)
	return block * name
}
