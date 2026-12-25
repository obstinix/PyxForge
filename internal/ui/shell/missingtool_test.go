package shell

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/obstinix/PyxForge/internal/managed"
	"github.com/obstinix/PyxForge/internal/toolchain"
)

// dialogButtons are the labels of the buttons at the foot of the dialog in front.
func dialogButtons(s *Shell) []string {
	var labels []string
	var walk func(o fyne.CanvasObject)
	walk = func(o fyne.CanvasObject) {
		switch o := o.(type) {
		case *dialogButton:
			labels = append(labels, o.Text)
		case *fyne.Container:
			for _, c := range o.Objects {
				walk(c)
			}
		case fyne.Widget:
			for _, c := range test.WidgetRenderer(o).Objects() {
				walk(c)
			}
		}
	}
	walk(s.win.Canvas().Overlays().Top())
	return labels
}

// TestMissingToolIsOffered: an action that needs a program that is not installed names it and offers
// to install it: PyxForge's own install, else its installer's command, else what its publisher says.
func TestMissingToolIsOffered(t *testing.T) {
	s, root, q := newEditorShell(t)
	s.win.Resize(fyne.NewSize(1200, 800))
	packages, look := managed.Packages, lookInstaller
	t.Cleanup(func() { lookInstaller = look; managed.SwapPackages(packages) })
	managed.SwapPackages(nil)
	have := true
	lookInstaller = func(string) (string, error) {
		if have {
			return "installer", nil
		}
		return "", exec.ErrNotFound
	}

	ask := func(program string) []string {
		t.Helper()
		err := fmt.Errorf("it failed: %w", &toolchain.MissingError{Program: program})
		if !s.offerMissing(err, "This build") {
			t.Fatalf("%v offers nothing", err)
		}
		labels := dialogButtons(s)
		s.lastDialog.Hide()
		return labels
	}
	if got := strings.Join(ask("nasm"), "|"); got != "Cancel|Doctor…|Install" {
		t.Errorf("with its installer there: %s", got)
	}
	have = false
	if got := strings.Join(ask("nasm"), "|"); got != "Cancel|Doctor…" {
		t.Errorf("without its installer: %s", got)
	}
	managed.SwapPackages(packages)
	if _, ok := managedFor("nasm"); ok {
		if got := strings.Join(ask(`C:\tools\nasm.exe`), "|"); got != "Cancel|Doctor…|Install" {
			t.Errorf("with a package of PyxForge's: %s", got)
		}
	}
	if s.offerMissing(errors.New("something else"), "This build") {
		t.Error("any error offers a tool")
	}

	// A build says it in one place, and names the program there and in the panel.
	if err := os.WriteFile(filepath.Join(root, "pyxforge.toml"), []byte("[project]\nname = \"x\"\n\n[profiles.boot]\ntool = \"no-such-assembler\"\nargs = [\"x\"]\noutput_dir = \"build\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.lastDialog = nil
	s.cmds.Run("build.run")
	q.pumpUntil(t, "the build to end", func() bool { return strings.HasPrefix(s.buildp.state.Text, "Build failed") })
	if got := s.buildp.state.Text; got != "Build failed · no-such-assembler is not installed" {
		t.Errorf("the Build panel says %q", got)
	}
	if s.lastDialog == nil {
		t.Error("the build asked nothing")
	}
	for _, n := range s.notes.History() {
		if n.Title == "Build failed" {
			t.Error("a toast says it again")
		}
	}
}
