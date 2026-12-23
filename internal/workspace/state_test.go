package workspace

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestStateRoundTrip(t *testing.T) {
	st := StateStore{Dir: filepath.Join(t.TempDir(), "workspaces")}
	root := t.TempDir()
	boot := filepath.Join(root, "boot.asm")
	if err := os.WriteFile(boot, []byte("org 0x7c00\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := st.Load(root); got.Root != root || got.Files != nil {
		t.Errorf("a new workspace: %+v", got)
	}
	off := false
	want := State{Root: root, Files: []string{boot, filepath.Join(root, "deleted.c")}, Active: boot,
		Expanded: []string{"src", "src/kernel"}, Inspector: &off, PanelTab: "Build", Build: "boot", Width: 1280, Height: 800}
	if err := st.Save(want); err != nil {
		t.Fatal(err)
	}
	got := st.Load(root)
	want.Files = want.Files[:1] // files that no longer exist are dropped
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Load:\n got %+v\nwant %+v", got, want)
	}

	// Another workspace has its own state; a damaged file reads as empty.
	other := t.TempDir()
	if s := st.Load(other); s.Build != "" {
		t.Errorf("another workspace inherited state: %+v", s)
	}
	if err := os.WriteFile(st.path(other), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if s := st.Load(other); s.Root != other || s.Build != "" {
		t.Errorf("damaged file: %+v", s)
	}
	// A file of NULs, as a crash between write and flush leaves one, reads as empty too, and
	// the next save replaces it.
	if err := os.WriteFile(st.path(other), make([]byte, 256), 0o644); err != nil {
		t.Fatal(err)
	}
	if s := st.Load(other); s.Root != other || s.Build != "" {
		t.Errorf("file of NULs: %+v", s)
	}
	if err := st.Save(State{Root: other, Build: "kernel"}); err != nil || st.Load(other).Build != "kernel" {
		t.Errorf("saving over a file of NULs: %v, %+v", err, st.Load(other))
	}
	if err := st.Forget(root); err != nil || st.Load(root).Build != "" {
		t.Errorf("Forget: %v", err)
	}
	if err := st.Forget(root); err != nil {
		t.Errorf("forgetting twice: %v", err)
	}
}

// TestGroupsFollowFiles: when a file is gone, the others keep the editor group each was in. The
// groups were a list of their own that stayed whole, no longer matched the files, and was then
// ignored: one deleted file put every tab back in the first group.
func TestGroupsFollowFiles(t *testing.T) {
	st, root := StateStore{Dir: t.TempDir()}, t.TempDir()
	var files []string
	for _, n := range []string{"a.c", "gone.c", "b.c", "c.c"} {
		p := filepath.Join(root, n)
		if n != "gone.c" {
			if err := os.WriteFile(p, []byte("x\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		files = append(files, p)
	}
	if err := st.Save(State{Root: root, Files: files, Groups: []int{0, 0, 1, 2}}); err != nil {
		t.Fatal(err)
	}
	if got := st.Load(root); len(got.Files) != 3 || !slices.Equal(got.Groups, []int{0, 1, 2}) {
		t.Errorf("files %v in groups %v", got.Files, got.Groups)
	}
}

// TestPruneForgetsMissingWorkspaces: the state and editor history of a workspace whose folder
// is gone are removed; a workspace that still exists keeps both.
func TestPruneForgetsMissingWorkspaces(t *testing.T) {
	st := StateStore{Dir: t.TempDir()}
	here, gone := t.TempDir(), filepath.Join(t.TempDir(), "deleted-project")
	shada := func(root string) string { return strings.TrimSuffix(st.path(root), ".json") + ".shada" }
	if err := os.WriteFile(filepath.Join(here, "boot.asm"), []byte("hlt\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, root := range []string{here, gone} {
		if err := st.Save(State{Root: root, Files: []string{filepath.Join(root, "boot.asm")}}); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(shada(root), []byte("shada"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	removed, err := st.Prune()
	if err != nil || len(removed) != 2 {
		t.Fatalf("removed %v, %v", removed, err)
	}
	if _, err := os.Stat(st.path(gone)); !os.IsNotExist(err) {
		t.Errorf("the missing workspace's state is still there: %v", err)
	}
	if _, err := os.Stat(shada(gone)); !os.IsNotExist(err) {
		t.Errorf("its history is still there: %v", err)
	}
	if got := st.Load(here); len(got.Files) != 1 {
		t.Errorf("the existing workspace lost its state: %+v", got)
	}
	if _, err := os.Stat(shada(here)); err != nil {
		t.Errorf("the existing workspace lost its history: %v", err)
	}
}
