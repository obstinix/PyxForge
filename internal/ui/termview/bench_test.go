package termview

import (
	"fmt"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/obstinix/PyxForge/internal/vt"
)

// BenchmarkFrame is one redraw of a full 200x50 terminal of coloured compiler output with new
// output in it, as a flood causes once a frame.
func BenchmarkFrame(b *testing.B) {
	test.NewTempApp(b)
	v := New()
	v.Dispatch = func(f func()) { f() }
	scr := vt.New(200, 50)
	v.OnResize = func(c, r int) { scr.Resize(c, r) }
	v.SetScreen(scr)
	w := test.NewTempWindow(b, v)
	cell := v.CellSize()
	w.Resize(fyne.NewSize(cell.Width*200+60, cell.Height*50+40))
	for i := range 500 {
		fmt.Fprintf(scr, "\x1b[1msrc/main.c:\x1b[32m%d\x1b[0m: \x1b[38;5;203mwarning\x1b[0m: unused variable 'x%d' [-Wunused-variable]\r\n", i, i)
	}
	r := test.WidgetRenderer(v)
	b.ReportAllocs()
	n := 0
	for b.Loop() {
		n++
		fmt.Fprintf(scr, "\x1b[1msrc/main.c:\x1b[32m%d\x1b[0m: note\r\n", n)
		r.Refresh()
	}
}
