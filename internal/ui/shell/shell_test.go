package shell

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"github.com/obstinix/PyxForge/internal/managed"
	"github.com/obstinix/PyxForge/internal/toolchain"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

func newTestShell(t *testing.T) (*Shell, string) {
	t.Helper()
	a := test.NewTempApp(t)
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "boot.asm"), []byte("org 0x7c00\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := NewWithOptions(a, root, Options{})
	noToastExpiry(s)
	return s, root
}

// noToastExpiry keeps toasts up for the whole test. A toast expires from a timer goroutine
// through fyne.Do, which Fyne's test driver runs right there, on that goroutine, against
// widgets the test goroutine is using: a data race that crashed long tests.
// The app's driver runs fyne.Do on the UI thread, so it is safe there.
func noToastExpiry(s *Shell) {
	s.notes.Dispatch = func(func()) {}
	s.tips.Dispatch = func(func()) {} // a delayed tooltip would race the same way
}

func TestCommandsAreReachable(t *testing.T) {
	s, _ := newTestShell(t)
	ids := map[string]bool{}
	for _, c := range s.Commands().All() {
		ids[c.ID] = true
	}
	for _, id := range []string{"view.commands", "go.file", "view.explorer", "view.panel", "view.inspector",
		"prefs.settings", "prefs.theme", "prefs.accent", "prefs.reset", "help.about",
		"prefs.theme.system", "prefs.theme.ink-paper", "prefs.accent.amber"} {
		if !ids[id] {
			t.Errorf("command %s not registered", id)
		}
	}
	s.ShowCommands()
	if !s.Palette().Visible() || len(s.Palette().Results()) != len(s.Commands().All()) {
		t.Errorf("palette shows %d of %d commands", len(s.Palette().Results()), len(s.Commands().All()))
	}
	test.Type(s.win.Canvas().Focused(), "toggle right")
	if r := s.Palette().Results(); len(r) == 0 || r[0].Title != "Show or hide right sidebar" {
		t.Errorf("search for 'toggle right' gave %v", r)
	}
	s.Palette().Hide()
}

// TestKeyboardPolicy: PyxForge binds Ctrl+Shift chords, the conventional
// editor keys and Ctrl(+Shift)+Tab, each once and never with Alt (AltGr arrives as Ctrl+Alt); the
// editor hands those keys to PyxForge; the terminal leaves every plain-Ctrl key to the shell
// program.
func TestKeyboardPolicy(t *testing.T) {
	s, _ := newTestShell(t)
	conventional := map[fyne.KeyName]bool{fyne.KeyN: true, fyne.KeyO: true, fyne.KeyS: true, fyne.KeyW: true,
		fyne.KeyF: true, fyne.KeyH: true, fyne.KeyP: true}
	seen := map[string]bool{}
	for _, sc := range s.shortcuts {
		switch {
		case sc.Modifier&fyne.KeyModifierAlt != 0:
			t.Errorf("%s uses Alt", shortcutLabel(sc))
		case IsShellChord(sc), isTabSwitch(sc), isTerminalToggle(sc):
		case isPlainCtrl(sc) && conventional[sc.KeyName]:
		default:
			t.Errorf("%s is outside the keyboard policy", shortcutLabel(sc))
		}
		if seen[sc.ShortcutName()] {
			t.Errorf("%s is bound twice", shortcutLabel(sc))
		}
		seen[sc.ShortcutName()] = true
	}
	for _, want := range []*desktop.CustomShortcut{ctrl(fyne.KeyS), ctrl(fyne.KeyW), ctrl(fyne.KeyP), ctrl(fyne.KeyO),
		chord(fyne.KeyS), chord(fyne.KeyW), chord(fyne.KeyP), ctrlTab(false), ctrlTab(true)} {
		if !seen[want.ShortcutName()] {
			t.Errorf("%s is not bound", shortcutLabel(want))
		}
	}

	ctrlW, ctrlB := ctrl(fyne.KeyW), ctrl(fyne.KeyB)
	altGr := &desktop.CustomShortcut{KeyName: fyne.KeyB, Modifier: fyne.KeyModifierControl | fyne.KeyModifierAlt}
	if !s.takesFromEditor(ctrlW) || !s.takesFromEditor(chord(fyne.KeyE)) || !s.takesFromEditor(ctrlTab(false)) {
		t.Error("the editor does not hand PyxForge its keys")
	}
	if s.takesFromEditor(ctrlB) || s.takesFromEditor(altGr) || s.takesFromEditor(&fyne.ShortcutCopy{}) {
		t.Error("the editor gives PyxForge a key PyxForge does not bind")
	}
	if s.takesFromTerminal(ctrlW) || s.takesFromTerminal(ctrl(fyne.KeyP)) || !s.takesFromTerminal(chord(fyne.KeyE)) ||
		!s.takesFromTerminal(ctrlTab(true)) {
		t.Error("the terminal does not leave plain Ctrl keys to the shell, or keeps the chords from PyxForge")
	}

	// The empty state teaches the bindings as registered.
	c, _ := s.Commands().Get("go.file")
	found := false
	for _, o := range s.emptyKeys.Objects {
		if box, ok := o.(*fyne.Container); ok { // the keys' column stands clear of the names
			o = box.Objects[0]
		}
		if txt, ok := o.(*kit.Text); ok && txt.Text == c.Keys {
			found = true
		}
	}
	if c.Keys == "" || !found {
		t.Errorf("empty state does not show Go to File's binding %q", c.Keys)
	}
}

func TestTogglesAndRail(t *testing.T) {
	s, _ := newTestShell(t) // every panel area starts collapsed
	s.ToggleExplorer()
	if !s.bench.explorerOn || s.ribbonTop.Selected() != "explorer" {
		t.Error("explorer not on, and marked, after toggle")
	}
	if !s.Commands().Run("view.explorer") || s.bench.explorerOn || s.ribbonTop.Selected() == "explorer" {
		t.Error("explorer command did not toggle it back off")
	}
	s.ToggleDock()
	if !s.bench.dockOn {
		t.Error("dock not on after toggle")
	}
	s.ToggleDock()
	if s.bench.dockOn {
		t.Error("dock still on after the second toggle")
	}
}

func TestInspectorFloatsWhenNarrow(t *testing.T) {
	root := t.TempDir()
	machineToml(t, root)
	s := NewWithOptions(test.NewTempApp(t), root, Options{})
	noToastExpiry(s)
	s.win.Resize(fyne.NewSize(1440, 900))
	s.ToggleInspector() // panels start collapsed: the inspector is opened, then the window narrowed
	s.content.Refresh()
	if s.bench.inspector.floating {
		t.Error("inspector floats at 1440 px")
	}
	s.win.Resize(fyne.NewSize(1024, 640))
	s.content.Refresh()
	if !s.bench.inspector.floating {
		t.Error("inspector docked at 1024 px")
	}
	// Narrowing collapses it; reopening shows it floating over the editor.
	if s.bench.inspectorOn {
		t.Error("inspector did not collapse when the window narrowed")
	}
	// Widening restores an automatically collapsed inspector, docked.
	s.win.Resize(fyne.NewSize(1440, 900))
	s.content.Refresh()
	if !s.bench.inspectorOn || s.bench.inspector.floating {
		t.Error("inspector not restored, docked, after widening")
	}
	// Reopened by the user below the breakpoint, it floats.
	s.win.Resize(fyne.NewSize(1024, 640))
	s.content.Refresh()
	s.ToggleInspector()
	if !s.bench.inspectorOn || !s.bench.inspector.Visible() || !s.bench.inspector.floating {
		t.Error("inspector did not reopen as an overlay")
	}
	// Closed by the user, it stays closed across resizes.
	s.ToggleInspector()
	s.win.Resize(fyne.NewSize(1440, 900))
	s.content.Refresh()
	if s.bench.inspectorOn {
		t.Error("a user-closed inspector reopened on resize")
	}
}

func TestEditorTabs(t *testing.T) {
	s, root := newTestShell(t)
	if s.editorPane.Visible() || !s.editorEmpty.Visible() {
		t.Error("empty state not shown with no tabs")
	}
	p := filepath.Join(root, "boot.asm")
	s.OpenFile(p)
	s.OpenFile(p) // a second open selects, it does not duplicate
	if len(s.editors.Items) != 1 || !s.editorPane.Visible() {
		t.Fatalf("%d tabs after opening one file twice", len(s.editors.Items))
	}
	// Settings is a modal over the workspace, not a tab.
	s.OpenSettings()
	if len(s.editors.Items) != 1 || s.settingsUI == nil {
		t.Error("Settings opened as a tab, or not at all")
	}
	hooks := len(s.settingsHooks)
	s.closeSettings()
	s.OpenSettings()
	if len(s.settingsHooks) != hooks {
		t.Errorf("reopening Settings left %d appearance hooks, want %d", len(s.settingsHooks), hooks)
	}
	s.closeSettings()
	s.closeEditor()
	if len(s.editors.Items) != 0 || len(s.open) != 0 || !s.editorEmpty.Visible() {
		t.Error("closing every tab did not restore the empty state")
	}
	s.OpenFile(filepath.Join(root, "missing.asm"))
	if s.notes.Count() != 1 {
		t.Error("opening a missing file did not notify")
	}
}

func TestSelectionPersists(t *testing.T) {
	s, _ := newTestShell(t)
	if !s.Commands().Run("prefs.theme.verdigris-forge") || !s.Commands().Run("prefs.accent.amber") {
		t.Fatal("theme commands missing")
	}
	if got := theme.Current(); got.ID != theme.VerdigrisForge.ID || got.AccentID != theme.Amber.ID {
		t.Errorf("current tokens are %s/%s", got.ID, got.AccentID)
	}
	if got := loadSelection(s.app.Preferences()); got != s.Selection() {
		t.Errorf("persisted %v, shell has %v", got, s.Selection())
	}
	if s.statusTheme.text.Text != "Verdigris Forge · Amber" {
		t.Errorf("status bar says %q", s.statusTheme.text.Text)
	}
}

// TestAccentFollowsTheActiveRegion: exactly one tab bar, the active region's, is
// drawn in the accent, and keyboard commands move it.
func TestAccentFollowsTheActiveRegion(t *testing.T) {
	s, root := newTestShell(t)
	accented := func() []region {
		var out []region
		for r, bar := range s.regionBars {
			if bar.Accent() {
				out = append(out, r)
			}
		}
		return out
	}
	only := func(want region) {
		t.Helper()
		if want == regionInspector { // the right sidebar's sections have headers, not a tab bar
			if got := accented(); len(got) != 0 || s.active != want {
				t.Errorf("accented %v, active %v; want none, active %v", got, s.active, want)
			}
			return
		}
		if got := accented(); len(got) != 1 || got[0] != want || s.active != want {
			t.Errorf("accented %v, active %v; want only %v", got, s.active, want)
		}
	}
	only(regionEditor)

	s.Commands().Run("panel.log")
	only(regionPanel)
	if s.dock.Selected() != s.logTab || s.win.Canvas().Focused() != s.logList || !s.logFrame.Focused() {
		t.Error("Show Log did not focus the log list with a visible ring")
	}

	s.Commands().Run("view.focusExplorer")
	if len(accented()) != 0 || s.active != regionExplorer || !s.explorerFrame.Focused() || s.logFrame.Focused() {
		t.Error("Focus Explorer did not move focus and its ring to the explorer")
	}
	// Space previews a file and keeps the user in the tree; a click or Enter opens it for
	// editing and moves them to the editor.
	s.explorer.OnPreview(filepath.Join(root, "boot.asm"))
	if s.active != regionExplorer || len(s.editors.Items) != 1 {
		t.Error("previewing a file from the tree moved the user out of the tree")
	}
	s.Commands().Run("view.focusExplorer")
	s.explorer.OnOpen(filepath.Join(root, "boot.asm"))
	if s.active != regionEditor || s.explorerFrame.Focused() || s.explorer.Active() != "boot.asm" {
		t.Errorf("opening a file from the tree left the active region %v", s.active)
	}
	s.Commands().Run("view.focusExplorer")

	s.Commands().Run("view.focusEditor")
	only(regionEditor)
	if s.explorerFrame.Focused() {
		t.Error("explorer ring still showing after Focus Editor")
	}

	s.Commands().Run("inspector.hex")
	only(regionInspector)
	s.Commands().Run("view.nextTab")
	// The right sidebar's sections: Registers, Image Bytes, Map, Disassembly, Call Stack…
	if !s.panelShown("map") || s.panelShown("hex") {
		t.Errorf("Next Tab in the right sidebar did not open the Map alone")
	}
	s.Commands().Run("view.previousTab")
	s.Commands().Run("view.previousTab")
	if !s.panelShown("registers") || s.panelShown("map") {
		t.Errorf("Previous Tab twice did not open Registers alone")
	}
	s.ToggleInspector()
	only(regionEditor)
}

// TestKeyboardReachesEveryControl is the P0 keyboard contract: Tab reaches every interactive
// control in Settings and the status bar, and Space or Enter operates it.
func TestKeyboardReachesEveryControl(t *testing.T) {
	s, _ := newTestShell(t)
	c := s.win.Canvas()
	s.openAppearanceFocused() // the status bar's theme item
	at := slices.IndexFunc(s.themeCards, func(c *themeCard) bool { return c.id == s.Selection().PaletteID })
	if len(s.themeCards) != len(theme.Palettes)+1 || at < 0 || c.Focused() != s.themeCards[at] || !s.themeCards[at].focused {
		t.Fatal("Settings > Appearance did not put keyboard focus on the current theme's card")
	}

	card := s.themeCards[slices.IndexFunc(s.themeCards, func(c *themeCard) bool { return c.id == theme.VerdigrisForge.ID })]
	c.Focus(card)
	test.Type(card, " ")
	if s.Selection().PaletteID != theme.VerdigrisForge.ID {
		t.Errorf("Space on the Verdigris Forge card selected %q", s.Selection().PaletteID)
	}

	seen := map[fyne.Focusable]bool{}
	c.Unfocus()
	for range 100 {
		c.FocusNext()
		seen[c.Focused()] = true
	}
	for _, card := range s.themeCards {
		if !seen[card] {
			t.Errorf("Tab never reaches the %s card", card.name)
		}
	}
	accents := 0
	for f := range seen {
		if a, ok := f.(*accentCard); ok {
			accents++
			if a.a.ID == theme.Amber.ID {
				c.Focus(a)
				a.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
			}
		}
	}
	if accents != len(theme.Accents)+1 || s.Selection().AccentID != theme.Amber.ID { // and Custom
		t.Errorf("Tab reached %d accent cards; Enter on Amber gave %q", accents, s.Selection().AccentID)
	}
	if seen[s.statusTheme] || seen[s.ribbonTop] {
		t.Error("Tab left the Settings modal for the workspace behind it")
	}
	s.closeSettings()

	seen = map[fyne.Focusable]bool{}
	c.Unfocus()
	for range 100 {
		c.FocusNext()
		seen[c.Focused()] = true
	}
	if !seen[s.statusTheme] || !seen[s.ribbonTop] {
		t.Error("Tab never reaches the status-bar theme item or the rail")
	}
	c.Focus(s.statusTheme)
	if !s.statusTheme.focused {
		t.Error("the status-bar item draws no focus ring")
	}
	s.statusTheme.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEnter})
	if s.settingsUI == nil || s.settingsUI.current != "appearance" {
		t.Error("Enter on the status-bar theme item did not open Settings > Appearance")
	}
}

// TestToolchainReport checks that the desktop app reports the same detection as the CLI's
// doctor: every tool in the Log, missing tools on demand; the editor needs none of them.
func TestToolchainReport(t *testing.T) {
	old := managed.Packages // the tools' own hints, and no first-run offer of PyxForge's installs
	t.Cleanup(func() { managed.SwapPackages(old) })
	managed.SwapPackages(nil)
	s, _ := newTestShell(t)
	gcc := toolchain.Tool{ID: "gcc", Label: "GCC"}
	qemu := toolchain.Tool{ID: "qemu-x86_64", Label: "QEMU (x86-64)", Hint: map[string]string{runtime.GOOS: "get qemu"}}
	arm := toolchain.Tool{ID: "qemu-arm", Label: "QEMU (ARM)", Optional: true}
	st := []toolchain.Status{{Tool: gcc, Path: "gcc", Version: "16.2.0"}, {Tool: qemu}, {Tool: arm}}

	s.applyTools(st, false)
	log := strings.Join(s.logLines, "\n")
	for _, want := range []string{"GCC 16.2.0: gcc", "QEMU (x86-64): not found. Install: get qemu", "QEMU (ARM): not found (optional)"} {
		if !strings.Contains(log, want) {
			t.Errorf("Log is missing %q:\n%s", want, log)
		}
	}
	if s.notes.Count() != 0 {
		t.Error("the startup check posted a notification")
	}
	if got := s.statusEditor.text.Text; got != noFileOpen {
		t.Errorf("the toolchain check changed the editor's status to %q", got)
	}
	s.applyTools(st, true) // Tools: Check Toolchain
	if s.notes.Count() != 1 {
		t.Error("an explicit check did not report missing tools")
	}
	if _, ok := s.Commands().Get("tools.check"); !ok {
		t.Error("Check Toolchain is not a command")
	}
}

// TestSentenceCase: the names of commands, panels and settings are in sentence case; what has a name of
// its own keeps its capitals.
func TestSentenceCase(t *testing.T) {
	s, _ := newTestShell(t)
	proper := []string{"PyxForge", "QEMU", "GDB", "ASCII", "CPU", "RAM", "Git", "Markdown", "Problems", "Windows"}
	for _, c := range s.cmds.All() {
		if c.Category == "Theme" || c.Category == "Accent" {
			continue // names
		}
		for i, w := range strings.FieldsFunc(c.Title, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '\'' && r != '+' }) {
			if i > 0 && unicode.IsUpper([]rune(w)[0]) && !slices.Contains(proper, w) && !strings.Contains(c.Title, "("+w) {
				t.Errorf("%s: %q", c.ID, c.Title)
			}
		}
	}
}

// TestKeymapDocumentsEveryChord keeps docs/KEYMAP.md true: every chord the shell
// registers must be listed there with its command.
func TestKeymapDocumentsEveryChord(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "KEYMAP.md"))
	if err != nil {
		t.Fatal(err)
	}
	doc := string(data)
	s, _ := newTestShell(t)
	for _, c := range s.cmds.All() {
		if c.Keys == "" {
			continue
		}
		row := "| " + c.Keys + " | " + c.Title + " |"
		if !strings.Contains(doc, row) {
			t.Errorf("KEYMAP.md lacks the row %q", row)
		}
	}
}

// TestEveryCommandIsReachableFromTheKeyboard: every command can be run without the mouse.
// The palette opens with its own chord, Ctrl+Shift+P, and typing a command's title finds that
// command among the results, where Enter (after the arrow keys, if it isn't first) runs it.
func TestEveryCommandIsReachableFromTheKeyboard(t *testing.T) {
	s, _ := newTestShell(t)
	if sc := s.cmdKeys["view.commands"]; sc == nil || sc.KeyName != fyne.KeyP || sc.Modifier != fyne.KeyModifierShortcutDefault|fyne.KeyModifierShift {
		t.Fatalf("Show All Commands is not on Ctrl+Shift+P: %v", sc)
	}
	all := s.Commands().All()
	if len(all) < 50 {
		t.Fatalf("only %d commands are registered", len(all))
	}
	for _, c := range all {
		s.ShowCommands()
		test.Type(s.win.Canvas().Focused(), c.Title)
		found := -1
		for i, r := range s.Palette().Results() {
			if r.Title == c.Title && r.Detail == c.Category {
				found = i
				break
			}
		}
		if found < 0 {
			t.Errorf("typing %q in the palette does not find %s", c.Title, c.ID)
		} else if found > 9 {
			t.Errorf("%s is result %d for its own title: too far down to reach quickly", c.ID, found+1)
		}
		s.Palette().Hide()
	}
}

// TestStatusFollowsTheTab: the status bar names what the selected tab shows, also when that is no
// document.
func TestStatusFollowsTheTab(t *testing.T) {
	s, root, q := newEditorShell(t)
	f := filepath.Join(root, "a.md")
	if err := os.WriteFile(f, []byte("# a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.OpenFile(f)
	q.rest()
	if got := s.statusEditor.text.Text; !strings.HasPrefix(got, "a.md · Ln 1, Col 1") {
		t.Fatalf("status %q with a.md open", got)
	}
	s.openGraph()
	q.rest()
	if got := s.statusEditor.text.Text; got != "Graph" {
		t.Errorf("status %q with the graph open", got)
	}
	s.OpenFile(f)
	q.rest()
	if got := s.statusEditor.text.Text; !strings.HasPrefix(got, "a.md · Ln 1, Col 1") {
		t.Errorf("status %q back in a.md", got)
	}
}
