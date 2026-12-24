package theme

// More of PyxForge's own themes. Pyxis and Engraving are the two sides of its website: bone on black,
// and ink on bone paper, with one crimson. VGA and Phosphor remember older screens.

const familyHouse = "PyxForge"

var (
	// Pyxis is what a new install starts in: the website's black, bone, ash, crimson and maroon.
	Pyxis = build(spec{id: "pyxis", name: "Pyxis", family: familyHouse,
		base: "#000000", raised: "#241518", sunken: "#0f080a", overlay: "#1d1215",
		text: "#e9e1d3", text2: "#bdb5a8", text3: "#8d867b",
		ok: "#9fb08e", warn: "#dfa254", err: "#f2705f", info: "#a4c4f4",
		comment: "#8d867b", keyword: "#ec5f74", typ: "#e6d3b1", fn: "#f3ecdf", variable: "#d8d0c3",
		constant: "#ffdcbf", str: "#9fb08e", number: "#f6bb84", operator: "#bdb5a8", attribute: "#c0bbb3",
		accent: "#ec5f74", ansi: [16]string{"#2b2723", "#d9566a", "#8fa27d", "#d19a56", "#7f9fce", "#a690d8", "#6fb8a8", "#cfc6b8",
			"#6f685f", "#ec5f74", "#a9bb97", "#eebb7e", "#a4c4f4", "#c4b2ee", "#8fd3c4", "#f3ecdf"}})
	// Engraving is its light counterpart: ink on bone paper, and maroon where Pyxis has crimson.
	Engraving = build(spec{id: "engraving", name: "Engraving", family: familyHouse, light: true,
		base: "#e9e1d3", raised: "#f4eee2", sunken: "#ddd3c2", overlay: "#f6f1e7",
		text: "#17120f", text2: "#443b33", text3: "#655a4e",
		ok: "#3f5a33", warn: "#7a4a12", err: "#a11d2c", info: "#2c4a78",
		comment: "#6a5f53", keyword: "#7a2734", typ: "#3f3a2c", fn: "#17120f", variable: "#3a322b",
		constant: "#7d3f1c", str: "#4a5a2c", number: "#7d3f1c", operator: "#443b33", attribute: "#5a4630",
		accent: "#9c2a3c", ansi: [16]string{"#17120f", "#9c2230", "#48602f", "#7a5312", "#2f4f80", "#6a3f7a", "#26605c", "#6f6558",
			"#5a5046", "#b5303f", "#587338", "#8f641c", "#3c619a", "#7f4f91", "#33736e", "#3a322b"}})
	// VGA has the sixteen colours of a PC's text screen, calmed: grey, white and yellow on blue.
	VGA = build(spec{id: "vga", name: "VGA", family: familyHouse,
		base: "#0d1445", raised: "#1a2360", sunken: "#080d30", overlay: "#1b2566",
		text: "#d6d6dc", text2: "#b7bcd6", text3: "#939bc4",
		ok: "#7fd48a", warn: "#e8c35a", err: "#ff8b86", info: "#7ad3dc",
		comment: "#939bc4", keyword: "#ffffff", typ: "#74d4d4", fn: "#f0dc78", variable: "#d6d6dc",
		constant: "#f29a94", str: "#8ad895", number: "#e5a0dc", operator: "#b7bcd6", attribute: "#a3b0f2",
		accent: "#f0d25a", ansi: [16]string{"#2a3168", "#d9706c", "#5cbd72", "#c99a55", "#6f86e0", "#c07cc4", "#52bcbc", "#bfc2cf",
			"#7a82b0", "#ff9a94", "#93e39c", "#f5e58a", "#a0b0f8", "#eaa8e4", "#93e8e8", "#ffffff"}})
	// Phosphor is a green tube, without scan lines and without a glow over the text.
	Phosphor = build(spec{id: "phosphor", name: "Phosphor", family: familyHouse,
		base: "#07120a", raised: "#102217", sunken: "#030a05", overlay: "#13271a",
		text: "#b4eabb", text2: "#8cc997", text3: "#6da879",
		ok: "#7ee08f", warn: "#dcc566", err: "#f08d72", info: "#7fd3c0",
		comment: "#6da879", keyword: "#e0ffe4", typ: "#9fe6c2", fn: "#c8f7a8", variable: "#b4eabb",
		constant: "#dcf08a", str: "#7fd9a6", number: "#dcf08a", operator: "#8cc997", attribute: "#9cdcc9",
		accent: "#6fe08a", ansi: [16]string{"#1f3a28", "#e0826a", "#62d47c", "#cdbf5c", "#69b7b0", "#b3c07c", "#6fd6b4", "#a5d8ae",
			"#5f9a6c", "#f2a088", "#8bec9e", "#e6da7e", "#8fd6cf", "#cdd99a", "#97ecd0", "#e0ffe4"}})
)
