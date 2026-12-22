package graphview

import (
	"fmt"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/obstinix/PyxForge/internal/graph"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// BenchmarkDraw paints a settled graph of 1,000 files and 3,000 links into a 1400x900 window.
func BenchmarkDraw(b *testing.B) {
	a := test.NewTempApp(b)
	a.Settings().SetTheme(theme.NewFyne(theme.Default))
	g := &graph.Graph{Root: "/p"}
	for i := range 1000 {
		g.Nodes = append(g.Nodes, graph.Node{ID: fmt.Sprintf("src/d%d/f%d.c", i%20, i), Dir: fmt.Sprintf("src/d%d", i%20), Ext: "c"})
	}
	g = rebuildIndex(g)
	x := uint64(88172645463325252)
	for range 3000 {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		if from, to := int(x%1000), int(x>>20%1000); from != to {
			g.Edges = append(g.Edges, graph.Edge{From: from, To: to, Kind: "include"})
		}
	}
	v := New()
	v.Dispatch = func(f func()) { f() }
	w := test.NewTempWindow(b, v)
	w.Resize(fyne.NewSize(1400, 900))
	v.SetGraph(g, 1)
	v.StopLayout()
	v.Settle(100)
	v.Fit()
	b.ReportAllocs()
	for b.Loop() {
		v.Refresh()
		w.Canvas().Capture()
	}
}
