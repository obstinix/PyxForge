// Package brand carries PyxForge's identity: one solid block that reads as a P from the left and
// as an F from the right, and the name in its lettering. Every file here is written by
// tools/appicon from one definition (tools/appicon/brand.go): the application icon, and the mark
// and the name for dark and light surfaces. The Windows executable and installer carry the same
// icon as an .ico. solid.go is the block as the solid it is, for the start-up screen, which
// builds it from its bricks, and for About, which turns it.
package brand

import (
	_ "embed"

	"fyne.io/fyne/v2"
)

//go:embed icon.png
var iconPNG []byte

//go:embed mark.svg
var markSVG []byte

//go:embed mark-light.svg
var markLightSVG []byte

//go:embed word.svg
var wordSVG []byte

//go:embed word-light.svg
var wordLightSVG []byte

// WordAspect is the name's width over its height, as tools/appicon draws it.
const WordAspect = 684.0 / 145

// Icon is the application icon, 256 pixels square: the mark on its dark tile.
var Icon fyne.Resource = fyne.NewStaticResource("pyxforge.png", iconPNG)

// Mark is the mark alone, in a square frame, for a dark surface or, with light, a light one.
func Mark(light bool) fyne.Resource {
	if light {
		return fyne.NewStaticResource("pyxforge-mark-light.svg", markLightSVG)
	}
	return fyne.NewStaticResource("pyxforge-mark.svg", markSVG)
}

// Word is the name in its lettering, for a dark surface or, with light, a light one.
func Word(light bool) fyne.Resource {
	if light {
		return fyne.NewStaticResource("pyxforge-word-light.svg", wordLightSVG)
	}
	return fyne.NewStaticResource("pyxforge-word.svg", wordSVG)
}
