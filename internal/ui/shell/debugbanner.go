package shell

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// The right sidebar's debug banner (owner review, 2026-11-30): with no debug session, one row at
// the top of the sidebar says so and holds the one Debug in QEMU action, shown only while a
// debug panel (Registers, Call Stack, Disassembly, Image Bytes, the Boot-sector Map) is open
// there. Each of those panels says only what it would show ("No registers"); none repeats the
// action. A session fills them as before.

func (s *Shell) newDebugBanner() *fyne.Container {
	title := kit.NewText("No debug session", kit.Strong, kit.Secondary)
	start := kit.NewButton("Debug in QEMU", func() { s.mach.start(true) })
	start.Variant = kit.ButtonCTA
	// The words above the button: side by side they do not fit the sidebar at its least width.
	row := container.New(layout.NewCustomPaddedLayout(theme.Space2, theme.Space2, theme.Space2, theme.Space2),
		container.NewVBox(container.NewHBox(kit.NewIcon(icons.Bug, kit.Secondary), title), start))
	b := container.NewVBox(row, kit.NewRule(false))
	b.Hide()
	return b
}

// debugging says a debug session is on or starting.
func (s *Shell) debugging() bool {
	m := s.mach
	return s.host.active() || (m != nil && (m.dbg != nil || (m.starting && m.debugOn)))
}

// syncDebugBanner shows the banner while there is no session and a debug panel is open in the
// right sidebar.
func (s *Shell) syncDebugBanner() {
	a := s.areas[areaRight]
	if a == nil || a.banner == nil {
		return
	}
	show := false
	if !s.debugging() {
		for _, p := range a.panels {
			if p.open && p.group == "Debug" && !p.host { // those two say it themselves
				show = true
				break
			}
		}
	}
	if show != a.banner.Visible() {
		if show {
			a.banner.Show()
		} else {
			a.banner.Hide()
		}
		a.box.Refresh()
	}
}
