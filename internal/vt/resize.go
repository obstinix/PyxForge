package vt

// A new size. Lines the terminal wrapped are wrapped anew, so that nothing is cut off and a position
// stays on its text. The Windows console does the same with its own copy of the screen and then
// paints that over this one, so the rules are the console's, or its picture would land on the wrong
// lines: the screen starts a line of its own, whatever the history ended with; blanks at a line's
// end do not count; when there are too many lines the top ones go, to the history, but none past the
// cursor's, and after those the bottom ones.

// Resize gives the screen a new size.
func (s *Screen) Resize(cols, rows int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cols, rows = max(cols, 2), max(rows, 1)
	if cols == s.cols && rows == s.rows {
		return
	}
	cur := &s.cur
	if s.altOn {
		cur = &s.altSaved
	}
	x := cur.x
	if cur.wrapNext {
		x++ // past the last cell
	}
	used := cur.y + 1 // the rows with something on them
	for y := len(s.main) - 1; y >= used; y-- {
		if textLen(s.main[y]) > 0 {
			used = y + 1
		}
	}
	old := len(s.history)
	hist := wrapTo(s.history, cols, -1, 0)
	page := wrapTo(s.main[:used], cols, cur.y, x)
	top := len(hist.lines)
	move := func(line, col int) (int, int) {
		switch {
		case line < old:
			return hist.at(line, col)
		case line-old < used:
			y, x := page.at(line-old, col)
			return top + y, x
		}
		return top + len(page.lines) + line - old - used, col
	}
	cy, cx := page.at(cur.y, x)
	cut := min(max(len(page.lines)-rows, 0), cy)

	s.history = hist.lines
	for _, l := range page.lines[:cut] {
		s.history = append(s.history, compact(l))
	}
	s.main = make([]Line, rows)
	for y := range s.main {
		if cut+y < len(page.lines) {
			s.main[y] = page.lines[cut+y].fill(cols)
		} else {
			s.main[y] = blankLine(cols, Cell{Width: 1})
		}
	}
	marks := s.marks[:0]
	for _, m := range s.marks {
		if m.At.Line < s.dropped {
			continue
		}
		y, x := move(m.At.Line-s.dropped, m.At.Col)
		if m.At = (Pos{Line: s.dropped + y, Col: x}); y < top+cut+rows {
			marks = append(marks, m)
		}
	}
	s.marks = marks
	for _, p := range s.follow {
		if y := p.Line - s.dropped; y >= 0 {
			y, x := move(y, p.Col)
			*p = Pos{Line: s.dropped + min(y, top+cut+rows-1), Col: x}
		}
	}
	saved := &s.saved
	if y := old + saved.y; saved.y < used {
		y, saved.x = move(y, saved.x)
		saved.y = y - top - cut
	}
	saved.x, saved.y = clamp(saved.x, 0, cols-1), clamp(saved.y, 0, rows-1)
	cur.x, cur.y, cur.wrapNext = clamp(cx, 0, cols-1), clamp(cy-cut, 0, rows-1), cx >= cols

	// A full-screen program draws its screen again: that one is cut or padded.
	alt := s.alt
	if s.altOn {
		if over := min(len(alt)-rows, s.cur.y-rows+1); over > 0 { // the cursor's line stays
			alt = alt[over:]
			s.cur.y -= over
		}
		s.cur.x, s.cur.y, s.cur.wrapNext = clamp(s.cur.x, 0, cols-1), clamp(s.cur.y, 0, rows-1), false
	}
	s.alt = make([]Line, rows)
	for y := range s.alt {
		if y < len(alt) {
			s.alt[y] = fitLine(alt[y], cols)
		} else {
			s.alt[y] = blankLine(cols, Cell{Width: 1})
		}
	}

	s.cols, s.rows = cols, rows
	s.lines = s.main
	if s.altOn {
		s.lines = s.alt
	}
	s.top, s.bot = 0, rows-1
	s.resetTabs()
	s.trimHistory()
	s.gen++
}

// Follow keeps the positions on their text through the next resizes, until Follow is called again:
// what a view remembers of a screen, such as a selection.
func (s *Screen) Follow(ps ...*Pos) {
	s.mu.Lock()
	s.follow = ps
	s.mu.Unlock()
}

// rewrap is lines wrapped to another width, and where their cells went.
type rewrap struct {
	lines []Line
	start []int // for each line, the cells of its long line before it
	first []int // for each old line, the first line of the long line it was in
	off   []int // and the cells of that long line before it
}

// at is where cell x of old line y is now.
func (w *rewrap) at(y, x int) (int, int) {
	i, x := w.first[y], w.off[y]+x
	for i+1 < len(w.lines) && w.start[i+1] > 0 && w.start[i+1] <= x {
		i++
	}
	return i, x - w.start[i]
}

// wrapTo wraps lines to a width. Line cy, if there is one, has a cell at cx, the cursor's, whatever
// is on it.
func wrapTo(ls []Line, cols, cy, cx int) rewrap {
	w := rewrap{lines: make([]Line, 0, len(ls)), start: make([]int, 0, len(ls)), first: make([]int, len(ls)), off: make([]int, len(ls))}
	for i := 0; i < len(ls); i++ {
		w.first[i] = len(w.lines)
		end := i // the long line's last line
		for end < len(ls)-1 && ls[end].Wrapped {
			end++
		}
		if n := textLen(ls[i]); end == i && n <= cols && (i != cy || cx < cols) { // it fits, as nearly all do
			w.lines, w.start = append(w.lines, ls[i]), append(w.start, 0)
			continue
		}
		var cells []Cell
		var rest Cell // what the end of the last line is filled with
		for k := i; k <= end; k++ {
			w.first[k], w.off[k] = len(w.lines), len(cells)
			cs := ls[k].Cells
			if k < end {
				cs = ls[k].before(ls[k+1])
			} else if n := textLen(ls[k]); n < len(cs) {
				rest, cs = cs[len(cs)-1], cs[:n]
			}
			cells = append(cells, cs...)
			for k == cy && len(cells) < w.off[k]+cx+1 && !(k < end) {
				cells = append(cells, Cell{Width: 1})
			}
		}
		for at := 0; ; {
			to := min(at+cols, len(cells))
			whole := to == len(cells)
			l := Line{Cells: append(make([]Cell, 0, cols), cells[at:to]...), Wrapped: !whole || ls[end].Wrapped}
			if !whole && cells[to].Width == 0 && cells[to-1].Width == 2 { // not half a wide character
				to--
				l.Cells[cols-1] = Cell{Width: 1}
			}
			if whole && rest.BG != Default {
				for len(l.Cells) < cols {
					l.Cells = append(l.Cells, Cell{BG: rest.BG, Width: 1})
				}
			}
			w.lines, w.start = append(w.lines, l), append(w.start, at)
			if whole {
				break
			}
			at = to
		}
		i = end
	}
	return w
}

// before is a wrapped line's text when next is the line it goes on in: without the blank that a wide
// character left behind when it did not fit.
func (l Line) before(next Line) []Cell {
	if n := len(l.Cells); n > 0 && l.Cells[n-1].R == 0 && l.Cells[n-1].Width == 1 && len(next.Cells) > 0 && next.Cells[0].Width == 2 {
		return l.Cells[:n-1]
	}
	return l.Cells
}

// textLen is a line's length without the blanks at its end. A wrapped line is all text.
func textLen(l Line) int {
	n := len(l.Cells)
	if l.Wrapped {
		return n
	}
	for n > 0 && l.Cells[n-1].Width != 0 && (l.Cells[n-1].R == 0 || l.Cells[n-1].R == ' ') {
		n--
	}
	return n
}

// fill is the line at the screen's width, still marked as wrapped if it is: a line's last part may
// be short.
func (l Line) fill(cols int) Line {
	if len(l.Cells) == cols {
		return l
	}
	f := fitLine(l, cols)
	f.Wrapped = l.Wrapped
	return f
}
