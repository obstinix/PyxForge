package shell

import (
	"os"
	"path/filepath"
	"time"

	"fyne.io/fyne/v2/container"

	"github.com/obstinix/PyxForge/internal/config"
)

// PyxForge is a code editor first. The machine tools (the QEMU, GDB and Snapshots panel tabs,
// and the register Inspector beside the editor) belong to projects that boot something in
// QEMU. A project whose pyxforge.toml has a [qemu] table starts with them; any other project
// starts with the editor, the terminal, the build output, problems and Git only. They are
// never out of reach: starting a machine, or any Show QEMU, Show GDB, Show Snapshots or
// Inspector command, brings them in.

// machineProject reports whether the open project is set up to boot in QEMU.
func (s *Shell) machineProject() bool {
	if s.root == "" {
		return false
	}
	// Asked at every header refresh, so the file is read again only once it has changed.
	fi, err := os.Stat(filepath.Join(s.root, config.FileName))
	if err != nil {
		return false
	}
	if k := &s.machineFile; k.root != s.root || k.size != fi.Size() || !k.mod.Equal(fi.ModTime()) {
		c, err := config.Load(s.root)
		*k = projectRead{root: s.root, size: fi.Size(), mod: fi.ModTime(), has: err == nil && c.Qemu != nil}
	}
	return s.machineFile.has
}

// projectRead is what machineProject last read, and from which file.
type projectRead struct {
	root string
	size int64
	mod  time.Time
	has  bool
}

// showMachineTools brings the machine's panels (Machine, Snapshots, and the debug views) into
// their areas, if they are not there.
func (s *Shell) showMachineTools() {
	if s.machineShown {
		return
	}
	s.machineShown = true
	for _, id := range s.panelOrder {
		if p := s.panels[id]; p.parked && p.where == nil && p.id != "layouts" && !p.host {
			keep := p.open
			s.areas[p.home].add(p, s.homeIndex(p))
			p.open = keep
		}
	}
	s.areas[areaRight].sync()
}

// showDockItem shows the panel whose tab item it is, wherever that panel is.
func (s *Shell) showDockItem(it *container.TabItem) {
	if p := s.panelOf(it); p != nil {
		if p.parked {
			s.showMachineTools()
		}
		s.showPanel(p.id)
	}
}
