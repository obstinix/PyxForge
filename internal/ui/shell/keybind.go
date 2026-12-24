package shell

import (
	"encoding/json"
	"image/color"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// Hotkey rebinding: Settings > Hotkeys changes a
// command's key or takes it away. A new key keeps to the keyboard policy (KEYMAP.md): Ctrl+Shift
// chords, or Ctrl with a key the editor does not need; never Alt, never a key without a
// modifier. What changed is saved as overrides of the defaults and put in force at start.

// prefKeyOverrides holds the changed keys: a JSON object of command ID to key ("" for none).
const prefKeyOverrides = "keys.overrides"

// reservedKeys are keys a command cannot take: the editor's and the terminal's own.
var reservedKeys = map[string]bool{}

func init() {
	for _, k := range []fyne.KeyName{fyne.KeyC, fyne.KeyV, fyne.KeyX, fyne.KeyA, fyne.KeyZ, fyne.KeyY} {
		reservedKeys[keyID(&desktop.CustomShortcut{KeyName: k, Modifier: fyne.KeyModifierShortcutDefault})] = true
	}
	for _, k := range []fyne.KeyName{fyne.KeyC, fyne.KeyV} { // the terminal's copy and paste
		reservedKeys[keyID(&desktop.CustomShortcut{KeyName: k, Modifier: ShellModifier})] = true
	}
}

// keyID is how a key is saved: its modifiers' number and its name.
func keyID(sc *desktop.CustomShortcut) string {
	return strconv.Itoa(int(sc.Modifier)) + ":" + string(sc.KeyName)
}

// parseKeyID reads keyID's form back; "" is no key.
func parseKeyID(s string) (*desktop.CustomShortcut, bool) {
	if s == "" {
		return nil, true
	}
	m, name, ok := strings.Cut(s, ":")
	if !ok || name == "" {
		return nil, false
	}
	n, err := strconv.Atoi(m)
	if err != nil {
		return nil, false
	}
	return &desktop.CustomShortcut{KeyName: fyne.KeyName(name), Modifier: fyne.KeyModifier(n)}, true
}

// keyAllowed says whether a command may take sc, and if not, why.
func keyAllowed(sc *desktop.CustomShortcut) (bool, string) {
	switch {
	case sc.Modifier&fyne.KeyModifierAlt != 0:
		return false, "Alt is never used: on Windows AltGr arrives as Ctrl+Alt, and code needs it."
	case sc.Modifier != ShellModifier && sc.Modifier != fyne.KeyModifierShortcutDefault:
		return false, "A key needs Ctrl, or Ctrl and Shift."
	case sc.KeyName == fyne.KeyTab || sc.KeyName == fyne.KeyEscape || sc.KeyName == fyne.KeyReturn ||
		sc.KeyName == fyne.KeyEnter || sc.KeyName == fyne.KeyBackspace || sc.KeyName == fyne.KeyDelete:
		return false, shortcutLabel(sc) + " is kept for moving between tabs and editing."
	case reservedKeys[keyID(sc)]:
		return false, shortcutLabel(sc) + " is the editor's or the terminal's own (copy, paste, cut, undo, select all)."
	}
	return true, ""
}

// rebindable says whether a command's key can be changed: not a key the editor handles itself
// (F9 for a breakpoint), only one PyxForge binds on the window.
func (s *Shell) rebindable(id string) bool {
	sc, ok := s.cmdKeys[id]
	if !ok {
		return true // no key yet: one can be given
	}
	_, bound := s.chordRuns[sc.ShortcutName()]
	return bound && s.cmdRuns[id] != nil
}

// commandWithKey is the command whose key sc is, or "".
func (s *Shell) commandWithKey(sc *desktop.CustomShortcut) string {
	for id, k := range s.cmdKeys {
		if k.ShortcutName() == sc.ShortcutName() {
			return id
		}
	}
	return ""
}

// setKey gives command id the key sc, or none for nil, and saves it. A key another command had
// is taken from it (the caller asked first).
func (s *Shell) setKey(id string, sc *desktop.CustomShortcut) {
	run := s.cmdRuns[id]
	if run == nil {
		return
	}
	if sc != nil {
		if other := s.commandWithKey(sc); other != "" && other != id {
			s.unbindKey(other)
			s.overrideKey(other, nil)
		}
	}
	s.unbindKey(id)
	if sc != nil {
		s.bindKey(sc, run)
		s.cmdKeys[id] = sc
		s.cmds.SetKeys(id, shortcutLabel(sc))
	}
	s.overrideKey(id, sc)
	s.keysChanged()
}

// bindKey puts a command's key on the window. Fyne runs it when nothing has the keyboard that takes
// shortcuts; whatever does (a text field, the editor, a terminal, the Explorer) hands it to
// runChord.
func (s *Shell) bindKey(sc *desktop.CustomShortcut, run func()) {
	s.win.Canvas().AddShortcut(sc, func(sc fyne.Shortcut) { s.runChord(sc) })
	s.shortcuts = append(s.shortcuts, sc)
	s.chordRuns[sc.ShortcutName()] = run
}

// unbindKey takes a command's key off the window.
func (s *Shell) unbindKey(id string) {
	old, ok := s.cmdKeys[id]
	if !ok {
		return
	}
	s.win.Canvas().RemoveShortcut(old)
	delete(s.chordRuns, old.ShortcutName())
	for i, k := range s.shortcuts {
		if k.ShortcutName() == old.ShortcutName() {
			s.shortcuts = append(s.shortcuts[:i], s.shortcuts[i+1:]...)
			break
		}
	}
	delete(s.cmdKeys, id)
	s.cmds.SetKeys(id, "")
}

// keyOverrides are the saved changes.
func (s *Shell) keyOverrides() map[string]string {
	out := map[string]string{}
	_ = json.Unmarshal([]byte(s.app.Preferences().String(prefKeyOverrides)), &out)
	return out
}

// overrideKey records a command's key as a change from its default, or forgets the change when
// the key is the default again.
func (s *Shell) overrideKey(id string, sc *desktop.CustomShortcut) {
	o := s.keyOverrides()
	def := s.defaultKeys[id]
	switch {
	case sc == nil && def == nil, sc != nil && def != nil && sc.ShortcutName() == def.ShortcutName():
		delete(o, id)
	case sc == nil:
		o[id] = ""
	default:
		o[id] = keyID(sc)
	}
	data, _ := json.Marshal(o)
	s.app.Preferences().SetString(prefKeyOverrides, string(data))
}

// resetKey gives a command its default key back.
func (s *Shell) resetKey(id string) { s.setKey(id, s.defaultKeys[id]) }

// resetAllKeys gives every changed command its default key back.
func (s *Shell) resetAllKeys() {
	for id := range s.keyOverrides() {
		s.unbindKey(id)
	}
	for id := range s.keyOverrides() {
		if def := s.defaultKeys[id]; def != nil {
			s.setKey(id, def)
		}
	}
	s.app.Preferences().SetString(prefKeyOverrides, "")
	s.keysChanged()
}

// applyKeyOverrides puts the saved changes in force at start. A change that no longer fits
// (its command is gone, the key is not allowed) is dropped.
func (s *Shell) applyKeyOverrides() {
	for id, k := range s.keyOverrides() {
		sc, ok := parseKeyID(k)
		if !ok || s.cmdRuns[id] == nil || !s.rebindable(id) {
			continue
		}
		if sc != nil {
			if ok, _ := keyAllowed(sc); !ok {
				continue
			}
		}
		s.setKey(id, sc)
	}
}

// keysChanged updates what shows keys: the empty editor's list, the header and the toolbars'
// tooltips (menus and the palette read the registry each time).
func (s *Shell) keysChanged() {
	if s.emptyKeys != nil {
		s.fillEmptyKeys()
	}
	text := "Commands"
	if k := s.keyLabel("view.commands"); k != "" {
		text += "  " + k
	}
	s.headerPalette.SetText(text)
	s.headerRow.Refresh()
	s.syncButtons()
}

// keyCapture is the field that takes a command's new key: the next Ctrl or Ctrl+Shift chord
// pressed while it has focus. Backspace takes the key away; Esc leaves it as it was.
type keyCapture struct {
	widget.BaseWidget
	onKey    func(sc *desktop.CustomShortcut) // nil: no key
	onCancel func()
	text     *kit.Text
	note     *kit.Text
	focused  bool
}

func newKeyCapture(onKey func(*desktop.CustomShortcut), onCancel func()) *keyCapture {
	c := &keyCapture{onKey: onKey, onCancel: onCancel}
	c.text = kit.NewText("Press keys…", kit.Mono, kit.Accent)
	c.note = kit.NewText("Backspace removes · Esc cancels", kit.Label, kit.Tertiary)
	c.ExtendBaseWidget(c)
	return c
}

func (c *keyCapture) CreateRenderer() fyne.WidgetRenderer {
	frame := canvas.NewRectangle(color.Transparent)
	frame.CornerRadius = theme.RadiusControl
	frame.StrokeWidth = 1
	frame.StrokeColor = theme.Current().Accent.Primary
	box := container.NewStack(frame, container.New(layout.NewCustomPaddedLayout(theme.Space1, theme.Space1, theme.Space2, theme.Space2),
		container.NewVBox(c.text, c.note)))
	return widget.NewSimpleRenderer(box)
}

func (c *keyCapture) FocusGained()     { c.focused = true }
func (c *keyCapture) FocusLost()       { c.focused = false }
func (c *keyCapture) TypedRune(rune)   {}
func (c *keyCapture) AcceptsTab() bool { return true } // Ctrl+Tab reaches it, to be refused

func (c *keyCapture) TypedKey(e *fyne.KeyEvent) {
	switch e.Name {
	case fyne.KeyEscape:
		c.onCancel()
	case fyne.KeyBackspace, fyne.KeyDelete:
		c.onKey(nil)
	default:
		c.refuse("A key needs Ctrl, or Ctrl and Shift.")
	}
}

// TypedShortcut takes a chord, PyxForge's own included: a focused field gets it first.
func (c *keyCapture) TypedShortcut(sc fyne.Shortcut) {
	cs, ok := sc.(*desktop.CustomShortcut)
	if !ok {
		c.refuse("That is the editor's own (copy, paste, cut, undo or select all).")
		return
	}
	if ok, why := keyAllowed(cs); !ok {
		c.refuse(why)
		return
	}
	c.onKey(cs)
}

func (c *keyCapture) refuse(why string) {
	c.note.Role = kit.Error
	c.note.SetText(why)
}

// askToSetKey gives command id the key sc, asking first when another command has it; done runs
// after, whatever was chosen.
func (s *Shell) askToSetKey(id string, sc *desktop.CustomShortcut, done func()) {
	if sc != nil {
		if other := s.commandWithKey(sc); other != "" && other != id {
			oc, _ := s.cmds.Get(other)
			mc, _ := s.cmds.Get(id)
			d := escConfirm("Move "+shortcutLabel(sc)+"?",
				shortcutLabel(sc)+" is "+oc.Title+"'s key. Give it to "+mc.Title+" instead? "+oc.Title+" will have none.",
				func(yes bool) {
					if yes {
						s.setKey(id, sc)
					}
					done()
				}, s.win)
			s.present(d, d.Confirm)
			return
		}
	}
	s.setKey(id, sc)
	done()
}
