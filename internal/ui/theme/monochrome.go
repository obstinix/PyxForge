package theme

// Monochrome is a dark theme without hue: in its syntax colours weight sets keywords apart.
var Monochrome = Palette{
	ID:       "monochrome",
	Name:     "Monochrome",
	Polarity: Dark,
	Family:   "PyxForge",
	Surface: Surfaces{
		// True neutral greys over black, so that it never reads as Smoked Kraft.
		Base:    hex("#0c0c0c"),
		Raised:  hex("#151515"),
		Sunken:  hex("#000000"),
		Overlay: hex("#171717"),
	},
	Text: Text{
		Primary:   hex("#ededed"),
		Secondary: hex("#a0a0a0"),
		Tertiary:  hex("#8c8c8c"),
		Disabled:  hex("#5a5a5a"),
	},
	Border: Borders{
		Hairline: rgba(255, 255, 255, 0.09),
		Strong:   rgba(255, 255, 255, 0.20),
	},
	State: States{
		Hover:    rgba(255, 255, 255, 0.05),
		Pressed:  rgba(255, 255, 255, 0.12),
		Selected: rgba(255, 255, 255, 0.09),
		Focus:    rgba(255, 255, 255, 0.16),
	},
	Float: Float{
		Rim:           rgba(255, 255, 255, 0.18),
		Scrim:         rgba(0, 0, 0, 0.45),
		Shadow:        rgba(0, 0, 0, 0.55),
		ShadowBlur:    32,                           // rule
		ShadowOffsetY: 12,                           // rule
		GlassTint:     rgba(0x17, 0x17, 0x17, 0.62), // Overlay at 62 %
	},
	Status: Status{
		Success:  hex("#10b981"),
		Warning:  hex("#f59e0b"),
		Error:    hex("#ef4444"),
		Info:     hex("#a0a0a0"), // rule: Info = Text.Secondary
		OnStatus: hex("#0a0a0a"),
	},
	Syntax: Syntax{
		Comment:   hex("#8c8c8c"), // = Text.Tertiary
		Keyword:   hex("#ffffff"), // ramp top, bold in the editor
		Type:      hex("#d4d4d4"), // ramp
		Function:  hex("#ededed"), // = Text.Primary
		Variable:  hex("#c8c8c8"), // ramp
		Constant:  hex("#bdbdbd"), // ramp
		String:    hex("#b0b0b0"), // ramp
		Number:    hex("#bdbdbd"), // ramp
		Operator:  hex("#a0a0a0"), // = Text.Secondary
		Attribute: hex("#c8c8c8"), // ramp
		Error:     hex("#ef4444"), // = Status.Error
	},
}
