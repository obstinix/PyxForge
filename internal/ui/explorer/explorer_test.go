package explorer

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
)

func TestListingAndQuickOpen(t *testing.T) {
	test.NewTempApp(t)
	root := t.TempDir()
	for _, f := range []string{"boot.asm", "Kernel/main.c", "lib/link.ld", ".git/HEAD", "build/boot.bin", ".cache/x"} {
		p := filepath.Join(root, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	e := New(root)

	// Directories first, sorted case-insensitively; .git is hidden. Quick open follows the
	// same rules, so .cache is both listed and searchable.
	if got, want := e.childUIDs(""), []string{".cache", "build", "Kernel", "lib", "boot.asm"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("root children = %v, want %v", got, want)
	}
	if !e.isDir["Kernel"] || e.isDir["boot.asm"] {
		t.Error("directory flags wrong")
	}

	files, truncated := e.Files(100)
	sort.Strings(files)
	if want := []string{".cache/x", "Kernel/main.c", "boot.asm", "build/boot.bin", "lib/link.ld"}; truncated || !reflect.DeepEqual(files, want) {
		t.Errorf("quick-open files = %v (truncated %v), want %v", files, truncated, want)
	}
	if files, truncated := e.Files(2); len(files) != 2 || !truncated {
		t.Errorf("limit: %d files, truncated %v", len(files), truncated)
	}
	if _, truncated := e.Files(5); truncated {
		t.Error("an exact fit reported truncation")
	}

	var opened string
	e.OnOpen = func(p string) { opened = p }
	e.tree.OnSelected("boot.asm")
	if opened != filepath.Join(root, "boot.asm") {
		t.Errorf("opened %q", opened)
	}
}

func TestEmptyRootNeverListsOrWatchesCWD(t *testing.T) {
	test.NewTempApp(t)
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.WriteFile(filepath.Join(dir, "unrelated.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	e := New("")
	defer e.Close()
	if got := e.childUIDs(""); len(got) != 0 {
		t.Fatalf("listed cwd: %v", got)
	}
	if got, _ := e.Files(100); len(got) != 0 {
		t.Fatalf("walked cwd: %v", got)
	}
	if err := e.Watch(func(f func()) { f() }); err != nil || e.watch != nil {
		t.Fatal("empty explorer started watcher")
	}
	if _, err := e.Create("unexpected.txt", false); err == nil {
		t.Fatal("created a file without a workspace")
	}
	if e.Reveal(filepath.Join(dir, "unrelated.txt")) {
		t.Fatal("revealed cwd file")
	}
	e.Reload()
	if len(e.children) != 0 {
		t.Fatal("reload listed cwd")
	}
}

func TestWatchCreateExpandReveal(t *testing.T) {
	test.NewTempApp(t)
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "src", "kernel"), 0o755); err != nil {
		t.Fatal(err)
	}
	e := New(root)
	// Everything the explorer does on the UI thread comes through posted and runs here: a
	// listing slower than syncWait (likely under the race detector) included.
	posted := make(chan func(), 64)
	e.Dispatch = func(f func()) { posted <- f }
	if err := e.Watch(e.Dispatch); err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	pump := func(what string, cond func() bool) {
		t.Helper()
		for deadline := time.Now().Add(5 * time.Second); !cond(); {
			select {
			case f := <-posted:
				f()
			case <-time.After(time.Until(deadline)):
				t.Fatalf("waited 5 s for %s", what)
			}
		}
	}
	listed := func(id, want string) func() bool {
		return func() bool { return slices.Contains(e.childUIDs(id), want) }
	}
	pump("the root's listing", listed("", "src"))
	pump("src's listing", listed("src", "src/kernel"))

	// A file written by another program appears once the change settles.
	if err := os.WriteFile(filepath.Join(root, "src", "boot.asm"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	pump("a refresh after a file was created on disk", listed("src", "src/boot.asm"))

	// Create makes files and folders, parents included, and refuses bad names.
	p, err := e.Create("src/drivers/vga.c", false)
	if err != nil || p != filepath.Join(root, "src", "drivers", "vga.c") {
		t.Fatalf("Create = %q, %v", p, err)
	}
	pump("the new folder in src", listed("src", "src/drivers"))
	if _, err := e.Create("docs", true); err != nil {
		t.Error(err)
	}
	for _, bad := range []string{"", "src/boot.asm", "../escape.c"} {
		if _, err := e.Create(bad, false); err == nil {
			t.Errorf("Create(%q) succeeded", bad)
		}
	}

	// A folder that links outside the workspace is refused.
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "escape")); err == nil {
		if _, err := e.Create("escape/evil.c", false); err == nil || !strings.Contains(err.Error(), "links outside") {
			t.Errorf("Create through a link: %v", err)
		}
		if _, err := os.Stat(filepath.Join(outside, "evil.c")); err == nil {
			t.Error("a file was written outside the workspace")
		}
	} else {
		t.Logf("symbolic links unavailable here (%v); link check not exercised", err)
	}
	if _, err := e.Create("..notes/a.txt", false); err != nil {
		t.Errorf("a name starting with two dots was refused: %v", err)
	}

	// Expanded and Expand round-trip the open folders; Reveal opens the path without opening the file.
	e.Expand([]string{"src/kernel", "src", "gone"})
	if got, want := e.Expanded(), []string{"src", "src/kernel"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Expanded = %v, want %v", got, want)
	}
	opened := ""
	e.OnOpen = func(p string) { opened = p }
	revealed := e.Reveal(filepath.Join(root, "src", "drivers", "vga.c"))
	pump("drivers' listing", listed("src/drivers", "src/drivers/vga.c"))
	if !revealed || opened != "" || !e.tree.IsBranchOpen("src/drivers") {
		t.Errorf("Reveal: opened %q, drivers open %v", opened, e.tree.IsBranchOpen("src/drivers"))
	}
	if e.Reveal(filepath.Join(t.TempDir(), "x.c")) {
		t.Error("revealed a file outside the workspace")
	}
}

// TestOpenPreviewAndActiveRow: a click or Enter opens a file for editing, Space previews it,
// opening the same row twice opens it twice (Fyne reports no tap on a selected row, so none
// stays selected), and the file shown in the editor is the row drawn selected.
func TestOpenPreviewAndActiveRow(t *testing.T) {
	test.NewTempApp(t)
	root := t.TempDir()
	for _, f := range []string{"a.txt", "b.txt"} {
		if err := os.WriteFile(filepath.Join(root, f), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	e := New(root)
	w := test.NewTempWindow(t, e.Widget())
	w.Resize(fyne.NewSize(300, 200))
	var opened, previewed []string
	e.OnOpen = func(p string) { opened = append(opened, filepath.Base(p)) }
	e.OnPreview = func(p string) { previewed = append(previewed, filepath.Base(p)) }

	e.tree.OnSelected("a.txt") // what a tap does
	e.tree.OnSelected("a.txt") // the same row again
	if fmt.Sprint(opened) != "[a.txt a.txt]" {
		t.Fatalf("two taps on a.txt opened %v", opened)
	}

	w.Canvas().Focus(e.tree)                            // highlights the first row
	e.tree.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown}) // then the second
	e.tree.TypedKey(&fyne.KeyEvent{Name: fyne.KeySpace})
	e.tree.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if fmt.Sprint(previewed) != "[b.txt]" || fmt.Sprint(opened) != "[a.txt a.txt b.txt]" {
		t.Fatalf("Space previewed %v; Enter opened %v", previewed, opened)
	}
	e.OnPreview = nil // without a preview handler Space opens
	e.tree.TypedKey(&fyne.KeyEvent{Name: fyne.KeySpace})
	if len(opened) != 4 {
		t.Errorf("Space without OnPreview opened %v", opened)
	}

	// The active file's row carries the selection wash; no other row does.
	wash := func(id string) color.Color {
		r := e.create(false)
		e.update(id, false, r)
		return r.(*row).box.Objects[0].(*canvas.Rectangle).FillColor
	}
	e.SetActive(filepath.Join(root, "b.txt"))
	if e.Active() != "b.txt" || wash("b.txt") == color.Color(color.Transparent) || wash("a.txt") != color.Color(color.Transparent) {
		t.Errorf("active %q: b washed %v, a washed %v", e.Active(), wash("b.txt"), wash("a.txt"))
	}
	e.SetActive(filepath.Join(t.TempDir(), "elsewhere.txt"))
	if e.Active() != "" {
		t.Errorf("a file outside the workspace became the active row %q", e.Active())
	}
}

// TestRename: a rename moves the file within its folder; clashes, separators and paths outside
// the workspace are refused; a change of letter case alone goes through.
func TestRename(t *testing.T) {
	test.NewTempApp(t)
	root := t.TempDir()
	for _, f := range []string{"a.txt", "b.txt", "src/main.c"} {
		p := filepath.Join(root, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(f), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	e := New(root)
	to, err := e.Rename(filepath.Join(root, "a.txt"), " c.txt ")
	if err != nil || to != filepath.Join(root, "c.txt") {
		t.Fatalf("rename a.txt: %q, %v", to, err)
	}
	if b, _ := os.ReadFile(to); string(b) != "a.txt" {
		t.Errorf("c.txt holds %q", b)
	}
	if to, err := e.Rename(filepath.Join(root, "src"), "lib"); err != nil || to != filepath.Join(root, "lib") {
		t.Errorf("rename a folder: %q, %v", to, err)
	}
	for _, c := range []struct{ path, name string }{
		{filepath.Join(root, "b.txt"), "c.txt"},
		{filepath.Join(root, "b.txt"), "../b.txt"},
		{filepath.Join(root, "b.txt"), `x\y.txt`},
		{filepath.Join(root, "b.txt"), "  "},
		{filepath.Join(root, "b.txt"), ".."},
		{root, "other"},
		{filepath.Join(t.TempDir(), "x.txt"), "y.txt"},
	} {
		if _, err := e.Rename(c.path, c.name); err == nil {
			t.Errorf("Rename(%q, %q) was accepted", c.path, c.name)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "b.txt")); err != nil {
		t.Errorf("a refused rename moved b.txt: %v", err)
	}
	if to, err := e.Rename(filepath.Join(root, "b.txt"), "B.txt"); err != nil || filepath.Base(to) != "B.txt" {
		t.Fatalf("case-only rename: %q, %v", to, err)
	}
	names, _ := os.ReadDir(root)
	var got []string
	for _, n := range names {
		got = append(got, n.Name())
	}
	if !slices.Contains(got, "B.txt") || slices.Contains(got, "b.txt") {
		t.Errorf("after the case-only rename the folder holds %v", got)
	}
}

// TestContextMenuHook: a secondary click on a row reports its path, kind and position.
func TestContextMenuHook(t *testing.T) {
	test.NewTempApp(t)
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	e := New(root)
	var got string
	e.OnContext = func(p string, dir bool, at fyne.Position) { got = fmt.Sprintln(filepath.Base(p), dir, at.X) }
	r := e.create(true)
	e.update("src", true, r)
	r.(*row).TappedSecondary(&fyne.PointEvent{AbsolutePosition: fyne.NewPos(7, 9)})
	if got != "src true 7\n" {
		t.Errorf("OnContext got %q", got)
	}
}

// TestRenameAndTrashKeys: F2 and Delete act on the row the keyboard is on, or with none on the
// active file's row.
func TestRenameAndTrashKeys(t *testing.T) {
	test.NewTempApp(t)
	root := t.TempDir()
	for _, f := range []string{"a.txt", "b.txt"} {
		if err := os.WriteFile(filepath.Join(root, f), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	e := New(root)
	w := test.NewTempWindow(t, e.Widget())
	w.Resize(fyne.NewSize(300, 200))
	var got []string
	e.OnRename = func(p string, dir bool) { got = append(got, fmt.Sprintf("rename %s:%v", filepath.Base(p), dir)) }
	e.OnTrash = func(p string, dir bool) { got = append(got, fmt.Sprintf("trash %s:%v", filepath.Base(p), dir)) }
	var opened []string
	e.OnOpen = func(p string) { opened = append(opened, p) }

	e.SetActive(filepath.Join(root, "b.txt"))
	e.tree.TypedKey(&fyne.KeyEvent{Name: fyne.KeyF2}) // no keyboard row yet: the active file
	w.Canvas().Focus(e.tree)                          // highlights the first row, a.txt
	e.tree.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDelete})
	if strings.Join(got, "|") != "rename b.txt:false|trash a.txt:false" || len(opened) != 0 {
		t.Errorf("keys did %q and opened %v", got, opened)
	}
}

// TestCollapseAll closes every open folder.
func TestCollapseAll(t *testing.T) {
	test.NewTempApp(t)
	root := t.TempDir()
	for _, d := range []string{"src/kernel", "docs"} {
		if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(d)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	e := New(root)
	e.tree.OpenBranch("src")
	e.tree.OpenBranch("src/kernel")
	e.tree.OpenBranch("docs")
	if len(e.Expanded()) != 3 {
		t.Fatalf("open: %v", e.Expanded())
	}
	e.CollapseAll()
	if got := e.Expanded(); len(got) != 0 {
		t.Errorf("still open after Collapse All: %v", got)
	}
}

// walkAt calls f with every visible object and its absolute position, parents before
// children (so later calls are on top), as Fyne's driver walks the canvas.
func walkAt(o fyne.CanvasObject, at fyne.Position, f func(fyne.CanvasObject, fyne.Position)) {
	if o == nil || !o.Visible() {
		return
	}
	at = at.Add(o.Position())
	f(o, at)
	var kids []fyne.CanvasObject
	switch x := o.(type) {
	case *fyne.Container:
		kids = x.Objects
	case fyne.Widget:
		kids = test.WidgetRenderer(x).Objects()
	}
	for _, k := range kids {
		walkAt(k, at, f)
	}
}

// clickTarget is the object Fyne's GL driver gives a click at pos to: the topmost object under
// it that takes any mouse event, Tappable or not (fyne/internal/driver/glfw/window.go). Fyne's
// test.Tap and test.TapCanvas look for Tappable objects only, which hid rows that took no clicks.
func clickTarget(c fyne.Canvas, pos fyne.Position) fyne.CanvasObject {
	var found fyne.CanvasObject
	walkAt(c.Content(), fyne.Position{}, func(o fyne.CanvasObject, at fyne.Position) {
		sz := o.Size()
		if pos.X < at.X || pos.Y < at.Y || pos.X >= at.X+sz.Width || pos.Y >= at.Y+sz.Height {
			return
		}
		switch o.(type) {
		case fyne.Tappable, fyne.SecondaryTappable, fyne.DoubleTappable, fyne.Focusable, desktop.Mouseable:
			found = o
		}
	})
	return found
}

// TestRowsTakeClicks: a click on a row, hit-tested as the real driver does,
// reaches a Tappable object; one click selects a file and shows it, or opens or closes a folder,
// at once; a second soon after opens the file for editing and leaves a folder as it is.
func TestRowsTakeClicks(t *testing.T) {
	test.NewTempApp(t)
	root := t.TempDir()
	os.Mkdir(filepath.Join(root, "src"), 0o755)
	os.WriteFile(filepath.Join(root, "src", "main.c"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(root, "a.txt"), []byte("x"), 0o644)
	e := New(root)
	w := test.NewTempWindow(t, e.Widget())
	w.Resize(fyne.NewSize(300, 300))
	var opened, shown []string
	e.OnOpen = func(p string) { opened = append(opened, filepath.Base(p)) }
	e.OnPreview = func(p string) { shown = append(shown, filepath.Base(p)) }
	clock := time.Now()
	now = func() time.Time { return clock }
	t.Cleanup(func() { now = time.Now })
	rowAt := func(name string) fyne.Position {
		var pos fyne.Position
		found := false
		walkAt(w.Canvas().Content(), fyne.Position{}, func(o fyne.CanvasObject, at fyne.Position) {
			if r, ok := o.(*row); ok && filepath.Base(r.id) == name {
				sz := r.Size() // its middle: clear of the tree's expand arrow on its left
				pos, found = at.AddXY(sz.Width/2, sz.Height/2), true
			}
		})
		if !found {
			t.Fatalf("no row %s", name)
		}
		return pos
	}
	at := rowAt("a.txt")
	target := clickTarget(w.Canvas(), at)
	tap, ok := target.(fyne.Tappable)
	if !ok {
		t.Fatalf("a click on a row reaches %T, which drops it", target)
	}
	tap.Tapped(&fyne.PointEvent{Position: at})
	if e.Selected() != "a.txt" || len(opened) != 0 || len(shown) != 1 || shown[0] != "a.txt" {
		t.Errorf("one click: selected %q, opened %v, showed %v", e.Selected(), opened, shown)
	}
	if _, waits := target.(fyne.DoubleTappable); waits {
		t.Error("the driver holds every click back to see whether a second one follows")
	}
	tap.Tapped(&fyne.PointEvent{Position: at})
	if len(opened) != 1 || opened[0] != "a.txt" {
		t.Errorf("a double click opened %v", opened)
	}
	clock = clock.Add(5 * time.Second)
	tap.Tapped(&fyne.PointEvent{Position: at})
	clock = clock.Add(5 * time.Second)
	tap.Tapped(&fyne.PointEvent{Position: at})
	if len(opened) != 1 || len(shown) != 3 {
		t.Errorf("two slow clicks: opened %v, showed %v", opened, shown)
	}
	src := clickTarget(w.Canvas(), rowAt("src"))
	src.(fyne.Tappable).Tapped(&fyne.PointEvent{})
	if !e.tree.IsBranchOpen("src") {
		t.Error("one click did not open the folder")
	}
	src.(fyne.Tappable).Tapped(&fyne.PointEvent{})
	if !e.tree.IsBranchOpen("src") {
		t.Error("a double click opened the folder and closed it again")
	}
	clock = clock.Add(5 * time.Second)
	src.(fyne.Tappable).Tapped(&fyne.PointEvent{})
	if e.tree.IsBranchOpen("src") {
		t.Error("a later click did not close the folder")
	}
}
