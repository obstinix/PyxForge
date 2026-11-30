package theme

import (
	"image/color"
	"math"
	"sync/atomic"
)

// Material is what floating surfaces are made of (decision D21): Flat, the opaque Overlay
// surface (the default), or Liquid Glass, a blurred, tinted backdrop. It is chosen in Settings
// › Appearance and applies only to things that float over the workspace.
type Material int

const (
	Flat Material = iota
	Glass
)

// Blur radii for Settings › Appearance › Blur strength.
const (
	BlurSubtle float32 = 12
	BlurNormal float32 = 24
	BlurStrong float32 = 40
)

var (
	material   atomic.Int32
	blurRadius atomic.Uint32 // float32 bits
)

func init() { blurRadius.Store(math.Float32bits(BlurNormal)) }

// SetMaterial chooses the material of floating surfaces and the glass's blur radius. The
// shell calls it from the user's preferences; widgets read it when they refresh.
func SetMaterial(m Material, radius float32) {
	material.Store(int32(m))
	if radius > 0 {
		blurRadius.Store(math.Float32bits(radius))
	}
}

// CurrentMaterial is the material chosen.
func CurrentMaterial() Material { return Material(material.Load()) }

// GlassOn reports whether floating surfaces are Liquid Glass.
func GlassOn() bool { return CurrentMaterial() == Glass }

// GlassRadius is the glass's blur radius.
func GlassRadius() float32 { return math.Float32frombits(blurRadius.Load()) }

// Docked glass (D26, Phase 9): with the Glass material, the panes of the workbench (ribbon,
// sidebars, dock, header, status bar, tab rows) are the backdrop seen through a tint of their
// own surface colour, with a 1 px highlight above and to the left and a shade below and to the
// right; text-dense areas (the editor's text, the terminal) sit on a near-solid plate.
var (
	glassIntensity = atomic.Uint32{} // float32 bits: the panes' tint alpha
	glassHighlight = atomic.Uint32{} // float32 bits: 0…1
)

// Glass limits and defaults.
const (
	GlassIntensityMin     float32 = 0.55
	GlassIntensityMax     float32 = 0.75
	GlassIntensityDefault float32 = 0.55
	GlassHighlightDefault float32 = 0.5
	// GlassPlate is the plate under text-dense areas: never less than 0.85 (owner review F10).
	GlassPlate float32 = 0.88
)

func init() {
	glassIntensity.Store(math.Float32bits(GlassIntensityDefault))
	glassHighlight.Store(math.Float32bits(GlassHighlightDefault))
}

// SetGlassLook sets the panes' tint alpha (clamped to its limits) and the highlight's strength.
func SetGlassLook(intensity, highlight float32) {
	glassIntensity.Store(math.Float32bits(min(max(intensity, GlassIntensityMin), GlassIntensityMax)))
	glassHighlight.Store(math.Float32bits(min(max(highlight, 0), 1)))
}

// GlassIntensity is the panes' tint alpha.
func GlassIntensity() float32 { return math.Float32frombits(glassIntensity.Load()) }

// GlassHighlight is the edges' strength, 0…1.
func GlassHighlight() float32 { return math.Float32frombits(glassHighlight.Load()) }

// Pane is a pane's fill: its surface colour, translucent over the backdrop with glass on.
func Pane(c color.NRGBA) color.NRGBA {
	if GlassOn() {
		return withAlpha(c, float64(GlassIntensity()))
	}
	return c
}

// Plate is the fill under text-dense content: near-solid with glass on, opaque without.
func Plate(c color.NRGBA) color.NRGBA {
	if GlassOn() {
		return withAlpha(c, float64(GlassPlate))
	}
	return c
}
