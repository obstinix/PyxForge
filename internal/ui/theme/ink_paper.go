package theme

// InkPaper is the default light theme: warm paper, white chrome and one sepia for literals.
var InkPaper = Palette{
	ID:       "ink-paper",
	Name:     "Ink & Paper",
	Polarity: Light,
	Family:   "PyxForge",
	Surface: Surfaces{
		Base:    hex("#faf9f6"),
		Raised:  hex("#ffffff"),
		Sunken:  hex("#f3f3f4"),
		Overlay: hex("#ffffff"), // flat paper overlay
	},
	Text: Text{
		Primary:   hex("#1a1c1c"),
		Secondary: hex("#4c4546"),
		Tertiary:  hex("#6e6566"), // darkened to 4.5:1
		Disabled:  hex("#9f9798"), // rule: about 2.7:1, weaker than Tertiary
	},
	Border: Borders{
		Hairline: rgba(0, 0, 0, 0.12),
		Strong:   rgba(0, 0, 0, 0.24),
	},
	State: States{
		Hover:    rgba(0, 0, 0, 0.04),
		Pressed:  rgba(0, 0, 0, 0.10),
		Selected: rgba(0, 0, 0, 0.07),
		Focus:    rgba(0, 0, 0, 0.14),
	},
	Float: Float{
		Rim:           rgba(0, 0, 0, 0.14),
		Scrim:         rgba(26, 28, 28, 0.22),
		Shadow:        rgba(0, 0, 0, 0.14),
		ShadowBlur:    24,                           // rule
		ShadowOffsetY: 8,                            // rule
		GlassTint:     rgba(0xff, 0xff, 0xff, 0.72), // D21: Overlay (#ffffff) at 72 %
	},
	Status: Status{
		Success:  hex("#2f6b3a"), // derived: light-theme green at 6:1
		Warning:  hex("#8a5300"), // derived: light-theme amber at 6:1
		Error:    hex("#ba1a1a"),
		Info:     hex("#4c4546"), // rule: Info = Text.Secondary
		OnStatus: hex("#ffffff"),
	},
	Syntax: Syntax{
		Comment:   hex("#6e6566"), // = Text.Tertiary
		Keyword:   hex("#000000"), // ink, bold in the editor
		Type:      hex("#474747"),
		Function:  hex("#1b1b1b"),
		Variable:  hex("#4c4546"),
		Constant:  hex("#6b4e2e"), // derived: sepia ink for literals
		String:    hex("#6b4e2e"), // derived: sepia ink for literals
		Number:    hex("#6b4e2e"), // derived: sepia ink for literals
		Operator:  hex("#4c4546"),
		Attribute: hex("#474747"),
		Error:     hex("#ba1a1a"), // = Status.Error
	},
}
