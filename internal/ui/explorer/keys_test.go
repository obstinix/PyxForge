package explorer

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func smallTree(t *testing.T) (*Explorer, string) {
	t.Helper()
	test.NewTempApp(t)
	root := t.TempDir()
	for _, f := range []string{"a.txt", "b.txt", "c.txt", "dir/sub/deep/x.txt", "other/y.txt"} {
		p := filepath.Join(root, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	e := New(root)
	w := test.NewTempWindow(t, e.Widget())
	w.Resize(fyne.NewSize(300, 500))
	return e, root
}

// TestKeysActOnTheClickedRow: Delete and the arrow keys go on from the row last clicked. They
// acted on the row the keyboard was on before, so Delete asked about another file.
func TestKeysActOnTheClickedRow(t *testing.T) {
	e, root := smallTree(t)
	var got string
	e.OnTrash = func(p string, _ bool) { got = p }
	e.click("b.txt", false)
	e.tree.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDelete})
	if got != filepath.Join(root, "b.txt") {
		t.Errorf("Delete after a click on b.txt acts on %s", got)
	}
	e.tree.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	e.tree.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDelete})
	if got != filepath.Join(root, "c.txt") {
		t.Errorf("Down, then Delete acts on %s", got)
	}
}

// TestRenameAWatchedFolder: a folder open in the tree, its subfolders too, can be renamed and
// moved, and is still watched afterwards.
func TestRenameAWatchedFolder(t *testing.T) {
	e, root := smallTree(t)
	if err := e.Watch(func(f func()) {}); err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	e.Expand([]string{"dir", "dir/sub", "dir/sub/deep"})
	time.Sleep(50 * time.Millisecond)
	if _, err := e.Rename(filepath.Join(root, "dir"), "renamed"); err != nil {
		t.Errorf("rename: %v", err)
	}
	e.Expand([]string{"renamed", "renamed/sub"})
	if _, err := e.Move(filepath.Join(root, "renamed"), filepath.Join(root, "other")); err != nil {
		t.Errorf("move: %v", err)
	}
	e.Expand([]string{"other", "other/renamed"})
	if l := e.watch.fs.WatchList(); !slices.Contains(l, filepath.Join(root, "other", "renamed")) {
		t.Errorf("watched after the move: %q", l)
	}
}
