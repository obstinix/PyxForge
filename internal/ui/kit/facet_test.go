package kit

import (
	"testing"

	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// TestFacetMedallion (Phase 9): an empty state's medallion is the same stone every time for one
// kind and a different one for another; it has one accent facet, on the outer band; and its
// icon, a graphic, keeps 3:1 against the apex facets it sits on in every theme and accent.
func TestFacetMedallion(t *testing.T) {
	a, b := FacetTriangles("terminal", 64, 74), FacetTriangles("terminal", 64, 74)
	c := FacetTriangles("search", 64, 74)
	if len(a) != 18 {
		t.Fatalf("%d facets, want 18", len(a))
	}
	same, differs, accents := true, false, 0
	for i := range a {
		same = same && a[i] == b[i]
		differs = differs || a[i].P != c[i].P
		if a[i].Accent {
			accents++
			if i%3 == 0 {
				t.Error("the accent facet is under the icon")
			}
		}
		if a[i].Light < 0 || a[i].Light > 1 {
			t.Errorf("facet %d is lit %v", i, a[i].Light)
		}
	}
	if !same || !differs || accents != 1 {
		t.Errorf("same stone for one kind %v, another for another %v, %d accent facets", same, differs, accents)
	}
	for _, p := range theme.Palettes {
		for _, ac := range theme.Accents {
			tk := theme.Resolve(p, ac)
			for i, tr := range a {
				if i%3 != 0 { // the six facets round the apex are under the icon
					continue
				}
				bg := facetColour(tk, tr.Light, tr.Accent)
				if r := theme.Contrast(tk.Text.Secondary, bg); r < 3 {
					t.Errorf("%s/%s: the icon on a facet lit %.2f (accent %v) is %.2f:1", p.Name, ac.Name, tr.Light, tr.Accent, r)
				}
			}
		}
	}
}
