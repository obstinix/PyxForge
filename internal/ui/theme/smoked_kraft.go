package theme

// SmokedKraft is the default dark theme: warm charcoal and chalk.
var SmokedKraft = Palette{
	ID:       "smoked-kraft",
	Name:     "Smoked Kraft",
	Polarity: Dark,
	Family:   "PyxForge",
	Surface: Surfaces{
		// Warm enough that a whole window of them does not read as Monochrome.
		Base:    hex("#1c1916"),
		Raised:  hex("#26211b"), // kraft chrome for rail and tab bars
		Sunken:  hex("#14120f"),
		Overlay: hex("#221e1a"),
	},
	Text: Text{
		Primary:   hex("#e8e6e1"), // chalk
		Secondary: hex("#b5b0a8"), // graphite
		Tertiary:  hex("#969088"),
		Disabled:  hex("#54514c"),
	},
	Border: Borders{
		Hairline: rgba(232, 230, 225, 0.09),
		Strong:   rgba(232, 230, 225, 0.20),
	},
	State: States{
		Hover:    rgba(232, 230, 225, 0.05),
		Pressed:  rgba(232, 230, 225, 0.12),
		Selected: rgba(232, 230, 225, 0.09),
		Focus:    rgba(232, 230, 225, 0.16),
	},
	Float: Float{
		Rim:           rgba(232, 230, 225, 0.18),
		Scrim:         rgba(0, 0, 0, 0.45),
		Shadow:        rgba(0, 0, 0, 0.55),
		ShadowBlur:    36,
		ShadowOffsetY: 16,
		GlassTint:     rgba(0x22, 0x1e, 0x1a, 0.62), // D21: Overlay (#221e1a) at 62 %
	},
	Status: Status{
		Success:  hex("#8a9a7b"), // lichen sage
		Warning:  hex("#d19a66"), // amber filament
		Error:    hex("#d4685a"), // clay #c75a4a, lightened to 4.5:1 on Base
		Info:     hex("#b5b0a8"), // rule: Info = Text.Secondary
		OnStatus: hex("#141312"),
	},
	Syntax: Syntax{
		Comment:   hex("#969088"),
		Keyword:   hex("#e8e6e1"), // bold in the editor
		Type:      hex("#cbc6bd"),
		Function:  hex("#e4e2dd"),
		Variable:  hex("#ccc5bd"),
		Constant:  hex("#ffdcbf"),
		String:    hex("#8a9a7b"), // lichen sage
		Number:    hex("#f6bb84"),
		Operator:  hex("#b5b0a8"),
		Attribute: hex("#c0bbb3"),
		Error:     hex("#d4685a"), // = Status.Error
	},
}
