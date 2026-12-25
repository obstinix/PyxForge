package shell

import (
	"fmt"
	"image/color"
	"strings"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/mattn/go-runewidth"

	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// printList shows lines that were printed, by a build, by GDB or into the log. A line longer than the
// list is wide goes on in the next row. The list follows its end while the end is on view, and keeps its
// place while something earlier is read. A click marks a line; Ctrl+C copies it, or all of them when none
// is marked, and a right click offers both.
type printList struct {
	logList
	s     *Shell
	lines func() []string
	role  func(line string) kit.Role
	hang  int // how many cells the further rows of a line are set in by

	rows   []printRow
	cols   int // cells to a row, 0 before the list has a size
	rowH   float32
	marked int // the line that was clicked, -1 for none
}

// printRow is the part of a line that one row shows, in bytes.
type printRow struct{ line, from, to int }

func newPrintList(s *Shell, hang int, lines func() []string, role func(string) kit.Role, onFocus func(bool)) *printList {
	p := &printList{logList: logList{onFocus: onFocus}, s: s, lines: lines, role: role, hang: hang, marked: -1}
	p.Length = func() int { return len(p.rows) }
	p.CreateItem = func() fyne.CanvasObject { return newPrintedRow(p) }
	p.UpdateItem = func(i widget.ListItemID, o fyne.CanvasObject) { o.(*printedRow).show(i) }
	p.OnSelected = func(i widget.ListItemID) { // the space bar on the row the arrow keys went to
		p.UnselectAll()
		p.mark(p.rows[i].line)
	}
	p.HideSeparators = true // what a program prints reads as one text, not as rows
	p.ExtendBaseWidget(p)
	p.rowH = newPrintedRow(p).MinSize().Height
	return p
}

// wrapLines gives every line its rows: cols cells in the first, hang fewer in the others.
func wrapLines(rows []printRow, lines []string, cols, hang int) []printRow {
	rows = rows[:0]
	for i, line := range lines {
		from, room := 0, cols
		for cols > 0 && len(line)-from > room { // a text never has fewer bytes than cells
			n := fitting(line[from:], room)
			if from+n >= len(line) {
				break
			}
			rows = append(rows, printRow{i, from, from + n})
			from, room = from+n, max(cols-hang, 1)
		}
		rows = append(rows, printRow{i, from, len(line)})
	}
	return rows
}

// fitting is how many bytes of a text go into room cells: up to a space when there is one in the second
// half of them, and at least one character.
func fitting(text string, room int) int {
	cells, space := 0, 0
	for i, r := range text {
		w := runewidth.RuneWidth(r)
		if r == '\t' {
			w = 4
		}
		if cells += w; cells > room {
			if space > 0 {
				return space
			}
			_, first := utf8.DecodeRuneInString(text)
			return max(i, first)
		}
		if r == ' ' && cells > room/2 {
			space = i + 1
		}
	}
	return len(text)
}

// wrap finds the rows for the lines there are and the width the list has.
func (p *printList) wrap() {
	const probe = 64
	t := printedText()
	t.Text = strings.Repeat("0", probe)
	p.cols = int((p.Size().Width - 2*dockInset) / (t.Width() / probe))
	p.rows = wrapLines(p.rows, p.lines(), p.cols, p.hang)
}

// atEnd says the last row is on view, or there is no view yet.
func (p *printList) atEnd() bool {
	rows := float32(len(p.rows)) * (p.rowH + listGap)
	return p.Size().Height <= 0 || p.GetScrollOffset()+p.Size().Height >= rows-p.rowH-listGap
}

// Refresh shows the lines as they are now.
func (p *printList) Refresh() {
	end := p.atEnd()
	p.wrap()
	p.logList.Refresh()
	if end {
		p.ScrollToBottom()
	}
}

// Resize implements fyne.CanvasObject: the line at the top stays there.
func (p *printList) Resize(size fyne.Size) {
	if size == p.Size() {
		return
	}
	end, top := p.atEnd(), -1
	if i := int(p.GetScrollOffset() / (p.rowH + listGap)); i < len(p.rows) {
		top = p.rows[i].line
	}
	p.logList.Resize(size)
	p.wrap()
	p.logList.Refresh()
	if end {
		p.ScrollToBottom()
		return
	}
	for i, r := range p.rows {
		if r.line == top {
			p.ScrollToOffset(float32(i) * (p.rowH + listGap))
			return
		}
	}
}

// dropped tells the list that the first n lines are gone.
func (p *printList) dropped(n int) { p.marked = max(p.marked-n, -1) }

func (p *printList) mark(line int) {
	p.marked = line
	p.logList.Refresh()
}

// TypedKey implements fyne.Focusable: Esc takes the mark away.
func (p *printList) TypedKey(e *fyne.KeyEvent) {
	if e.Name == fyne.KeyEscape && p.marked >= 0 {
		p.mark(-1)
		return
	}
	p.logList.TypedKey(e)
}

// TypedShortcut implements fyne.Shortcutable.
func (p *printList) TypedShortcut(sc fyne.Shortcut) {
	if _, ok := sc.(*fyne.ShortcutCopy); ok {
		p.copy(p.marked)
		return
	}
	kit.Chord(sc)
}

// copy puts a line on the clipboard, or all of them.
func (p *printList) copy(line int) {
	lines := p.lines()
	switch {
	case len(lines) == 0:
		return
	case line >= 0 && line < len(lines):
		p.s.app.Clipboard().SetContent(lines[line])
		p.s.flashStatus(notifications.Success, "Line copied")
	default:
		p.s.app.Clipboard().SetContent(strings.Join(lines, "\n") + "\n")
		p.s.flashStatus(notifications.Success, fmt.Sprintf("%d %s copied", len(lines), plural(len(lines), "line", "lines")))
	}
}

func printedText() *kit.Text {
	t := kit.NewText("", kit.Mono, kit.Secondary)
	t.TextSize = theme.TextSmall
	return t
}

// printedRow is one row of a printList.
type printedRow struct {
	widget.BaseWidget
	list *printList
	bg   *canvas.Rectangle
	text *kit.Text
	line int
}

func newPrintedRow(p *printList) *printedRow {
	r := &printedRow{list: p, bg: canvas.NewRectangle(color.Transparent), text: printedText()}
	r.bg.CornerRadius = theme.RadiusControl
	r.ExtendBaseWidget(r)
	return r
}

func (r *printedRow) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewStack(r.bg,
		container.New(layout.NewCustomPaddedLayout(0, 0, dockInset, dockInset), r.text)))
}

// MinSize implements fyne.CanvasObject: a row asks for no width, so a long text widens no panel.
func (r *printedRow) MinSize() fyne.Size { return fyne.NewSize(0, r.text.MinSize().Height) }

func (r *printedRow) show(i int) {
	p, text := r.list, ""
	if i < len(p.rows) {
		row, lines := p.rows[i], p.lines()
		if r.line = row.line; row.line < len(lines) && row.to <= len(lines[row.line]) {
			line := lines[row.line]
			text = line[row.from:row.to]
			if row.from > 0 {
				text = strings.Repeat(" ", p.hang) + text
			}
			r.text.Role = kit.Secondary
			if p.role != nil {
				r.text.Role = p.role(line)
			}
		}
	}
	r.text.SetText(text)
	r.bg.FillColor = color.Transparent
	if r.line == p.marked {
		r.bg.FillColor = theme.Current().Accent.Selection
	}
	r.bg.Refresh()
}

// Tapped implements fyne.Tappable.
func (r *printedRow) Tapped(*fyne.PointEvent) {
	if c := fyne.CurrentApp().Driver().CanvasForObject(r); c != nil {
		c.Focus(r.list)
	}
	r.list.mark(r.line)
}

// TappedSecondary implements fyne.SecondaryTappable.
func (r *printedRow) TappedSecondary(e *fyne.PointEvent) {
	p, line := r.list, r.line
	p.mark(line)
	p.s.showMenuAt(fyne.NewMenu("", fyne.NewMenuItem("Copy line", func() { p.copy(line) }),
		fyne.NewMenuItem("Copy all", func() { p.copy(-1) })), e.AbsolutePosition)
}
