package shell

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"

	"github.com/obstinix/PyxForge/internal/ui/codeedit"
	"github.com/obstinix/PyxForge/internal/workspace"
)

// TestGoAndRustLanguageServers drives the real gopls and rust-analyzer through the editor, each
// on a small project in a trusted folder: the errors, completion, hover, definition, references,
// symbols, rename across files, formatting, and the errors going once fixed. The call to twice
// follows a character of two UTF-16 units, so a column counted in another unit misses it. Each
// runs where its server is installed.
func TestGoAndRustLanguageServers(t *testing.T) {
	for _, c := range []struct {
		server, version string // and the argument that has it print its version
		needs           string // the tool the server runs
		files           map[string]string
		main, lib       string // the file that calls twice, and the one that defines it
		formatted       string // a line of main once formatted
		renamed         string // the call in main once renamed
	}{
		{server: "gopls", version: "version", needs: "go", main: "main.go", lib: "lib.go",
			files: map[string]string{
				"go.mod":  "module example.com/demo\n\ngo 1.24\n",
				"lib.go":  "package main\n\n// twice doubles x.\nfunc twice(x int) int { return 2 * x }\n",
				"main.go": "package main\n\nfunc main() {\n\ty := /* 😀 */ twice(1)\n\tprintln(y,   missing)\n}\n",
			}, formatted: "\tprintln(y, 0)", renamed: "y := /* 😀 */ doubled(1)"},
		{server: "rust-analyzer", version: "--version", needs: "cargo", main: "src/main.rs", lib: "src/lib2.rs",
			files: map[string]string{
				"Cargo.toml":  "[package]\nname = \"demo\"\nversion = \"0.1.0\"\nedition = \"2021\"\n",
				"src/lib2.rs": "/// Doubles x.\npub fn twice(x: i32) -> i32 {\n    2 * x\n}\n",
				"src/main.rs": "mod lib2;\nuse lib2::twice;\nfn main() {\n    let y = /* 😀 */ twice(1);\n    println!(\"{}\", y +   missing);\n}\n",
			}, formatted: "    println!(\"{}\", y + 0);", renamed: "let y = /* 😀 */ doubled(1);"},
	} {
		t.Run(c.server, func(t *testing.T) {
			// Run, not only looked up: rustup leaves a rust-analyzer that does nothing on PATH.
			if err := exec.Command(c.server, c.version).Run(); err != nil {
				t.Skip(c.server + " is not installed")
			}
			if _, err := exec.LookPath(c.needs); err != nil {
				t.Skip(c.needs + " is not installed")
			}
			root := t.TempDir()
			for name, text := range c.files {
				p := filepath.Join(root, filepath.FromSlash(name))
				if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
					t.Fatal(err)
				}
				writeFile(t, p, text)
			}
			store := &workspace.TrustStore{Path: filepath.Join(t.TempDir(), "trusted.json")}
			if err := store.Trust(root); err != nil {
				t.Fatal(err)
			}
			q := make(queue, 1024)
			s := NewWithOptions(test.NewTempApp(t), root, Options{Editor: true, Dispatch: q.post, Trust: store})
			noToastExpiry(s)
			t.Cleanup(s.Shutdown)
			s.OpenFile(filepath.Join(root, filepath.FromSlash(c.lib)))
			lib := s.activeDoc()
			s.OpenFile(filepath.Join(root, filepath.FromSlash(c.main)))
			d := s.activeDoc()

			const callLine, badLine = 3, 4
			line := func(d *nativeDoc, n int) string { return string(d.ed.Buf.Line(n)) }
			// where is text's column on line n of the calling file, in characters.
			where := func(n int, text string) int {
				before, _, _ := strings.Cut(line(d, n), text)
				return len([]rune(before))
			}
			names := func(diags []Diagnostic) bool {
				for _, x := range diags {
					if x.Line == badLine && x.Severity == 1 && strings.Contains(x.Message, "missing") {
						return true
					}
				}
				return false
			}
			q.pumpWithin(t, "the undeclared name reported", 120*time.Second, func() bool { return names(d.lspDiags) })
			listed := false
			for _, p := range s.problems {
				listed = listed || strings.Contains(p.d.Message, "missing")
			}
			if !listed {
				t.Errorf("Problems lists %+v", s.problems)
			}
			if !strings.Contains(s.statusEditor.text.Text, c.server) {
				t.Errorf("status bar: %q", s.statusEditor.text.Text)
			}

			call := codeedit.Pos{Line: callLine, Col: where(callLine, "twice") + 2}
			d.ed.SetCursor(call, false)
			s.nat.hover(d)
			q.pumpWithin(t, "hover", 30*time.Second, func() bool {
				return strings.Contains(strings.ToLower(strings.Join(rendered(d.ed), " ")), "doubles x")
			})
			s.nat.definition(d)
			q.pumpWithin(t, "go to definition", 30*time.Second, func() bool { return s.activeDoc() == lib })
			if got := line(lib, lib.ed.Cur.Line); !strings.Contains(got, "twice(x") {
				t.Errorf("the definition is at %q", got)
			}
			s.OpenFile(d.path)

			d.ed.SetCursor(call, false)
			s.nat.references(d)
			q.pumpWithin(t, "references", 30*time.Second, func() bool { return s.palette.Visible() })
			if n := len(s.palette.Results()); n < 2 {
				t.Errorf("%d references", n)
			}
			s.palette.Hide()
			s.nat.symbols(d)
			q.pumpWithin(t, "symbols", 30*time.Second, func() bool { return s.palette.Visible() })
			found := false
			for _, it := range s.palette.Results() {
				found = found || strings.TrimSpace(it.Title) == "main"
			}
			if !found {
				t.Errorf("symbols %+v", s.palette.Results())
			}
			s.palette.Hide()

			d.ed.SetCursor(call, false)
			s.nat.rename(d, "doubled")
			q.pumpWithin(t, "rename", 30*time.Second, func() bool { return logged(s, "Renamed") || logged(s, "Not renamed") })
			if !strings.Contains(line(d, callLine), c.renamed) || !strings.Contains(lib.ed.Buf.Text(), "doubled(x") {
				t.Errorf("after rename: %q and %q; log %q", d.ed.Buf.Text(), lib.ed.Buf.Text(), s.logLines[max(len(s.logLines)-3, 0):])
			}

			// Completion offers the function by its new name.
			d.ed.SetCursor(codeedit.Pos{Line: callLine, Col: where(callLine, "doubled") + 4}, false)
			s.nat.complete(d, d.ed.Cur)
			q.pumpWithin(t, "completion", 30*time.Second, func() bool {
				return strings.Count(strings.Join(rendered(d.ed), "\n"), "doubled") > 1 // the call, and the offer
			})
			d.ed.SetCursor(codeedit.Pos{}, false)

			// Fix the error, format and save: it goes from the editor.
			at := where(badLine, "missing")
			d.ed.SetCursor(codeedit.Pos{Line: badLine, Col: at}, false)
			d.ed.MoveCursor(codeedit.WordRight, true, 1)
			d.ed.Paste("0")
			d.ed.OnEdit()
			s.nat.format(d)
			q.pumpWithin(t, "format", 30*time.Second, func() bool { return line(d, badLine) == c.formatted })
			if !s.nat.saveAll() {
				t.Fatal("not saved")
			}
			q.pumpWithin(t, "the error to clear", 90*time.Second, func() bool { return !names(d.lspDiags) })
		})
	}
}
