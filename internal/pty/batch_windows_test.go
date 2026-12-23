package pty

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestBatchFileInAnOddFolder: a batch file in a terminal gets its argument whole, and what follows
// an & in it is not run.
func TestBatchFileInAnOddFolder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "R&D")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "say.cmd")
	if err := os.WriteFile(file, []byte("@echo got %*\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := Start(Options{Argv: []string{file, "a&echo ran"}, Dir: dir, Cols: 80, Rows: 24})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { p.Close(); <-p.Done() })
	b, _ := io.ReadAll(p)
	if out := string(b); !strings.Contains(out, `got "a&echo ran"`) || strings.Contains(out, "\nran") {
		t.Errorf("printed %q", out)
	}
}
