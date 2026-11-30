package shell

import (
	"testing"

	"fyne.io/fyne/v2/test"

	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// TestAccentChoices (owner review, 2026-11-30): a preset chosen in Appearance applies at once and
// is kept across a restart; a custom colour too; a Crimson saved before the presets, when every
// install saved it, becomes the theme's own accent, which leaves PyxForge's themes as they were
// and gives a community theme its own colour back; a colour that is not one is refused.
func TestAccentChoices(t *testing.T) {
	a := test.NewTempApp(t)
	p := a.Preferences()
	p.SetString(prefPalette, theme.Nord.ID)
	p.SetString(prefAccent, theme.Crimson.ID) // what Phase 9 and before saved for everyone
	s := NewWithOptions(a, t.TempDir(), Options{})
	noToastExpiry(s)
	if s.Selection().AccentID != theme.ThemeAccent.ID || theme.Current().Accent != theme.Nord.Fixed.Dark {
		t.Errorf("the old default Crimson on Nord resolved to %q", s.Selection().AccentID)
	}

	s.setAccent("azure")
	if theme.Current().AccentName != "Azure" || p.String(prefAccent) != "azure" {
		t.Errorf("Azure is not in force or saved: %q", theme.Current().AccentName)
	}
	again := NewWithOptions(a, t.TempDir(), Options{})
	noToastExpiry(again)
	if again.Selection().AccentID != "azure" {
		t.Errorf("after a restart the accent is %q", again.Selection().AccentID)
	}

	s.openSettingsAt("appearance")
	var entry *dialogEntry
	for _, o := range test.LaidOutObjects(s.settingsUI.scroll.Content) {
		if e, ok := o.(*dialogEntry); ok && e.PlaceHolder == "#4a8fe0" {
			entry = e
		}
	}
	if entry == nil {
		t.Fatal("no custom colour field in Appearance")
	}
	entry.SetText("not a colour")
	entry.OnSubmitted(entry.Text)
	if s.Selection().AccentID == theme.CustomAccentID {
		t.Error("a bad colour was taken")
	}
	entry.SetText("#d08040")
	entry.OnSubmitted(entry.Text)
	if s.Selection().AccentID != theme.CustomAccentID || p.String(prefAccentCustom) != "#d08040" {
		t.Errorf("the custom colour was not applied and saved: %q %q", s.Selection().AccentID, p.String(prefAccentCustom))
	}
	s.closeSettings()
	theme.SetCustomAccent(theme.Crimson.Dark.Primary) // another start reads it back
	again = NewWithOptions(a, t.TempDir(), Options{})
	noToastExpiry(again)
	if hexOf(theme.CustomAccent()) != "#d08040" || again.Selection().AccentID != theme.CustomAccentID {
		t.Errorf("after a restart the custom colour is %s", hexOf(theme.CustomAccent()))
	}
}
