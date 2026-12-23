package graphview

import (
	"fmt"
	"image"
	"image/draw"
	"testing"
	"time"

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

// codeGraph is a graph shaped like a project's: n files in folders of 25, each linked to a few in
// its own and to a hub.
func codeGraph(n int) *graph.Graph {
	g := &graph.Graph{Root: "/p"}
	for i := range n {
		g.Nodes = append(g.Nodes, graph.Node{ID: fmt.Sprintf("src/d%d/f%d.c", i/25, i), Dir: fmt.Sprintf("src/d%d", i/25), Ext: "c"})
	}
	for i := range n {
		for _, j := range []int{i / 25 * 25, i/25*25 + i*7%25, i * 13 % 40} {
			if i != j && j < n {
				g.Edges = append(g.Edges, graph.Edge{From: i, To: j, Kind: "include"})
			}
		}
	}
	return rebuildIndex(g)
}

// BenchmarkUIThreadFrame is what one new frame costs the window's own thread at 2560x1440: the
// view's Refresh, and Fyne's hand-over of the finished picture to the graphics driver, which
// converts any picture but an *image.RGBA pixel by pixel.
func BenchmarkUIThreadFrame(b *testing.B) {
	v, _ := benchView(b, 1500)
	v.Settle(100)
	v.Fit()
	var img image.Image = v.draw(2560, 1440)
	b.ReportAllocs()
	for b.Loop() {
		v.Refresh()
		if _, ok := img.(*image.RGBA); !ok {
			rgba := image.NewRGBA(image.Rect(0, 0, 2560, 1440))
			draw.Draw(rgba, rgba.Rect, img, image.Point{}, draw.Over)
		}
	}
}

// BenchmarkDrawFrame draws one frame at 2560x1440 (on a worker in the app).
func BenchmarkDrawFrame(b *testing.B) {
	v, _ := benchView(b, 1500)
	v.Settle(100)
	v.Fit()
	b.ReportAllocs()
	for b.Loop() {
		v.draw(2560, 1440)
	}
}

// BenchmarkHoverWhileMoving moves the pointer over the graph while its layout runs: the longest one
// movement holds the window's thread is reported as max-ms.
func BenchmarkHoverWhileMoving(b *testing.B) {
	v, _ := benchView(b, 1500)
	longest := time.Duration(0)
	i := 0
	for b.Loop() {
		if i%200 == 0 {
			v.Reform(uint64(i))
		}
		i++
		at := time.Now()
		v.HoverAt(fyne.NewPos(float32(i*37%1200), float32(i*91%700)))
		longest = max(longest, time.Since(at))
		time.Sleep(time.Millisecond)
	}
	v.StopLayout()
	b.ReportMetric(float64(longest.Microseconds())/1000, "max-ms")
}

func benchView(b *testing.B, n int) (*View, fyne.Window) {
	b.Helper()
	a := test.NewTempApp(b)
	a.Settings().SetTheme(theme.NewFyne(theme.Default))
	v := New()
	v.Dispatch = func(func()) {}
	w := test.NewTempWindow(b, v)
	w.Resize(fyne.NewSize(1280, 720))
	v.SetGraph(codeGraph(n), 1)
	v.StopLayout()
	return v, w
}
