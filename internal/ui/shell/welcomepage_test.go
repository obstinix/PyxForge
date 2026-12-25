package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/ui/asciiart"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/mdview"
	"github.com/obstinix/PyxForge/internal/ui/theme"
	"github.com/obstinix/PyxForge/internal/workspace"
)

// welcomeRows are the page's rows in order.
func welcomeRows(s *Shell) (out []*welcomeRow) {
	walkObjects(s.welcome.Content, func(o fyne.CanvasObject) {
		if r, ok := o.(*welcomeRow); ok {
			out = append(out, r)
		}
	})
	return out
}

// find is the first object of a kind drawn under o that is what is looked for.
func find[T fyne.CanvasObject](o fyne.CanvasObject, is func(T) bool) (found T, ok bool) {
	walkObjects(o, func(o fyne.CanvasObject) {
		if w, isT := o.(T); isT && !ok && is(w) {
			found, ok = w, true
		}
	})
	return found, ok
}

func emptyShell(t *testing.T, opts Options) (*Shell, queue) {
	t.Helper()
	q := make(queue, 1024)
	opts.Dispatch = q.post
	s := NewWithOptions(test.NewTempApp(t), "", opts)
	noToastExpiry(s)
	t.Cleanup(func() { s.group.currentShell().Shutdown() })
	return s, q
}

// TestWelcomePage: the page has the six ways to start with their keys, exactly one of them the
// main action, the links and the check; a first visit is offered the boot sector instead of an
// empty column, and a later one its projects.
func TestWelcomePage(t *testing.T) {
	s, _ := emptyShell(t, Options{})
	want := []string{"Open folder…", "New project…", "Clone repository…", "Open file…", "New file", "All commands", "Boot your first sector"}
	var got []string
	main := 0
	for _, r := range welcomeRows(s) {
		got = append(got, r.title)
		if r.primary {
			main++
		}
	}
	if !slices.Equal(got, want) || main != 1 || !welcomeRows(s)[0].primary {
		t.Errorf("rows %q, %d main actions", got, main)
	}
	for id, title := range map[string]string{"file.open": "Open file…", "file.new": "New file", "view.commands": "All commands"} {
		c, _ := s.cmds.Get(id)
		if r := welcomeRows(s)[slices.Index(got, title)]; c.Keys == "" || r.keys != c.Keys {
			t.Errorf("%s shows the key %q, the registry has %q", title, r.keys, c.Keys)
		}
	}
	for _, link := range []string{"What's new in ", "Set up tools", "Themes and settings", "Keyboard shortcuts", "Documentation"} {
		if _, ok := find(s.welcome.Content, func(b *kit.Button) bool { return strings.HasPrefix(b.Text, link) }); !ok {
			t.Errorf("no link %q", link)
		}
	}
	if _, ok := find(s.welcome.Content, func(c *widget.Check) bool { return c.Text == "Show this page on start-up" }); !ok {
		t.Error("no check for the page itself")
	}
	if _, ok := find(s.welcome.Content, func(b *asciiart.Backdrop) bool { return b.Visible() }); !ok {
		t.Error("the compass is not behind the page")
	}
	dir := t.TempDir()
	s.addRecent(prefRecentFolders, dir)
	s.refreshWelcomeRecent()
	rows := welcomeRows(s)
	if last := rows[len(rows)-1]; len(rows) != 7 || last.title != filepath.Base(dir) || last.offer {
		t.Errorf("with a project the last row is %q of %d", last.title, len(rows))
	}
}

// TestWelcomeFits: from the smallest window to a very large one, with ten projects whose paths are
// long, everything on the page is within its width, nothing lies over anything else, and what is
// too high for the window scrolls.
func TestWelcomeFits(t *testing.T) {
	s, _ := emptyShell(t, Options{})
	deep := t.TempDir()
	for i := range 10 {
		s.addRecent(prefRecentFolders, filepath.Join(deep, strings.Repeat("a long folder name ", 4), fmt.Sprintf("project number %d with a long name of its own", i)))
	}
	s.refreshWelcomeRecent()
	d := fyne.CurrentApp().Driver()
	for _, size := range []fyne.Size{fyne.NewSize(800, 640), fyne.NewSize(1024, 640), fyne.NewSize(1280, 800), fyne.NewSize(1440, 900), fyne.NewSize(2560, 1440)} {
		s.win.Resize(size)
		s.relayoutWelcome()
		page := s.welcomeScroll
		left := d.AbsolutePositionForObject(page).X
		right := left + page.Size().Width
		if h := page.Content.MinSize().Height; page.Content.Size().Height < h {
			t.Errorf("%v: the page is %v high and needs %v", size, page.Content.Size().Height, h)
		}
		var at []fyne.Position
		walkObjects(page.Content, func(o fyne.CanvasObject) {
			switch o.(type) {
			case *welcomeRow, *kit.Button, *kit.IconButton, *widget.Check, *kit.Badge:
			default:
				return
			}
			p, z := d.AbsolutePositionForObject(o), o.Size()
			if p.X < left || p.X+z.Width > right+0.5 || z.Width < o.MinSize().Width-0.5 || z.Height < o.MinSize().Height-0.5 {
				t.Errorf("%v: %T at %v, %v, is outside the page (%v to %v) or cut", size, o, p, z, left, right)
			}
			if _, row := o.(*welcomeRow); row {
				at = append(at, p)
			}
		})
		if len(at) != 16 {
			t.Fatalf("%v: %d rows", size, len(at))
		}
		for i := 1; i < len(at); i++ {
			if at[i].X == at[i-1].X && at[i].Y < at[i-1].Y+welcomeRowHeight {
				t.Errorf("%v: row %d lies over row %d", size, i, i-1)
			}
		}
		if words := s.welcomeWords(); len(words) != 2 || words[0].W < 300 || words[1].Y <= words[0].Y {
			t.Errorf("%v: the words are at %v", size, words)
		}
	}
}

// TestWelcomeByKeyboard: the arrow keys go through the rows, and Enter runs one.
func TestWelcomeByKeyboard(t *testing.T) {
	s, _ := emptyShell(t, Options{})
	rows, c := welcomeRows(s), s.win.Canvas()
	c.Focus(rows[0])
	for _, want := range rows[1:4] {
		c.Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
		if c.Focused() != fyne.Focusable(want) {
			t.Fatalf("Down went to %T, not to %q", c.Focused(), want.title)
		}
	}
	c.Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	if c.Focused() != fyne.Focusable(rows[2]) {
		t.Error("Up does not go back")
	}
	c.Focus(rows[5])
	c.Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if !s.palette.Visible() {
		t.Error("Enter on All Commands did not open them")
	}
}

// TestBootYourFirstSector: the offer makes the example in the projects folder, opens it as a
// trusted project with its source in the editor, and the line under the terminal goes from Build to
// Run to Debug as each is done, never back, and can be closed.
func TestBootYourFirstSector(t *testing.T) {
	projects := filepath.Join(t.TempDir(), "PyxForge Projects")
	defer func(f func() (string, error)) { projectsFolder = f }(projectsFolder)
	projectsFolder = func() (string, error) { return projects, nil }
	trust := &workspace.TrustStore{Path: filepath.Join(t.TempDir(), "trust.json")}
	s, q := emptyShell(t, Options{Trust: trust})
	offer := welcomeRows(s)[6]
	offer.Tapped(nil)
	q.pumpUntil(t, "the example to open", func() bool { n := s.group.currentShell(); return n != s && n != nil && n.guide != nil })
	n := s.group.currentShell()
	noToastExpiry(n)
	dir := filepath.Join(projects, "boot-sector")
	if !sameFile(n.root, dir) || !n.trusted(dir) || n.open[filepath.Join(dir, "boot.asm")] == nil {
		t.Fatalf("root %s, trusted %v, tabs %v", n.root, n.trusted(dir), n.open)
	}
	if !n.panelShown("terminal") {
		t.Error("the terminal is not in view")
	}
	line := func() string { return strings.Join(texts(n.guideBox), " ") }
	key := func() string {
		b, _ := find(n.guideBox, func(*kit.Badge) bool { return true })
		if b == nil {
			return ""
		}
		return b.Text
	}
	for _, step := range []struct {
		reached      int
		says, button string
		command      string
	}{{guideBuild, "step 1 of 3", "Build", "build.run"}, {guideRun, "Step 2 of 3", "Run in QEMU", "run.run"}, {guideDebug, "Step 3 of 3", "Debug in QEMU", "run.debug"}} {
		n.reached(step.reached)
		if l := line(); !strings.Contains(l, step.says) || !strings.Contains(l, step.button) || key() != n.keyLabel(step.command) || key() == "" {
			t.Errorf("at %d the line is %q with the key %q", step.reached, l, key())
		}
	}
	n.reached(guideRun) // built again
	if !strings.Contains(line(), "Step 3") {
		t.Errorf("the guide went back: %q", line())
	}
	n.reached(guideDone)
	if l := line(); !strings.Contains(l, "the whole way") || key() != "" {
		t.Errorf("at the end: %q, key %q", l, key())
	}
	x, ok := find(n.guideBox, func(b *kit.IconButton) bool { return true })
	if !ok {
		t.Fatal("the guide cannot be closed")
	}
	x.Tapped(nil)
	if n.guide != nil || line() != "" {
		t.Error("closing the guide left it")
	}
}

// TestExampleProject: the example is made once and then belongs to the user: it is opened again as
// it is, a folder of that name with something else in it is left alone, and only an unchanged one
// counts as PyxForge's own.
func TestExampleProject(t *testing.T) {
	projects := t.TempDir()
	defer func(f func() (string, error)) { projectsFolder = f }(projectsFolder)
	projectsFolder = func() (string, error) { return projects, nil }
	dir, err := exampleProject()
	if err != nil || dir != filepath.Join(projects, "boot-sector") || !isExample(dir) {
		t.Fatalf("made %s (%v), PyxForge's own: %v", dir, err, isExample(dir))
	}
	source := filepath.Join(dir, "boot.asm")
	b, _ := os.ReadFile(source)
	// A checkout or an editor may have given it Windows' line ends.
	os.WriteFile(source, []byte(strings.ReplaceAll(string(b), "\n", "\r\n")), 0o644)
	if !isExample(dir) {
		t.Error("with other line ends it is not PyxForge's own")
	}
	os.WriteFile(source, append(b, "; mine\n"...), 0o644)
	if again, err := exampleProject(); err != nil || again != dir {
		t.Errorf("the second time it is %s (%v)", again, err)
	}
	if b, _ := os.ReadFile(source); !strings.HasSuffix(string(b), "; mine\n") {
		t.Error("the user's change is gone")
	}
	if isExample(dir) {
		t.Error("a changed example counts as PyxForge's own")
	}
	os.WriteFile(source, b, 0o644)
	os.WriteFile(filepath.Join(dir, "pyxforge.toml"), []byte("[profiles.boot]\ntool = \"evil\"\n"), 0o644)
	if isExample(dir) {
		t.Error("an example with other commands counts as PyxForge's own")
	}
	projects = t.TempDir()
	os.MkdirAll(filepath.Join(projects, "boot-sector", "thesis"), 0o755)
	if dir, err := exampleProject(); err != nil || dir != filepath.Join(projects, "boot-sector-2") {
		t.Errorf("beside a folder of the user's: %s, %v", dir, err)
	}
}

// TestASCIIArtSetting: Settings › Appearance › ASCII artwork takes the compass away from the Welcome
// page, the empty editor and the terminal, and the block from About, and brings them back.
func TestASCIIArtSetting(t *testing.T) {
	s, _ := emptyShell(t, Options{})
	s.win.Resize(fyne.NewSize(1200, 800))
	pieces := func() (n int) {
		for _, o := range []fyne.CanvasObject{s.editorEmpty, s.term.body} {
			o.Resize(fyne.NewSize(1000, 600))
			o.Refresh() // as a panel is when it comes into view after a change (freshen)
			walkObjects(o, func(o fyne.CanvasObject) {
				if _, ok := o.(*asciiart.Piece); ok {
					n++
				}
			})
		}
		return n
	}
	block := func() bool {
		s.about()
		defer func() { s.modals[len(s.modals)-1].hide() }()
		_, ok := find(s.win.Canvas().Overlays().Top(), func(*asciiart.Block) bool { return true })
		return ok
	}
	s.editorEmpty.Show()
	if s.welcomeArt.Hidden || pieces() != 2 || !block() {
		t.Fatalf("on: the page %v, %d pieces, the block %v", !s.welcomeArt.Hidden, pieces(), block())
	}
	s.openSettingsAt("appearance")
	sw := s.settingsUI.rows[prefASCIIArt].Control.(*kit.Switch)
	sw.Tapped(nil)
	s.closeSettings()
	if !s.welcomeArt.Hidden || pieces() != 0 || block() || ASCIIArt(s.app) {
		t.Errorf("off: the page %v, %d pieces, the block %v", !s.welcomeArt.Hidden, pieces(), block())
	}
	s.app.Preferences().SetBool(prefASCIIArt, true)
	s.syncArt()
	if s.welcomeArt.Hidden || pieces() != 2 {
		t.Error("on again, it did not come back")
	}
}

// TestHeroGivesWay: the piece stands over the words where there is room, beside them in a low
// panel, and not at all in a narrow one; the words are always there, inside.
func TestHeroGivesWay(t *testing.T) {
	s, _ := emptyShell(t, Options{})
	h := s.newHero(150, 300, false, widget.NewLabel("No terminal session"))
	c := h.(*fyne.Container)
	piece, words := c.Objects[0], c.Objects[1]
	for name, v := range map[string]struct {
		size         fyne.Size
		shown, above bool
	}{"large": {fyne.NewSize(900, 500), true, true}, "low": {fyne.NewSize(900, 190), true, false}, "narrow": {fyne.NewSize(300, 500), false, false}, "very low": {fyne.NewSize(900, 90), false, false}} {
		h.Resize(v.size)
		above := piece.Position().Y+piece.Size().Height <= words.Position().Y
		if piece.Visible() != v.shown || v.shown && above != v.above {
			t.Errorf("%s: the piece shows %v, above the words %v", name, piece.Visible(), above)
		}
		if p := words.Position(); p.X < 0 || p.Y < 0 || p.X+words.Size().Width > v.size.Width || p.Y+words.Size().Height > v.size.Height {
			t.Errorf("%s: the words are at %v, %v, outside %v", name, p, words.Size(), v.size)
		}
	}
}

// TestWhatsNew: the link opens the changelog that is shipped, as a page to read.
func TestWhatsNew(t *testing.T) {
	s, _, _ := newNativeShell(t, nil)
	s.openSettingsAt("general") // which has a link to it as well, and would cover it
	s.openChangelog()
	tab := s.editors.Selected()
	if tab == nil || tab.Text != "Changelog" || s.settingsUI != nil {
		t.Fatalf("the tab in front is %v, Settings open %v", tab, s.settingsUI != nil)
	}
	if _, ok := s.win.Canvas().Focused().(*mdview.View); !ok {
		t.Errorf("the keys go to %T, not to the page", s.win.Canvas().Focused())
	}
	s.openChangelog()
	if n := len(s.allTabs()); n != 1 {
		t.Errorf("%d tabs; the page is one, however often it is opened", n)
	}
	// A link from one document to another opens it, and one to a heading goes there.
	s.openDoc("ACCESSIBILITY.md")
	h := s.notesHost()
	h.previewLink("", docPath("ACCESSIBILITY.md"), mdview.Link{Target: "KEYMAP.md"})
	if got := s.editors.Selected().Text; got != "Keyboard shortcuts" {
		t.Errorf("the link to KEYMAP.md shows %q", got)
	}
	if !h.previews[docPath("ACCESSIBILITY.md")].view.Jump("screen-readers") {
		t.Error("no heading for #screen-readers")
	}
	page := h.previews[docPath("KEYMAP.md")].view
	before := page.Segments()[0]
	s.SetSelection(theme.Selection{PaletteID: theme.InkPaper.ID, AccentID: theme.Amber.ID})
	if page.Segments()[0] == before {
		t.Error("the page is not drawn again in the new theme")
	}
	for _, it := range s.allTabs() {
		s.removeTab(it)
	}
	if len(h.previews) != 0 {
		t.Errorf("%d closed pages are kept", len(h.previews))
	}
}
