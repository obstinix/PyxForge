package theme

// VerdigrisForge is a dark theme of oxidized green, with cream text and copper operators.
var VerdigrisForge = Palette{
	ID:       "verdigris-forge",
	Name:     "Verdigris Forge",
	Polarity: Dark,
	Family:   "PyxForge",
	Surface: Surfaces{
		Base:    hex("#111e1a"),
		Raised:  hex("#1f2d28"),
		Sunken:  hex("#091612"),
		Overlay: hex("#142822"),
	},
	Text: Text{
		Primary:   hex("#f4ede2"), // cream
		Secondary: hex("#c2c8c4"),
		Tertiary:  hex("#8c928f"),
		Disabled:  hex("#4e786b"),
	},
	Border: Borders{
		Hairline: rgba(244, 237, 226, 0.09),
		Strong:   hex("#2d5a4c"), // division lines
	},
	State: States{
		Hover:    rgba(244, 237, 226, 0.05),
		Pressed:  rgba(244, 237, 226, 0.12),
		Selected: rgba(244, 237, 226, 0.09),
		Focus:    rgba(244, 237, 226, 0.16),
	},
	Float: Float{
		Rim:           rgba(244, 237, 226, 0.18),
		Scrim:         rgba(0, 0, 0, 0.45),
		Shadow:        rgba(0, 0, 0, 0.55),
		ShadowBlur:    32,                           // rule
		ShadowOffsetY: 12,                           // rule
		GlassTint:     rgba(0x14, 0x28, 0x22, 0.62), // Overlay at 62 %
	},
	Status: Status{
		Success:  hex("#72b896"), // moss jade
		Warning:  hex("#d48243"), // copper-amber
		Error:    hex("#ffb4ab"),
		Info:     hex("#a1d1bf"),
		OnStatus: hex("#091612"),
	},
	Syntax: Syntax{
		Comment:   hex("#8c928f"),
		Keyword:   hex("#a1d1bf"), // sage statements
		Type:      hex("#b5ccc2"),
		Function:  hex("#bcedda"),
		Variable:  hex("#c2c8c4"),
		Constant:  hex("#f4ede2"), // cream constants
		String:    hex("#90bfae"),
		Number:    hex("#ccc6bb"),
		Operator:  hex("#d48243"), // copper-amber operators
		Attribute: hex("#d0e8de"),
		Error:     hex("#ffb4ab"), // = Status.Error
	},
}
