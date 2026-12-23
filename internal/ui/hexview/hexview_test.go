package hexview

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
)

// counting is a ReaderAt of any size whose byte at i is byte(i).
type counting struct{}

func (counting) ReadAt(p []byte, off int64) (int, error) {
	for i := range p {
		p[i] = byte(off + int64(i))
	}
	return len(p), nil
}

// queue runs the view's redraws on the test's goroutine.
type queue chan func()

func (q queue) post(f func()) { q <- f }

func (q queue) drain(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.After(10 * time.Second)
	for !cond() {
		select {
		case f := <-q:
			f()
		case <-deadline:
			t.Fatal("timed out")
		}
	}
}

func newView(t *testing.T, size int64) (*View, queue) {
	test.NewTempApp(t)
	q := make(queue, 64)
	v := New(counting{}, size)
	v.Dispatch = q.post
	w := test.NewTempWindow(t, v)
	w.Resize(fyne.NewSize(900, 400))
	return v, q
}

// shown reports whether the byte at off has been read and drawn.
func shown(v *View, off int64) bool {
	_, ok, _ := v.pg.at(off)
	return ok
}

// TestPagesReadOffTheUIThread: a byte not read yet draws as "··" and its page arrives from a
// worker; pages are 64 KB and at most MaxPages are kept.
func TestPagesReadOffTheUIThread(t *testing.T) {
	v, q := newView(t, 1<<30)
	v.Refresh()
	q.drain(t, func() bool { return shown(v, 0) })
	for i := int64(0); i < 40; i++ {
		v.GoTo(i * PageSize * 3)
		q.drain(t, func() bool { return shown(v, i*PageSize*3) })
	}
	v.pg.mu.Lock()
	kept := v.pg.lru.Len()
	v.pg.mu.Unlock()
	if kept > MaxPages {
		t.Fatalf("%d pages kept", kept)
	}
}

// TestFourGigabytesScroll: paging through a 4 GB file grows the heap by well under 50 MB.
func TestFourGigabytesScroll(t *testing.T) {
	p := filepath.Join(t.TempDir(), "disk.img")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(4 << 30); err != nil {
		t.Skip("no room for a 4 GB sparse file:", err)
	}
	f.Close()
	test.NewTempApp(t)
	q := make(queue, 64)
	v, err := Open(p)
	if err != nil {
		t.Fatal(err)
	}
	v.Dispatch = q.post
	w := test.NewTempWindow(t, v)
	w.Resize(fyne.NewSize(900, 600))
	heap := func() uint64 {
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return m.HeapAlloc
	}
	before := heap()
	start := time.Now()
	for i := int64(0); i < 200; i++ {
		off := i * (4 << 30) / 200
		v.GoTo(off)
		q.drain(t, func() bool { return shown(v, off) })
		for k := 0; k < 5; k++ {
			v.TypedKey(&fyne.KeyEvent{Name: fyne.KeyPageDown})
		}
	}
	took := time.Since(start)
	grew := int64(heap()) - int64(before)
	t.Logf("200 jumps and 1,000 pages through 4 GB: %v, heap %+.1f MB", took, float64(grew)/(1<<20))
	if grew > 50<<20 {
		t.Fatalf("the heap grew by %.1f MB", float64(grew)/(1<<20))
	}
}

func TestCursorSelectionAndCopy(t *testing.T) {
	v, q := newView(t, 4096)
	q.drain(t, func() bool { v.Refresh(); return shown(v, 0) })
	v.GoTo(0x10)
	v.move(3, true)
	if a, b := v.Selection(); a != 0x10 || b != 0x13 {
		t.Fatalf("selection %#x–%#x", a, b)
	}
	if got := v.CopyText(); got != "10 11 12 13" {
		t.Fatalf("copied %q", got)
	}
	v.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	if v.Pos() != 0x23 {
		t.Fatalf("Down went to %#x", v.Pos())
	}
}

func TestPanel(t *testing.T) {
	v, q := newView(t, 1<<20)
	p := NewPanel(v)
	test.NewTempWindow(t, p.Widget())
	q.drain(t, func() bool { v.Refresh(); return shown(v, 0) })
	if err := p.GoTo("0x7c00"); err != nil || v.Pos() != 0x7c00 {
		t.Fatalf("GoTo: %v, at %#x", err, v.Pos())
	}
	if p.GoTo("zz") == nil || p.GoTo("0x200000") == nil {
		t.Fatal("bad addresses accepted")
	}
	p.Find("55 56 57") // bytes 0x55.. appear at every offset ≡ 0x55 mod 256
	q.drain(t, func() bool { a, _ := v.Selection(); return a == 0x7c55 })
	if a, b := v.Selection(); b-a != 2 {
		t.Fatalf("found %#x–%#x", a, b)
	}
	if pat, _ := Pattern(`"MZ"`); string(pat) != "MZ" {
		t.Fatalf("text pattern %q", pat)
	}
	q.drain(t, func() bool { v.Refresh(); return shown(v, 0x7c55) })
	p.sync()
	if !strings.Contains(p.ints.Text, "u16 LE 0x5655") || !strings.HasPrefix(p.insn.Text, "x86-16") {
		t.Fatalf("strip: %q / %q", p.ints.Text, p.insn.Text)
	}
}

// The interpretations stand beside the bytes when both fit, wide enough for their longest line,
// and come back after a size with no room for them.
func TestPanelStripFits(t *testing.T) {
	v, q := newView(t, 1<<12)
	p := NewPanel(v)
	w := test.NewTempWindow(t, p.Widget())
	q.drain(t, func() bool { v.Refresh(); return shown(v, 0) })
	w.Resize(fyne.NewSize(1300, 600))
	p.wide64.SetText("u64 LE 0x8877665544332211 BE 0x1122334455667788")
	if have, need := p.wide64.Size().Width, p.wide64.MinSize().Width; have < need {
		t.Errorf("the u64 line has %v of the %v it needs", have, need)
	}
	strip := &stripLayout{v: v}
	objs := []fyne.CanvasObject{canvas.NewRectangle(nil), canvas.NewRectangle(nil)}
	objs[1].(*canvas.Rectangle).SetMinSize(fyne.NewSize(100, 100))
	strip.Layout(objs, fyne.NewSize(300, 60)) // too small for both
	if objs[1].Visible() {
		t.Error("the strip shows where there is no room")
	}
	strip.Layout(objs, fyne.NewSize(1300, 600))
	if !objs[1].Visible() {
		t.Error("the strip did not come back with the room")
	}
}

func TestInterpret(t *testing.T) {
	b := []byte{0x00, 0x00, 0x80, 0x3f, 0, 0, 0, 0}
	if got := Floats(b); !strings.HasPrefix(got, "f32 LE 1") {
		t.Errorf("Floats = %q", got)
	}
	if got := Instruction([]byte{0xfa, 0x31, 0xc0}, 0x7c00, 16); !strings.Contains(got, "cli") {
		t.Errorf("Instruction = %q", got)
	}
	if a, err := ParseAddress("7C00h"); err != nil || a != 0x7c00 {
		t.Errorf("ParseAddress = %#x, %v", a, err)
	}
	if a, err := ParseAddress("#512"); err != nil || a != 512 {
		t.Errorf("decimal = %d, %v", a, err)
	}
}
