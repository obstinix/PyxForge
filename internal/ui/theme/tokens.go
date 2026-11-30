// Package theme holds PyxForge's design tokens and the Fyne theme built from them.
//
// A theme is data: a Palette (surfaces, text, borders, floating overlays, status, syntax) plus an Accent
// chosen independently. Widgets read semantic tokens through Current and never branch on a
// theme's name. Every value cites its source in docs/design/DESIGN_SYSTEM.md.
package theme

import "image/color"

// Polarity says whether a palette is drawn light-on-dark or dark-on-light. Accents keep one
// value set per polarity so they stay readable on every palette.
type Polarity int

const (
	Dark Polarity = iota
	Light
)

// Surfaces run from the sunken wells up to floating overlays.
type Surfaces struct {
	Base    color.NRGBA // editor and panel background
	Raised  color.NRGBA // rail, tab bars, panel headers
	Sunken  color.NRGBA // terminal, status bar, input wells
	Overlay color.NRGBA // opaque body colour of palette, dialogs, notifications
}

// Text is the four-step reading hierarchy.
type Text struct {
	Primary   color.NRGBA
	Secondary color.NRGBA
	Tertiary  color.NRGBA // metadata; still meets 4.5:1
	Disabled  color.NRGBA // exempt from WCAG contrast, kept visibly weaker than Tertiary
}

// Borders are 1 px rules. Dividers between panels use Hairline.
type Borders struct {
	Hairline color.NRGBA
	Strong   color.NRGBA
}

// States are translucent washes laid over whatever surface is underneath.
type States struct {
	Hover    color.NRGBA
	Pressed  color.NRGBA
	Selected color.NRGBA
	// Focus is the wash Fyne's own widgets draw for keyboard focus (buttons, menu items). It
	// is neutral so it never reads as the accent-tinted selection.
	Focus color.NRGBA
}

// Float is the material of things that float over the workspace: the command palette,
// menus, dialogs, notifications, tooltips, the floating inspector. Flat (the default), its
// body is the opaque Overlay surface; a 1 px rim and one soft shadow set it apart from what is
// underneath. Liquid Glass (D21) replaces the body with a blurred backdrop under GlassTint.
type Float struct {
	Rim           color.NRGBA // 1 px outline
	Scrim         color.NRGBA // dims the workspace behind a modal
	Shadow        color.NRGBA
	ShadowBlur    float32
	ShadowOffsetY float32
	// GlassTint is laid over the blurred backdrop when the material is Liquid Glass: the
	// Overlay colour at about 62 % on dark palettes and 72 % on light ones (D21). Text on bare
	// glass is checked against the workspace actually behind it (TestGlassContrast); denser
	// text sits on an opaque plate.
	GlassTint color.NRGBA
}

// Status colours are functional only: diagnostics, notifications, process state.
type Status struct {
	Success  color.NRGBA
	Warning  color.NRGBA
	Error    color.NRGBA
	Info     color.NRGBA
	OnStatus color.NRGBA // text drawn on a solid status fill
}

// Syntax is the semantic palette shared by the editor and the terminal. Keywords are also
// set in bold by the editor theme, so their colour can stay quiet.
type Syntax struct {
	Comment   color.NRGBA
	Keyword   color.NRGBA
	Type      color.NRGBA
	Function  color.NRGBA
	Variable  color.NRGBA
	Constant  color.NRGBA
	String    color.NRGBA
	Number    color.NRGBA
	Operator  color.NRGBA
	Attribute color.NRGBA
	Error     color.NRGBA
}

// Palette is everything a theme defines except its accent.
type Palette struct {
	ID       string
	Name     string
	Polarity Polarity
	// Family groups themes in the picker: "PyxForge", "Contrast", or a community theme's own
	// name; Credit names a community theme's authors and licence.
	Family, Credit string
	// ANSI is the terminal's sixteen colours; nil derives them from the status and syntax
	// colours (termview.Palette).
	ANSI *[16]color.NRGBA
	// Fixed is a community theme's own accent, used whatever accent is chosen (owner review
	// F12: one accent per theme). Nil follows the user's accent.
	Fixed   *Accent
	Surface Surfaces
	Text    Text
	Border  Borders
	State   States
	Float   Float
	Status  Status
	Syntax  Syntax
}

// AccentSet is one accent's values for one polarity.
type AccentSet struct {
	Primary   color.NRGBA // links, active markers, primary buttons
	Hover     color.NRGBA
	Active    color.NRGBA
	Muted     color.NRGBA // tinted fills behind accented content
	Focus     color.NRGBA // the single 2 px focus ring colour
	Selection color.NRGBA // selected rows and text
	Border    color.NRGBA
	OnPrimary color.NRGBA // text on a Primary fill
}

// Accent is chosen independently of the palette (decision D2).
type Accent struct {
	ID    string
	Name  string
	Dark  AccentSet
	Light AccentSet
	// Seed, when set, is the one colour a preset or custom accent is made from, fitted to each
	// theme by accentFrom; Dark and Light then hold it only for swatches.
	Seed color.NRGBA
}

// Tokens are a palette resolved with an accent: what widgets actually read.
type Tokens struct {
	Palette
	AccentID   string // the accent chosen: "theme" for the theme's own
	AccentName string // what the accent in force is called
	Accent     AccentSet
}

// Resolve pairs a palette with the accent values for its polarity.
func Resolve(p Palette, a Accent) Tokens {
	id := a.ID
	switch {
	case a.ID == ThemeAccent.ID || a.ID == "":
		id = ThemeAccent.ID
		if p.Fixed != nil {
			a = *p.Fixed
		} else {
			a = Crimson
		}
	case a.Seed.A != 0:
		a = accentFrom(a.ID, a.Name, a.Seed, p)
	case p.Fixed != nil:
		// A hand-made accent was made for PyxForge's own surfaces; on a community theme it is
		// fitted from its colour like a preset.
		seed := a.Dark.Primary
		if p.Polarity == Light {
			seed = a.Light.Primary
		}
		a = accentFrom(a.ID, a.Name, seed, p)
	}
	set := a.Dark
	if p.Polarity == Light {
		set = a.Light
	}
	return Tokens{Palette: p, AccentID: id, AccentName: a.Name, Accent: set}
}
