package shell

import (
	"net/url"
	"os"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/obstinix/PyxForge/internal/buildinfo"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/marks"
)

// TestAbout: the dialog and Settings › About say the same: what PyxForge is made with, with the two
// logos, whom it thanks, who made it, its licence and that it is affiliated with nobody it names; every
// name leads to a page over https.
func TestAbout(t *testing.T) {
	s, _ := newTestShell(t)
	s.win.Resize(fyne.NewSize(1440, 900))
	read := func(root fyne.CanvasObject) (string, int) {
		var words []string
		logos := 0
		for _, o := range test.LaidOutObjects(root) {
			switch o := o.(type) {
			case *marks.Mark:
				logos++
				if o.OnTapped == nil {
					t.Errorf("%s leads nowhere", o.AccessibilityLabel())
				}
			case *kit.Text:
				words = append(words, o.Text)
			case *widget.RichText:
				words = append(words, o.String())
			case *kit.Link:
				words = append(words, o.Text)
				if u, err := url.Parse(o.Tip); err != nil || u.Scheme != "https" || u.Host == "" {
					t.Errorf("%s leads to %q", o.Text, o.Tip)
				}
			}
		}
		return strings.Join(words, "\n"), logos
	}
	s.about()
	dialog, inDialog := read(s.win.Canvas().Overlays().Top())
	s.modals[len(s.modals)-1].hide()
	s.openSettingsAt("about")
	page, inPage := read(s.settingsUI.layer)
	if inDialog != 2 || inPage != 2 {
		t.Errorf("%d logos in the dialog, %d in Settings", inDialog, inPage)
	}
	want := []string{aboutMade, aboutNames, "Apache License 2.0", "obstinix", "t7-rehan", aboutTestedBy, buildinfo.Read().Go}
	for _, x := range thanks {
		want = append(want, x.name, x.what)
	}
	for _, x := range want {
		for name, got := range map[string]string{"the dialog": dialog, "Settings": page} {
			if !strings.Contains(got, x) {
				t.Errorf("%s does not say %q", name, x)
			}
		}
	}
}

// TestCopyBuildDetails: what is copied for a report says which build it is, and not which folder is open.
func TestCopyBuildDetails(t *testing.T) {
	s, root := newTestShell(t)
	s.copyBuildFacts()
	got := s.app.Clipboard().Content()
	for _, x := range []string{"PyxForge " + buildinfo.Friendly(), "Version: " + buildinfo.Version, "Platform: "} {
		if !strings.Contains(got, x) {
			t.Errorf("the details do not say %q:\n%s", x, got)
		}
	}
	if strings.Contains(got, root) || !strings.Contains(strings.Join(factValues(s), "\n"), root) {
		t.Errorf("the folder is shown %v, and copied %v", factValues(s), strings.Contains(got, root))
	}
}

func factValues(s *Shell) (out []string) {
	for _, f := range s.buildFacts() {
		out = append(out, f[1])
	}
	return out
}

// TestLicences: the licences of what PyxForge includes are there to open, in a checkout as in a package.
func TestLicences(t *testing.T) {
	p := licencesPath()
	b, err := os.ReadFile(p)
	if err != nil || !strings.Contains(string(b), "Fyne logo") {
		t.Errorf("%q: %v", p, err)
	}
}
