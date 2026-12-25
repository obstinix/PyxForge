package shell

import (
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"

	"github.com/obstinix/PyxForge/internal/shipdocs"
)

// TestHelpOpensShippedDocs: Help > Documentation… lists every shipped document, found on disk
// (here in the source checkout, where the packagers read them), and shows the chosen one as a page,
// whose button opens its text in the editor; nothing is fetched.
func TestHelpOpensShippedDocs(t *testing.T) {
	s, _, _ := newEditorShell(t)
	for _, d := range shipdocs.List {
		if docPath(d.Name) == "" {
			t.Errorf("%s is not found", d.Name)
		}
	}
	if !s.Commands().Run("help.docs") || !s.palette.Visible() {
		t.Fatal("Help > Documentation… did not list the documents")
	}
	items := s.palette.Results()
	if len(items) != len(shipdocs.List) {
		t.Fatalf("%d documents listed", len(items))
	}
	for _, it := range items {
		if strings.Contains(it.Detail, "not installed") {
			t.Errorf("%s: %s", it.Title, it.Detail)
		}
		if it.Title == "Keyboard shortcuts" {
			it.Run()
		}
	}
	s.palette.Hide()
	page := s.editors.Selected()
	if page == nil || page.Text != "Keyboard shortcuts" {
		t.Fatalf("choosing Keyboard shortcuts shows %v", page)
	}
	test.Tap(findButton(page.Content, "Open as text"))
	if d := s.activeDoc(); d == nil || filepath.Base(d.path) != "KEYMAP.md" {
		t.Error("Open as text did not open KEYMAP.md in the editor")
	}
}
