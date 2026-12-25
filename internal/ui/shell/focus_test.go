package shell

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

// TestOpeningFromTheExplorerFocusesTheEditor replays what a tap on a tree row does in Fyne:
// the open handler runs, then the tree takes keyboard focus, then queued work runs. The editor
// must end up with focus, showing the file under its own tab; a preview (Space)
// must leave focus in the tree; and the file shown is the row the explorer draws selected.
func TestOpeningFromTheExplorerFocusesTheEditor(t *testing.T) {
	s, root, q := newEditorShell(t)
	a, b := filepath.Join(root, "a.txt"), filepath.Join(root, "b.txt")
	for _, p := range []string{a, b} {
		if err := os.WriteFile(p, []byte(filepath.Base(p)+" body\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if !s.bench.explorerOn {
		s.ToggleExplorer() // panels start collapsed; the explorer is opened to be used
	}
	c := s.win.Canvas()
	tree := s.explorer.Widget().(fyne.Focusable)
	current := func() string { // the document in the selected tab
		if d := s.activeDoc(); d != nil {
			return d.name()
		}
		return ""
	}
	editorFocused := func() bool { d := s.activeDoc(); return d != nil && c.Focused() == fyne.Focusable(d.ed) }

	s.explorer.OnOpen(a)
	c.Focus(tree) // Fyne's treeNode.Tapped focuses the tree after OnSelected
	q.pumpUntil(t, "a.txt in the editor with focus", func() bool {
		sel := s.editors.Selected()
		return sel != nil && sel.Text == "a.txt" && editorFocused()
	})
	if s.active != regionEditor || s.explorer.Active() != "a.txt" || current() != "a.txt" {
		t.Fatalf("after opening a.txt: active %v, explorer row %q, document %q", s.active, s.explorer.Active(), current())
	}

	// Space in the tree previews b.txt: its tab shows, the tree keeps focus.
	c.Focus(tree)
	s.explorer.OnPreview(b)
	q.pumpUntil(t, "b.txt's tab", func() bool { sel := s.editors.Selected(); return sel != nil && sel.Text == "b.txt" })
	if c.Focused() != tree || s.active != regionExplorer || current() != "b.txt" || s.explorer.Active() != "b.txt" {
		t.Errorf("preview: focused %T, active %v, buffer %q, row %q", c.Focused(), s.active, current(), s.explorer.Active())
	}

	// Opening a.txt again, already open, selects its tab and moves focus to the editor.
	s.explorer.OnOpen(a)
	c.Focus(tree)
	q.pumpUntil(t, "a.txt selected again with focus", func() bool {
		return s.editors.Selected().Text == "a.txt" && editorFocused() && current() == "a.txt"
	})
	if len(s.editors.Items) != 2 {
		t.Errorf("%d tabs after reopening a file", len(s.editors.Items))
	}
}

// TestEditorShortcutRunsOnce: a conventional key typed in the editor (Ctrl+W) runs PyxForge's
// command once, not also the editor's own; and Ctrl+Tab moves between editor tabs.
func TestEditorShortcutRunsOnce(t *testing.T) {
	s, root, q := newEditorShell(t)
	var files []string
	for _, n := range []string{"a.txt", "b.txt", "c.txt"} {
		p := filepath.Join(root, n)
		if err := os.WriteFile(p, []byte(n+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		files = append(files, p)
	}
	for _, p := range files {
		s.OpenFile(p)
	}
	q.pumpUntil(t, "three tabs", func() bool { return len(s.editors.Items) == 3 && s.editors.Selected().Text == "c.txt" })

	s.activeDoc().ed.TypedShortcut(ctrlTab(false)) // wraps to the first tab
	q.pumpUntil(t, "Ctrl+Tab to a.txt", func() bool { return s.editors.Selected().Text == "a.txt" })
	s.activeDoc().ed.TypedShortcut(ctrlTab(true))
	q.pumpUntil(t, "Ctrl+Shift+Tab back to c.txt", func() bool { return s.editors.Selected().Text == "c.txt" })

	s.activeDoc().ed.TypedShortcut(ctrl(fyne.KeyW))
	q.pumpUntil(t, "one tab closed", func() bool { return len(s.editors.Items) == 2 })
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		select {
		case f := <-q:
			f()
		default:
			time.Sleep(10 * time.Millisecond)
		}
	}
	if len(s.editors.Items) != 2 {
		t.Errorf("Ctrl+W closed %d tabs", 3-len(s.editors.Items))
	}
}

// TestTypingStaysInSight: with a file's bytes, a page or the graph in front, what is typed does not go into
// the document behind it, however that tab came to the front.
func TestTypingStaysInSight(t *testing.T) {
	s, root, _ := newNativeShell(t, map[string]string{"blob.bin": "\x00\x01\x02\x03", "a.txt": "alpha\n", "b.txt": "beta\n"})
	open := func(name string) *container.TabItem {
		s.OpenFile(filepath.Join(root, name))
		return s.editors.Selected()
	}
	blob, a, b := open("blob.bin"), open("a.txt"), open("b.txt")
	s.openDoc("CHANGELOG.md")
	page := s.editors.Selected()
	s.openGraph()
	graph := s.editors.Selected()
	for _, tab := range []struct {
		name string
		it   *container.TabItem
	}{{"bytes", blob}, {"page", page}, {"graph", graph}, {"document", b}} {
		for _, quiet := range []bool{false, true} {
			s.selectTab(a, false)
			s.FocusEditor()
			if s.win.Canvas().Focused() != fyne.Focusable(s.docOf(a).ed) {
				t.Fatal("a.txt does not have the keyboard")
			}
			if quiet {
				s.selectTab(tab.it, false)
			} else {
				s.editors.Select(tab.it)
			}
			if f := s.win.Canvas().Focused(); f != nil {
				f.TypedRune('X')
			}
			if s.docOf(a).ed.Buf.Modified() {
				t.Fatalf("%s in front, quietly %v: the letter went into a.txt behind it", tab.name, quiet)
			}
		}
	}
}
