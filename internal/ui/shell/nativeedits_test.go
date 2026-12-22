package shell

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/obstinix/PyxForge/internal/lsp"
	"github.com/obstinix/PyxForge/internal/textbuf"
	"github.com/obstinix/PyxForge/internal/ui/codeedit"
	"github.com/obstinix/PyxForge/internal/workspace"
)

func readFile(t *testing.T, p string) string {
	t.Helper()
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func writeFile(t *testing.T, p, text string) {
	t.Helper()
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func lspEdit(l1, c1, l2, c2 int, text string) lsp.TextEdit {
	return lsp.TextEdit{Range: lsp.Range{Start: lsp.Position{Line: l1, Character: c1}, End: lsp.Position{Line: l2, Character: c2}}, NewText: text}
}

// TestReplacedByAnOlderFile: a file replaced by one with an earlier time (a restored backup) is
// noticed: a clean document reloads, and a modified one asks before it is written over.
func TestReplacedByAnOlderFile(t *testing.T) {
	s, root, _ := newNativeShell(t, map[string]string{"a.txt": "new\n"})
	p := filepath.Join(root, "a.txt")
	s.OpenFile(p)
	d := s.activeDoc()
	older := func(text string, back time.Duration) {
		writeFile(t, p, text)
		if err := os.Chtimes(p, time.Now().Add(-back), time.Now().Add(-back)); err != nil {
			t.Fatal(err)
		}
	}
	older("backup\n", time.Hour)
	s.checkFiles()
	if got := d.ed.Buf.Text(); got != "backup\n" || d.ed.Buf.Modified() {
		t.Fatalf("the document holds %q, modified %v", got, d.ed.Buf.Modified())
	}
	d.ed.Type('x')
	older("older backup\n", 2*time.Hour)
	if s.nat.save(d) || readFile(t, p) != "older backup\n" {
		t.Errorf("saved over a file that changed: %q", readFile(t, p))
	}
	if !d.asking {
		t.Error("nothing was asked")
	}
}

// TestReloadKeepsTheFilesForm: a file rewritten with other line endings is saved with those, and
// a breakpoint stays on its line through the reload.
func TestReloadKeepsTheFilesForm(t *testing.T) {
	s, root, _ := newNativeShell(t, map[string]string{"a.c": "one\ntwo\nthree\n"})
	p := filepath.Join(root, "a.c")
	s.OpenFile(p)
	d := s.activeDoc()
	s.nat.toggleBreakpointAt(d, 3)
	d.ed.SetCursor(codeedit.Pos{Line: 1}, false)
	s.toggleBookmark()
	writeFile(t, p, "zero\r\none\r\ntwo\r\nthree\r\n")
	s.checkFiles()
	if got := d.ed.Buf.LineEnding(); got != "CRLF" {
		t.Errorf("line endings %s after the reload", got)
	}
	d.ed.SetCursor(codeedit.Pos{}, false)
	d.ed.Type('x')
	s.nat.edited(d)
	if !s.nat.save(d) || readFile(t, p) != "xzero\r\none\r\ntwo\r\nthree\r\n" {
		t.Errorf("saved %q", readFile(t, p))
	}
	if b := s.breakpoints; len(b) != 1 || len(b[0].Lines) != 1 || b[0].Lines[0] != 4 {
		t.Errorf("breakpoints %+v, want line 4", b)
	}
	if b := s.bookmarks; len(b) != 1 || len(b[0].Lines) != 1 || b[0].Lines[0] != 3 {
		t.Errorf("bookmarks %+v, want line 3", b)
	}
}

// TestEditsFromAServer: a server's edits are refused when the document has changed since it was
// asked, when a file cannot be read, and when a document is read-only, and then nothing at all
// changes; text inserted at one place keeps its order.
func TestEditsFromAServer(t *testing.T) {
	s, root, _ := newNativeShell(t, map[string]string{"a.txt": "one two\n", "b.txt": "one\n"})
	a, b := filepath.Join(root, "a.txt"), filepath.Join(root, "b.txt")
	s.OpenFile(a)
	d := s.activeDoc()
	c := &lsp.Client{Encoding: "utf-32"}
	edits := func(more ...string) map[string][]lsp.TextEdit {
		m := map[string][]lsp.TextEdit{lsp.URI(a): {lspEdit(0, 0, 0, 3, "ONE")}, lsp.URI(b): {lspEdit(0, 0, 0, 3, "ONE")}}
		for _, p := range more {
			m[p] = []lsp.TextEdit{lspEdit(0, 0, 0, 1, "x")}
		}
		return m
	}
	untouched := func(when string) {
		t.Helper()
		if d.ed.Buf.LineText(0) == "ONE two" || readFile(t, b) != "one\n" {
			t.Errorf("%s: the document holds %q, the other file %q", when, d.ed.Buf.Text(), readFile(t, b))
		}
	}
	if _, _, err := s.nat.applyEdits(edits(lsp.URI(filepath.Join(root, "gone.txt"))), c, s.nat.versions()); err == nil {
		t.Error("a missing file was no error")
	}
	untouched("with a file missing")
	if _, _, err := s.nat.applyEdits(edits("jar:/x"), c, s.nat.versions()); err == nil {
		t.Error("something that is no file was no error")
	}
	untouched("with something that is no file")
	asked := s.nat.versions()
	d.ed.Buf.Insert(textbuf.Pos{}, "> ")
	if _, _, err := s.nat.applyEdits(edits(), c, asked); err == nil || !strings.Contains(err.Error(), "changed while") {
		t.Errorf("stale edits: %v", err)
	}
	untouched("with stale positions")
	d.ed.Undo()
	if n, files, err := s.nat.applyEdits(edits(), c, s.nat.versions()); err != nil || n != 2 || files != 2 {
		t.Errorf("%d edits in %d files, %v", n, files, err)
	}
	if d.ed.Buf.Text() != "ONE two\n" || readFile(t, b) != "ONE\n" {
		t.Errorf("the document holds %q, the other file %q", d.ed.Buf.Text(), readFile(t, b))
	}
	buf := textbuf.New("b\n")
	applyTo(buf, []lsp.TextEdit{lspEdit(0, 0, 0, 0, "1"), lspEdit(0, 0, 0, 0, "2"), lspEdit(0, 0, 0, 1, "3")}, c)
	if buf.Text() != "123\n" {
		t.Errorf("edits at one place gave %q", buf.Text())
	}
}

// TestSaveAsRefusesAnOpenFile: two tabs never edit one file.
func TestSaveAsRefusesAnOpenFile(t *testing.T) {
	s, root, _ := newNativeShell(t, map[string]string{"a.txt": "a\n", "b.txt": "b\n"})
	a, b := filepath.Join(root, "a.txt"), filepath.Join(root, "b.txt")
	s.OpenFile(a)
	s.OpenFile(b)
	d := s.activeDoc()
	if s.nat.saveAs(d, a) || d.path != b || readFile(t, a) != "a\n" {
		t.Errorf("saved b over the open a: path %s, a holds %q", d.path, readFile(t, a))
	}
}

// TestSaveAsTakesTheNewLanguage: an untitled document saved as C is coloured as C.
func TestSaveAsTakesTheNewLanguage(t *testing.T) {
	s, root, _ := newNativeShell(t, nil)
	s.startNative()
	s.nat.newUntitled()
	d := s.activeDoc()
	d.ed.Paste("int main(void) { return 0; }\n")
	if !s.nat.saveAs(d, filepath.Join(root, "x.c")) {
		t.Fatal("not saved")
	}
	if d.ed.Language() != "C" || d.ed.LineComment != "//" {
		t.Errorf("language %q, comment %q", d.ed.Language(), d.ed.LineComment)
	}
}

// TestSavingUntitledFilesOnTheWayOut: quitting with two untitled documents asks for one name
// after the other and then quits; cancelling a name stops it.
func TestSavingUntitledFilesOnTheWayOut(t *testing.T) {
	s, root, q := newNativeShell(t, nil)
	s.startNative()
	for range 2 {
		s.nat.newUntitled()
		s.activeDoc().ed.Paste("text")
	}
	quit := false
	s.nativeConfirm(func() { quit = true })
	tapInDialog(t, s, "Save")
	for i, name := range []string{"one.txt", "two.txt"} {
		if quit {
			t.Fatalf("quit with %d files saved", i)
		}
		entry, ok := s.win.Canvas().Focused().(interface{ SetText(string) })
		if !ok {
			t.Fatalf("no name asked for: focus is on %T", s.win.Canvas().Focused())
		}
		entry.SetText(filepath.Join(root, name))
		s.win.Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
		q.pumpUntil(t, name, func() bool { _, err := os.Stat(filepath.Join(root, name)); return err == nil })
	}
	if !quit {
		t.Error("did not go on after both were saved")
	}
}

// TestLanguageServersWaitForTrust: a server that can run the project's own code starts only once
// the folder is trusted, and is stopped when the trust is taken back; one that cannot is not held
// up.
func TestLanguageServersWaitForTrust(t *testing.T) {
	root := t.TempDir()
	rs, c := filepath.Join(root, "main.rs"), filepath.Join(root, "main.c")
	writeFile(t, rs, "fn main() {}\n")
	writeFile(t, c, "int x;\n")
	store := &workspace.TrustStore{Path: filepath.Join(t.TempDir(), "trusted.json")}
	q := make(queue, 1024)
	s := NewWithOptions(test.NewTempApp(t), root, Options{Editor: true, Dispatch: q.post, Trust: store})
	noToastExpiry(s)
	t.Cleanup(s.Shutdown)
	var started []string
	s.startNative()
	s.nat.command = func(srv *lsp.Server) []string { started = append(started, srv.Name); return nil }
	s.OpenFile(rs)
	d := s.activeDoc()
	if len(started) != 0 || d.untrusted != "rust-analyzer" {
		t.Fatalf("in an untrusted folder %v started, waiting %q", started, d.untrusted)
	}
	if got := s.statusEditor.text.Text; !strings.Contains(got, "rust-analyzer (folder not trusted)") {
		t.Errorf("the status bar says %q", got)
	}
	s.OpenFile(c)
	if len(started) != 1 || started[0] != "clangd" {
		t.Errorf("clangd runs nothing of the project's; started %v", started)
	}
	s.trustFolder()
	if len(started) != 2 || started[1] != "rust-analyzer" || d.untrusted != "" {
		t.Errorf("after trusting the folder: started %v, waiting %q", started, d.untrusted)
	}
	d.client = &lsp.Client{}
	s.revokeTrust()
	if d.client != nil || d.untrusted != "rust-analyzer" {
		t.Error("the server stayed after the trust was revoked")
	}
}
