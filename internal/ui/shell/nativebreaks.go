package shell

import (
	"image/color"
	"slices"
	"strings"

	"github.com/obstinix/PyxForge/internal/textbuf"
	"github.com/obstinix/PyxForge/internal/ui/codeedit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// --- Breakpoints and the stopped line

func (h *nativeHost) toggleBreakpointAt(d *nativeDoc, line int) {
	s := h.s
	list := slices.Clone(s.breakpoints)
	i := slices.IndexFunc(list, func(b Breakpoint) bool { return sameFile(b.File, d.path) })
	if i < 0 {
		list = append(list, Breakpoint{File: d.path, Lines: []int{line}})
	} else {
		lines := slices.Clone(list[i].Lines)
		if j := slices.Index(lines, line); j >= 0 {
			lines = slices.Delete(lines, j, j+1)
		} else {
			lines = append(lines, line)
			slices.Sort(lines)
		}
		if len(lines) == 0 {
			list = slices.Delete(list, i, i+1)
		} else {
			list[i] = Breakpoint{File: list[i].File, Lines: lines}
		}
	}
	s.setBreakpoints(list)
	h.marks(d)
}

// shiftLines keeps a document's breakpoints, bookmarks and stopped line on their lines when
// lines are added or removed above; one whose own line is removed goes with it.
func (h *nativeHost) shiftLines(d *nativeDoc, c textbuf.Change) {
	if d.path == "" || strings.Count(c.Text, "\n") == c.Range.End.Line-c.Range.Start.Line {
		return
	}
	if d.stopLine > 0 {
		l, ok := c.Line(d.stopLine - 1)
		if d.stopLine = l + 1; !ok {
			d.stopLine = 0
		}
	}
	if list, moved := shifted(h.s.breakpoints, d.path, c); moved {
		h.s.setBreakpoints(list)
		h.marks(d)
	}
	if list, moved := shifted(h.s.bookmarks, d.path, c); moved {
		h.s.bookmarks = list
		h.s.syncBookmarks()
		h.marks(d)
	}
}

// shifted is list after a change to file, and whether any of its lines moved.
func shifted(list []Breakpoint, file string, c textbuf.Change) (out []Breakpoint, moved bool) {
	for _, b := range list {
		if sameFile(b.File, file) {
			var lines []int
			for _, l := range b.Lines {
				if to, ok := c.Line(l - 1); ok {
					lines = append(lines, to+1)
				}
			}
			if !slices.Equal(lines, b.Lines) {
				moved = true
				if b.Lines = slices.Compact(lines); len(lines) == 0 {
					continue
				}
			}
		}
		out = append(out, b)
	}
	return out, moved
}

// marks draws a document's breakpoints and stopped line in its gutter.
func (h *nativeHost) marks(d *nativeDoc) {
	// One redraw for all of them: a mark set line by line redrew the editor once per line of
	// the file, which took a minute on a 100 MB log (owner review F4).
	t := theme.Current()
	m := map[int]color.NRGBA{}
	for _, b := range h.s.bookmarks { // under the breakpoints, which take the line when both are set
		if d.path != "" && sameFile(b.File, d.path) {
			for _, l := range b.Lines {
				m[l-1] = t.Text.Tertiary
			}
		}
	}
	for _, b := range h.s.breakpoints {
		if d.path != "" && sameFile(b.File, d.path) {
			for _, l := range b.Lines {
				m[l-1] = t.Status.Error
			}
		}
	}
	if d.stopLine > 0 {
		m[d.stopLine-1] = t.Accent.Primary
	}
	d.ed.SetMarks(m)
}

// showStop marks the line a debugger stopped at and scrolls to it.
func (h *nativeHost) showStop(file string, line int) {
	d := h.open(file, false)
	if d == nil {
		return
	}
	for _, o := range h.docs {
		if o != d && o.stopLine > 0 {
			o.stopLine = 0
			h.marks(o)
		}
	}
	d.stopLine = line
	h.marks(d)
	d.ed.Reveal(codeedit.Pos{Line: line - 1})
}

func (h *nativeHost) clearStop() {
	for _, d := range h.docs {
		if d.stopLine > 0 {
			d.stopLine = 0
			h.marks(d)
		}
	}
}
