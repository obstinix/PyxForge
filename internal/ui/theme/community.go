package theme

// The contrast themes and the community themes, from their authors'
// published palettes: role for role as the authors map them where they do, PyxForge's mapping
// otherwise. build nudges any colour under its contrast target; the third_party folder holds each
// licence. One accent per community theme.

const (
	familyContrast = "Contrast"
	cat            = "Catppuccin · MIT, Copyright (c) 2021 Catppuccin"
	rosePine       = "Rosé Pine · MIT, Copyright (c) mvllow"
	tokyo          = "Tokyo Night · Apache-2.0, folke/tokyonight.nvim"
	kanagawa       = "Kanagawa · MIT, Copyright (c) 2021 Tommaso Laurenzi"
	gruvMat        = "Gruvbox Material · MIT, Copyright (c) 2020 sainnhe"
	everforest     = "Everforest · MIT, Copyright (c) 2019 sainnhe"
	nord           = "Nord · MIT, Copyright (c) 2016-present Sven Greb"
	oxocarbon      = "Oxocarbon · MIT, Copyright (c) 2022 Riccardo Mazzarini"
	nightfox       = "Nightfox (Carbonfox) · MIT, Copyright (c) 2021 James Simpson"
	dracula        = "Dracula · MIT, Copyright (c) 2023 Dracula Theme"
	solarized      = "Solarized · MIT, Copyright (c) 2011 Ethan Schoonover"
	ayu            = "Ayu · MIT, Copyright (c) Konstantin Pschera"
)

// Contrast themes: the user's accent applies.
var (
	PureBlack = build(spec{id: "pure-black", name: "Pure Black", family: familyContrast,
		base: "#000000", raised: "#0d0d0d", sunken: "#000000", overlay: "#141414",
		text: "#ffffff", text2: "#c9c9c9", text3: "#a3a3a3",
		ok: "#7fd98b", warn: "#f2b866", err: "#ff7a72", info: "#8fb4ff",
		comment: "#a3a3a3", keyword: "#ffffff", typ: "#d6d6d6", fn: "#f0f0f0", variable: "#e0e0e0",
		constant: "#f2b866", str: "#9ed8a4", number: "#f5c08a", operator: "#c9c9c9", attribute: "#d0c4ff"})
	HighContrastDark = build(spec{id: "high-contrast-dark", name: "High Contrast Dark", family: familyContrast,
		base: "#0f1115", raised: "#1b1e24", sunken: "#07080a", overlay: "#20242b",
		text: "#ffffff", text2: "#eceff4", text3: "#d2d6dc",
		ok: "#8ee69b", warn: "#ffd27a", err: "#ff9a92", info: "#a6c8ff",
		comment: "#c8ccd2", keyword: "#ffffff", typ: "#b8e3ff", fn: "#ffffff", variable: "#eceff4",
		constant: "#ffd27a", str: "#a8f0b4", number: "#ffc48f", operator: "#eceff4", attribute: "#d9ccff",
		hairline: 0.24, strong: 0.50})
	HighContrastLight = build(spec{id: "high-contrast-light", name: "High Contrast Light", family: familyContrast, light: true,
		base: "#ffffff", raised: "#f1f1f1", sunken: "#e7e7e7", overlay: "#ffffff",
		text: "#000000", text2: "#1a1a1a", text3: "#333333",
		ok: "#0b6b1f", warn: "#7a4600", err: "#a3150c", info: "#0b4aa8",
		comment: "#3d3d3d", keyword: "#000000", typ: "#003f73", fn: "#1a1a1a", variable: "#000000",
		constant: "#6b3500", str: "#0b5c1b", number: "#6b3500", operator: "#1a1a1a", attribute: "#4b2a8a",
		hairline: 0.30, strong: 0.60})
)

func catppuccin(id, name string, light bool, c map[string]string, ansi [16]string) Palette {
	return build(spec{id: id, name: name, family: "Catppuccin", credit: cat, light: light,
		base: c["base"], raised: c["mantle"], sunken: c["crust"], overlay: c["surface0"],
		text: c["text"], text2: c["subtext1"], text3: c["subtext0"],
		ok: c["green"], warn: c["yellow"], err: c["red"], info: c["sky"],
		comment: c["overlay2"], keyword: c["mauve"], typ: c["yellow"], fn: c["blue"], variable: c["text"],
		constant: c["peach"], str: c["green"], number: c["peach"], operator: c["sky"], attribute: c["lavender"],
		accent: c["mauve"], ansi: ansi})
}

// Catppuccin, from catppuccin/palette palette.json: colours and the terminal colours as published.
var (
	CatppuccinMocha = catppuccin("catppuccin-mocha", "Catppuccin Mocha", false, map[string]string{
		"base": "#1e1e2e", "mantle": "#181825", "crust": "#11111b", "surface0": "#313244", "text": "#cdd6f4",
		"subtext1": "#bac2de", "subtext0": "#a6adc8", "overlay2": "#9399b2", "green": "#a6e3a1", "yellow": "#f9e2af",
		"red": "#f38ba8", "sky": "#89dceb", "mauve": "#cba6f7", "blue": "#89b4fa", "peach": "#fab387", "lavender": "#b4befe"},
		[16]string{"#45475a", "#f38ba8", "#a6e3a1", "#f9e2af", "#89b4fa", "#f5c2e7", "#94e2d5", "#a6adc8",
			"#585b70", "#f37799", "#89d88b", "#ebd391", "#74a8fc", "#f2aede", "#6bd7ca", "#bac2de"})
	CatppuccinMacchiato = catppuccin("catppuccin-macchiato", "Catppuccin Macchiato", false, map[string]string{
		"base": "#24273a", "mantle": "#1e2030", "crust": "#181926", "surface0": "#363a4f", "text": "#cad3f5",
		"subtext1": "#b8c0e0", "subtext0": "#a5adcb", "overlay2": "#939ab7", "green": "#a6da95", "yellow": "#eed49f",
		"red": "#ed8796", "sky": "#91d7e3", "mauve": "#c6a0f6", "blue": "#8aadf4", "peach": "#f5a97f", "lavender": "#b7bdf8"},
		[16]string{"#494d64", "#ed8796", "#a6da95", "#eed49f", "#8aadf4", "#f5bde6", "#8bd5ca", "#a5adcb",
			"#5b6078", "#ec7486", "#8ccf7f", "#e1c682", "#78a1f6", "#f2a9dd", "#63cbc0", "#b8c0e0"})
	CatppuccinFrappe = catppuccin("catppuccin-frappe", "Catppuccin Frappé", false, map[string]string{
		"base": "#303446", "mantle": "#292c3c", "crust": "#232634", "surface0": "#414559", "text": "#c6d0f5",
		"subtext1": "#b5bfe2", "subtext0": "#a5adce", "overlay2": "#949cbb", "green": "#a6d189", "yellow": "#e5c890",
		"red": "#e78284", "sky": "#99d1db", "mauve": "#ca9ee6", "blue": "#8caaee", "peach": "#ef9f76", "lavender": "#babbf1"},
		[16]string{"#51576d", "#e78284", "#a6d189", "#e5c890", "#8caaee", "#f4b8e4", "#81c8be", "#a5adce",
			"#626880", "#e67172", "#8ec772", "#d9ba73", "#7b9ef0", "#f2a4db", "#5abfb5", "#b5bfe2"})
	CatppuccinLatte = catppuccin("catppuccin-latte", "Catppuccin Latte", true, map[string]string{
		"base": "#eff1f5", "mantle": "#e6e9ef", "crust": "#dce0e8", "surface0": "#ccd0da", "text": "#4c4f69",
		"subtext1": "#5c5f77", "subtext0": "#6c6f85", "overlay2": "#7c7f93", "green": "#40a02b", "yellow": "#df8e1d",
		"red": "#d20f39", "sky": "#04a5e5", "mauve": "#8839ef", "blue": "#1e66f5", "peach": "#fe640b", "lavender": "#7287fd"},
		[16]string{"#5c5f77", "#d20f39", "#40a02b", "#df8e1d", "#1e66f5", "#ea76cb", "#179299", "#acb0be",
			"#6c6f85", "#de293e", "#49af3d", "#eea02d", "#456eff", "#fe85d8", "#2d9fa8", "#bcc0cc"})
)

func rosePineTheme(id, name string, light bool, c map[string]string, sunken string) Palette {
	return build(spec{id: id, name: name, family: "Rosé Pine", credit: rosePine, light: light,
		base: c["base"], raised: c["surface"], sunken: sunken, overlay: c["overlay"],
		text: c["text"], text2: c["subtle"], text3: c["muted"],
		ok: c["foam"], warn: c["gold"], err: c["love"], info: c["iris"],
		comment: c["muted"], keyword: c["pine"], typ: c["foam"], fn: c["rose"], variable: c["text"],
		constant: c["gold"], str: c["gold"], number: c["gold"], operator: c["subtle"], attribute: c["iris"],
		accent: c["rose"], ansi: [16]string{c["overlay"], c["love"], c["pine"], c["gold"], c["foam"], c["iris"], c["rose"], c["text"],
			c["muted"], c["love"], c["pine"], c["gold"], c["foam"], c["iris"], c["rose"], c["text"]}})
}

// Rosé Pine, from rose-pine/palette palette.json; the terminal follows its ports' mapping.
var (
	RosePine = rosePineTheme("rose-pine", "Rosé Pine", false, map[string]string{"base": "#191724", "surface": "#1f1d2e",
		"overlay": "#26233a", "muted": "#6e6a86", "subtle": "#908caa", "text": "#e0def4", "love": "#eb6f92", "gold": "#f6c177",
		"rose": "#ebbcba", "pine": "#31748f", "foam": "#9ccfd8", "iris": "#c4a7e7"}, "#13111c")
	RosePineMoon = rosePineTheme("rose-pine-moon", "Rosé Pine Moon", false, map[string]string{"base": "#232136", "surface": "#2a273f",
		"overlay": "#393552", "muted": "#6e6a86", "subtle": "#908caa", "text": "#e0def4", "love": "#eb6f92", "gold": "#f6c177",
		"rose": "#ea9a97", "pine": "#3e8fb0", "foam": "#9ccfd8", "iris": "#c4a7e7"}, "#1c1a2c")
	RosePineDawn = rosePineTheme("rose-pine-dawn", "Rosé Pine Dawn", true, map[string]string{"base": "#faf4ed", "surface": "#fffaf3",
		"overlay": "#f2e9e1", "muted": "#9893a5", "subtle": "#797593", "text": "#464261", "love": "#b4637a", "gold": "#ea9d34",
		"rose": "#d7827e", "pine": "#286983", "foam": "#56949f", "iris": "#907aa9"}, "#f2e9de")
)

func tokyoNight(id, name, bg, bgDark, bgDark1 string) Palette {
	return build(spec{id: id, name: name, family: "Tokyo Night", credit: tokyo,
		base: bg, raised: bgDark, sunken: bgDark1, overlay: "#292e42",
		text: "#c0caf5", text2: "#a9b1d6", text3: "#737aa2",
		ok: "#9ece6a", warn: "#e0af68", err: "#f7768e", info: "#7dcfff",
		comment: "#565f89", keyword: "#bb9af7", typ: "#2ac3de", fn: "#7aa2f7", variable: "#c0caf5",
		constant: "#ff9e64", str: "#9ece6a", number: "#ff9e64", operator: "#89ddff", attribute: "#73daca",
		accent: "#7aa2f7", ansi: [16]string{"#414868", "#f7768e", "#9ece6a", "#e0af68", "#7aa2f7", "#bb9af7", "#7dcfff", "#a9b1d6",
			"#414868", "#f7768e", "#9ece6a", "#e0af68", "#7aa2f7", "#bb9af7", "#7dcfff", "#c0caf5"}})
}

// Tokyo Night, from folke/tokyonight.nvim colors/storm.lua and night.lua.
var (
	TokyoNight      = tokyoNight("tokyo-night", "Tokyo Night", "#1a1b26", "#16161e", "#0c0e14")
	TokyoNightStorm = tokyoNight("tokyo-night-storm", "Tokyo Night Storm", "#24283b", "#1f2335", "#1b1e2d")
)

// Kanagawa, from rebelot/kanagawa.nvim colors.lua and themes.lua (roles and terminal colours).
var (
	KanagawaWave = build(spec{id: "kanagawa-wave", name: "Kanagawa Wave", family: "Kanagawa", credit: kanagawa,
		base: "#1F1F28", raised: "#2A2A37", sunken: "#181820", overlay: "#2A2A37",
		text: "#DCD7BA", text2: "#C8C093", text3: "#727169",
		ok: "#98BB6C", warn: "#FF9E3B", err: "#E82424", info: "#7FB4CA",
		comment: "#727169", keyword: "#957FB8", typ: "#7AA89F", fn: "#7E9CD8", variable: "#DCD7BA",
		constant: "#FFA066", str: "#98BB6C", number: "#D27E99", operator: "#C0A36E", attribute: "#E6C384",
		accent: "#7E9CD8", ansi: [16]string{"#16161D", "#C34043", "#76946A", "#C0A36E", "#7E9CD8", "#957FB8", "#6A9589", "#C8C093",
			"#727169", "#E82424", "#98BB6C", "#E6C384", "#7FB4CA", "#938AA9", "#7AA89F", "#DCD7BA"}})
	KanagawaDragon = build(spec{id: "kanagawa-dragon", name: "Kanagawa Dragon", family: "Kanagawa", credit: kanagawa,
		base: "#181616", raised: "#282727", sunken: "#12120f", overlay: "#282727",
		text: "#c5c9c5", text2: "#C8C093", text3: "#a6a69c",
		ok: "#87a987", warn: "#c4b28a", err: "#c4746e", info: "#8ba4b0",
		comment: "#737c73", keyword: "#8992a7", typ: "#8ea4a2", fn: "#8ba4b0", variable: "#c5c9c5",
		constant: "#b6927b", str: "#8a9a7b", number: "#a292a3", operator: "#c4746e", attribute: "#c4b28a",
		accent: "#8ba4b0", ansi: [16]string{"#0d0c0c", "#c4746e", "#8a9a7b", "#c4b28a", "#8ba4b0", "#a292a3", "#8ea4a2", "#C8C093",
			"#a6a69c", "#E46876", "#87a987", "#E6C384", "#7FB4CA", "#938AA9", "#7AA89F", "#c5c9c5"}})
	KanagawaLotus = build(spec{id: "kanagawa-lotus", name: "Kanagawa Lotus", family: "Kanagawa", credit: kanagawa, light: true,
		base: "#f2ecbc", raised: "#e7dba0", sunken: "#dcd5ac", overlay: "#e5ddb0",
		text: "#545464", text2: "#43436c", text3: "#716e61",
		ok: "#6f894e", warn: "#cc6d00", err: "#c84053", info: "#5a7785",
		comment: "#8a8980", keyword: "#624c83", typ: "#597b75", fn: "#4d699b", variable: "#545464",
		constant: "#cc6d00", str: "#6f894e", number: "#b35b79", operator: "#836f4a", attribute: "#77713f",
		accent: "#4d699b", ansi: [16]string{"#1F1F28", "#c84053", "#6f894e", "#77713f", "#4d699b", "#b35b79", "#597b75", "#545464",
			"#8a8980", "#d7474b", "#6e915f", "#836f4a", "#6693bf", "#624c83", "#5e857a", "#43436c"}})
)

// Gruvbox Material (dark, medium), Everforest (dark, medium), Nord, Oxocarbon and Carbonfox, from
// their authors' palette files.
var (
	GruvboxMaterial = build(spec{id: "gruvbox-material", name: "Gruvbox Material", family: "Gruvbox Material", credit: gruvMat,
		base: "#282828", raised: "#32302f", sunken: "#1b1b1b", overlay: "#45403d",
		text: "#d4be98", text2: "#a89984", text3: "#928374",
		ok: "#a9b665", warn: "#d8a657", err: "#ea6962", info: "#7daea3",
		comment: "#928374", keyword: "#ea6962", typ: "#d8a657", fn: "#a9b665", variable: "#d4be98",
		constant: "#d3869b", str: "#89b482", number: "#d3869b", operator: "#e78a4e", attribute: "#7daea3",
		accent: "#e78a4e", ansi: [16]string{"#45403d", "#ea6962", "#a9b665", "#d8a657", "#7daea3", "#d3869b", "#89b482", "#d4be98",
			"#928374", "#ea6962", "#a9b665", "#d8a657", "#7daea3", "#d3869b", "#89b482", "#ddc7a1"}})
	Everforest = build(spec{id: "everforest", name: "Everforest", family: "Everforest", credit: everforest,
		base: "#2d353b", raised: "#343f44", sunken: "#232a2e", overlay: "#3d484d",
		text: "#d3c6aa", text2: "#9da9a0", text3: "#859289",
		ok: "#a7c080", warn: "#dbbc7f", err: "#e67e80", info: "#7fbbb3",
		comment: "#859289", keyword: "#e67e80", typ: "#dbbc7f", fn: "#a7c080", variable: "#d3c6aa",
		constant: "#d699b6", str: "#83c092", number: "#d699b6", operator: "#e69875", attribute: "#7fbbb3",
		accent: "#a7c080", ansi: [16]string{"#475258", "#e67e80", "#a7c080", "#dbbc7f", "#7fbbb3", "#d699b6", "#83c092", "#d3c6aa",
			"#859289", "#e67e80", "#a7c080", "#dbbc7f", "#7fbbb3", "#d699b6", "#83c092", "#d3c6aa"}})
	Nord = build(spec{id: "nord", name: "Nord", family: "Nord", credit: nord,
		base: "#2e3440", raised: "#3b4252", sunken: "#272c36", overlay: "#434c5e",
		text: "#eceff4", text2: "#d8dee9", text3: "#a1aabb",
		ok: "#a3be8c", warn: "#ebcb8b", err: "#bf616a", info: "#88c0d0",
		comment: "#7b88a1", keyword: "#81a1c1", typ: "#8fbcbb", fn: "#88c0d0", variable: "#d8dee9",
		constant: "#b48ead", str: "#a3be8c", number: "#b48ead", operator: "#81a1c1", attribute: "#8fbcbb",
		accent: "#88c0d0", ansi: [16]string{"#3b4252", "#bf616a", "#a3be8c", "#ebcb8b", "#81a1c1", "#b48ead", "#88c0d0", "#e5e9f0",
			"#4c566a", "#bf616a", "#a3be8c", "#ebcb8b", "#81a1c1", "#b48ead", "#8fbcbb", "#eceff4"}})
	Oxocarbon = build(spec{id: "oxocarbon", name: "Oxocarbon", family: "Oxocarbon", credit: oxocarbon,
		base: "#161616", raised: "#2a2a2a", sunken: "#131313", overlay: "#393939",
		text: "#f3f3f3", text2: "#d4d4d4", text3: "#a8a8a8",
		ok: "#42be65", warn: "#ff7eb6", err: "#ee5396", info: "#33b1ff",
		comment: "#6f6f6f", keyword: "#78a9ff", typ: "#3ddbd9", fn: "#ff7eb6", variable: "#d4d4d4",
		constant: "#82cfff", str: "#be95ff", number: "#82cfff", operator: "#78a9ff", attribute: "#08bdba",
		accent: "#78a9ff", ansi: [16]string{"#2a2a2a", "#33b1ff", "#be95ff", "#42be65", "#78a9ff", "#82cfff", "#3ddbd9", "#d4d4d4",
			"#525252", "#33b1ff", "#be95ff", "#42be65", "#78a9ff", "#82cfff", "#08bdba", "#ffffff"}})
	Carbonfox = build(spec{id: "carbonfox", name: "Carbonfox", family: "Nightfox", credit: nightfox,
		base: "#161616", raised: "#252525", sunken: "#0c0c0c", overlay: "#2a2a2a",
		text: "#f2f4f8", text2: "#b6b8bb", text3: "#8c8d8f",
		ok: "#25be6a", warn: "#08bdba", err: "#ee5396", info: "#78a9ff",
		comment: "#6e6f70", keyword: "#be95ff", typ: "#08bdba", fn: "#33b1ff", variable: "#f2f4f8",
		constant: "#3ddbd9", str: "#25be6a", number: "#3ddbd9", operator: "#b6b8bb", attribute: "#ff7eb6",
		accent: "#33b1ff", ansi: [16]string{"#282828", "#ee5396", "#25be6a", "#08bdba", "#78a9ff", "#be95ff", "#33b1ff", "#dfdfe0",
			"#484848", "#f16da6", "#46c880", "#2dc7c4", "#8cb6ff", "#c8a5ff", "#52bdff", "#e4e4e5"}})
)

// Dracula, from dracula/spec dracula-spec.md; the surfaces besides the background are its own for VS
// Code (dracula/visual-studio-code src/dracula.yml).
var Dracula = build(spec{id: "dracula", name: "Dracula", family: "Dracula", credit: dracula,
	base: "#282A36", raised: "#21222C", sunken: "#191A21", overlay: "#343746",
	text: "#F8F8F2", text2: "#C5C6C8", text3: "#6272A4",
	ok: "#50FA7B", warn: "#FFB86C", err: "#FF5555", info: "#8BE9FD",
	comment: "#6272A4", keyword: "#FF79C6", typ: "#8BE9FD", fn: "#50FA7B", variable: "#F8F8F2",
	constant: "#BD93F9", str: "#F1FA8C", number: "#BD93F9", operator: "#FF79C6", attribute: "#50FA7B",
	accent: "#BD93F9", ansi: [16]string{"#21222C", "#FF5555", "#50FA7B", "#F1FA8C", "#BD93F9", "#FF79C6", "#8BE9FD", "#F8F8F2",
		"#6272A4", "#FF6E6E", "#69FF94", "#FFFFA5", "#D6ACFF", "#FF92DF", "#A4FFFF", "#FFFFFF"}})

// solarizedTheme is one of the two sides of Solarized: the tones run from the background, and the
// accents are the same on both.
func solarizedTheme(id, name string, light bool, base, raised, sunken, overlay, text, text2, text3 string) Palette {
	return build(spec{id: id, name: name, family: "Solarized", credit: solarized, light: light,
		base: base, raised: raised, sunken: sunken, overlay: overlay,
		text: text, text2: text2, text3: text3,
		ok: "#859900", warn: "#b58900", err: "#dc322f", info: "#268bd2",
		comment: text3, keyword: "#859900", typ: "#b58900", fn: "#268bd2", variable: text,
		constant: "#cb4b16", str: "#2aa198", number: "#d33682", operator: "#859900", attribute: "#6c71c4",
		// The terminal's colours as published, but for bright black, which is the background of the dark
		// side: what a shell writes in it, a comment or a suggestion, would not be seen.
		accent: "#268bd2", ansi: [16]string{"#073642", "#dc322f", "#859900", "#b58900", "#268bd2", "#d33682", "#2aa198", "#eee8d5",
			"#586e75", "#cb4b16", "#586e75", "#657b83", "#839496", "#6c71c4", "#93a1a1", "#fdf6e3"}})
}

// Solarized, from altercation/solarized README.md; the surfaces it does not name are those of its VS
// Code themes.
var (
	SolarizedDark = solarizedTheme("solarized-dark", "Solarized Dark", false,
		"#002b36", "#073642", "#00212b", "#073642", "#93a1a1", "#839496", "#586e75")
	SolarizedLight = solarizedTheme("solarized-light", "Solarized Light", true,
		"#fdf6e3", "#eee8d5", "#f5edd8", "#eee8d5", "#586e75", "#657b83", "#93a1a1")
)

// AyuMirage, from ayu-theme/ayu-colors themes/mirage.yaml, with the values ayu-theme/vscode-ayu works
// out from it; its translucent text laid over its background, a little stronger.
var AyuMirage = build(spec{id: "ayu-mirage", name: "Ayu Mirage", family: "Ayu", credit: ayu,
	base: "#242936", raised: "#1f2430", sunken: "#181c26", overlay: "#282e3b",
	text: "#d7d4cb", text2: "#9fabc1", text3: "#737d8f",
	ok: "#87d96c", warn: "#ffcc66", err: "#ff6666", info: "#73d0ff",
	comment: "#6e7c8f", keyword: "#ffa659", typ: "#73d0ff", fn: "#ffcd66", variable: "#d7d4cb",
	constant: "#dfbfff", str: "#d5ff80", number: "#dfbfff", operator: "#f29e74", attribute: "#d9be98",
	accent: "#ffcc66", ansi: [16]string{"#171b24", "#f28273", "#87d96c", "#fcca60", "#6acdff", "#ddbbff", "#93e2c8", "#c7c7c7",
		"#686868", "#f28779", "#d5ff80", "#ffcd66", "#73d0ff", "#dfbfff", "#95e6cb", "#ffffff"}})
