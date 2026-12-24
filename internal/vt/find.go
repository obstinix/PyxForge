package vt

import (
	"slices"
	"unicode"
)

// Find is every place a text stands on the kept lines, from its first cell to just past its last,
// also where a long line was wrapped in the middle of it.
func (s *Screen) Find(text string, matchCase bool) [][2]Pos {
	same := func(r rune) rune { return r }
	if !matchCase {
		same = unicode.ToLower
	}
	var want []rune
	for _, r := range text {
		want = append(want, same(r))
	}
	if len(want) == 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var found [][2]Pos
	var line []rune // a long line's characters, and where each is
	var at []Pos
	lines := len(s.history) + s.rows
	get := func(i int) Line {
		if i < len(s.history) {
			return s.history[i]
		}
		return s.lines[i-len(s.history)]
	}
	for i := range lines {
		l := get(i)
		cells := l.Cells
		wrapped := l.Wrapped && i+1 < lines
		if wrapped {
			cells = l.before(get(i + 1))
		}
		for x, c := range cells {
			switch {
			case c.Width == 0: // a wide character's second half
				continue
			case c.R == 0:
				c.R = ' '
			}
			line, at = append(line, same(c.R)), append(at, Pos{Line: s.dropped + i, Col: x})
		}
		if wrapped {
			continue
		}
		for from := 0; from+len(want) <= len(line); {
			if line[from] != want[0] || !slices.Equal(line[from:from+len(want)], want) {
				from++
				continue
			}
			last := at[from+len(want)-1]
			w := 1
			if c := get(last.Line - s.dropped).Cells[last.Col]; c.Width == 2 {
				w = 2
			}
			found = append(found, [2]Pos{at[from], {Line: last.Line, Col: last.Col + w}})
			from += len(want)
		}
		line, at = line[:0], at[:0]
	}
	return found
}
