package shell

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"github.com/obstinix/PyxForge/internal/qemu"
)

// pageText is what the open Settings page shows, as one string.
func pageText(s *Shell) string {
	var b strings.Builder
	for _, o := range test.LaidOutObjects(s.settingsUI.scroll.Content) {
		if t, ok := o.(*canvas.Text); ok && o.Visible() {
			b.WriteString(t.Text)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// TestMachineSettings: Settings › Machine says what this project boots and offers Set Up
// Machine…; the accelerator and window it sets reach QEMU's command line, and one saved on the
// other system is not used here.
func TestMachineSettings(t *testing.T) {
	s, root := newTestShell(t)
	machineToml(t, root)
	s.win.Resize(fyne.NewSize(1440, 900))
	s.OpenSettingsAt("machine")
	if s.settingsUI.current != "machine" {
		t.Fatalf("Settings opened at %q", s.settingsUI.current)
	}
	page := pageText(s)
	for _, want := range []string{"this project", "boot", "build/boot.bin", "accelerator", "qemu window", "every project"} {
		if !strings.Contains(strings.ToLower(page), want) {
			t.Errorf("the Machine page does not say %q:\n%s", want, page)
		}
	}
	if findButton(s.settingsUI.scroll.Content, "Set Up Machine…") == nil {
		t.Error("no Set Up Machine… on the Machine page")
	}
	if d := s.machineDefaults(); d != (qemu.Defaults{}) {
		t.Errorf("defaults before any choice: %+v", d)
	}
	p := s.app.Preferences()
	p.SetString(prefMachineAccel, accelHere())
	p.SetString(prefMachineDisplay, qemu.DisplayNone)
	d := s.machineDefaults()
	if d.Accel != accelHere() || d.Display != qemu.DisplayNone {
		t.Errorf("defaults after choosing: %+v", d)
	}
	if got := strings.Join(d.Args(nil), " "); got != "-accel "+accelHere()+" -display none" {
		t.Errorf("QEMU gets %q", got)
	}
	other := qemu.AccelKVM
	if accelHere() == qemu.AccelKVM {
		other = qemu.AccelWHPX
	}
	p.SetString(prefMachineAccel, other)
	if s.machineDefaults().Accel != qemu.AccelNone {
		t.Errorf("%s, saved on the other system, is used here", other)
	}
}

// TestSourceControlSettings: Settings › Source Control shows the name in Git's own settings and
// writes what is changed back there, keeping the rest of the file.
func TestSourceControlSettings(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	f := filepath.Join(t.TempDir(), "gitconfig")
	if err := os.WriteFile(f, []byte("[user]\n\tname = Ada Lovelace\n[core]\n\tautocrlf = false\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", f)
	s, _, q := newEditorShell(t)
	s.OpenSettingsAt("sourceControl")
	fields := entries(s.settingsUI.scroll.Content)
	if len(fields) != 3 {
		t.Fatalf("%d fields on the page", len(fields))
	}
	q.pumpUntil(t, "Git's settings read", func() bool { return fields[0].Text == "Ada Lovelace" })
	fields[1].SetText("ada@example.com")
	fields[2].SetText("main")
	save := findButton(s.settingsUI.scroll.Content, "Save to Git")
	if save == nil || save.Disabled() {
		t.Fatal("no enabled Save to Git")
	}
	test.Tap(save)
	q.pumpUntil(t, "the save", func() bool { return logged(s, "Git settings saved") })
	data, _ := os.ReadFile(f)
	for _, want := range []string{"email = ada@example.com", "defaultBranch = main", "name = Ada Lovelace", "autocrlf = false"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("the file lacks %q:\n%s", want, data)
		}
	}
}

// TestBackgroundFetch: with Fetch in the background on, the open repository's remote is fetched
// on the schedule, quietly; turned off, the schedule stops.
func TestBackgroundFetch(t *testing.T) {
	old := fetchMinute
	t.Cleanup(func() { fetchMinute = old })
	fetchMinute = 30 * time.Millisecond
	root := t.TempDir()
	gitInit(t, root)
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, root, "add", ".")
	gitRun(t, root, "commit", "--quiet", "-m", "first")
	bare := filepath.Join(t.TempDir(), "remote.git")
	gitRun(t, filepath.Dir(bare), "init", "--quiet", "--bare", bare)
	gitRun(t, root, "remote", "add", "origin", bare)
	gitRun(t, root, "push", "--quiet", "origin", "HEAD")

	q := make(queue, 1024)
	s := NewWithOptions(test.NewTempApp(t), root, Options{Dispatch: q.post})
	t.Cleanup(s.Shutdown)
	g := s.gitp
	if g.fetchTimer != nil {
		t.Fatal("a background fetch is scheduled while the setting is off")
	}
	g.refresh()
	q.pumpUntil(t, "the status", func() bool { return g.loaded && !g.running && len(g.remotes) > 0 })
	s.app.Preferences().SetInt(prefGitAutoFetch, 5)
	g.scheduleFetch()
	q.pumpUntil(t, "two background fetches", func() bool { return g.fetches >= 2 && g.netBusy == "" })
	if logged(s, "background fetch:") {
		t.Errorf("the fetch failed: %v", s.logLines)
	}
	s.app.Preferences().SetInt(prefGitAutoFetch, 0)
	g.scheduleFetch()
	if g.fetchTimer != nil {
		t.Error("turning it off left a fetch scheduled")
	}
}
