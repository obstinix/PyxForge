package shell

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/obstinix/PyxForge/internal/graph"
)

// TestGraphSymbols (Phase 12): the Graph view's Symbols switch builds the project graph again
// with each file's definitions and the calls between files, shown in the view; off, it is built
// without them. A file changed under a graph with symbols builds it again.
func TestGraphSymbols(t *testing.T) {
	s, root, q := newEditorShell(t)
	src := filepath.Join("..", "..", "graph", "testdata", "ld")
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		data, _ := os.ReadFile(filepath.Join(src, e.Name()))
		if err := os.WriteFile(filepath.Join(root, e.Name()), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s.openGraph()
	h := s.graphs
	q.pumpUntil(t, "the graph", func() bool { return h.g != nil && h.view.Graph() != nil })
	if h.g.HasSymbols() {
		t.Fatal("the graph was built with symbols by default")
	}
	gs := h.view.Settings()
	gs.Symbols = true
	h.view.SetSettings(gs)
	q.pumpUntil(t, "the graph with symbols", func() bool { return h.g != nil && h.g.HasSymbols() && h.view.Graph() == h.g })
	shown := 0
	for _, n := range h.g.Nodes {
		if n.Kind == graph.Symbol && h.view.Shown(n.ID) {
			shown++
		}
	}
	if shown == 0 {
		t.Error("no symbol is shown with Symbols on")
	}
	if !s.graphSettings().Symbols {
		t.Error("the Symbols choice was not kept")
	}

	before := h.g
	h.filesChanged([]string{filepath.Join(root, "kernel.c")})
	q.pumpUntil(t, "the graph built again after a change", func() bool { return h.g != nil && h.g != before })

	gs = h.view.Settings()
	gs.Symbols = false
	h.view.SetSettings(gs)
	q.pumpUntil(t, "the graph without symbols", func() bool { return h.g != nil && !h.g.HasSymbols() })
}
