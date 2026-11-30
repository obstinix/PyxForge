package shell

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
)

// Accent preferences (owner review, 2026-11-30).
const (
	prefAccentCustom = "appearance.accentCustom" // the custom accent's colour, as #rrggbb
	prefAccentChosen = "appearance.accentChosen" // the accent was chosen, not the old default
)

// parseHex reads #rrggbb (the # optional).
func parseHex(v string) (color.NRGBA, bool) {
	v = strings.TrimPrefix(strings.TrimSpace(v), "#")
	if len(v) != 6 {
		return color.NRGBA{}, false
	}
	n, err := strconv.ParseUint(v, 16, 32)
	if err != nil {
		return color.NRGBA{}, false
	}
	return color.NRGBA{R: uint8(n >> 16), G: uint8(n >> 8), B: uint8(n), A: 0xff}, true
}

func hexOf(c color.NRGBA) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }
