// Package shipdocs lists the documents that ship with PyxForge, which Help opens offline. The
// packages put them in a docs folder beside the program, the Linux package in
// /usr/share/pyxforge/docs.
package shipdocs

// Doc is one shipped document.
type Doc struct {
	Title string // as Help lists it
	Name  string // its file name in the packages
	Repo  string // its path in the repository, slash-separated
}

// List is every shipped document, in the order Help shows them.
var List = []Doc{
	{"Keyboard shortcuts", "KEYMAP.md", "docs/KEYMAP.md"},
	{"Project file: pyxforge.toml", "pyxforge-toml.md", "docs/pyxforge-toml.md"},
	{"Installing and updating", "INSTALL.md", "docs/INSTALL.md"},
	{"Accessibility", "ACCESSIBILITY.md", "docs/ACCESSIBILITY.md"},
	{"Changelog", "CHANGELOG.md", "CHANGELOG.md"},
}
