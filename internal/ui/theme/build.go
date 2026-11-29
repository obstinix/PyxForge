package theme

import (
	"image/color"
	"math"
)

// spec is a theme as its authors publish it: surfaces, text, status, syntax, one accent and
// the terminal's colours. build turns it into a Palette on PyxForge's ladder of states,
// borders and floats, so every theme behaves alike, and nudges any colour that misses its
// contrast target toward the text's end of the scale, keeping its hue (owner review F12: each
// theme passes the contrast checks on its plates).
type spec struct {
	id, name, family, credit string
	light                    bool

	base, raised, sunken, overlay string
	text, text2, text3            string
	ok, warn, err, info           string

	comment, keyword, typ, fn, variable, constant, str, number, operator, attribute string

	accent string     // "" leaves the user's accent
	ansi   [16]string // black, red, green, yellow, blue, magenta, cyan, white, then bright; "" derives

	hairline, strong float64 // border alphas; 0 means 0.09 and 0.20
}

// fitTarget is the contrast a nudged colour is fitted to.
const fitTarget = 4.7

// mix moves c toward t by f (0…1).
func mix(c, t color.NRGBA, f float64) color.NRGBA {
	m := func(a, b uint8) uint8 { return uint8(math.Round(float64(a) + (float64(b)-float64(a))*f)) }
	return color.NRGBA{R: m(c.R, t.R), G: m(c.G, t.G), B: m(c.B, t.B), A: 0xff}
}

var (
	white = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	black = color.NRGBA{A: 0xff}
)

// fit moves c toward far until it reaches min contrast on every background; c is returned as
// it is when it already does.
func fit(c, far color.NRGBA, min float64, bgs ...color.NRGBA) color.NRGBA {
	ok := func(x color.NRGBA) bool {
		for _, bg := range bgs {
			if Contrast(x, bg) < min {
				return false
			}
		}
		return true
	}
	for f := 0.0; f <= 1.0001; f += 0.02 {
		if x := mix(c, far, f); ok(x) {
			return x
		}
	}
	return far
}

// onColour is the darkest or lightest text that reads on c at 4.5:1: the theme's base first,
// then black or white.
func onColour(c color.NRGBA, prefer color.NRGBA) color.NRGBA {
	for _, o := range []color.NRGBA{prefer, black, white} {
		if Contrast(o, c) >= 4.5 {
			return o
		}
	}
	if Contrast(black, c) > Contrast(white, c) {
		return black
	}
	return white
}

// build makes a Palette, and the accent it fixes if it has one.
func build(sp spec) Palette {
	base, raised, sunken, overlay := hex(sp.base), hex(sp.raised), hex(sp.sunken), hex(sp.overlay)
	surfaces := []color.NRGBA{base, raised, sunken, overlay}
	text := hex(sp.text)
	far := white
	pol := Dark
	if sp.light {
		far, pol = black, Light
	}
	// Fitted colours aim a little above 4.5:1, so they keep 4.5:1 over the glass's backdrop too.
	body := func(s string) color.NRGBA { return fit(hex(s), far, fitTarget, surfaces...) }
	code := func(s string) color.NRGBA { return fit(hex(s), far, fitTarget, base, sunken) }
	t2, t3 := body(sp.text2), body(sp.text3)
	// The shared ladder (Phase 9): the same steps in every theme, a little stronger on light ones.
	hair, strong, hover, pressed, selected, focusW, rim := 0.09, 0.20, 0.05, 0.12, 0.09, 0.16, 0.18
	if sp.light {
		hair, strong, hover, pressed, selected, focusW, rim = 0.12, 0.24, 0.04, 0.10, 0.07, 0.14, 0.14
	}
	if sp.hairline != 0 {
		hair, strong = sp.hairline, sp.strong
	}
	// A strong border on a sunken well (an off switch) must still part it from the card
	// around it, whose surface may be close to the well's.
	for strong < 0.4 && Contrast(Over(withAlpha(text, strong), sunken), raised) < 1.25 {
		strong += 0.02
	}
	// Status colours are text too: a danger button's label sits on Raised.
	status := func(s string) color.NRGBA { return fit(hex(s), far, fitTarget, base, sunken, raised) }
	ok, warn, er, info := status(sp.ok), status(sp.warn), status(sp.err), status(sp.info)
	onStatus := base
	for _, c := range []color.NRGBA{ok, warn, er, info} {
		if Contrast(onStatus, c) < 4.5 {
			onStatus = onColour(c, base)
		}
	}
	scrim, shadow, shadowBlur, tint := 0.45, 0.55, float32(32), 0.62
	behind := color.NRGBA{R: 215, G: 215, B: 215, A: 0xff} // the brightest a blurred workspace gets
	if sp.light {
		scrim, shadow, shadowBlur, tint = 0.22, 0.14, 28, 0.72
		behind = color.NRGBA{R: 40, G: 40, B: 40, A: 0xff}
	}
	// A lighter Overlay than the house themes' lets more of the workspace through its glass:
	// thicken the tint until primary text on bare glass keeps its contrast (TestGlassContrast).
	primary := fit(text, far, 7, surfaces...)
	for tint < 0.92 && Contrast(primary, Over(withAlpha(overlay, tint), behind)) < 4.6 {
		tint += 0.02
	}
	p := Palette{
		ID: sp.id, Name: sp.name, Polarity: pol, Family: sp.family, Credit: sp.credit,
		Surface: Surfaces{Base: base, Raised: raised, Sunken: sunken, Overlay: overlay},
		Text: Text{Primary: fit(text, far, 7, surfaces...), Secondary: t2, Tertiary: t3,
			Disabled: mix(t3, base, 0.45)},
		Border: Borders{Hairline: withAlpha(text, hair), Strong: withAlpha(text, strong)},
		State: States{Hover: withAlpha(text, hover), Pressed: withAlpha(text, pressed),
			Selected: withAlpha(text, selected), Focus: withAlpha(text, focusW)},
		Float: Float{Rim: withAlpha(text, rim), Scrim: withAlpha(black, scrim), Shadow: withAlpha(black, shadow),
			ShadowBlur: shadowBlur, ShadowOffsetY: 12, GlassTint: withAlpha(overlay, tint)},
		Status: Status{Success: ok, Warning: warn, Error: er, Info: info, OnStatus: onStatus},
		Syntax: Syntax{Comment: code(sp.comment), Keyword: code(sp.keyword), Type: code(sp.typ),
			Function: code(sp.fn), Variable: code(sp.variable), Constant: code(sp.constant),
			String: code(sp.str), Number: code(sp.number), Operator: code(sp.operator),
			Attribute: code(sp.attribute), Error: er},
	}
	if sp.ansi[0] != "" {
		var a [16]color.NRGBA
		for i, s := range sp.ansi {
			if s == "" {
				s = sp.ansi[i%8]
			}
			a[i] = hex(s)
		}
		p.ANSI = &a
	}
	if sp.accent != "" {
		acc := accentFrom(sp.id, sp.name, hex(sp.accent), p)
		p.Fixed = &acc
	}
	return p
}

// accentFrom makes a theme's own accent from one colour, for its polarity.
func accentFrom(id, name string, c color.NRGBA, p Palette) Accent {
	s := p.Surface
	far, back := white, s.Base
	if p.Polarity == Light {
		far = black
	}
	primary := fit(c, far, 4.5, s.Base, s.Raised, s.Overlay)
	on := onColour(primary, back)
	hover := mix(primary, far, 0.12)
	if Contrast(on, hover) < 4.5 {
		hover = primary
	}
	sel := 0.30
	if p.Polarity == Light {
		sel = 0.18
	}
	for sel > 0.08 && Contrast(p.Text.Primary, Over(withAlpha(primary, sel), s.Base)) < 4.5 {
		sel -= 0.02
	}
	// The selection must not read as the neutral focus wash: push it apart while text still reads.
	focus := Over(p.State.Focus, s.Base)
	for a := sel; a <= 0.5 && DeltaE(focus, Over(withAlpha(primary, sel), s.Base)) < 9; a += 0.02 {
		if Contrast(p.Text.Primary, Over(withAlpha(primary, a), s.Base)) < 4.5 {
			break
		}
		sel = a
	}
	set := AccentSet{Primary: primary, Hover: hover, Active: mix(primary, s.Base, 0.15),
		Muted: withAlpha(primary, 0.16), Focus: primary, Selection: withAlpha(primary, sel),
		Border: withAlpha(primary, 0.55), OnPrimary: on}
	return Accent{ID: id + "-accent", Name: name, Dark: set, Light: set}
}
