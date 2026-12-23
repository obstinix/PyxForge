package hexview

import (
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
)

// heldSource answers its first read, with ones, only when let go; later reads give twos.
type heldSource struct {
	reads atomic.Int32
	let   chan struct{}
}

func (s *heldSource) ReadAt(b []byte, _ int64) (int, error) {
	v := byte(2)
	if s.reads.Add(1) == 1 {
		<-s.let
		v = 1
	}
	for i := range b {
		b[i] = v
	}
	return len(b), nil
}

// TestForgetDropsReadsUnderWay: bytes read before the source changed are not shown after it.
func TestForgetDropsReadsUnderWay(t *testing.T) {
	src := &heldSource{let: make(chan struct{})}
	p := newPages(src, 100, nil)
	read := func() byte {
		t.Helper()
		for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(time.Millisecond) {
			if b, ok, _ := p.at(0); ok {
				return b
			}
		}
		t.Fatal("the page never came")
		return 0
	}
	_, _, _ = p.at(0)
	for src.reads.Load() == 0 {
		time.Sleep(time.Millisecond)
	}
	p.forget(100)
	if b := read(); b != 2 {
		t.Errorf("after the change the byte reads %d", b)
	}
	close(src.let)
	time.Sleep(50 * time.Millisecond)
	if b := read(); b != 2 {
		t.Errorf("the read from before the change replaced it: %d", b)
	}
}

// TestRowsWhileReading: rows not read yet show placeholders in their columns.
func TestRowsWhileReading(t *testing.T) {
	test.NewTempApp(t)
	src := &heldSource{let: make(chan struct{})}
	defer close(src.let)
	v := New(src, 64)
	v.Dispatch = func(func()) {}
	v.Resize(fyne.NewSize(900, 200))
	want := ".. .. .. .. .. .. .. .." // a row's first eight; a wide view has eight more
	found := false
	for _, o := range test.WidgetRenderer(v).Objects() {
		if tx, ok := o.(*canvas.Text); ok {
			if !utf8.ValidString(tx.Text) {
				t.Errorf("garbled text %q", tx.Text)
			}
			found = found || strings.HasPrefix(tx.Text, want)
		}
	}
	if !found {
		t.Errorf("no row begins %q", want)
	}
}
