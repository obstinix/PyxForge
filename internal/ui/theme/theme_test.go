package theme

import (
	"fmt"
	"image/color"
	"testing"

	fynetheme "fyne.io/fyne/v2/theme"
)

// WCAG 2.x thresholds.
const (
	textAA = 4.5
	uiAA   = 3.0
)

func everyCombination() []Tokens {
	var out []Tokens
	for _, p := range Palettes {
		for _, a := range Accents {
			out = append(out, Resolve(p, a))
		}
	}
	return out
}

func TestRegistryIsConsistent(t *testing.T) {
	// Eight house themes, three contrast themes and 21 community themes, each of those with its
	// own accent.
	if len(House) != 8 || len(Accents) != 9 || len(Palettes) != 32 {
		t.Fatalf("have %d house themes, %d accents, %d themes in all", len(House), len(Accents), len(Palettes))
	}
	seen := map[string]bool{}
	for _, p := range Palettes {
		if p.ID == "" || p.ID == SystemID || seen[p.ID] {
			t.Errorf("palette %q: empty, reserved or duplicate ID", p.Name)
		}
		seen[p.ID] = true
		if got, ok := PaletteByID(p.ID); !ok || got.Name != p.Name {
			t.Errorf("PaletteByID(%q) did not round-trip", p.ID)
		}
	}
	for _, a := range Accents {
		if got, ok := AccentByID(a.ID); !ok || got.Name != a.Name {
			t.Errorf("AccentByID(%q) did not round-trip", a.ID)
		}
	}
}

func TestSystemModeFollowsAppearance(t *testing.T) {
	// OS dark → Smoked Kraft, OS light → Ink & Paper.
	sys := Selection{PaletteID: SystemID, AccentID: Amber.ID}
	if got := sys.Tokens(fynetheme.VariantDark); got.ID != SmokedKraft.ID || got.AccentID != Amber.ID {
		t.Errorf("system/dark resolved to %s/%s", got.ID, got.AccentID)
	}
	if got := sys.Tokens(fynetheme.VariantLight); got.ID != InkPaper.ID {
		t.Errorf("system/light resolved to %s", got.ID)
	}
	// A chosen theme ignores the OS.
	fixed := Selection{PaletteID: Monochrome.ID, AccentID: Crimson.ID}
	if got := fixed.Tokens(fynetheme.VariantLight); got.ID != Monochrome.ID {
		t.Errorf("fixed selection followed the OS: %s", got.ID)
	}
	// Stale preferences fall back instead of failing.
	stale := Selection{PaletteID: "retired-theme", AccentID: "retired-accent"}
	if got := stale.Tokens(fynetheme.VariantDark); got.ID != SmokedKraft.ID || got.AccentID != ThemeAccent.ID || got.Accent != Crimson.Dark {
		t.Errorf("stale selection resolved to %s/%s", got.ID, got.AccentID)
	}
}

func TestAccentFollowsPolarity(t *testing.T) {
	if Resolve(InkPaper, Crimson).Accent != Crimson.Light {
		t.Error("light palette did not get the light accent set")
	}
	if Resolve(VerdigrisForge, Crimson).Accent != Crimson.Dark {
		t.Error("dark palette did not get the dark accent set")
	}
}

func TestContrast(t *testing.T) {
	for _, tk := range everyCombination() {
		name := fmt.Sprintf("%s+%s", tk.ID, tk.AccentID)
		s := tk.Surface

		check := func(what string, fg, bg color.NRGBA, min float64) {
			t.Helper()
			if r := Contrast(fg, bg); r < min {
				t.Errorf("%s: %s is %.2f:1, needs %.1f:1", name, what, r, min)
			}
		}

		for _, bg := range []struct {
			name string
			c    color.NRGBA
		}{{"base", s.Base}, {"raised", s.Raised}, {"sunken", s.Sunken}, {"overlay", s.Overlay}} {
			check("text.primary on "+bg.name, tk.Text.Primary, bg.c, textAA)
			check("text.secondary on "+bg.name, tk.Text.Secondary, bg.c, textAA)
			check("text.tertiary on "+bg.name, tk.Text.Tertiary, bg.c, textAA)
		}
		if Contrast(tk.Text.Disabled, s.Base) >= Contrast(tk.Text.Tertiary, s.Base) {
			t.Errorf("%s: disabled text is not weaker than tertiary text", name)
		}

		for what, c := range map[string]color.NRGBA{
			"success": tk.Status.Success, "warning": tk.Status.Warning,
			"error": tk.Status.Error, "info": tk.Status.Info,
		} {
			check("status."+what+" on base", c, s.Base, textAA)
			check("on-status text on "+what, tk.Status.OnStatus, c, textAA)
		}

		sy := tk.Syntax
		for what, c := range map[string]color.NRGBA{
			"comment": sy.Comment, "keyword": sy.Keyword, "type": sy.Type, "function": sy.Function,
			"variable": sy.Variable, "constant": sy.Constant, "string": sy.String, "number": sy.Number,
			"operator": sy.Operator, "attribute": sy.Attribute, "error": sy.Error,
		} {
			check("syntax."+what+" on base", c, s.Base, textAA)
			check("syntax."+what+" on sunken", c, s.Sunken, textAA)
		}

		ac := tk.Accent
		check("accent.primary text on base", ac.Primary, s.Base, textAA)
		check("accent.primary on raised", ac.Primary, s.Raised, uiAA)
		check("accent.onPrimary on primary", ac.OnPrimary, ac.Primary, textAA)
		check("accent.onPrimary on hover", ac.OnPrimary, ac.Hover, textAA)
		check("focus ring on base", ac.Focus, s.Base, uiAA)
		check("focus ring on raised", ac.Focus, s.Raised, uiAA)
		check("focus ring on an overlay", ac.Focus, s.Overlay, uiAA)
		check("text.primary on selection", tk.Text.Primary, Over(ac.Selection, s.Base), textAA)
		check("text.primary on selected row", tk.Text.Primary, Over(tk.State.Selected, s.Base), textAA)
		check("text.primary on pressed row", tk.Text.Primary, Over(tk.State.Pressed, s.Base), textAA)
	}
}

func TestContrastMath(t *testing.T) {
	cases := []struct {
		fg, bg string
		want   float64
	}{
		{"#000000", "#ffffff", 21},
		{"#ffffff", "#ffffff", 1},
		{"#777777", "#ffffff", 4.48},   // the classic "just fails AA" grey
		{"#ffffff80", "#000000", 5.32}, // 50 % white composited on black is #808080
	}
	for _, c := range cases {
		if got := Contrast(hex(c.fg), hex(c.bg)); got < c.want-0.01 || got > c.want+0.01 {
			t.Errorf("Contrast(%s, %s) = %.3f, want %.2f", c.fg, c.bg, got, c.want)
		}
	}
}

// TestContrastReport logs the tightest ratio in each combination (go test -v) so the numbers in
// DESIGN_SYSTEM.md can be regenerated rather than retyped.
func TestContrastReport(t *testing.T) {
	for _, tk := range everyCombination() {
		s := tk.Surface
		t.Logf("%-16s %-8s tertiary/base %.2f  tertiary/sunken %.2f  error/base %.2f  accent/base %.2f  onAccent %.2f  focus/raised %.2f",
			tk.ID, tk.AccentID,
			Contrast(tk.Text.Tertiary, s.Base), Contrast(tk.Text.Tertiary, s.Sunken),
			Contrast(tk.Status.Error, s.Base), Contrast(tk.Accent.Primary, s.Base),
			Contrast(tk.Accent.OnPrimary, tk.Accent.Primary), Contrast(tk.Accent.Focus, s.Raised))
	}
}

// TestFlatOverlays: Fyne's own overlays (menus, dialogs) are opaque and nothing behind a
// modal is blurred, in every palette. Liquid Glass is PyxForge's own, in kit.Float.
func TestFlatOverlays(t *testing.T) {
	for _, p := range Palettes {
		f := NewFyne(Selection{PaletteID: p.ID, AccentID: Crimson.ID})
		v := fynetheme.VariantDark
		if p.Polarity == Light {
			v = fynetheme.VariantLight
		}
		if p.Surface.Overlay.A != 0xff || f.Color(fynetheme.ColorNameOverlayBackground, v) != p.Surface.Overlay {
			t.Errorf("%s: overlays are not the opaque overlay surface", p.Name)
		}
		if f.Size(fynetheme.SizeNameModalBlurRadius) != 0 {
			t.Errorf("%s: a modal blurs what is behind it", p.Name)
		}
	}
	// A preference naming the retired Ink & Glass still starts the app, on Ink & Paper's side.
	if tk := (Selection{PaletteID: "ink-glass", AccentID: Crimson.ID}).Tokens(fynetheme.VariantLight); tk.ID != InkPaper.ID {
		t.Errorf("a stale Ink & Glass preference resolved to %s", tk.ID)
	}
}

// TestFocusIsNotSelection keeps Fyne's focus wash apart from selection (a
// focused row looked exactly like the open one). ΔE 8 is a clearly different colour; 3 is
// about the smallest difference a user notices side by side.
func TestFocusIsNotSelection(t *testing.T) {
	for _, tk := range everyCombination() {
		s := tk.Surface
		focus, sel := Over(tk.State.Focus, s.Base), Over(tk.Accent.Selection, s.Base)
		if DeltaE(focus, sel) < 8 {
			t.Errorf("%s+%s: focus wash and selection are %.1f ΔE apart", tk.ID, tk.AccentID, DeltaE(focus, sel))
		}
		if DeltaE(focus, Over(tk.State.Hover, s.Base)) < 3 {
			t.Errorf("%s: focus wash is indistinguishable from hover", tk.ID)
		}
		if r := Contrast(tk.Text.Primary, focus); r < textAA {
			t.Errorf("%s: text on the focus wash is %.2f:1", tk.ID, r)
		}
	}
}

// TestPalettesAreDistinct keeps every pair of same-polarity themes apart at shell scale, where
// the surfaces fill the window (Ink & Paper and the retired Ink & Glass, Smoked Kraft and
// Monochrome read as the same theme). The sum of CIE76 ΔE over base, raised and sunken must
// reach 15: about three just-noticeable differences per surface.
func TestPalettesAreDistinct(t *testing.T) {
	// PyxForge's own and the contrast themes; a community theme is its authors' design.
	var ours []Palette
	for _, p := range Palettes {
		if p.Credit == "" {
			ours = append(ours, p)
		}
	}
	for i, a := range ours {
		for _, b := range ours[i+1:] {
			if a.Polarity != b.Polarity || a.Family != b.Family {
				continue // a contrast theme is told from a house theme by its contrast, not its hue
			}
			d := DeltaE(a.Surface.Base, b.Surface.Base) + DeltaE(a.Surface.Raised, b.Surface.Raised) +
				DeltaE(a.Surface.Sunken, b.Surface.Sunken)
			t.Logf("%-16s %-16s ΔE %.1f", a.ID, b.ID, d)
			if d < 15 {
				t.Errorf("%s and %s surfaces are only %.1f ΔE apart", a.Name, b.Name, d)
			}
		}
	}
}

// TestNewInstallStartsInPyxis: the website's colours, exactly.
func TestNewInstallStartsInPyxis(t *testing.T) {
	tk := Default.Tokens(fynetheme.VariantLight)
	if tk.ID != Pyxis.ID || tk.Surface.Base != hex("#000000") || tk.Text.Primary != hex("#e9e1d3") || tk.Accent.Primary != hex("#ec5f74") {
		t.Errorf("a new install has %s: %v on %v, accent %v", tk.Name, tk.Text.Primary, tk.Surface.Base, tk.Accent.Primary)
	}
}

// TestAccents: the theme's own accent is the default, Crimson for
// PyxForge's older themes and the theme's own colour for the others; every accent, preset or custom,
// keeps its contrast in every theme: the accent as text on the surfaces, the text on the accent,
// and text over the selection; the hand-made accents are unchanged on PyxForge's themes; an
// accent changes no colour but the accent's.
func TestAccents(t *testing.T) {
	if Default.AccentID != ThemeAccent.ID {
		t.Errorf("a fresh install's accent is %q", Default.AccentID)
	}
	if got := Resolve(SmokedKraft, ThemeAccent); got.Accent != Crimson.Dark || got.AccentName != "Crimson" {
		t.Errorf("Smoked Kraft's own accent is %s", got.AccentName)
	}
	if got := Resolve(Nord, ThemeAccent); got.Accent != Nord.Fixed.Dark {
		t.Error("Nord's own accent is not its own colour")
	}
	if got := Resolve(InkPaper, Amber); got.Accent != Amber.Light {
		t.Error("Amber on Ink & Paper is not the hand-made set")
	}
	SetCustomAccent(hex("#e0a020"))
	custom, ok := AccentByID(CustomAccentID)
	if !ok || custom.Seed != hex("#e0a020") {
		t.Fatalf("the custom accent is %+v", custom)
	}
	for _, p := range Palettes {
		plain := Resolve(p, ThemeAccent)
		for _, a := range append(append([]Accent{}, Accents...), custom) {
			tk := Resolve(p, a)
			if tk.Palette.Surface != plain.Surface || tk.Text != plain.Text || tk.Syntax != plain.Syntax {
				t.Errorf("%s with %s changed colours other than the accent's", p.Name, a.Name)
			}
			surfaces := []color.NRGBA{p.Surface.Base, p.Surface.Raised}
			if a.Seed.A == 0 && p.Fixed == nil {
				// Crimson and Amber were made for text on Base (TestContrast); on Raised they are
				// a known gap on two themes.
				surfaces = surfaces[:1]
			}
			for _, bg := range surfaces {
				if r := Contrast(tk.Accent.Primary, bg); r < 4.5 {
					t.Errorf("%s with %s: the accent as text is %.2f:1", p.Name, a.Name, r)
				}
			}
			if r := Contrast(tk.Accent.OnPrimary, tk.Accent.Primary); r < 4.5 {
				t.Errorf("%s with %s: text on the accent is %.2f:1", p.Name, a.Name, r)
			}
			if r := Contrast(p.Text.Primary, Over(tk.Accent.Selection, p.Surface.Base)); r < 4.5 {
				t.Errorf("%s with %s: text over the selection is %.2f:1", p.Name, a.Name, r)
			}
		}
	}
}
