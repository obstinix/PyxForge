package shell

import (
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2/test"

	"github.com/obstinix/PyxForge/internal/ui/theme"
	"github.com/obstinix/PyxForge/internal/workspace"
)

// TestRibbonHasNoDeadEntries walks every ribbon entry: each opens a working panel, or runs
// what it names (owner review gate 8).
func TestRibbonHasNoDeadEntries(t *testing.T) {
	root := t.TempDir()
	machineToml(t, root)
	q := make(queue, 1024)
	s := NewWithOptions(test.NewTempApp(t), root, Options{Editor: true, Dispatch: q.post})
	noToastExpiry(s)
	t.Cleanup(func() { s.stopEditor(); s.term.stop() })
	entries := s.ribbonEntries()
	if len(entries) < 10 {
		t.Fatalf("only %d ribbon entries", len(entries))
	}
	for _, e := range entries {
		switch {
		case e.panel != "":
			if s.panelShown(e.panel) && s.panels[e.panel].where.id == areaLeft {
				s.ToggleExplorer() // a second click would hide it: start hidden
			}
			s.ribbonPick(e.id)
			if !s.panelShown(e.panel) {
				t.Errorf("ribbon %q did not show the %s panel", e.label, e.panel)
			}
			if c := s.panels[e.panel].item.Content; c == nil {
				t.Errorf("ribbon %q shows a panel with nothing in it", e.label)
			}
		case e.run == nil:
			t.Errorf("ribbon %q neither shows a panel nor runs anything", e.label)
		}
	}
	// The actions: the Graph opens its tab, Dev Log a note, Settings the Settings window.
	before := len(s.allTabs())
	s.ribbonPick("graph")
	if len(s.allTabs()) != before+1 {
		t.Error("the Graph entry opened no tab")
	}
	s.ribbonPick("settings")
	if s.settingsUI == nil {
		t.Error("the Settings entry did not open Settings")
	}
}

// TestPanelsMoveAndPersist: a panel moved to another area stays there in the next session,
// and a saved layout survives a restart; Reset Layout puts everything home.
func TestPanelsMoveAndPersist(t *testing.T) {
	a := test.NewTempApp(t)
	root := t.TempDir()
	store := &workspace.StateStore{Dir: t.TempDir()}
	q := make(queue, 1024) // showing Git refreshes it on a worker: its result waits here
	s := NewWithOptions(a, root, Options{State: store, Dispatch: q.post})
	noToastExpiry(s)
	s.movePanel("problems", areaRight)
	if p := s.panels["problems"]; p.where == nil || p.where.id != areaRight || !s.panelShown("problems") {
		t.Fatal("Problems did not move to the right sidebar")
	}
	if !s.Commands().Run("panel.git.to.left") || s.panels["git"].where.id != areaLeft || !s.panelShown("git") {
		t.Fatal("Move Git to the Left Sidebar did not")
	}
	s.saveLayout("review")
	s.resetLayout()
	if s.panels["problems"].where.id != areaBottom || s.panels["git"].where.id != areaBottom {
		t.Fatal("Reset Layout left panels away from home")
	}
	s.useLayout("review")
	if s.panels["problems"].where.id != areaRight {
		t.Fatal("the saved layout did not put Problems back on the right")
	}
	s.saveState()

	r := NewWithOptions(a, root, Options{State: store, Dispatch: q.post})
	noToastExpiry(r)
	if p := r.panels["problems"]; p.where == nil || p.where.id != areaRight {
		t.Fatalf("after a restart Problems is in %v", p.where)
	}
	if _, ok := r.savedLayouts()["review"]; !ok {
		t.Fatal("the saved layout did not survive a restart")
	}
	r.hidePanel("problems")
	if r.panels["problems"].where != nil || r.panelShown("problems") {
		t.Fatal("Hide left the panel in place")
	}
	r.Commands().Run("panel.problems")
	if !r.panelShown("problems") {
		t.Fatal("Show Problems did not bring a hidden panel back")
	}
}

// TestDragPanelToAnotherArea: a panel's tab dragged off its row and let go over another area
// moves there; let go over its own, it stays.
func TestDragPanelToAnotherArea(t *testing.T) {
	s, _ := newTestShell(t)
	p := s.panels["log"]
	s.dragPanel(p, s.areaCentre(areaBottom), true)
	if p.where.id != areaBottom {
		t.Fatal("a drop on its own area moved it")
	}
	s.dragPanel(p, s.areaCentre(areaLeft), false)
	if s.ghost == nil || !s.ghost.Visible() {
		t.Fatal("no label while dragging a panel")
	}
	s.dragPanel(p, s.areaCentre(areaLeft), true)
	if p.where.id != areaLeft || s.ghost.Visible() {
		t.Fatalf("the drop left Log in %v", p.where.id)
	}
}

// TestPaletteReachesEverything: every panel, layout action, theme and setting has a command
// (owner review F9).
func TestPaletteReachesEverything(t *testing.T) {
	s, _ := newTestShell(t)
	for _, id := range s.panelOrder {
		for _, c := range []string{"panel." + id, "panel." + id + ".to.left", "panel." + id + ".to.bottom"} {
			if _, ok := s.Commands().Get(c); !ok {
				t.Errorf("no %s command", c)
			}
		}
	}
	for _, c := range []string{"layout.choose", "layout.save", "layout.reset", "prefs.theme"} {
		if _, ok := s.Commands().Get(c); !ok {
			t.Errorf("no %s command", c)
		}
	}
	_, rows := s.settingsIndex()
	if len(rows) < 10 {
		t.Fatalf("only %d settings", len(rows))
	}
	n := 0
	for _, c := range s.Commands().All() {
		if c.Category == "Setting" {
			n++
		}
	}
	if n != len(rows) {
		t.Errorf("%d setting commands for %d settings", n, len(rows))
	}
	if !s.Commands().Run("settings.page.files") || s.settingsUI == nil || s.settingsUI.current != "files" {
		t.Error("the Files & Explorer page command did not open it")
	}
}

// TestFontsApplyLive: choosing another interface or editor font, or line height, applies at
// once, without a restart (owner review F11).
func TestFontsApplyLive(t *testing.T) {
	s, root, _ := newEditorShell(t)
	if theme.FontUI != theme.Inter.Regular || theme.FontMono != theme.JetBrainsMono.Regular {
		t.Fatal("the defaults are not Inter and JetBrains Mono")
	}
	p := filepath.Join(root, "a.c")
	write(t, p, "int x;\n")
	s.OpenFile(p)
	ed := s.activeDoc().ed
	if got := ed.LineHeight; got != theme.EditorLineHeight {
		t.Fatalf("editor line height %v", got)
	}
	s.app.Preferences().SetString(prefUIFont, "geist")
	s.app.Preferences().SetFloat(prefEditorLineHigh, 1.8)
	s.applyFonts()
	if theme.FontUI != theme.Geist.Regular {
		t.Error("the interface font did not change")
	}
	if ed.LineHeight != 1.8 {
		t.Errorf("the open editor's line height is %v", ed.LineHeight)
	}
	s.app.Preferences().SetString(prefUIFont, theme.DefaultUIFont)
	s.app.Preferences().SetFloat(prefEditorLineHigh, theme.EditorLineHeight)
	s.applyFonts()
}

func TestLoadFontDir(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"Iosevka-Regular.ttf", "Iosevka-Bold.ttf", "notes.txt"} {
		os.WriteFile(filepath.Join(dir, n), theme.JetBrainsMono.Regular.Content(), 0o644)
	}
	ids := theme.LoadFontDir(dir)
	f := theme.FamilyByID("user:iosevka")
	if len(ids) != 1 || f == nil || f.Bold == nil || !f.User {
		t.Fatalf("loaded %v, family %+v", ids, f)
	}
}
