package mdview

import (
	"regexp"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// TableSegment is a table: a heading and rows, whose cells wrap to the width the preview has, with a line
// under each.
type TableSegment struct {
	Rows [][][]widget.RichTextSegment // by row and column; the first row is the heading

	width *float32 // what the preview has for it
}

var tableRule = regexp.MustCompile(`^\|?\s*:?-+:?\s*(\|\s*:?-+:?\s*)*\|?$`)

// isTable says a table begins at line i: a row with the line of dashes under it.
func isTable(lines []string, i int) bool {
	return strings.HasPrefix(strings.TrimSpace(lines[i]), "|") && i+1 < len(lines) &&
		strings.Contains(lines[i+1], "|") && tableRule.MatchString(strings.TrimSpace(lines[i+1]))
}

// cells are the texts between a row's bars; \| is a bar of the text itself.
func cells(line string) []string {
	line = strings.ReplaceAll(strings.TrimSpace(line), `\|`, "\x00")
	line = strings.TrimSuffix(strings.TrimPrefix(line, "|"), "|")
	out := strings.Split(line, "|")
	for i, c := range out {
		out[i] = strings.ReplaceAll(strings.TrimSpace(c), "\x00", "|")
	}
	return out
}

// newTable makes a table of a heading's and the rows' lines. A short row is filled up, a long one cut.
func newTable(head string, rows []string, onLink func(Link)) *TableSegment {
	t := &TableSegment{}
	n := len(cells(head))
	for i, line := range append([]string{head}, rows...) {
		row := make([][]widget.RichTextSegment, n)
		texts := cells(line)
		for c := range row {
			text := ""
			if c < len(texts) {
				text = texts[c]
			}
			if i == 0 {
				style := widget.RichTextStyleStrong
				style.Inline = false
				row[c] = []widget.RichTextSegment{&widget.TextSegment{Text: text, Style: style}}
			} else {
				row[c] = inline(text, widget.RichTextStyleParagraph, onLink)
			}
		}
		t.Rows = append(t.Rows, row)
	}
	return t
}

func (t *TableSegment) Inline() bool    { return false }
func (t *TableSegment) Textual() string { return "" }

func (t *TableSegment) Visual() fyne.CanvasObject {
	l := &tableLayout{cols: len(t.Rows[0]), width: t.width}
	l.natural = make([]float32, l.cols)
	var objs, rules []fyne.CanvasObject
	for _, row := range t.Rows {
		for c, segs := range row {
			cell := widget.NewRichText(segs...)
			l.natural[c] = max(l.natural[c], cell.MinSize().Width-2*cellInset())
			cell.Wrapping = fyne.TextWrapWord
			objs = append(objs, cell)
		}
		rules = append(rules, canvas.NewRectangle(theme.Current().Border.Hairline))
	}
	return container.New(l, append(objs, rules...)...)
}

func (t *TableSegment) Update(fyne.CanvasObject)  {}
func (t *TableSegment) Select(_, _ fyne.Position) {}
func (t *TableSegment) SelectedText() string      { return "" }
func (t *TableSegment) Unselect()                 {}

// cellInset is the space Fyne keeps around a rich text's words.
func cellInset() float32 { return fynetheme.InnerPadding() }

// tableLayout places the cells, row by row, and then a line under each row.
type tableLayout struct {
	cols    int
	natural []float32 // what each column needs for its longest cell on one line
	width   *float32
}

func (l *tableLayout) Layout(objs []fyne.CanvasObject, s fyne.Size) { l.place(objs, s.Width, true) }

func (l *tableLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	w := float32(600)
	if l.width != nil && *l.width > 0 {
		w = *l.width
	}
	return fyne.NewSize(0, l.place(objs, w, false))
}

// place returns the table's height at width w, with everything put in its place when move is set.
func (l *tableLayout) place(objs []fyne.CanvasObject, w float32, move bool) float32 {
	const between, above = theme.Space6, theme.Space1
	in := cellInset()
	cols := columns(l.natural, w-between*float32(l.cols-1))
	rows := len(objs) / (l.cols + 1)
	y := float32(0)
	for r := range rows {
		high := float32(0)
		for c := range l.cols {
			cell := objs[r*l.cols+c]
			if want := cols[c] + 2*in; cell.Size().Width != want { // its height depends on the width it has
				cell.Resize(fyne.NewSize(want, cell.Size().Height))
			}
			high = max(high, cell.MinSize().Height-2*in)
		}
		if move {
			x := float32(0)
			for c := range l.cols {
				cell := objs[r*l.cols+c]
				cell.Move(fyne.NewPos(x-in, y+above-in))
				cell.Resize(fyne.NewSize(cols[c]+2*in, high+2*in))
				x += cols[c] + between
			}
		}
		y += high + 2*above
		if rule := objs[rows*l.cols+r]; move {
			rule.Move(fyne.NewPos(0, y))
			rule.Resize(fyne.NewSize(w, 1))
		}
		y++
	}
	return y
}

// columns shares w among columns that need natural: a column that needs less than an even share gets what it
// needs, and the others share the rest by their need.
func columns(natural []float32, w float32) []float32 {
	out := make([]float32, len(natural))
	left, open := w, len(natural)
	for done := false; !done && open > 0; {
		done = true
		share := left / float32(open)
		for i, n := range natural {
			if out[i] == 0 && n <= share {
				out[i] = max(n, 1)
				left -= out[i]
				open--
				done = false
			}
		}
	}
	need := float32(0)
	for i, n := range natural {
		if out[i] == 0 {
			need += n
		}
	}
	for i, n := range natural {
		if out[i] == 0 {
			out[i] = max(left*n/need, 40)
		}
	}
	return out
}
