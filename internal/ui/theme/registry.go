package theme

import (
	"image/color"

	"fyne.io/fyne/v2"
	fynetheme "fyne.io/fyne/v2/theme"
)

// SystemID selects a palette from the operating system's light or dark preference.
const SystemID = "system"

// House are PyxForge's own themes; Palettes lists every selectable theme in menu order: the
// house themes, the contrast themes, then the community themes by family, in the order that fills
// the rows of the theme picker.
var (
	House    = []Palette{Pyxis, Engraving, SmokedKraft, InkPaper, VerdigrisForge, Monochrome, VGA, Phosphor}
	Palettes = append(append([]Palette{}, House...),
		PureBlack, HighContrastDark, HighContrastLight,
		SolarizedDark, SolarizedLight,
		CatppuccinMocha, CatppuccinMacchiato, CatppuccinFrappe, CatppuccinLatte,
		Nord,
		RosePine, RosePineMoon, RosePineDawn,
		TokyoNight, TokyoNightStorm,
		KanagawaWave, KanagawaDragon, KanagawaLotus,
		Dracula, AyuMirage, GruvboxMaterial, Everforest, Oxocarbon, Carbonfox)
)

// Accents lists the accents in menu order: the theme's own, the two
// hand-made ones, and presets from one colour each, neutral, warm, cool and from nature. A preset
// is fitted to the theme it is used with (accentFrom), so it keeps its contrast in every theme.
var Accents = []Accent{ThemeAccent, Crimson, Amber,
	seeded("graphite", "Graphite", "#8b929c"),
	seeded("copper", "Copper", "#c97c4f"),
	seeded("azure", "Azure", "#4a8fe0"),
	seeded("teal", "Teal", "#2fa59b"),
	seeded("violet", "Violet", "#8f72d6"),
	seeded("moss", "Moss", "#7fa250"),
}

// HouseAccents are the hand-made accents, which every review render and contrast sweep covers;
// the presets are fitted by the same code as the community themes' accents.
var HouseAccents = []Accent{Crimson, Amber}

// ThemeAccent is a theme's own accent: Crimson for PyxForge's and the contrast themes, a
// community theme's own colour for it. A fresh install uses it, so a theme change brings a
// fitting accent.
var ThemeAccent = Accent{ID: "theme", Name: "Theme default"}

// CustomAccentID is the accent made from the colour the user chose (SetCustomAccent).
const CustomAccentID = "custom"

var customSeed = hex("#4a8fe0")

// SetCustomAccent sets the colour the custom accent is made from.
func SetCustomAccent(c color.NRGBA) { c.A = 0xff; customSeed = c }

// CustomAccent is the custom accent's colour.
func CustomAccent() color.NRGBA { return customSeed }

func seeded(id, name, c string) Accent {
	col := hex(c)
	return Accent{ID: id, Name: name, Seed: col, Dark: AccentSet{Primary: col}, Light: AccentSet{Primary: col}}
}

// Default is what a new install starts in, and what is used when no preference is stored.
var Default = Selection{PaletteID: Pyxis.ID, AccentID: ThemeAccent.ID}

// Selection is what the user picks in Settings → Appearance and what gets persisted.
type Selection struct {
	PaletteID string // a Palette ID or SystemID
	AccentID  string
}

// PaletteByID looks up a palette; ok is false for unknown IDs and for SystemID.
func PaletteByID(id string) (Palette, bool) {
	for _, p := range Palettes {
		if p.ID == id {
			return p, true
		}
	}
	return Palette{}, false
}

// AccentByID looks up an accent; ok is false for unknown IDs.
func AccentByID(id string) (Accent, bool) {
	if id == CustomAccentID {
		a := seeded(CustomAccentID, "Custom", "#000000")
		a.Seed, a.Dark.Primary, a.Light.Primary = customSeed, customSeed, customSeed
		return a, true
	}
	for _, a := range Accents {
		if a.ID == id {
			return a, true
		}
	}
	return Accent{}, false
}

// Tokens resolves the selection for the given OS appearance. Unknown IDs fall back to the
// defaults rather than failing, so a stale preference (such as the retired Ink & Glass) never
// stops the app from starting.
func (s Selection) Tokens(v fyne.ThemeVariant) Tokens {
	p, ok := PaletteByID(s.PaletteID)
	if !ok {
		p = SmokedKraft
		if v == fynetheme.VariantLight {
			p = InkPaper
		}
	}
	a, ok := AccentByID(s.AccentID)
	if !ok {
		a = ThemeAccent
	}
	return Resolve(p, a)
}
