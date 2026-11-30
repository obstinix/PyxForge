package shell

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/obstinix/PyxForge/docs/terminal"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/termview"
)

// TestPromptPreset (owner review F13): Install Prompt Preset asks first; Cancel writes nothing;
// Install writes the shipped preset to Starship's configuration file and nothing else.
func TestPromptPreset(t *testing.T) {
	s, _ := newTestShell(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "conf", "starship.toml")
	t.Setenv("STARSHIP_CONFIG", path)

	s.installPromptPreset()
	if b := findDialogButton(s.win.Canvas().Overlays().Top(), "Cancel"); b == nil {
		t.Fatal("no question before writing")
	} else {
		test.Tap(b)
	}
	if _, err := os.Stat(path); err == nil {
		t.Fatal("Cancel wrote the file")
	}
	s.installPromptPreset()
	test.Tap(findDialogButton(s.win.Canvas().Overlays().Top(), "Install"))
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, terminal.StarshipPreset) {
		t.Fatalf("the preset was not written as shipped: %v", err)
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Errorf("%d files written, want the one", len(entries))
	}
}

// TestTerminalLook (owner review F13): the cursor's shape and blink and bold-as-bright come from
// Settings > Terminal and apply to the open view at once; Ctrl+` shows and hides the terminal.
func TestTerminalLook(t *testing.T) {
	s, _, q := newEditorShell(t)
	s.win.Resize(fyne.NewSize(1440, 900))
	v := s.term.view
	if v.CursorShape != termview.CursorBeam || !v.Blink || v.BoldBright {
		t.Errorf("defaults: shape %v, blink %v, bold bright %v", v.CursorShape, v.Blink, v.BoldBright)
	}
	s.openSettingsAt("terminal")
	rows := s.settingsUI.rows
	rows[prefTermCursor].Control.(*kit.Dropdown).SetSelected("Block")
	test.Tap(rows[prefTermBlink].Control.(*kit.Switch))
	test.Tap(rows[prefTermBoldBright].Control.(*kit.Switch))
	if v.CursorShape != termview.CursorBlock || v.Blink || !v.BoldBright {
		t.Errorf("after Settings: shape %v, blink %v, bold bright %v", v.CursorShape, v.Blink, v.BoldBright)
	}
	s.closeSettings()

	s.Commands().Run("terminal.toggle")
	drainQueue(q)
	if !s.bench.dockOn || s.areas[areaBottom].active != s.panels["terminal"] {
		t.Fatal("Ctrl+` did not show the terminal")
	}
	s.win.Canvas().Focus(v)
	s.Commands().Run("terminal.toggle")
	if s.bench.dockOn {
		t.Error("Ctrl+` on the focused terminal did not hide it")
	}
}
