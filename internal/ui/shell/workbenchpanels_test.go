package shell

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"

	"github.com/obstinix/PyxForge/internal/ui/codeedit"
	"github.com/obstinix/PyxForge/internal/workspace"
)

func TestSearchPanel(t *testing.T) {
	s, root, q := newEditorShell(t)
	write(t, filepath.Join(root, "boot.asm"), "start:\n    mov ax, 0x7c00\n    jmp start\n")
	write(t, filepath.Join(root, "kernel.c"), "int main(void) { return START; }\n")
	os.WriteFile(filepath.Join(root, "blob.bin"), []byte("start\x00\x01"), 0o644)
	s.showPanel("search")
	s.search.query.SetText("start")
	s.search.run()
	q.pumpUntil(t, "the results", func() bool { return len(s.search.hits) > 0 })
	if n := len(s.search.hits); n != 3 { // two in boot.asm, START in kernel.c; never the binary
		t.Fatalf("%d hits: %+v", n, s.search.hits)
	}
	s.search.matchCas.SetChecked(true)
	q.pumpUntil(t, "the case-sensitive results", func() bool { return len(s.search.hits) == 2 })
	s.search.results.onTap(1)
	if d := s.activeDoc(); d == nil || !strings.HasSuffix(d.path, "boot.asm") || d.ed.Cur.Line != 2 {
		t.Fatalf("the result opened %+v", d)
	}
}

func TestScanOutline(t *testing.T) {
	c := "#include <stdio.h>\nstatic int add(int a, int b)\n{\n  if (a) return b;\n}\nint main(void) {\n  return add(1, 2);\n}\n"
	var names []string
	for _, it := range scanOutline("x.c", c) {
		names = append(names, it.name)
	}
	if strings.Join(names, ",") != "add,main" {
		t.Errorf("C outline %v", names)
	}
	md := scanOutline("n.md", "# Boot\ntext\n## Stage two\n")
	if len(md) != 2 || md[1].name != "Stage two" || md[1].depth != 1 {
		t.Errorf("Markdown outline %+v", md)
	}
	if asm := scanOutline("b.asm", "start:\n  cli\n.next:\n"); len(asm) != 2 || asm[1].name != ".next" {
		t.Errorf("asm outline %+v", asm)
	}
}

func TestOutlinePanel(t *testing.T) {
	s, root, q := newEditorShell(t)
	p := filepath.Join(root, "boot.asm")
	write(t, p, "start:\n  cli\nhalt:\n  hlt\n")
	s.OpenFile(p)
	s.showPanel("outline")
	q.pumpUntil(t, "the outline", func() bool { return len(s.outlineItems) == 2 })
	s.outline.onTap(1)
	if s.activeDoc().ed.Cur.Line != 2 {
		t.Fatalf("the outline went to line %d", s.activeDoc().ed.Cur.Line)
	}

	// Headings: the shallowest at the edge, those under it one level in.
	md := filepath.Join(root, "n.md")
	write(t, md, "## One\n### Under\n## Two\n")
	s.OpenFile(md)
	q.pumpUntil(t, "the headings", func() bool { return len(s.outline.rows) == 3 })
	if r := s.outline.rows; r[0].indent != 0 || r[1].indent != 1 || r[2].indent != 0 || r[1].title != "Under" {
		t.Errorf("headings %+v", r)
	}
}

// TestBookmarksAndBreakpoints: bookmarks toggle, list and persist; the Breakpoints panel lists
// breakpoints and removes one.
func TestBookmarksAndBreakpoints(t *testing.T) {
	a := test.NewTempApp(t)
	root := t.TempDir()
	store := &workspace.StateStore{Dir: t.TempDir()}
	q := make(queue, 1024)
	s := NewWithOptions(a, root, Options{State: store, Editor: true, Dispatch: q.post})
	noToastExpiry(s)
	p := filepath.Join(root, "a.c")
	write(t, p, "one\ntwo\nthree\n")
	s.OpenFile(p)
	d := s.activeDoc()
	d.ed.SetCursor(codeedit.Pos{Line: 1}, false)
	s.Commands().Run("bookmarks.toggle")
	if len(s.bookmarkRows) != 1 || s.bookmarkRows[0].line != 2 {
		t.Fatalf("bookmarks %+v", s.bookmarkRows)
	}
	if _, ok := d.ed.Marks()[1]; !ok {
		t.Error("no gutter mark for the bookmark")
	}
	s.setBreakpoints([]Breakpoint{{File: p, Lines: []int{1, 3}}})
	if len(s.breakpointRows) != 2 {
		t.Fatalf("breakpoints listed %+v", s.breakpointRows)
	}
	s.breakpointList.onRemove(0)
	if len(s.breakpoints) != 1 || s.breakpoints[0].Lines[0] != 3 {
		t.Fatalf("after removing: %+v", s.breakpoints)
	}
	s.watches = []string{"$ax"}
	s.saveState()
	s.stopEditor()
	r := NewWithOptions(a, root, Options{State: store, Editor: true, Dispatch: q.post})
	noToastExpiry(r)
	t.Cleanup(r.stopEditor)
	if len(r.bookmarkRows) != 1 || len(r.watches) != 1 {
		t.Fatalf("after a restart: bookmarks %+v, watch %v", r.bookmarkRows, r.watches)
	}
	r.refreshWatch()
	if row := r.watchList.rows[0]; !strings.Contains(row.detail, "no paused debug session") {
		t.Errorf("watch without a machine says %q", row.detail)
	}
}
