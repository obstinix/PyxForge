package shell

import (
	"math"
	"slices"

	"fyne.io/fyne/v2"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// previewTheme shows a theme on the whole window without keeping it, remembering what was
// chosen before the first preview.
func (s *Shell) previewTheme(id string) {
	if s.previewFrom == nil {
		was := s.sel
		s.previewFrom = &was
	}
	sel := *s.previewFrom
	sel.PaletteID = id
	s.applySelection(sel, false)
}

// endThemePreview goes back to the theme chosen before the preview, unless a theme card still
// has focus (the preview moved to it) or the preview was kept.
func (s *Shell) endThemePreview() {
	if s.previewFrom == nil {
		return
	}
	if c, ok := s.win.Canvas().Focused().(*themeCard); ok && slices.Contains(s.themeCards, c) {
		return
	}
	was := *s.previewFrom
	s.previewFrom = nil
	s.applySelection(was, false)
}

// neighbourCard is the card to the left or right in order, or the nearest one in the row above
// or below.
func (s *Shell) neighbourCard(c *themeCard, k fyne.KeyName) *themeCard {
	i := slices.Index(s.themeCards, c)
	if i < 0 {
		return nil
	}
	switch k {
	case fyne.KeyLeft:
		if i > 0 {
			return s.themeCards[i-1]
		}
		return nil
	case fyne.KeyRight:
		if i+1 < len(s.themeCards) {
			return s.themeCards[i+1]
		}
		return nil
	}
	d := fyne.CurrentApp().Driver()
	at := d.AbsolutePositionForObject(c)
	var best *themeCard
	bestDist := math.MaxFloat64
	for _, o := range s.themeCards {
		p := d.AbsolutePositionForObject(o)
		dy := float64(p.Y - at.Y)
		if (k == fyne.KeyUp && dy >= -1) || (k == fyne.KeyDown && dy <= 1) {
			continue
		}
		dist := math.Abs(dy)*4 + math.Abs(float64(p.X-at.X)) // the next row first, then the column
		if dist < bestDist {
			best, bestDist = o, dist
		}
	}
	return best
}

// themeFamilies lists the theme picker's groups in order, with their themes.
func themeFamilies() ([]string, map[string][]theme.Palette) {
	var order []string
	groups := map[string][]theme.Palette{}
	for _, p := range theme.Palettes {
		f := p.Family
		if f == "" || f == "PyxForge" {
			f = "PyxForge"
		} else if f != "Contrast" {
			f = "Community"
		}
		if _, ok := groups[f]; !ok {
			order = append(order, f)
		}
		groups[f] = append(groups[f], p)
	}
	return order, groups
}
