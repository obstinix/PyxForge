package shell

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"github.com/obstinix/PyxForge/examples"
	"github.com/obstinix/PyxForge/internal/config"
	"github.com/obstinix/PyxForge/internal/templates"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// Boot your first sector: with no recent projects the Welcome page offers PyxForge's example, a
// boot sector. It is a project of the user's own, opened like any other, and a line at the foot of
// the dock, under the terminal, says the next key: build it, boot it, debug it.

// projectsFolder is where PyxForge puts a project it is not told a place for: the folder the
// Windows installer makes for projects. Tests replace it.
var projectsFolder = func() (string, error) {
	docs, err := documentsFolder()
	if err != nil {
		return "", err
	}
	return filepath.Join(docs, "PyxForge Projects"), nil
}

const (
	exampleID   = "boot-sector"
	exampleFile = "boot.asm"
)

// bootFirstSector opens the example: the user's copy of it, or a new one.
func (s *Shell) bootFirstSector() {
	dir, err := exampleProject()
	if err != nil {
		s.Notify(notifications.Error, "Could not make the example", err.Error())
		return
	}
	if s.opts.Trust != nil && isExample(dir) {
		// Every file PyxForge runs from it is PyxForge's own, unchanged: nothing to ask about.
		if err := s.opts.Trust.Trust(dir); err != nil {
			s.logf("The example %s not marked trusted: %v", dir, err)
		}
	}
	begin := func(n *Shell) {
		n.OpenFile(filepath.Join(dir, exampleFile))
		n.guide = &bootGuide{s: n}
		n.showDockItem(n.term.tab)
		n.syncGuide()
	}
	if sameFile(s.root, dir) {
		begin(s)
		return
	}
	s.group.opened = func(n *Shell) {
		if sameFile(n.root, dir) {
			begin(n)
		}
	}
	s.openFolderAt(dir)
}

// exampleProject is the folder of the user's boot sector. A folder of that name that is no boot
// sector is left alone, and the example gets the next name.
func exampleProject() (string, error) {
	parent, err := projectsFolder()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return "", err
	}
	preset, ok := templates.ByID(exampleID)
	if !ok {
		return "", fs.ErrNotExist
	}
	for _, name := range []string{exampleID, exampleID + "-2", exampleID + "-3", exampleID + "-4"} {
		dir := filepath.Join(parent, name)
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			return createProject(parent, name, preset)
		}
		if fileExists(filepath.Join(dir, exampleFile)) && fileExists(filepath.Join(dir, config.FileName)) {
			return dir, nil
		}
	}
	return "", fs.ErrExist
}

// isExample says what a folder has PyxForge run is the example as PyxForge ships it: the same
// source and the same commands. The project's name does not count.
func isExample(dir string) bool {
	same := func(name string, what func([]byte) []byte) bool {
		want, err1 := examples.BootSector.ReadFile(exampleID + "/" + name)
		got, err2 := os.ReadFile(filepath.Join(dir, name))
		clean := func(b []byte) []byte { return what(bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))) }
		return err1 == nil && err2 == nil && bytes.Equal(clean(want), clean(got))
	}
	unnamed := func(b []byte) []byte {
		var out [][]byte
		for l := range bytes.Lines(b) {
			if !bytes.HasPrefix(l, []byte("name = ")) {
				out = append(out, l)
			}
		}
		return bytes.Join(out, nil)
	}
	return same(exampleFile, func(b []byte) []byte { return b }) && same(config.FileName, unnamed)
}

// bootGuide is where somebody is on the way from a source file to a machine that runs it.
type bootGuide struct {
	s    *Shell
	step int // guideBuild … guideDone
}

const (
	guideBuild = iota
	guideRun
	guideDebug
	guideDone
)

// guideSteps are what the line says at each step, and the command that goes on.
var guideSteps = [...]struct{ said, next, command, label string }{
	guideBuild: {"Your first boot sector, step 1 of 3.", "builds it.", "build.run", "Build"},
	guideRun:   {"Step 2 of 3: it is built, 512 bytes.", "boots it in QEMU.", "run.run", "Run in QEMU"},
	guideDebug: {"Step 3 of 3: it runs. What it printed is in the terminal, under “QEMU serial”.", "stops it at its first instruction.", "run.debug", "Debug in QEMU"},
	guideDone:  {"That is the whole way: built, booted, debugged. Change " + exampleFile + " and go again.", "", "", ""},
}

// reached moves the guide on, if there is one and it is not farther already.
func (s *Shell) reached(step int) {
	if g := s.guide; g != nil && step > g.step {
		g.step = step
		s.syncGuide()
	}
}

// syncGuide shows the guide's line at the foot of the dock, or takes it away.
func (s *Shell) syncGuide() {
	if s.guideBox == nil {
		return
	}
	s.guideBox.Objects = nil
	if g := s.guide; g != nil {
		s.guideBox.Objects = []fyne.CanvasObject{kit.NewRule(false), g.line()}
	}
	s.guideBox.Refresh()
	s.relayout()
}

// line is the guide's line: how far it is, the next key and what it does, and the same as a button.
func (g *bootGuide) line() fyne.CanvasObject {
	s, st := g.s, guideSteps[g.step]
	row := container.New(layout.NewCustomPaddedHBoxLayout(theme.Space2), kit.NewIcon(icons.CPU, kit.Accent), kit.NewText(st.said, kit.Body, kit.Secondary))
	if st.command != "" {
		row.Add(kit.NewKeys(s.keyLabel(st.command)))
		row.Add(kit.NewText(st.next, kit.Body, kit.Primary))
	}
	row.Add(layout.NewSpacer())
	if st.command != "" {
		b := kit.NewButton(st.label, func() { s.cmds.Run(st.command) })
		b.Compact = true
		row.Add(container.NewCenter(b))
	}
	row.Add(container.NewCenter(headerButton(icons.X, "Close the guide", func() { s.guide = nil; s.syncGuide() })))
	return container.New(layout.NewCustomPaddedLayout(theme.Space1, theme.Space1, theme.Space3, theme.Space2), row)
}

// homeDocuments is the Documents folder in the home folder, or the home folder where there is none.
func homeDocuments() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if fi, err := os.Stat(filepath.Join(home, "Documents")); err == nil && fi.IsDir() {
		return filepath.Join(home, "Documents"), nil
	}
	return home, nil
}

// inHome says dir is in the home folder this process has.
func inHome(dir string) bool {
	home, err := os.UserHomeDir()
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(strings.ToLower(home), strings.ToLower(dir))
	return err == nil && filepath.IsLocal(rel)
}
