package vt

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

// TestResizeAsTheConsole: with every new size the screen wraps its lines as the Windows console
// wraps its own copy, so that what the console then paints, recorded here from Windows 11, changes
// nothing: no line is lost, doubled or left half painted.
func TestResizeAsTheConsole(t *testing.T) {
	words := func(from, to, n int) string {
		var b strings.Builder
		for i := from; i <= to; i++ {
			fmt.Fprintf(&b, "row %d", i)
			for w := 1; w <= n; w++ {
				fmt.Fprintf(&b, " word%d", w)
			}
			b.WriteString("\r\n")
		}
		return b.String()
	}
	type size struct {
		cols, rows int
		paint      string
	}
	for _, c := range []struct {
		name, out string
		sizes     []size
	}{
		{"long lines", words(1, 9, 6) + "> ", []size{
			{30, 8, "\x1b[Hword5 word6\x1b[K\r\nrow 7 word1 word2 word3 word4 word5 word6\x1b[K\r\nrow 8 word1 word2 word3 word4 word5 word6\x1b[K\r\nrow 9 word1 word2 word3 word4 word5 word6\x1b[K\r\n>\x1b[K\x1b[1C"},
			{60, 8, "\x1b[Hword5 word6\x1b[K\r\nrow 7 word1 word2 word3 word4 word5 word6\x1b[K\r\nrow 8 word1 word2 word3 word4 word5 word6\x1b[K\r\nrow 9 word1 word2 word3 word4 word5 word6\x1b[K\r\n>\x1b[K\r\n\x1b[K\r\n\x1b[K\r\n\x1b[K\x1b[5;3H"},
			{60, 12, "\x1b[Hword5 word6\x1b[K\r\nrow 7 word1 word2 word3 word4 word5 word6\x1b[K\r\nrow 8 word1 word2 word3 word4 word5 word6\x1b[K\r\nrow 9 word1 word2 word3 word4 word5 word6\x1b[K\r\n>\x1b[K\r\n\x1b[K\r\n\x1b[K\r\n\x1b[K\r\n\x1b[K\r\n\x1b[K\r\n\x1b[K\r\n\x1b[K\x1b[5;3H"},
			{60, 5, "\x1b[Hword5 word6\x1b[K\r\nrow 7 word1 word2 word3 word4 word5 word6\x1b[K\r\nrow 8 word1 word2 word3 word4 word5 word6\x1b[K\r\nrow 9 word1 word2 word3 word4 word5 word6\x1b[K\r\n>\x1b[K\x1b[1C"},
			{30, 5, "\x1b[Hrow 8 word1 word2 word3 word4 word5 word6\x1b[K\r\nrow 9 word1 word2 word3 word4 word5 word6\x1b[K\r\n>\x1b[K\x1b[1C"},
			{60, 8, "\x1b[Hrow 8 word1 word2 word3 word4 word5 word6\x1b[K\r\nrow 9 word1 word2 word3 word4 word5 word6\x1b[K\r\n>\x1b[K\r\n\x1b[K\r\n\x1b[K\r\n\x1b[K\r\n\x1b[K\r\n\x1b[K\x1b[3;3H"}}},
		{"a coloured line, a full one and a wrapped one", "\x1b[44mblue row\x1b[K\x1b[m\r\n" + strings.Repeat("x", 60) + "\r\n" + strings.Repeat("y", 60) + "tail\r\n> ", []size{
			{30, 8, "\x1b[44m\x1b[Hblue row\x1b[K\x1b[m\r\n" + strings.Repeat("x", 60) + "\r\n" + strings.Repeat("y", 60) + "tail\x1b[K\r\n>\x1b[K\r\n\x1b[K\x1b[7;3H"},
			{60, 8, "\x1b[44m\x1b[Hblue row\x1b[K\x1b[m\r\n" + strings.Repeat("x", 60) + "\r\n" + strings.Repeat("y", 60) + "tail\x1b[K\r\n>\x1b[K\r\n\x1b[K\r\n\x1b[K\r\n\x1b[K\x1b[5;3H"}}},
		{"the cursor in a wrapped prompt", words(1, 3, 1) + "PS a long prompt here> ", []size{
			{20, 8, "\x1b[Hrow 1 word1\x1b[K\r\nrow 2 word1\x1b[K\r\nrow 3 word1\x1b[K\r\nPS a long prompt here>\x1b[K\r\n\x1b[K\r\n\x1b[K\r\n\x1b[K\x1b[5;4H"},
			{14, 8, "\x1b[Hrow 1 word1   \r\nrow 2 word1   \r\nrow 3 word1   \r\nPS a long prompt here>      \r\n\x1b[K\r\n\x1b[K\r\n\x1b[K\x1b[5;10H"},
			{60, 8, "\x1b[Hrow 1 word1\x1b[K\r\nrow 2 word1\x1b[K\r\nrow 3 word1\x1b[K\r\nPS a long prompt here>\x1b[K\r\n\x1b[K\r\n\x1b[K\r\n\x1b[K\r\n\x1b[K\x1b[4;24H"}}},
	} {
		s := New(60, 8)
		feed(s, c.out)
		all := s.String()
		for _, z := range c.sizes {
			s.Resize(z.cols, z.rows)
			before := s.View(0)
			if got := s.String(); got != all {
				t.Errorf("%s, %dx%d: the text is now\n%s", c.name, z.cols, z.rows, got)
			}
			feed(s, z.paint)
			after := s.View(0)
			if got := s.String(); got != all {
				t.Errorf("%s, %dx%d painted: the text is now\n%s", c.name, z.cols, z.rows, got)
			}
			if before.CursorX != after.CursorX || before.CursorY != after.CursorY || before.History != after.History {
				t.Errorf("%s, %dx%d: cursor %d,%d and %d lines of history, the console's %d,%d and %d", c.name, z.cols, z.rows,
					before.CursorX, before.CursorY, before.History, after.CursorX, after.CursorY, after.History)
			}
		}
	}
	// With the cursor above the end, the lines past the screen's foot go too: the console has no
	// history to keep them in.
	s := New(60, 8)
	feed(s, words(1, 7, 5)+"\x1b[2;4H")
	s.Resize(60, 5)
	wantRows(t, s, "row 2 word1 word2 word3 word4 word5", "row 3 word1 word2 word3 word4 word5", "row 4 word1 word2 word3 word4 word5",
		"row 5 word1 word2 word3 word4 word5", "row 6 word1 word2 word3 word4 word5")
	if v := s.View(0); v.CursorX != 3 || v.CursorY != 0 {
		t.Errorf("cursor %d,%d", v.CursorX, v.CursorY)
	}
}

// TestResizeKeepsText: whatever the sizes, no text is lost, and a command's mark, a selection and
// the cursor stay on theirs.
func TestResizeKeepsText(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for round := range 60 {
		s := New(40, 6)
		s.SetMaxHistory(100000)
		at := map[string]*Pos{}
		var follow []*Pos
		for i := range 40 {
			word := fmt.Sprintf("<%d>", i)
			line := strings.Repeat("a中 b", r.Intn(30)) + word + strings.Repeat("-", r.Intn(70))
			s.mu.Lock()
			y := s.screenTop() + s.cur.y
			s.mu.Unlock()
			feed(s, "\x1b]133;A\x07"+line+"\r\n")
			// where the word is, found on the rows the line took
			for ln := y; ln < s.EndLine(); ln++ {
				if text, _ := s.LineText(ln); strings.Contains(text, word) {
					l, _ := s.LineAt(ln)
					for x := range l.Cells {
						if l.Cells[x].R == '<' {
							at[word] = &Pos{Line: ln, Col: x}
							follow = append(follow, at[word])
						}
					}
				}
			}
		}
		feed(s, "$ cmd")
		all := s.String()
		s.Follow(follow...)
		for range 12 {
			s.Resize(2+r.Intn(90), 1+r.Intn(20))
			if got := s.String(); got != all {
				t.Fatalf("round %d: the text changed:\n%s\nwas\n%s", round, got, all)
			}
			v := s.View(0)
			if x := v.CursorX - 1; x >= 0 && v.Lines[v.CursorY].Cells[x].R != 'd' {
				t.Fatalf("round %d: the cursor is not after the command", round)
			}
			for word, p := range at {
				if l, ok := s.LineAt(p.Line); !ok || l.Cells[p.Col].R != '<' {
					t.Fatalf("round %d: %s is not at %v", round, word, *p)
				}
			}
			for i, m := range s.Marks() {
				if m.At.Col != 0 || i > 0 && s.Marks()[i-1].At.Line >= m.At.Line {
					t.Fatalf("round %d: mark %d at %v", round, i, m.At)
				}
			}
		}
	}
}

// TestClearDropsMarks: the commands on a cleared screen go with it, also when the Windows console
// clears it line by line.
func TestClearDropsMarks(t *testing.T) {
	for _, clear := range []string{"\x1b[H\x1b[2J", "\x1b[H" + strings.Repeat("\x1b[K\r\n", 3) + "\x1b[K\x1b[H\x1b[3J"} {
		s := New(20, 4)
		prompt(s, "ls", "a\r\nb\r\n", 0)
		feed(s, clear)
		if ms := s.Marks(); len(ms) != 0 {
			t.Errorf("%q left %d marks", clear, len(ms))
		}
	}
}
