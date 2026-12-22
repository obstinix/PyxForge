package textbuf

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func load(t *testing.T, content string) (*Buffer, string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "file.txt")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	return b, p
}

func saved(t *testing.T, b *Buffer, p string) string {
	t.Helper()
	if err := b.Save(p); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestMixedLineEndingsStay: a file with both line endings keeps each line's own, so an edit to
// one line never rewrites the others; a new line takes the ending of the line it was made from.
func TestMixedLineEndingsStay(t *testing.T) {
	const text = "one\r\ntwo\nthree\r\nfour\n\nlast"
	b, p := load(t, text)
	if b.LineEnding() != "Mixed" {
		t.Errorf("line ending %q, want Mixed", b.LineEnding())
	}
	b.Insert(Pos{0, 0}, "x")
	if got := saved(t, b, p); got != "x"+text {
		t.Fatalf("one character typed gave %q", got)
	}
	b.Seal()
	b.Insert(Pos{1, 3}, "\nnew")
	if got, want := saved(t, b, p), "xone\r\ntwo\nnew\nthree\r\nfour\n\nlast"; got != want {
		t.Errorf("a line after an LF line: %q, want %q", got, want)
	}
	b.Undo()
	b.Seal()
	b.Delete(Range{Pos{0, 1}, Pos{4, 0}}) // over all four endings
	if got, want := saved(t, b, p), "x\nlast"; got != want {
		t.Errorf("after a delete: %q, want %q", got, want)
	}
	b.Undo()
	if got := saved(t, b, p); got != "x"+text {
		t.Errorf("undo gave %q, want the endings back", got)
	}
	b.Redo()
	b.Undo()
	if got := saved(t, b, p); got != "x"+text {
		t.Errorf("redo and undo gave %q", got)
	}
}

// TestSaveKeepsASymlink: saving through a symbolic link writes the file it points to and leaves
// the link a link.
func TestSaveKeepsASymlink(t *testing.T) {
	b, target := load(t, "a\n")
	link := filepath.Join(t.TempDir(), "link.txt")
	if err := os.Symlink(target, link); err != nil {
		t.Skip("no symbolic links here: ", err)
	}
	b.Insert(Pos{0, 0}, "b")
	if err := b.Save(link); err != nil {
		t.Fatal(err)
	}
	if st, err := os.Lstat(link); err != nil || st.Mode()&fs.ModeSymlink == 0 {
		t.Errorf("the link is now %v, %v", st.Mode(), err)
	}
	if data, _ := os.ReadFile(target); string(data) != "ba\n" {
		t.Errorf("the target holds %q", data)
	}
}

// TestSaveRefusesAReadOnlyFile: a write-protected file is not replaced; the buffer stays
// modified and nothing is left behind.
func TestSaveRefusesAReadOnlyFile(t *testing.T) {
	b, p := load(t, "a\n")
	if err := os.Chmod(p, 0o444); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(p, 0o644) })
	b.Insert(Pos{0, 0}, "b")
	if err := b.Save(p); !errors.Is(err, fs.ErrPermission) {
		t.Errorf("saved over a read-only file: %v", err)
	}
	if data, _ := os.ReadFile(p); string(data) != "a\n" {
		t.Errorf("the file holds %q", data)
	}
	if !b.Modified() {
		t.Error("the buffer counts as saved")
	}
	if left, _ := os.ReadDir(filepath.Dir(p)); len(left) != 1 {
		t.Errorf("%d files in the folder, want 1", len(left))
	}
}

// TestSaveKeepsStreams: on Windows a saved file keeps what belongs to it besides its text: its
// alternate streams and, stored the same way, its own permissions.
func TestSaveKeepsStreams(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("alternate data streams are an NTFS feature")
	}
	b, p := load(t, "a\n")
	if err := os.WriteFile(p+":note", []byte("kept"), 0o644); err != nil {
		t.Skip("no alternate streams on this volume: ", err)
	}
	b.Insert(Pos{0, 0}, "b")
	if got := saved(t, b, p); got != "ba\n" {
		t.Errorf("saved %q", got)
	}
	if data, err := os.ReadFile(p + ":note"); err != nil || string(data) != "kept" {
		t.Errorf("the stream holds %q, %v", data, err)
	}
}

// TestChangeLine: what is kept by line (a breakpoint, a fold) follows its line through an edit.
func TestChangeLine(t *testing.T) {
	const gone = -1
	for _, c := range []struct {
		name string
		r    Range
		text string
		want [5]int // where lines 0 to 4 go
	}{
		{"typing", Range{Pos{2, 1}, Pos{2, 1}}, "x", [5]int{0, 1, 2, 3, 4}},
		{"a line above", Range{Pos{2, 0}, Pos{2, 0}}, "new\n", [5]int{0, 1, 3, 4, 5}},
		{"Enter at a line's end", Range{Pos{2, 3}, Pos{2, 3}}, "\n", [5]int{0, 1, 2, 4, 5}},
		{"a whole line deleted", Range{Pos{2, 0}, Pos{3, 0}}, "", [5]int{0, 1, gone, 2, 3}},
		{"two whole lines deleted", Range{Pos{1, 0}, Pos{3, 0}}, "", [5]int{0, gone, gone, 1, 2}},
		{"joined to the line before", Range{Pos{1, 3}, Pos{2, 0}}, "", [5]int{0, 1, gone, 2, 3}},
		{"lines replaced by as many", Range{Pos{1, 0}, Pos{3, 0}}, "a\nb\n", [5]int{0, 1, 2, 3, 4}},
		{"lines replaced by more", Range{Pos{1, 0}, Pos{3, 0}}, "a\nb\nc\n", [5]int{0, 1, gone, 4, 5}},
	} {
		for l, want := range c.want {
			got, ok := Change{Range: c.r, Text: c.text}.Line(l)
			if !ok {
				got = gone
			}
			if got != want {
				t.Errorf("%s: line %d is at %d, want %d", c.name, l, got, want)
			}
		}
	}
}

// TestReloadChangesOnlyWhatDiffers: a reload edits the lines that differ, leaves the text and
// its storage as the new file has them, counts as saved, and is one undo step.
func TestReloadChangesOnlyWhatDiffers(t *testing.T) {
	texts := []string{"", "a", "a\n", "a\nb\nc\n", "a\nX\nc\n", "a\nc\n", "a\nb\nb\nc\n", "b\nc\n", "a\nb", "a\nb\nc\nd", "\n\n", "x\ny\nz"}
	for _, from := range texts {
		for _, to := range texts {
			b := New(from)
			changes := 0
			b.OnChange = func(Change) { changes++ }
			nb := New(to)
			b.Reload(nb)
			if b.Text() != to || b.Modified() || changes > 1 || (from == to) != (changes == 0) {
				t.Errorf("%q to %q: %q, modified %v, %d changes", from, to, b.Text(), b.Modified(), changes)
			}
			if from != to {
				if b.Undo(); b.Text() != from {
					t.Errorf("%q to %q: undo gave %q", from, to, b.Text())
				}
			}
		}
	}
	b := New("one\ntwo\nthree\n")
	var got Change
	b.OnChange = func(c Change) { got = c }
	nb, p := load(t, "one\r\n2\r\nthree\r\n")
	b.Reload(nb)
	if got.Range != (Range{Pos{1, 0}, Pos{2, 0}}) || got.Text != "2\n" {
		t.Errorf("the reload changed %+v", got)
	}
	if s := saved(t, b, p); s != "one\r\n2\r\nthree\r\n" {
		t.Errorf("saved after the reload: %q", s)
	}
}
