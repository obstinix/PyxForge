package trash

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoRecycleBin: a file on a network share is refused and stays where it is. Windows has no
// Recycle Bin there and deleted it for good, though asked to keep it. The share is this
// computer's own administrative one, or a WSL folder; without either there is nothing to test.
func TestNoRecycleBin(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "keep.txt"), []byte("work"), 0o644); err != nil {
		t.Fatal(err)
	}
	share := `\\localhost\` + strings.Replace(dir, ":", "$", 1)
	p := filepath.Join(share, "keep.txt")
	if _, err := os.Stat(p); err != nil {
		t.Skip("this computer's administrative share cannot be reached: " + err.Error())
	}
	if err := Move(p); !errors.Is(err, ErrNoBin) {
		t.Errorf("Move on a network share: %v", err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "keep.txt")); string(b) != "work" {
		t.Errorf("the file is gone: %v", err)
	}
}

// TestRecyclable: a junction is followed to the drive it leads to.
func TestRecyclable(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "real")
	if err := os.Mkdir(real, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, real).CombinedOutput(); err != nil {
		t.Skipf("no junction: %v %s", err, out)
	}
	got, err := recyclable(filepath.Join(link, "a.txt"))
	if err != nil || !strings.EqualFold(filepath.Base(filepath.Dir(got)), "real") || filepath.Base(got) != "a.txt" {
		t.Errorf("recyclable = %q, %v", got, err)
	}
}
