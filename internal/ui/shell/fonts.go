package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// Fonts (owner review F11): the interface's, the editor's and the terminal's typefaces, and
// the editor's line height, chosen in Settings › Appearance › Fonts and applied at once.
const (
	prefUIFont         = "type.uiFont"
	prefEditorFont     = "type.editorFont"
	prefTerminalFont   = "type.terminalFont"
	prefEditorLineHigh = "type.editorLineHeight"
)

// fontDirs are where fonts beyond the bundled ones are found: "fonts" beside the program, and
// "fonts" in PyxForge's configuration folder, where a user can drop a TTF.
func fontDirs() []string {
	var dirs []string
	if exe, err := os.Executable(); err == nil {
		dirs = append(dirs, filepath.Join(filepath.Dir(exe), "fonts"))
	}
	if cfg, err := os.UserConfigDir(); err == nil {
		dirs = append(dirs, filepath.Join(cfg, "PyxForge", "fonts"))
	}
	return dirs
}

var fontsLoaded bool

// LoadFonts reads the font folders once and puts the user's chosen typefaces in force; it runs
// before the first theme is set (ApplyAppearance).
func LoadFonts(p fyne.Preferences) {
	if !fontsLoaded {
		fontsLoaded = true
		for _, d := range fontDirs() {
			theme.LoadFontDir(d)
		}
	}
	theme.SetFonts(p.StringWithFallback(prefUIFont, theme.DefaultUIFont),
		p.StringWithFallback(prefEditorFont, theme.DefaultCodeFont),
		p.StringWithFallback(prefTerminalFont, theme.DefaultCodeFont))
}

// editorLineHeight is the editor's line height from the preferences.
func (s *Shell) editorLineHeight() float32 {
	return float32(s.app.Preferences().FloatWithFallback(prefEditorLineHigh, theme.EditorLineHeight))
}

// applyFonts puts the font preferences in force everywhere, without a restart: the theme is
// set again (every widget redraws in the new face), the editors and terminals measure again.
func (s *Shell) applyFonts() {
	LoadFonts(s.app.Preferences())
	s.app.Settings().SetTheme(theme.NewFyne(s.sel))
	lh := s.editorLineHeight()
	if s.nat != nil {
		for _, d := range s.nat.docs {
			d.ed.LineHeight = lh
			d.ed.SetTextSize(s.textSize(prefEditorTextSize))
		}
	}
	if s.term != nil {
		s.term.setTextSize(s.textSize(prefTerminalTextSize))
	}
	for _, f := range s.settingsHooks {
		f()
	}
	s.content.Refresh()
}

// fontPicker is a dropdown of typefaces with a sample under it in the face chosen.
func (s *Shell) fontPicker(pref string, mono bool, def, sample string) fyne.CanvasObject {
	fams := theme.Families(mono)
	var names []string
	byName := map[string]string{}
	current := s.app.Preferences().StringWithFallback(pref, def)
	selected := ""
	for _, f := range fams {
		name := f.Name
		if f.User {
			name += " (fonts folder)"
		}
		names = append(names, name)
		byName[name] = f.ID
		if f.ID == current {
			selected = name
		}
	}
	text := canvas.NewText(sample, theme.Current().Text.Secondary)
	text.TextSize = theme.TextBody
	show := func(id string) {
		if f := theme.FamilyByID(id); f != nil {
			text.FontSource = f.Regular
			text.Color = theme.Current().Text.Secondary
			text.Refresh()
		}
	}
	show(current)
	d := kit.NewDropdown(names, selected, func(name string) {
		id := byName[name]
		s.app.Preferences().SetString(pref, id)
		show(id)
		s.applyFonts()
	})
	return container.NewVBox(d, text)
}

// fontRows are Settings › Appearance › Fonts.
func (m *settingsModal) fontRows(p *settingsPage) []*kit.SettingRow {
	s := m.s
	heights := []string{"1.3", "1.4", "1.5", "1.6", "1.8"}
	lh := kit.NewDropdown(heights, strconv.FormatFloat(float64(s.editorLineHeight()), 'f', 1, 32), func(v string) {
		f, _ := strconv.ParseFloat(v, 64)
		s.app.Preferences().SetFloat(prefEditorLineHigh, f)
		s.applyFonts()
	})
	lh.Label = "Line height"
	return []*kit.SettingRow{
		m.row(p, prefUIFont, "Interface font", "Menus, panels, dialogs and the status bar. Inter by default; a TTF in PyxForge's fonts folder is listed here too.",
			s.fontPicker(prefUIFont, false, theme.DefaultUIFont, "Explorer · Build succeeded · 0 errors"), "typeface", "inter", "geist"),
		m.row(p, prefEditorFont, "Editor font", "The code in the editor. JetBrains Mono by default.",
			s.fontPicker(prefEditorFont, true, theme.DefaultCodeFont, "mov ax, 0x7c00 ; boot"), "typeface", "monospace", "code"),
		m.row(p, prefTerminalFont, "Terminal font", "Text in the terminal; it can differ from the editor's.",
			s.fontPicker(prefTerminalFont, true, theme.DefaultCodeFont, "$ make -j8 && qemu-system-i386"), "typeface", "monospace", "console"),
		m.row(p, prefEditorLineHigh, "Editor line height", fmt.Sprintf("Space between lines of code, as a multiple of the font's size; %.1f by default.", theme.EditorLineHeight),
			lh, "spacing", "leading"),
	}
}
