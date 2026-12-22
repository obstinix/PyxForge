package graph

import (
	"os"
	"path/filepath"
	"testing"
)

// BenchmarkBuildTree builds a project's graph: this repository's, or the folder named by
// PYXFORGE_BENCH_TREE, so two versions of PyxForge can be timed on the same files.
func BenchmarkBuildTree(b *testing.B) {
	root := os.Getenv("PYXFORGE_BENCH_TREE")
	if root == "" {
		root = filepath.Join("..", "..")
	}
	for _, symbols := range []bool{false, true} {
		name := "files"
		if symbols {
			name = "symbols"
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := Build(root, Options{Symbols: symbols}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkLayoutSettle lays out 2,000 nodes from nothing until they rest, at most 300 ticks.
func BenchmarkLayoutSettle(b *testing.B) {
	g := synthetic(2000, 6000)
	for b.Loop() {
		l := NewLayout(g, 1)
		for range 300 {
			l.Tick()
		}
	}
}
