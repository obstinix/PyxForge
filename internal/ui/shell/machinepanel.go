package shell

import (
	"context"
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/config"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// The Machine panel: what QEMU boots and how, the controls, and the QEMU
// monitor. QEMU's output and the serial port are a terminal session, opened from
// here, never shown in the panel itself.

// machineSummary is the panel's middle: the [qemu] settings, the serial console's button and
// the monitor's last reply.
func (m *machine) machineSummary() fyne.CanvasObject {
	m.facts = container.New(layout.NewFormLayout())
	m.reply = widget.NewLabel("")
	m.reply.TextStyle = fyne.TextStyle{Monospace: true}
	serial := kit.NewButtonWithIcon("Open the serial console", icons.Terminal, m.showSerial)
	serial.Variant = kit.ButtonGhost
	m.syncFacts()
	return container.NewVScroll(container.New(layout.NewCustomPaddedLayout(theme.Space1, theme.Space2, dockInset, dockInset),
		container.NewVBox(m.facts, container.NewHBox(serial), m.reply)))
}

// syncFacts lists the [qemu] settings the machine boots with.
func (m *machine) syncFacts() {
	if m.facts == nil {
		return
	}
	m.facts.RemoveAll()
	c, err := config.Load(m.s.root)
	if err != nil || c.Qemu == nil {
		return
	}
	q := c.Qemu
	add := func(k, v string) {
		if v == "" {
			return
		}
		key := kit.NewText(k, kit.Body, kit.Tertiary)
		val := kit.NewText(v, kit.Mono, kit.Primary)
		val.TextSize = theme.TextSmall
		m.facts.Add(container.New(layout.NewCustomPaddedLayout(0, 0, 0, theme.Space3), key))
		m.facts.Add(val)
	}
	add("Emulator", q.Executable)
	add("Machine", q.Machine)
	add("Memory", q.Memory)
	add("Boot image", q.BootImage)
	add("Kernel", q.Kernel)
	if q.Debug.Enabled {
		add("GDB stub", fmt.Sprintf("port %d, starts paused", q.Debug.GdbPort))
	}
	if q.Snapshots {
		add("Machine states", "saved in a qcow2 overlay")
	}
	m.facts.Refresh()
}

// showSerial shows the serial port's terminal session, if the machine has run.
func (m *machine) showSerial() {
	t := m.s.term
	for _, ts := range t.sessions {
		if ts.kind == kindSerial {
			m.s.showPanel("terminal")
			t.showSession(ts)
			return
		}
	}
	m.s.Notify(notifications.Info, "No serial console yet", "“Run in QEMU” starts the machine; its serial port opens as a terminal session.")
}

// reset restarts the guest as the reset button would, without restarting QEMU.
func (m *machine) reset() {
	if m.inst == nil || m.inst.QMP == nil {
		return
	}
	q := m.inst.QMP
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := q.Execute(ctx, "system_reset", nil, nil)
		m.s.dispatch(func() {
			if err != nil {
				m.s.Notify(notifications.Error, "Reset failed", err.Error())
				return
			}
			m.s.logf("Machine reset")
			m.s.flashStatus(notifications.Success, "Machine reset")
		})
	}()
}
