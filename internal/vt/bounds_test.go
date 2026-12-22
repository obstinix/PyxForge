package vt

import (
	"strings"
	"testing"
)

// TestEndlessSequences: a sequence that never ends, as a binary file sent to the terminal can
// start, is given up: it does not grow for ever, and what follows shows again.
func TestEndlessSequences(t *testing.T) {
	for name, c := range map[string]struct {
		start, fill string
		n           int
	}{
		"OSC":          {"\x1b]0;", "x", maxString + 100},
		"OSC in UTF-8": {"\x1b]0;", "é", maxString + 100},
		"DCS":          {"\x1bP", "x", maxIgnored + 100},
		"DCS in UTF-8": {"\x1bP", "é", maxIgnored/2 + 100},
	} {
		s := New(20, 3)
		_, _ = s.Write([]byte(c.start + strings.Repeat(c.fill, c.n) + "\x1b[2J\x1b[Hstill here"))
		if got, _ := s.LineText(s.EndLine() - 3); got != "still here" {
			t.Errorf("%s: the screen's first line is %q", name, got)
		}
		if n := cap(s.p.str); n > 2*maxString {
			t.Errorf("%s: %d bytes kept", name, n)
		}
	}
	s := New(20, 3)
	_, _ = s.Write([]byte("\x1b[" + strings.Repeat("1;", 1<<20) + "31mred" + "\x1b" + strings.Repeat("(", 1<<20)))
	if n := cap(s.p.params); n > 2*maxParams {
		t.Errorf("%d parameters kept", n)
	}
	if n := cap(s.p.inter); n > 64 {
		t.Errorf("%d intermediate bytes kept", n)
	}
	if s.String() != "red" {
		t.Errorf("the screen shows %q", s.String())
	}
}

// TestInterruptedString: a sequence that starts inside an unfinished string ends the string and
// takes effect, as in xterm; its characters are not printed.
func TestInterruptedString(t *testing.T) {
	for _, start := range []string{"\x1b]0;title", "\x1bPdata"} {
		s := New(20, 3)
		_, _ = s.Write([]byte("old" + start + "\x1b[2J\x1b[Hnew"))
		if got := s.String(); got != "new" {
			t.Errorf("%q: the screen shows %q", start, got)
		}
	}
}

// FuzzWrite: no output makes the screen panic, lose its size, or put the cursor outside it.
func FuzzWrite(f *testing.F) {
	for _, s := range []string{"plain\r\n", "\x1b[31mred\x1b[0m", "\x1b[?1049h\x1b[2;5r\x1b[10;10H界\x1b[P\x1b[@", "\x1b]133;A\x07\x1b]7;file:///x\x1b\\",
		"\x1b[5L\x1b[5M\x1b[3S\x1b[3T\x1bM\x1b7\x1b8", "\x1b[4h界界界\x1b[1;1H\x1b[4lab\x1b[100b", "\x1b(0lqk\x0e\x1b)0", "\xe7\x95\x1b[K\xff"} {
		f.Add([]byte(s), uint8(7), uint8(4))
	}
	f.Fuzz(func(t *testing.T, data []byte, cols, rows uint8) {
		s := New(int(cols%40), int(rows%20))
		s.SetMaxHistory(50)
		_, _ = s.Write(data[:len(data)/2])
		s.Resize(int(rows%30), int(cols%15))
		_, _ = s.Write(data[len(data)/2:])
		v := s.View(3)
		w, h := s.Size()
		if len(v.Lines) != h || s.cur.x < 0 || s.cur.x >= w || s.cur.y < 0 || s.cur.y >= h {
			t.Fatalf("%d lines of %d, cursor %d,%d in %dx%d", len(v.Lines), h, s.cur.x, s.cur.y, w, h)
		}
		for i, l := range v.Lines {
			if len(l.Cells) != w {
				t.Fatalf("line %d has %d cells of %d", i, len(l.Cells), w)
			}
		}
		_ = s.Text(Pos{}, Pos{Line: s.EndLine(), Col: w})
	})
}
