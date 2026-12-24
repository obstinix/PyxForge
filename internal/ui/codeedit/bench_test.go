package codeedit

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/obstinix/PyxForge/internal/textbuf"
)

// source is a C file of n five-line functions.
func source(n int) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, "static int f%d(int x) {\n\t/* step %d */\n\treturn x * %d + 1;\n}\n\n", i, i, i)
	}
	return b.String()
}

func benchEditor(b *testing.B, text string) *Editor {
	b.Helper()
	test.NewTempApp(b)
	p := filepath.Join(b.TempDir(), "big.c")
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		b.Fatal(err)
	}
	buf, err := textbuf.Load(p)
	if err != nil {
		b.Fatal(err)
	}
	e := New(buf, p)
	w := test.NewTempWindow(b, e)
	w.Resize(fyne.NewSize(1400, 900))
	w.Canvas().Focus(e)
	return e
}

// BenchmarkOpen opens a 10,000-line C file and draws its first frame.
func BenchmarkOpen(b *testing.B) {
	test.NewTempApp(b)
	p := filepath.Join(b.TempDir(), "big.c")
	if err := os.WriteFile(p, []byte(source(2000)), 0o644); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		buf, err := textbuf.Load(p)
		if err != nil {
			b.Fatal(err)
		}
		e := New(buf, p)
		e.Resize(fyne.NewSize(1400, 900))
		test.WidgetRenderer(e).Refresh()
	}
}

// BenchmarkScroll scrolls a 10,000-line C file three lines and draws the frame.
func BenchmarkScroll(b *testing.B) {
	e := benchEditor(b, source(2000))
	r := test.WidgetRenderer(e)
	r.Refresh()
	b.ReportAllocs()
	n := 0
	for b.Loop() {
		n++
		if n%3000 == 0 {
			e.Reveal(Pos{})
		}
		e.scrollBy(3)
		r.Refresh()
	}
}

// benchmarkType types one character in the middle of a file and draws the frame: what a
// keystroke costs before the letter is on the screen.
func benchmarkType(b *testing.B, functions int) {
	e := benchEditor(b, source(functions))
	e.Reveal(Pos{Line: functions * 5 / 2})
	e.SetCursor(Pos{Line: functions * 5 / 2}, false)
	r := test.WidgetRenderer(e)
	r.Refresh()
	b.ReportAllocs()
	n := 0
	for b.Loop() {
		if n++; n%80 == 0 {
			e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
		}
		e.TypedRune('x')
		r.Refresh()
	}
}

func BenchmarkType200Lines(b *testing.B)   { benchmarkType(b, 40) }
func BenchmarkType10000Lines(b *testing.B) { benchmarkType(b, 2000) }
func BenchmarkType50000Lines(b *testing.B) { benchmarkType(b, 10000) }
