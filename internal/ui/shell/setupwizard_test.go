package shell

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/managed"
	"github.com/obstinix/PyxForge/internal/toolchain"
	"github.com/obstinix/PyxForge/internal/ui/kit"
)

// findCheck finds a check box by its label under o.
func findCheck(o fyne.CanvasObject, label string) *widget.Check {
	switch w := o.(type) {
	case *widget.Check:
		if w.Text == label {
			return w
		}
	case *fyne.Container:
		for _, c := range w.Objects {
			if found := findCheck(c, label); found != nil {
				return found
			}
		}
	}
	return nil
}

// TestSetupWizard walks the first-start wizard as someone new would: it opens with the window and waits
// for the tool check, the systems profile's tools are listed as found or missing, the missing NASM is
// offered from a toolchain PyxForge manages and really installed (from a local test server),
// and finishing records that setup was done, so it does not open again; Help brings it back.
func TestSetupWizard(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	f, _ := zw.Create("tc/bin/nasm.exe")
	f.Write([]byte("assembler"))
	zw.Close()
	archive := buf.Bytes()
	sum := sha256.Sum256(archive)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(archive) }))
	defer srv.Close()
	old := managed.Packages
	t.Cleanup(func() { managed.SwapPackages(old) })
	managed.SwapPackages([]managed.Package{{ID: "tc", Name: "Test toolchain", Version: "1.0", GOOS: runtime.GOOS, GOARCH: runtime.GOARCH,
		URL: srv.URL + "/tc.zip", SHA256: hex.EncodeToString(sum[:]), Size: 2_000_000, Bin: []string{"tc/bin"},
		Requires: []string{"tc/bin/nasm.exe"}, Provides: []string{"nasm"}, About: "An assembler for the test", License: "MIT", Source: "here"}})
	pkg := managed.Packages[0]
	dir := t.TempDir()
	m := &managed.Manager{Root: filepath.Join(dir, "toolchains"), Downloads: filepath.Join(dir, "dl"), LogFile: filepath.Join(dir, "log.txt")}
	q := make(queue, 1024)
	s := NewWithOptions(test.NewTempApp(t), t.TempDir(), Options{Dispatch: q.post, Toolchains: m, SetupWizard: true})
	noToastExpiry(s)
	t.Cleanup(s.Shutdown)
	tool := func(id string) toolchain.Tool {
		return toolchain.Tools[slices.IndexFunc(toolchain.Tools, func(tl toolchain.Tool) bool { return tl.ID == id })]
	}
	st := []toolchain.Status{{Tool: tool("nasm")}, {Tool: tool("git"), Path: "git", Version: "2.55.0", Source: toolchain.SourcePath}}

	s.FirstStart()
	w := s.setup
	if w == nil {
		t.Fatal("the first start did not open the setup wizard")
	}
	page := func() string { return strings.Join(texts(w.body), "\n") }
	w.go_(2)
	if p := page(); !strings.Contains(p, "Checking which tools are on this computer") {
		t.Errorf("before the tool check the tools step says:\n%s", p)
	}
	w.go_(0)
	s.applyTools(st, false)
	if w.step != 0 || !strings.Contains(w.count.Text, "Step 1 of 5") || !w.back.Disabled() {
		t.Fatalf("not on its first step: %q, back enabled %v", w.count.Text, !w.back.Disabled())
	}
	test.Tap(w.next)
	if w.profile.id != "systems" {
		t.Errorf("default profile %q", w.profile.id)
	}
	test.Tap(w.next) // Your tools
	if p := page(); !strings.Contains(p, "NASM") || !strings.Contains(p, "1 of 2 found") || !strings.Contains(p, "Git") {
		t.Errorf("the tools step says:\n%s", p)
	}
	if findButton(w.body, "Install Test toolchain (2 MB)") == nil {
		t.Errorf("the missing NASM has no Install on the tools step:\n%s", page())
	}
	test.Tap(w.next) // Install
	c := findCheck(w.body, "Test toolchain 1.0 (2 MB)")
	if c == nil || !c.Checked {
		t.Fatalf("the missing NASM's toolchain is not offered, checked: %q", page())
	}
	install := findButton(w.body, "Install selected")
	if install == nil || install.Disabled() {
		t.Fatal("no enabled Install Selected")
	}
	test.Tap(install)
	q.pumpUntil(t, "the install", func() bool { return len(s.depInstalls) == 0 && m.Status(pkg).State == managed.Installed })
	if p := page(); !strings.Contains(p, "Test toolchain 1.0 (2 MB) · installed") {
		t.Errorf("after the install the step says:\n%s", p)
	}
	test.Tap(w.next) // First project
	if findButton(w.body, "New project…") == nil || findButton(w.body, "Open folder…") == nil || w.next.Text != "Finish" {
		t.Fatalf("the last step offers %q, next is %q", page(), w.next.Text)
	}
	test.Tap(w.next)
	if s.setup != nil || !s.app.Preferences().Bool(prefSetupDone) {
		t.Fatal("Finish did not close the wizard and record it")
	}

	s.FirstStart()
	s.applyTools(st, false)
	if s.setup != nil {
		t.Error("the wizard opened again after it was finished")
	}
	if !s.Commands().Run("help.setup") || s.setup == nil {
		t.Error("Help > Setup wizard… does not open it")
	}
}

// TestInstallCommand reads the commands in the tools' install hints, and leaves the rest.
func TestInstallCommand(t *testing.T) {
	for hint, want := range map[string]string{
		"winget install --id NASM.NASM --exact":                               "winget install --id NASM.NASM --exact",
		"npm install -g pyright (needs Node.js), or pip install basedpyright": "npm install -g pyright",
		"go install golang.org/x/tools/gopls@latest":                          "go install golang.org/x/tools/gopls@latest",
		"sudo apt-get install gdb":                                            "sudo apt-get install gdb",
		"installed with QEMU":                                                 "",
		"download a release from github.com/LuaLS/lua-language-server":        "",
		"install Rust with rustup from rustup.rs":                             "",
		"": "",
	} {
		if got, _ := installCommand(hint); got != want {
			t.Errorf("installCommand(%q) = %q, want %q", hint, got, want)
		}
	}
	if _, prog := installCommand("sudo apt-get install gdb"); prog != "apt-get" {
		t.Errorf("sudo's program is %q", prog)
	}
}

// TestSetupWizardInstallsByCommand: a missing tool whose installer is a command (gopls, by go
// install) has Install on its row; it runs in a terminal of its own while the wizard steps
// aside, and when it ends the wizard is back where it was and says how it went.
func TestSetupWizardInstallsByCommand(t *testing.T) {
	oldLook, oldArgv := lookInstaller, installArgv
	t.Cleanup(func() { lookInstaller, installArgv = oldLook, oldArgv })
	lookInstaller = func(name string) (string, error) { return name, nil }
	installArgv = func(string) []string { return []string{os.Args[0], "-test.run=^$"} } // exits at once
	s, _, q := newEditorShell(t)
	tool := func(id string) toolchain.Tool {
		return toolchain.Tools[slices.IndexFunc(toolchain.Tools, func(tl toolchain.Tool) bool { return tl.ID == id })]
	}
	s.tools = []toolchain.Status{{Tool: tool("gopls")}, {Tool: tool("go"), Path: "go", Version: "1.27.4", Source: toolchain.SourcePath},
		{Tool: tool("git"), Path: "git", Version: "2.55.0", Source: toolchain.SourcePath}}
	s.app.Preferences().SetString(prefSetupProfile, "go")
	s.openSetupWizard()
	w := s.setup
	w.go_(2)
	page := func() string { return strings.Join(texts(w.body), "\n") }
	if !strings.Contains(page(), "go install golang.org/x/tools/gopls@latest") {
		t.Fatalf("the command is not shown:\n%s", page())
	}
	b := findButton(w.body, "Install")
	if b == nil {
		t.Fatalf("no Install for gopls:\n%s", page())
	}
	test.Tap(b)
	if s.cmdInstalls["gopls"] == nil || !w.aside {
		t.Fatalf("Install did not start in the terminal (running %v, aside %v)", s.cmdInstalls, w.aside)
	}
	if s.term.current == nil || !strings.HasPrefix(s.term.current.name, "Install gopls") {
		t.Errorf("the terminal shows %v", s.term.current)
	}
	q.pumpUntil(t, "the install command", func() bool { return len(s.cmdInstalls) == 0 })
	if w.aside || s.setup != w || w.step != 2 {
		t.Errorf("the wizard is not back on its step: aside %v, step %d", w.aside, w.step)
	}
	if s.app.Preferences().Bool(prefSetupDone) {
		t.Error("stepping aside recorded setup as done")
	}
	if !logged(s, "gopls (Go): install finished") {
		t.Errorf("no word on how it went: %v", s.logLines)
	}
}

// TestSetupWizardOffersAToolchainOnce: a toolchain that provides several missing tools has one
// Install, on the first of them; the others say they come with it. A new step starts at its top,
// and the steps keep one width.
func TestSetupWizardOffersAToolchainOnce(t *testing.T) {
	old := managed.Packages
	t.Cleanup(func() { managed.SwapPackages(old) })
	managed.SwapPackages([]managed.Package{{ID: "tc", Name: "Test toolchain", Version: "1.0", GOOS: runtime.GOOS, GOARCH: runtime.GOARCH,
		URL: "http://127.0.0.1:1/tc.zip", SHA256: "00", Size: 2_000_000, Bin: []string{"tc/bin"},
		Provides: []string{"nasm", "gdb", "make"}, About: "x"}})
	dir := t.TempDir()
	m := &managed.Manager{Root: filepath.Join(dir, "tc"), Downloads: filepath.Join(dir, "dl"), LogFile: filepath.Join(dir, "log.txt")}
	q := make(queue, 64)
	s := NewWithOptions(test.NewTempApp(t), "", Options{Dispatch: q.post, Toolchains: m})
	t.Cleanup(s.Shutdown)
	tool := func(id string) toolchain.Tool {
		return toolchain.Tools[slices.IndexFunc(toolchain.Tools, func(tl toolchain.Tool) bool { return tl.ID == id })]
	}
	s.tools = []toolchain.Status{{Tool: tool("nasm")}, {Tool: tool("gdb")}, {Tool: tool("make")}}
	s.openSetupWizard()
	w := s.setup
	w.go_(2)
	installs := 0
	for _, o := range test.LaidOutObjects(w.body) {
		if b, ok := o.(*kit.Button); ok && strings.HasPrefix(b.Text, "Install Test toolchain") {
			installs++
		}
	}
	page := strings.Join(texts(w.body), "\n")
	if installs != 1 || strings.Count(page, "with Test toolchain, above") != 2 {
		t.Errorf("%d Install buttons; page:\n%s", installs, page)
	}
	w.scroll.ScrollToBottom()
	w.go_(1)
	if w.scroll.Offset.Y != 0 {
		t.Errorf("the next step opened scrolled to %v", w.scroll.Offset.Y)
	}
	widths := map[float32]bool{}
	for i := range setupSteps {
		w.go_(i)
		widths[w.d.(*pyxDialog).float.MinSize().Width] = true
	}
	if len(widths) != 1 {
		t.Errorf("the dialog's width changes from step to step: %v", widths)
	}
}
