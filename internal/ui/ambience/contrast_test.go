package ambience

import (
	"image/color"
	"testing"

	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// TestAmbienceKeepsContrast draws every preset under every theme and takes the backdrop's
// darkest and lightest pixels (D26, owner review F10). Over each, a pane at its most transparent
// must keep every text colour at 4.5:1, and the editor's plate every code colour.
func TestAmbienceKeepsContrast(t *testing.T) {
	alpha := func(c color.NRGBA, a float32) color.NRGBA {
		c.A = uint8(a*255 + 0.5)
		return c
	}
	for _, p := range theme.Palettes {
		tk := theme.Resolve(p, theme.Crimson)
		s := tk.Surface
		light := p.Polarity == theme.Light
		for _, pr := range Presets {
			img := Render(Spec{Preset: pr, Base: s.Base, Limit: Room(tk, light), Light: light,
				W: 120, H: 75, Seed: 42, Blur: 1})
			lo, hi := s.Base, s.Base
			for i := 0; i < len(img.Pix); i += 4 {
				c := color.NRGBA{R: img.Pix[i], G: img.Pix[i+1], B: img.Pix[i+2], A: 0xff}
				if theme.Luminance(c) < theme.Luminance(lo) {
					lo = c
				}
				if theme.Luminance(c) > theme.Luminance(hi) {
					hi = c
				}
			}
			for _, amb := range []color.NRGBA{lo, hi} {
				check := func(what string, fg, bg color.NRGBA) {
					t.Helper()
					if r := theme.Contrast(fg, bg); r < 4.5 {
						t.Errorf("%s over %s (%v): %s is %.2f:1", p.Name, pr.Name, amb, what, r)
					}
				}
				for _, pane := range []struct {
					name string
					c    color.NRGBA
				}{{"base", s.Base}, {"raised", s.Raised}, {"sunken", s.Sunken}} {
					bg := theme.Over(alpha(pane.c, theme.GlassIntensityMin), amb)
					check("primary text on a "+pane.name+" pane", tk.Text.Primary, bg)
					check("secondary text on a "+pane.name+" pane", tk.Text.Secondary, bg)
					check("tertiary text on a "+pane.name+" pane", tk.Text.Tertiary, bg)
				}
				plate := theme.Over(alpha(s.Base, theme.GlassPlate), theme.Over(alpha(s.Base, theme.GlassIntensityMin), amb))
				for name, c := range map[string]color.NRGBA{"text": tk.Text.Primary, "comment": tk.Syntax.Comment,
					"keyword": tk.Syntax.Keyword, "string": tk.Syntax.String, "number": tk.Syntax.Number,
					"type": tk.Syntax.Type, "function": tk.Syntax.Function, "error": tk.Status.Error} {
					check(name+" on the editor's plate", c, plate)
				}
			}
		}
	}
}
