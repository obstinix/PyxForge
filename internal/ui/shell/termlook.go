package shell

import (
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/obstinix/PyxForge/docs/terminal"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
	"github.com/obstinix/PyxForge/internal/ui/theme"

	"github.com/obstinix/PyxForge/internal/pty"
	"github.com/obstinix/PyxForge/internal/term"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/termview"
)

// The terminal's look: the cursor's shape and blink, and whether
// bold is also bright. Settings > Terminal sets them; they apply to every pane at once.
const (
	prefTermCursor     = "terminal.cursor"      // beam, block or underline
	prefTermBlink      = "terminal.cursorBlink" // absent means on
	prefTermBoldBright = "terminal.boldBright"  // absent means off: bold is weight
	prefTermCard       = "terminal.card"        // floating-card mode; absent means off
)

var cursorShapes = []struct {
	id, name string
	shape    termview.CursorShape
}{
	{"beam", "Beam", termview.CursorBeam},
	{"block", "Block", termview.CursorBlock},
	{"underline", "Underline", termview.CursorUnderline},
}

// applyTermLook gives a terminal view the saved look.
func (s *Shell) applyTermLook(v *termview.View) {
	p := s.app.Preferences()
	v.CursorShape = termview.CursorBeam
	for _, c := range cursorShapes {
		if c.id == p.String(prefTermCursor) {
			v.CursorShape = c.shape
		}
	}
	v.Blink = p.BoolWithFallback(prefTermBlink, true)
	v.BoldBright = p.Bool(prefTermBoldBright)
	v.ResetBlink()
	v.Refresh()
}

// syncTermLook applies the saved look to every pane.
func (s *Shell) syncTermLook() {
	if s.term == nil {
		return
	}
	for _, p := range s.term.panes {
		s.applyTermLook(p.view)
	}
}

// termLookRows are Settings > Terminal's Cursor, Cursor blink and Bold as bright rows.
func (m *settingsModal) termLookRows(p *settingsPage) []*kit.SettingRow {
	s := m.s
	pr := s.app.Preferences()
	var names []string
	current := "Beam"
	for _, c := range cursorShapes {
		names = append(names, c.name)
		if c.id == pr.String(prefTermCursor) {
			current = c.name
		}
	}
	shape := kit.NewDropdown(names, current, func(name string) {
		for _, c := range cursorShapes {
			if c.name == name {
				pr.SetString(prefTermCursor, c.id)
			}
		}
		s.syncTermLook()
	})
	shape.Label = "Cursor"
	blink := kit.NewSwitch(pr.BoolWithFallback(prefTermBlink, true), func(on bool) {
		pr.SetBool(prefTermBlink, on)
		s.syncTermLook()
	})
	blink.Label = "Cursor blink"
	bright := kit.NewSwitch(pr.Bool(prefTermBoldBright), func(on bool) {
		pr.SetBool(prefTermBoldBright, on)
		s.syncTermLook()
	})
	bright.Label = "Bold as bright"
	preset := kit.NewButton("Install prompt preset…", s.installPromptPreset)
	card := kit.NewSwitch(pr.Bool(prefTermCard), func(on bool) {
		pr.SetBool(prefTermCard, on)
		s.applyTermCard()
	})
	card.Label = "Floating card"
	return []*kit.SettingRow{
		m.row(p, "terminal.promptPreset", "Prompt preset", "A Starship prompt in PyxForge's colours, with powerline segments for the folder, Git and the language in use. Starship and a Nerd Font are yours to install; this writes only Starship's configuration file, after asking.",
			preset, "starship", "prompt", "powerline", "nerd font"),
		m.row(p, prefTermCard, "Floating card", "The terminal sits in the dock as a card with rounded corners on a thinner glass, clear of the dock's edges. Its text keeps its near-solid plate.",
			card, "card", "rounded", "glass", "rice"),
		m.row(p, prefTermCursor, "Cursor", "The cursor's shape, in the accent colour: a beam before the character, a block over it, or a line under it.",
			shape, "caret", "beam", "block", "underline"),
		m.row(p, prefTermBlink, "Cursor blink", "The cursor fades out and back while the terminal has focus. Never with “Reduce motion” on.",
			blink, "blink", "caret"),
		m.row(p, prefTermBoldBright, "Bold as bright", "Bold text in the first eight colours is drawn in their bright versions too, as older terminals did. Off, bold is heavier text in the same colour.",
			bright, "bold", "colour", "ansi"),
	}
}

// profileIcon is a shell profile's icon: PowerShell's prompt, cmd's command key, Git's branch
// for Git Bash, a monitor for a WSL distribution. PyxForge bundles no Nerd Font, so the icons
// are Lucide's, as everywhere else.
func profileIcon(sh pty.Shell) icons.Name {
	switch sh.Kind() {
	case "cmd":
		return icons.Command
	case "wsl":
		return icons.Monitor
	case "bash":
		if strings.Contains(strings.ToLower(sh.Name), "git") {
			return icons.GitBranch
		}
	}
	return icons.Terminal
}

// sessionIcon is a session's icon in the rail: its shell profile's, or its kind's.
func (t *terminalHost) sessionIcon(ts *termSession) icons.Name {
	if ts.kind != kindShell {
		return ts.kind.icon()
	}
	if ts.shell != nil {
		return profileIcon(*ts.shell)
	}
	return profileIcon(t.s.terminalShell())
}

// sessionTitle is a session's name in the list and over its pane: the one the user gave it; else, for
// a shell with command blocks, the program running in it or the folder it is in; else its own.
func (t *terminalHost) sessionTitle(ts *termSession) string {
	if ts.named || ts.kind != kindShell || !ts.blocks || ts.screen == nil && ts.t == nil {
		return ts.name
	}
	bl := term.Blocks(ts.Screen())
	if len(bl) == 0 {
		return ts.name
	}
	last := bl[len(bl)-1]
	if f := strings.Fields(last.Command); last.Running && last.Duration() >= aMoment && len(f) > 0 {
		return filepath.Base(f[0])
	}
	dir := ts.Screen().Cwd()
	switch base := filepath.Base(dir); {
	case dir == "":
		return ts.name
	case len(base) < 2: // the root of a drive or of the system
		return dir
	default:
		return base
	}
}

// aMoment is how long a program runs before its session is called by its name: the name of a shorter
// one would only flash.
const aMoment = 500 * time.Millisecond

// retitle renames a session, after its output changed, when its shell is in another folder or runs
// another program.
func (t *terminalHost) retitle(ts *termSession) {
	seq := ts.Screen().MarkSeq()
	if seq == ts.titleSeq {
		return
	}
	ts.titleSeq = seq
	t.showTitle(ts)
	if ts.blocks && t.s.timersAllowed() {
		time.AfterFunc(aMoment, func() { t.s.dispatch(func() { t.showTitle(ts) }) })
	}
}

func (t *terminalHost) showTitle(ts *termSession) {
	title := t.sessionTitle(ts)
	if title == ts.title {
		return
	}
	ts.title = title
	t.rail.refresh()
	for _, p := range t.panes {
		if p.session == ts && p.strip != nil && p.strip.title.Text != "" {
			p.strip.title.Text = title
			p.box.Refresh()
		}
	}
}

// toggleTerminal is Ctrl+`: the terminal shown and focused hides the dock and returns to the
// editor; otherwise the dock shows the terminal and focuses it.
func (s *Shell) toggleTerminal() {
	if s.bench.dockOn && s.areas[areaBottom].active == s.panels["terminal"] && s.term.view != nil && s.term.view.Focused() {
		s.ToggleDock()
		s.FocusEditor()
		return
	}
	s.showDockItem(s.term.tab)
	s.term.start()
	s.term.focus()
}

// starshipConfig is where Starship reads its configuration: $STARSHIP_CONFIG, or
// ~/.config/starship.toml.
func starshipConfig() (string, error) {
	if p := os.Getenv("STARSHIP_CONFIG"); p != "" {
		return p, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "starship.toml"), nil
}

// installPromptPreset writes PyxForge's Starship preset to Starship's configuration file, after
// asking, and nothing else: Starship itself is installed by the user.
func (s *Shell) installPromptPreset() {
	path, err := starshipConfig()
	if err != nil {
		s.Notify(notifications.Error, "No home folder", "Starship's configuration goes in your home folder, which this system does not name.")
		return
	}
	what := "PyxForge writes its prompt preset to " + path + "."
	if _, err := os.Stat(path); err == nil {
		what += " The file there now is replaced."
	}
	what += " Nothing else is changed or installed: Starship itself is yours to install (the steps are at the top of the preset). A WSL distribution reads its own ~/.config/starship.toml."
	text := widget.NewLabel(what)
	text.Wrapping = fyne.TextWrapWord
	d := escCustomConfirm("Install the prompt preset?", "Install", "Cancel", text, func(ok bool) {
		if !ok {
			return
		}
		if err := s.writePromptPreset(path); err != nil {
			s.Notify(notifications.Error, "Prompt preset not installed", err.Error())
			return
		}
		s.Notify(notifications.Success, "Prompt preset installed", path)
	}, s.win)
	s.present(d, d.Confirm)
}

// writePromptPreset writes the preset to path, making its folder if there is none.
func (s *Shell) writePromptPreset(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, terminal.StarshipPreset, 0o644)
}

// applyTermCard sets the terminal in the dock flush, as other panels are, or, in floating-card
// mode (off by default), as a card with 12 px corners on a glass a little
// thinner than the panels', clear of the dock's edges by a margin and with no border. The text
// grid keeps its near-solid plate either way.
func (s *Shell) applyTermCard() {
	t := s.term
	if t == nil || t.tab == nil {
		return
	}
	if !s.app.Preferences().Bool(prefTermCard) {
		t.tab.Content = t.frame
	} else {
		if t.card == nil {
			bg := canvas.NewRectangle(color.Transparent)
			bg.CornerRadius = theme.RadiusOverlay
			sync := func() {
				c := theme.Pane(theme.Current().Surface.Raised)
				if c.A != 0xff { // on glass: a little thinner than the panels around it
					c.A = uint8(float32(c.A) * 0.85)
				}
				bg.FillColor = c
				bg.Refresh()
			}
			sync()
			s.onWindowAppearance(sync)
			// The inset keeps the square text plate inside the card's rounded corners.
			t.card = container.New(layout.NewCustomPaddedLayout(theme.Space2, theme.Space2, theme.Space2, theme.Space2),
				container.NewStack(bg, container.New(layout.NewCustomPaddedLayout(theme.Space2, theme.Space2, theme.Space2, theme.Space2), t.frame)))
		}
		t.tab.Content = t.card
	}
	if a := s.areas[areaBottom]; a != nil && a.tabs != nil {
		a.tabs.Refresh()
	}
	// The tabs hide the content they showed before, which was the frame when the card goes on:
	// the frame is inside the card now, and must show.
	t.frame.Show()
}

// SetTerminalCard turns floating-card mode on or off and saves it, as Settings does.
func (s *Shell) SetTerminalCard(on bool) {
	s.app.Preferences().SetBool(prefTermCard, on)
	s.applyTermCard()
}

// SetTerminalCursor sets the cursor's shape (beam, block or underline) and saves it.
func (s *Shell) SetTerminalCursor(id string) {
	s.app.Preferences().SetString(prefTermCursor, id)
	s.syncTermLook()
}
