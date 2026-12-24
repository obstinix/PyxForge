package shell

import (
	"github.com/obstinix/PyxForge/internal/ui/notifications"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// confirmReset returns appearance to the defaults after asking.
func (s *Shell) confirmReset() {
	reset := func() {
		s.SetSelection(theme.Default)
		s.Notify(notifications.Success, "Appearance reset", s.themeLabel())
	}
	d := escConfirm("Reset appearance",
		"Return to "+theme.Pyxis.Name+", the theme a new PyxForge starts in, with its own accent?",
		func(ok bool) {
			if ok {
				reset()
			}
		}, s.win)
	s.present(d, func() { d.Hide(); reset() })
}
