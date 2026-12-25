package shell

import (
	"fmt"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// TestWrapLines: a line that is too long goes on in further rows, set in, up to a space where there is
// one; nothing of it is lost, and a wide character counts as two cells.
func TestWrapLines(t *testing.T) {
	show := func(cols, hang int, lines ...string) string {
		var out []string
		for _, r := range wrapLines(nil, lines, cols, hang) {
			out = append(out, fmt.Sprintf("%d:%s", r.line, lines[r.line][r.from:r.to]))
		}
		return strings.Join(out, "|")
	}
	for _, c := range []struct {
		cols, hang int
		line, want string
	}{
		{10, 0, "short", "0:short"},
		{10, 0, "", "0:"},
		{0, 0, "a line before the list has a size", "0:a line before the list has a size"},
		{10, 0, "0123456789abc", "0:0123456789|0:abc"},
		{10, 2, "0123456789abcdefghij", "0:0123456789|0:abcdefgh|0:ij"},
		{12, 0, "make -C kernel all", "0:make -C |0:kernel all"},
		{10, 0, "ab cdefghijkl", "0:ab cdefghi|0:jkl"},
		{5, 0, "日本語日本", "0:日本|0:語日|0:本"},
		{1, 0, "日本", "0:日|0:本"},
	} {
		if got := show(c.cols, c.hang, c.line); got != c.want {
			t.Errorf("%q in %d cells, %d in: %s, want %s", c.line, c.cols, c.hang, got, c.want)
		}
	}
	if got := show(4, 0, "one", "three", "two"); got != "0:one|1:thre|1:e|2:two" {
		t.Errorf("several lines: %s", got)
	}
}

// TestPrintedLines: a panel that prints shows every line whole, follows its end while the end is on view
// and stays where it is while something earlier is read; a line that was clicked is copied, or everything.
func TestPrintedLines(t *testing.T) {
	s, _ := newTestShell(t)
	o := newOutputView(s, 200)
	w := test.NewTempWindow(t, o.Widget())
	w.SetPadded(false)
	w.Resize(fyne.NewSize(400, 200))
	long := "==> kernel: ld " + strings.Repeat("kernel/file.o ", 40) + "END"
	o.AddNow("first", long, "last")
	p := o.list
	var shown strings.Builder
	for _, r := range p.rows {
		if r.line == 1 {
			shown.WriteString(long[r.from:r.to])
		}
	}
	if shown.String() != long || len(p.rows) < 8 {
		t.Errorf("%d rows show %q", len(p.rows), shown.String())
	}
	rows := len(p.rows)
	w.Resize(fyne.NewSize(800, 200))
	if len(p.rows) >= rows {
		t.Errorf("%d rows in a list twice as wide, %d before", len(p.rows), rows)
	}

	for i := range 100 {
		o.AddNow(fmt.Sprint("line ", i))
	}
	if !p.atEnd() {
		t.Error("the list does not follow its end")
	}
	p.ScrollToTop()
	o.AddNow("one more")
	if p.GetScrollOffset() != 0 {
		t.Error("the list left what is being read")
	}

	clip := func() string { return s.app.Clipboard().Content() }
	p.TypedShortcut(&fyne.ShortcutCopy{})
	if got := clip(); !strings.HasPrefix(got, "first\n") || !strings.HasSuffix(got, "\none more\n") || !strings.Contains(got, long) {
		t.Errorf("with no line marked, %q is copied", got)
	}
	row := newPrintedRow(p)
	row.show(2) // a further row of the long line
	test.Tap(row)
	p.TypedShortcut(&fyne.ShortcutCopy{})
	if clip() != long {
		t.Errorf("a click on the long line's second row, and %q is copied", clip())
	}
	for range 100 { // the first lines go, and the mark goes with its line
		o.Add("filler")
	}
	o.Flush()
	if p.marked >= 0 {
		t.Errorf("line %d is marked after the marked line went", p.marked)
	}
}
