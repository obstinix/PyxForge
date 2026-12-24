package shell

import (
	"fyne.io/fyne/v2"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// Selection is the current appearance choice.
func (s *Shell) Selection() theme.Selection { return s.sel }

// SetSelection applies, persists and announces a new appearance.
func (s *Shell) SetSelection(sel theme.Selection) {
	s.previewFrom = nil
	s.applySelection(sel, true)
}

// applySelection puts a theme in force; with keep it is saved, else it is a preview.
func (s *Shell) applySelection(sel theme.Selection, keep bool) {
	if keep {
		p := s.app.Preferences()
		p.SetString(prefPalette, sel.PaletteID)
		p.SetString(prefAccent, sel.AccentID)
	}
	if sel == s.sel {
		return
	}
	s.sel = sel
	s.app.Settings().SetTheme(theme.NewFyne(sel))
	s.term.syncTheme()
	s.appearanceChanged()
	s.statusTheme.SetText(s.themeLabel())
	s.content.Refresh()
	s.logf("Appearance: %s", s.themeLabel())
}

func (s *Shell) onAppearance(f func()) { s.settingsHooks = append(s.settingsHooks, f) }

// onWindowAppearance is onAppearance for what lives as long as the window (the backdrop, the
// Welcome page): closing Settings drops its hooks, and must not drop these.
func (s *Shell) onWindowAppearance(f func()) { s.windowHooks = append(s.windowHooks, f) }

// appearanceChanged runs the hooks after a theme, font or material change.
func (s *Shell) appearanceChanged() {
	s.markStale()
	for _, f := range s.windowHooks {
		f()
	}
	for _, f := range s.settingsHooks {
		f()
	}
}

// ApplyAppearance gives the app the user's theme and returns its tokens, so what is drawn
// before the main window (the start-up screen) already looks like it.
func ApplyAppearance(a fyne.App) theme.Tokens {
	LoadFonts(a.Preferences())
	a.Settings().SetTheme(theme.NewFyne(loadSelection(a.Preferences())))
	return theme.Current()
}

// ReduceMotion reports whether the user turned animations off in Settings.
func ReduceMotion(a fyne.App) bool { return a.Preferences().Bool(PrefReduceMotion) }

// ASCIIArt reports whether pictures made of characters are shown (Settings > Appearance).
func ASCIIArt(a fyne.App) bool { return a.Preferences().BoolWithFallback(prefASCIIArt, true) }

// settleTheme gives an install that never chose a theme the one it keeps: a new one theme.Default, one
// that an older PyxForge has run in what it had there, the system's light or dark. It is saved, for
// after the first start the two cannot be told apart.
func settleTheme(p fyne.Preferences) {
	if p.String(prefPalette) != "" {
		return
	}
	id := theme.Default.PaletteID
	if usedBefore(p) {
		id = theme.SystemID
	}
	p.SetString(prefPalette, id)
}

// usedBefore reports whether PyxForge has saved anything here: every start saves whether the ribbon
// shows names, and the first keeps what the setup guide and the open folders were.
func usedBefore(p fyne.Preferences) bool {
	return p.BoolWithFallback(prefRibbonLabels, true) == p.BoolWithFallback(prefRibbonLabels, false) ||
		p.Bool(prefSetupDone) || len(p.StringList(prefRecentFolders)) > 0 || p.String(prefAccent) != ""
}

func loadSelection(p fyne.Preferences) theme.Selection {
	settleTheme(p)
	p.RemoveValue("appearance.glass") // the retired glass setting
	if c, ok := parseHex(p.String(prefAccentCustom)); ok {
		theme.SetCustomAccent(c)
	}
	accent := p.StringWithFallback(prefAccent, theme.Default.AccentID)
	// Before the accent presets (2026-11-30) Crimson was saved for everyone and community themes
	// ignored it: it becomes the theme's own accent, which is Crimson on PyxForge's themes, so
	// no theme changes colour. A choice made since is kept.
	if accent == theme.Crimson.ID && !p.Bool(prefAccentChosen) {
		accent = theme.ThemeAccent.ID
	}
	return theme.Selection{
		PaletteID: p.StringWithFallback(prefPalette, theme.Default.PaletteID),
		AccentID:  accent,
	}
}

func (s *Shell) themeLabel() string {
	t := theme.Current()
	name := t.Name
	if s.sel.PaletteID == theme.SystemID {
		name = "System (" + t.Name + ")"
	}
	if t.AccentName == t.Name { // the theme's own
		return name
	}
	return name + " · " + t.AccentName
}
