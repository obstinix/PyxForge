package shell

import (
	"errors"
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"github.com/obstinix/PyxForge/internal/git"
	"github.com/obstinix/PyxForge/internal/templates"
	"github.com/obstinix/PyxForge/internal/toolchain"
	"github.com/obstinix/PyxForge/internal/ui/kit"
)

// noticed is what a person can notice of the window: what it shows, a word in the status bar or the
// notification history, something opened over it, where the keys go, the terminals, the clipboard.
func noticed(s *Shell) string {
	c := s.win.Canvas()
	h := fnv.New64a()
	var look func(o fyne.CanvasObject, at fyne.Position)
	look = func(o fyne.CanvasObject, at fyne.Position) {
		if o == nil || !o.Visible() {
			return
		}
		at = at.Add(o.Position())
		fmt.Fprint(h, at, o.Size())
		switch o := o.(type) {
		case *fyne.Container:
			for _, child := range o.Objects {
				look(child, at)
			}
		case fyne.Widget:
			for _, child := range test.WidgetRenderer(o).Objects() {
				look(child, at)
			}
		case *canvas.Text:
			fmt.Fprint(h, o.Text, o.Color)
		case *canvas.Rectangle:
			fmt.Fprint(h, o.FillColor, o.StrokeColor)
		case *canvas.Image:
			if o.Resource != nil {
				fmt.Fprint(h, o.Resource.Name())
			}
		}
	}
	look(c.Content(), fyne.Position{})
	for _, o := range c.Overlays().List() {
		look(o, fyne.Position{})
	}
	return fmt.Sprintf("%x %d %d %d %p %d %q %s", h.Sum64(), s.noteGen, len(s.notes.History()), len(s.modals),
		c.Focused(), len(s.term.sessions), s.app.Clipboard().Content(), s.win.Title())
}

// TestNoCommandIsSilent runs every command with no folder open, with a folder, and with a file in
// the editor. None may panic, and none may be dead without a word: a command does something that
// can be noticed, or it is greyed out with a reason and says that reason when it is run all the
// same.
func TestNoCommandIsSilent(t *testing.T) {
	leave := map[string]bool{
		"app.exit":    true, // ends the program
		"tools.check": true, // needs the probe that tests leave out, and reports what it finds
	}
	boot, _ := templates.ByID("boot-sector")
	for _, with := range []string{"no folder", "a folder", "a file"} {
		t.Run(strings.ReplaceAll(with, " ", "-"), func(t *testing.T) {
			root := ""
			if with != "no folder" {
				root = filepath.Join(t.TempDir(), "boot-sector")
				if err := templates.Create(root, "boot-sector", boot); err != nil {
					t.Fatal(err)
				}
			}
			var s *Shell
			var q queue
			var windows int
			fresh := func() {
				if s != nil {
					s.StopAll()
				}
				windows++
				q = make(queue, 4096)
				s = NewWithOptions(test.NewTempApp(t), root, Options{Editor: true, Dispatch: q.post})
				s.win.Resize(fyne.NewSize(1000, 680))
				q.rest()
			}
			// ready closes what the last command opened and brings the file back. A command that went to
			// another folder, or left many terminals, has a new window after it.
			ready := func() {
				if s.group.currentShell() != s || s.root != root || len(s.term.sessions) > 3 {
					fresh()
				}
				s.closeMenu()
				s.palette.Hide()
				for n := len(s.modals); n > 0; n-- {
					s.modals[n-1].hide()
				}
				for o := s.win.Canvas().Overlays(); o.Top() != nil; {
					o.Remove(o.Top())
				}
				if with == "a file" && s.activeDoc() == nil {
					s.OpenFile(filepath.Join(root, "boot.asm"))
				}
				q.rest()
			}
			// run runs a command and waits until something can be noticed of it.
			run := func(id string, wait time.Duration) bool {
				c, _ := s.cmds.Get(id)
				why, before := s.whyNot(id), noticed(s)
				c.Run()
				for deadline := time.Now().Add(wait); noticed(s) == before; q.rest() {
					if time.Now().After(deadline) {
						return false
					}
				}
				if h := s.notes.History(); !why.none() && (len(h) == 0 || h[0].Title != why.title) {
					t.Errorf("%s (%s) is greyed out because %q, but does not say so when it is run", id, c.Title, why.title)
				}
				return true
			}
			fresh()
			t.Cleanup(func() { s.StopAll() })
			tried := 0
			for _, c := range s.cmds.All() {
				if leave[c.ID] || !firstOfItsKind(c.ID) || with == "a folder" && !needsAFile(c.ID) {
					continue
				}
				tried++
				func() {
					defer func() {
						if r := recover(); r != nil {
							t.Errorf("%s (%s) panics: %v", c.ID, c.Title, r)
							fresh()
						}
					}()
					ready()
					if run(c.ID, 200*time.Millisecond) {
						return
					}
					// What it asks for may be so already after the commands before it.
					fresh()
					ready()
					if !run(c.ID, 5*time.Second) {
						t.Errorf("%s (%s) does nothing and says nothing", c.ID, c.Title)
					}
				}()
			}
			t.Logf("%d commands, %d windows", tried, windows)
		})
	}
}

// firstOfItsKind leaves out the commands that are one command for each theme, accent, setting or
// panel, but for one of each: Settings alone is thousands of widgets, sixty times over.
func firstOfItsKind(id string) bool {
	for prefix, one := range map[string]string{"prefs.theme.": "prefs.theme.nord", "prefs.accent.": "prefs.accent.theme",
		"settings.row.": "settings.row.general.1"} {
		if strings.HasPrefix(id, prefix) {
			return id == one
		}
	}
	return !strings.Contains(id, ".to.") || strings.HasPrefix(id, "panel.git.")
}

// needsAFile reports whether a command may do something else with a file in the editor than without
// one: the others are the same in a folder with and without.
func needsAFile(id string) bool {
	group, _, _ := strings.Cut(id, ".")
	return slices.Contains([]string{"file", "edit", "editor", "go", "view", "bookmarks", "notes", "run", "debug"}, group)
}

// TestMenuSaysWhy: a click on a greyed-out row says why, and leaves the menu open.
func TestMenuSaysWhy(t *testing.T) {
	s, _, _ := newEditorShell(t)
	s.win.Resize(fyne.NewSize(1000, 680))
	s.OpenMenu("File")
	p := s.openMenu
	for p.menu.At() == nil || p.menu.At().Label != "Open recent…" {
		p.menu.Step(1)
	}
	if why := p.menu.Why(p.menu.At()); why != "Nothing recent yet. Files and folders you open are listed here." {
		t.Errorf("Open Recent… is greyed out because %q", why)
	}
	p.menu.Choose()
	if h := s.notes.History(); len(h) != 1 || h[0].Title != "Nothing recent yet" || !p.Visible() {
		t.Errorf("a click on it: %+v, the menu open: %v", h, p.Visible())
	}
}

// TestMenuKeys: an open menu has the keyboard. The arrows go through it and from one menu to the
// next, Enter runs the row, Escape closes it, and what had the keyboard gets it back.
func TestMenuKeys(t *testing.T) {
	s, root, q := newEditorShell(t)
	s.win.Resize(fyne.NewSize(1000, 680))
	f := filepath.Join(root, "a.txt")
	if err := os.WriteFile(f, []byte("some text\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.OpenFile(f)
	q.pumpUntil(t, "the editor focused", func() bool { return editorFocused(s) })
	press := func(k fyne.KeyName) {
		t.Helper()
		s.win.Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: k})
	}

	s.activeDoc().ed.SelectAll()
	s.OpenMenu("File")
	press(fyne.KeyRight)
	if !s.openMenu.Visible() || s.openMenu.bar != 1 {
		t.Fatalf("Right in File opened menu %d", s.openMenu.bar)
	}
	for it, why := range s.menuWhy {
		if it.Label == "Copy" {
			t.Errorf("Copy is greyed out (%s): Edit was built while File had the keyboard", why.title)
		}
	}
	press(fyne.KeyLeft)
	press(fyne.KeyLeft)
	if s.openMenu.bar != len(menus)-1 {
		t.Errorf("Left in File opened menu %d, not the last", s.openMenu.bar)
	}
	press(fyne.KeyEscape)
	if s.openMenu.Visible() || !editorFocused(s) {
		t.Fatal("Escape did not close the menu and give the editor the keyboard back")
	}

	s.OpenMenu("Edit")
	press(fyne.KeyEnd)
	press(fyne.KeyReturn) // Find and Replace
	if s.openMenu.Visible() || !s.find.box.Visible() {
		t.Error("Enter on the last row of Edit did not open Find and Replace")
	}

	// The pointer on another title, while a menu is open, opens that one in its place.
	s.OpenMenu("File")
	go4 := s.menuBar.Objects[3]
	at := fyne.CurrentApp().Driver().AbsolutePositionForObject(go4).AddXY(4, 4)
	s.openMenu.layer.Objects[0].(*menuCatcher).MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{AbsolutePosition: at}})
	if s.openMenu.bar != 3 {
		t.Errorf("the pointer on Go left menu %d open", s.openMenu.bar)
	}
	s.closeMenu()
}

// TestPaletteSaysWhy: the palette lists what cannot run now behind what can, with the reason.
func TestPaletteSaysWhy(t *testing.T) {
	s, _, _ := newEditorShell(t)
	s.ShowCommands()
	seen := ""
	for _, it := range s.palette.Results() {
		if it.Title == "Save" || strings.HasSuffix(it.Title, ": Save") {
			seen = it.Why
		}
	}
	if seen != "Nothing to save" {
		t.Errorf("Save in the palette says %q", seen)
	}
}

// TestGitCommandsSayWhy: before Git has read the folder its commands say that, not that there is no
// repository; the diff, which reads it itself, runs. Then they say what Git said.
func TestGitCommandsSayWhy(t *testing.T) {
	a, root := test.NewTempApp(t), t.TempDir()
	gitInit(t, root)
	file := filepath.Join(root, "boot.asm")
	if err := os.WriteFile(file, []byte("org 0x7c00\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	q := make(queue, 1024)
	s := NewWithOptions(a, root, Options{Editor: true, Dispatch: q.post})
	t.Cleanup(func() { s.stopEditor(); s.term.stop() })
	if !s.startNative() {
		t.Fatal("no editor")
	}
	s.OpenFile(file)
	want := func(when string, whys map[string]string) {
		t.Helper()
		for id, why := range whys {
			if got := s.whyNot(id).title; got != why {
				t.Errorf("%s, %s says %q, want %q", when, id, got, why)
			}
		}
	}
	reading := gitReading.title
	want("before Git has read the folder", map[string]string{"git.stageAll": reading, "git.fetch": reading, "git.init": reading, "git.diffCurrent": ""})
	s.gitp.refresh() // as New does
	q.pumpUntil(t, "the status", func() bool { return s.gitp.loaded && !s.gitp.running })
	want("in a repository", map[string]string{"git.stageAll": "", "git.fetch": "", "git.init": "Already a Git repository", "git.diffCurrent": ""})
	for err, said := range map[error]string{git.ErrNoRepo: "Not a Git repository", errors.New("fatal: bad index"): "Git status unavailable",
		&toolchain.MissingError{Program: "git"}: "Git is not installed"} {
		s.gitp.repo = nil
		s.gitp.show(nil, git.Status{}, nil, err)
		want(err.Error(), map[string]string{"git.stageAll": said, "git.fetch": said, "git.init": "", "git.diffCurrent": said})
	}
}

// TestDropdownListIsAMenu: a dropdown's list opens on the menus' material, as wide as the dropdown,
// and takes the keyboard.
func TestDropdownListIsAMenu(t *testing.T) {
	s, _, _ := newEditorShell(t)
	s.win.Resize(fyne.NewSize(1000, 680))
	s.openSettingsAt("appearance")
	d := s.settingsUI.rows[prefMaterial].Control.(*kit.Dropdown)
	test.Tap(d)
	p := s.openMenu
	if p == nil || !p.Visible() || !p.float.Glass || p.float.Size().Width < d.Size().Width {
		t.Fatalf("the dropdown's list: %+v", p)
	}
	if on := s.settingsUI.rows[prefGlassTint].Control.(*kit.Slider); on.Disabled() {
		t.Error("Glass intensity is greyed out on glass")
	}
	keys := s.win.Canvas().Focused()
	keys.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown}) // Flat is the first
	keys.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if p.Visible() || d.Selected != materialFlat {
		t.Fatalf("Enter on Flat left %q chosen", d.Selected)
	}
	t.Cleanup(func() { s.setMaterial(true, glassBlurStep(s.app.Preferences())) })
	for _, id := range []string{prefGlassBlur, prefGlassTint, prefGlassEdge} {
		if !s.settingsUI.rows[id].Control.(*kit.Slider).Disabled() {
			t.Errorf("%s can be changed on Flat, where it shows nowhere", id)
		}
	}
}
