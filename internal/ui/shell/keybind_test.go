package shell

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"github.com/obstinix/PyxForge/internal/ui/kit"
)

// TestHotkeyRebinding (Phase 13): Settings > Hotkeys gives a command the chord pressed in its
// field; the key runs it, the palette and menus show it, and it is kept across a restart. A key
// another command has moves only after a question. Reset and Reset All give the defaults back.
// Keys outside the keyboard policy are refused; the editor's own breakpoint key is not offered.
func TestHotkeyRebinding(t *testing.T) {
	for _, c := range []struct {
		sc   *desktop.CustomShortcut
		want bool
	}{
		{&desktop.CustomShortcut{KeyName: fyne.KeyK, Modifier: ShellModifier}, true},
		{&desktop.CustomShortcut{KeyName: fyne.KeyB, Modifier: fyne.KeyModifierShortcutDefault}, true},
		{&desktop.CustomShortcut{KeyName: fyne.KeyK, Modifier: fyne.KeyModifierShortcutDefault | fyne.KeyModifierAlt}, false},
		{&desktop.CustomShortcut{KeyName: fyne.KeyC, Modifier: fyne.KeyModifierShortcutDefault}, false},
		{&desktop.CustomShortcut{KeyName: fyne.KeyC, Modifier: ShellModifier}, false},
		{&desktop.CustomShortcut{KeyName: fyne.KeyK}, false},
		{&desktop.CustomShortcut{KeyName: fyne.KeyTab, Modifier: fyne.KeyModifierShortcutDefault}, false},
	} {
		if ok, _ := keyAllowed(c.sc); ok != c.want {
			t.Errorf("%s allowed %v, want %v", shortcutLabel(c.sc), ok, c.want)
		}
	}

	a := test.NewTempApp(t)
	s := NewWithOptions(a, t.TempDir(), Options{})
	noToastExpiry(s)
	free := (*desktop.CustomShortcut)(nil)
	for _, k := range []fyne.KeyName{fyne.KeyY, fyne.KeyU, fyne.KeyQ, fyne.Key0, fyne.Key9} {
		sc := &desktop.CustomShortcut{KeyName: k, Modifier: ShellModifier}
		if s.commandWithKey(sc) == "" {
			free = sc
			break
		}
	}
	if free == nil {
		t.Fatal("no free Ctrl+Shift key to test with")
	}

	s.openSettingsAt("hotkeys")
	var change *kit.Button
	for _, o := range test.LaidOutObjects(s.settingsUI.scroll.Content) {
		if r, ok := o.(*kit.SettingRow); ok && r.Title == "Go to Line…" {
			for _, oo := range test.LaidOutObjects(r) {
				if b, ok := oo.(*kit.Button); ok && b.Text == "Change" {
					change = b
				}
			}
		}
	}
	if change == nil {
		t.Fatal("Go to Line has no Change button")
	}
	test.Tap(change)
	var capture *keyCapture
	for _, o := range test.LaidOutObjects(s.settingsUI.scroll.Content) {
		if c, ok := o.(*keyCapture); ok {
			capture = c
		}
	}
	if capture == nil {
		t.Fatal("Change did not open a key field")
	}
	capture.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyC, Modifier: fyne.KeyModifierShortcutDefault})
	if s.cmdKeys["go.line"] != nil {
		t.Fatal("Ctrl+C was taken")
	}
	capture.TypedShortcut(free)
	if k := s.cmdKeys["go.line"]; k == nil || k.ShortcutName() != free.ShortcutName() || s.chordRuns[free.ShortcutName()] == nil {
		t.Fatal("the new key is not bound")
	}
	if c, _ := s.cmds.Get("go.line"); c.Keys != shortcutLabel(free) {
		t.Errorf("the registry shows %q", c.Keys)
	}
	s.closeSettings()

	again := NewWithOptions(a, t.TempDir(), Options{})
	noToastExpiry(again)
	if k := again.cmdKeys["go.line"]; k == nil || k.ShortcutName() != free.ShortcutName() {
		t.Error("the key was not kept across a restart")
	}

	// Taking Go to File's key asks first; yes moves it.
	ctrlP := s.cmdKeys["go.file"]
	s.askToSetKey("go.line", ctrlP, func() {})
	yes := findDialogButton(s.win.Canvas().Overlays().Top(), "Yes")
	if yes == nil {
		t.Fatal("no question before taking another command's key")
	}
	test.Tap(yes)
	if s.cmdKeys["go.file"] != nil || s.cmdKeys["go.line"].ShortcutName() != ctrlP.ShortcutName() {
		t.Error("the key did not move")
	}
	s.resetKey("go.file")
	if k := s.cmdKeys["go.file"]; k == nil || k.ShortcutName() != ctrlP.ShortcutName() || s.cmdKeys["go.line"] != nil {
		t.Errorf("Reset: Go to File %v, Go to Line %v", s.cmdKeys["go.file"], s.cmdKeys["go.line"])
	}
	s.setKey("go.line", free)
	s.resetAllKeys()
	if s.cmdKeys["go.line"] != nil || len(s.keyOverrides()) != 0 {
		t.Error("Reset All left a change")
	}
	if s.rebindable("debug.toggleBreakpoint") {
		t.Error("the editor's breakpoint key is offered for change")
	}
}
