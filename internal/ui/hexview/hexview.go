// Package hexview shows bytes as a hex dump: an offset column, sixteen
// bytes a row in two groups of eight, and the same bytes as text, with one cursor and one
// selection drawn in both. Bytes are read 64 KB at a time on a worker and the recent pages kept
// (pages.go), so a file of gigabytes opens at once and costs about a megabyte, and the UI
// thread never waits on a disk or a debugger. Zero bytes are dimmed and control bytes muted;
// nothing else is coloured.
package hexview

import (
	"fmt"
	"image/color"
	"io"
	"os"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// Width is the number of bytes a row shows when the view is wide enough; a narrow view (the
// right sidebar) shows half as many, so nothing is cut off.
const Width = 16

// barWidth is the width of the scroll strip along the right edge.
const barWidth = 10

// View is a scrolling hex dump with a cursor and a selection.
type View struct {
	widget.BaseWidget

	// Base is added to every offset shown: a memory dump's start address. 0 for a file.
	Base uint64
	// Dispatch runs a redraw on the UI thread when a page arrives; nil means fyne.Do.
	Dispatch func(func())

	wheel kit.Wheel
	// OnGoTo is called for Ctrl+G, to ask for an address (Panel shows its Go to field).
	OnGoTo func()
	// OnFind is called for Ctrl+F.
	OnFind func()
	// OnCursor is called when the cursor or the selection changes.
	OnCursor func()
	// OnRead is called, on the UI thread, when a page has been read.
	OnRead func()

	pg      *pages
	size    int64
	top     int64 // the first row shown
	rows    int   // rows that fit
	cursor  int64
	anchor  int64 // the selection runs from anchor to cursor, both included
	focused bool
	selDrag bool // a drag in the bytes is selecting (not on the scroll strip)
	cellW   float32
	cellH   float32
	per     int // bytes a row: Width, or Width/2 when narrow
}

// New returns a view of size bytes read from src.
func New(src io.ReaderAt, size int64) *View {
	v := &View{size: size, per: Width}
	v.pg = newPages(src, size, func() {
		v.dispatch(func() {
			v.Refresh()
			if v.OnRead != nil {
				v.OnRead()
			}
		})
	})
	v.ExtendBaseWidget(v)
	m := fyne.MeasureText("0", theme.TextBody, fyne.TextStyle{Monospace: true})
	v.cellW, v.cellH = m.Width, m.Height+4
	return v
}

// Open returns a view of a file. The file is opened for each page read and closed again, so
// the view holds no handle: a tab can go without anyone closing it, and the file can be
// renamed or deleted while it shows.
func Open(path string) (*View, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	return New(fileAt(path), st.Size()), nil
}

// fileAt reads a file by path, opening it for each read.
type fileAt string

func (p fileAt) ReadAt(b []byte, off int64) (int, error) {
	f, err := os.Open(string(p))
	if err != nil {
		return 0, err
	}
	defer f.Close()
	return f.ReadAt(b, off)
}

func (v *View) dispatch(f func()) {
	if v.Dispatch != nil {
		v.Dispatch(f)
		return
	}
	fyne.Do(f)
}

// Len is how many bytes the view shows.
func (v *View) Len() int64 { return v.size }

// SetSize changes how many bytes the view shows (a machine whose address space grew when it
// entered long mode); the pages read are dropped.
func (v *View) SetSize(n int64) {
	if n == v.size {
		return
	}
	v.size = n
	v.pg.forget(n)
	v.cursor, v.anchor = min(v.cursor, max(n-1, 0)), min(v.anchor, max(n-1, 0))
	v.Refresh()
}

// Reload drops the pages read, so the next draw reads the source again.
func (v *View) Reload() {
	v.pg.forget(v.size)
	v.Refresh()
}

// ReadAt reads the source directly, for search and the interpret strip; not on the UI thread.
func (v *View) ReadAt(b []byte, off int64) (int, error) { return v.pg.read(b, off) }

// BytesRead is how much has been read from the source, for tests.
func (v *View) BytesRead() int64 {
	v.pg.mu.Lock()
	defer v.pg.mu.Unlock()
	return v.pg.reads
}

// totalRows is the number of rows the data needs.
func (v *View) totalRows() int64 { return max((v.size+int64(v.per)-1)/int64(v.per), 1) }

// PerRow is how many bytes a row shows now.
func (v *View) PerRow() int { return v.per }

// maxTop is the last first row that still fills the view.
func (v *View) maxTop() int64 { return max(v.totalRows()-int64(max(v.rows, 1)), 0) }

// Top is the first row shown.
func (v *View) Top() int64 { return v.top }

// Pos is the offset the cursor is on.
func (v *View) Pos() int64 { return v.cursor }

// Selection is the selected bytes, start and end included.
func (v *View) Selection() (int64, int64) { return min(v.anchor, v.cursor), max(v.anchor, v.cursor) }

// GoTo moves the cursor to offset off, selecting nothing, and scrolls to it.
func (v *View) GoTo(off int64) { v.Select(off, off) }

// Select selects the bytes from a to b, both included, with the cursor at b, and scrolls to b.
func (v *View) Select(a, b int64) {
	last := max(v.size-1, 0)
	v.anchor, v.cursor = min(max(a, 0), last), min(max(b, 0), last)
	v.reveal()
	v.changed()
}

// move moves the cursor by n bytes; with extend the selection follows.
func (v *View) move(n int64, extend bool) {
	v.cursor = min(max(v.cursor+n, 0), max(v.size-1, 0))
	if !extend {
		v.anchor = v.cursor
	}
	v.reveal()
	v.changed()
}

func (v *View) changed() {
	v.Refresh()
	if v.OnCursor != nil {
		v.OnCursor()
	}
}

// reveal scrolls so the cursor's row shows.
func (v *View) reveal() {
	row := v.cursor / int64(v.per)
	rows := int64(max(v.rows, 1))
	switch {
	case row < v.top:
		v.top = row
	case row >= v.top+rows:
		v.top = row - rows + 1
	}
	v.top = min(max(v.top, 0), v.maxTop())
}

// scroll moves the view by n rows, the cursor staying where it is.
func (v *View) scroll(n int64) {
	v.top = min(max(v.top+n, 0), v.maxTop())
	v.Refresh()
}

// Scrolled implements fyne.Scrollable: three rows a wheel step.
func (v *View) Scrolled(ev *fyne.ScrollEvent) {
	if n := v.wheel.Lines(ev); n != 0 {
		v.scroll(int64(-n))
	}
}

// hexSpan is the hex column's width in cells: three a byte and the gap between the groups.
func (v *View) hexSpan() int { return 3*v.per + v.per/8 - 1 }

func (v *View) offsetDigits() int {
	return max(len(fmt.Sprintf("%x", v.Base+uint64(max(v.size-1, 0)))), 8)
}

// Inset is the space beside the rows.
const Inset = theme.Space4

func (v *View) xHex() float32  { return Inset + v.cellW*float32(v.offsetDigits()+2) }
func (v *View) xText() float32 { return v.xHex() + v.cellW*float32(v.hexSpan()+2) }

// widthFor is how wide the view must be to show per bytes a row.
func (v *View) widthFor(per int) float32 {
	return v.xHex() + v.cellW*float32(3*per+per/8-1+2+per+1) + barWidth
}

// hexX is where byte i of a row starts in the hex column.
func (v *View) hexX(i int) float32 { return v.xHex() + v.cellW*float32(3*i+i/8) }

// byteAt is the offset under a point, and whether there is one.
func (v *View) byteAt(p fyne.Position) (int64, bool) {
	row := v.top + int64(p.Y/v.cellH)
	var i int
	switch {
	case p.X >= v.xText() && p.X < v.xText()+v.cellW*float32(v.per):
		i = int((p.X - v.xText()) / v.cellW)
	case p.X >= v.xHex() && p.X < v.xHex()+v.cellW*float32(v.hexSpan()):
		c := int((p.X - v.xHex()) / v.cellW)
		if c >= 3*8 && v.per > 8 {
			c-- // the gap between the groups
		}
		i = min(max(c/3, 0), v.per-1)
	default:
		return 0, false
	}
	off := row*int64(v.per) + int64(i)
	if off < 0 || off >= v.size {
		return 0, false
	}
	return off, true
}

func (v *View) focus() {
	if c := fyne.CurrentApp(); c != nil {
		if w := c.Driver().CanvasForObject(v); w != nil {
			w.Focus(v)
		}
	}
}

// Tapped takes focus.
func (v *View) Tapped(*fyne.PointEvent) { v.focus() }

// MouseDown puts the cursor on the byte under the pointer; with Shift the selection extends.
func (v *View) MouseDown(ev *desktop.MouseEvent) {
	if ev.Button != desktop.MouseButtonPrimary {
		return
	}
	off, ok := v.byteAt(ev.Position)
	v.selDrag = ok
	if !ok {
		return
	}
	v.cursor = off
	if ev.Modifier&fyne.KeyModifierShift == 0 {
		v.anchor = off
	}
	v.changed()
}

// MouseUp implements desktop.Mouseable.
func (v *View) MouseUp(*desktop.MouseEvent) {}

// Dragged selects to the pointer, or, begun off the bytes (the scroll strip), scrolls to it.
func (v *View) Dragged(ev *fyne.DragEvent) {
	if v.selDrag {
		p := ev.Position
		p.Y = min(max(p.Y, 0), v.Size().Height-1)
		if off, ok := v.byteAt(p); ok {
			v.cursor = off
			v.reveal()
			v.changed()
		}
		return
	}
	h := v.Size().Height
	if h <= 0 {
		return
	}
	f := min(max(float64(ev.Position.Y/h), 0), 1)
	v.top = int64(f * float64(v.maxTop()))
	v.Refresh()
}

// DragEnd implements fyne.Draggable.
func (v *View) DragEnd() {
	v.selDrag = false
	v.focus() // Fyne takes it when the pointer is let go outside
}

// FocusGained implements fyne.Focusable.
func (v *View) FocusGained() { v.focused = true; v.Refresh() }

// FocusLost implements fyne.Focusable.
func (v *View) FocusLost() { v.focused = false; v.Refresh() }

// TypedRune implements fyne.Focusable.
func (v *View) TypedRune(rune) {}

// TypedKey moves the cursor: arrows by a byte or a row, Page Up and Down by a screen, Home and
// End to the row's ends; with Shift the selection follows. Ctrl keys are in TypedShortcut.
func (v *View) TypedKey(ev *fyne.KeyEvent) {
	per := int64(v.per)
	page := int64(max(v.rows-1, 1)) * per
	ext := v.shift()
	switch ev.Name {
	case fyne.KeyLeft:
		v.move(-1, ext)
	case fyne.KeyRight:
		v.move(1, ext)
	case fyne.KeyUp:
		v.move(-per, ext)
	case fyne.KeyDown:
		v.move(per, ext)
	case fyne.KeyPageUp:
		v.move(-page, ext)
	case fyne.KeyPageDown:
		v.move(page, ext)
	case fyne.KeyHome:
		v.move(-(v.cursor % per), ext)
	case fyne.KeyEnd:
		v.move(per-1-v.cursor%per, ext)
	}
}

// shift reports whether Shift is held.
func (v *View) shift() bool {
	if a := fyne.CurrentApp(); a != nil {
		if d, ok := a.Driver().(desktop.Driver); ok {
			return d.CurrentKeyModifiers()&fyne.KeyModifierShift != 0
		}
	}
	return false
}

// TypedShortcut takes Ctrl+G (go to), Ctrl+F (find), Ctrl+Home and Ctrl+End (the ends of the
// data) and Ctrl+C (copy the selection as hex).
func (v *View) TypedShortcut(sc fyne.Shortcut) {
	switch s := sc.(type) {
	case *fyne.ShortcutCopy:
		v.copySelection(s.Clipboard)
	case *desktop.CustomShortcut:
		const ctrl = fyne.KeyModifierShortcutDefault
		switch {
		case s.KeyName == fyne.KeyG && s.Modifier == ctrl && v.OnGoTo != nil:
			v.OnGoTo()
		case s.KeyName == fyne.KeyF && s.Modifier == ctrl && v.OnFind != nil:
			v.OnFind()
		case s.KeyName == fyne.KeyHome && s.Modifier&ctrl != 0:
			v.move(-v.cursor, s.Modifier&fyne.KeyModifierShift != 0)
		case s.KeyName == fyne.KeyEnd && s.Modifier&ctrl != 0:
			v.move(v.size, s.Modifier&fyne.KeyModifierShift != 0)
		default:
			kit.Chord(sc)
		}
	}
}

// CopyText is the selection as hex pairs, as far as it has been read, at most 64 KB of it.
func (v *View) CopyText() string {
	a, b := v.Selection()
	n := min(b-a+1, 64<<10)
	var s strings.Builder
	for off := a; off < a+n; off++ {
		c, ok, err := v.pg.at(off)
		if !ok || err != nil {
			break
		}
		if s.Len() > 0 {
			s.WriteByte(' ')
		}
		fmt.Fprintf(&s, "%02x", c)
	}
	return s.String()
}

func (v *View) copySelection(cb fyne.Clipboard) {
	if cb != nil {
		cb.SetContent(v.CopyText())
	}
}

// Cursor is the text cursor.
func (v *View) Cursor() desktop.Cursor { return desktop.TextCursor }

// MinSize is a dump row wide and a few rows high.
func (v *View) MinSize() fyne.Size {
	return fyne.NewSize(v.widthFor(Width/2), v.cellH*4)
}

// CreateRenderer implements fyne.Widget.
func (v *View) CreateRenderer() fyne.WidgetRenderer {
	r := &renderer{v: v, bg: canvas.NewRectangle(color.Transparent)}
	r.Refresh()
	return r
}

type renderer struct {
	v       *View
	bg      *canvas.Rectangle
	objects []fyne.CanvasObject
}

func (r *renderer) Layout(fyne.Size)             { r.Refresh() }
func (r *renderer) MinSize() fyne.Size           { return r.v.MinSize() }
func (r *renderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *renderer) Destroy()                     {}

// class is how a byte is drawn: plain, a zero (dimmed), a control byte (muted), not read yet,
// or unreadable.
type class int

const (
	plain class = iota
	zero
	control
	pending
	failed
	nClass
)

func classOf(c byte) class {
	switch {
	case c == 0:
		return zero
	case c < 0x20 || c >= 0x7f:
		return control
	}
	return plain
}

func (r *renderer) Refresh() {
	v := r.v
	t := theme.Current()
	size := v.Size()
	r.bg.FillColor = theme.Plate(t.Surface.Base)
	r.bg.Resize(size)
	objs := []fyne.CanvasObject{r.bg}
	v.rows = max(int(size.Height/v.cellH), 1)
	per := Width
	if size.Width > 0 && size.Width < v.widthFor(Width) {
		per = Width / 2
	}
	if per != v.per { // keep the same bytes at the top
		v.top = v.top * int64(v.per) / int64(per)
		v.per = per
	}
	v.top = min(v.top, v.maxTop())
	n := int64(per)
	span := v.hexSpan()

	colours := [nClass]color.NRGBA{t.Text.Primary, t.Text.Tertiary, t.Text.Secondary, t.Text.Tertiary, t.Status.Error}
	text := func(s string, c color.NRGBA, x, y float32) {
		if strings.TrimSpace(s) == "" {
			return
		}
		tx := canvas.NewText(s, c)
		tx.TextSize, tx.TextStyle = theme.TextBody, fyne.TextStyle{Monospace: true}
		tx.Move(fyne.NewPos(x, y+2))
		objs = append(objs, tx)
	}
	rect := func(c color.Color, x, y, w, h float32) *canvas.Rectangle {
		rc := canvas.NewRectangle(c)
		rc.Move(fyne.NewPos(x, y))
		rc.Resize(fyne.NewSize(w, h))
		objs = append(objs, rc)
		return rc
	}
	selA, selB := v.Selection()
	digits := v.offsetDigits()
	for i := 0; i < v.rows; i++ {
		first := (v.top + int64(i)) * n
		if first >= v.size {
			break
		}
		y := float32(i) * v.cellH
		// The selection and the cursor first, under the text, in both columns.
		if selB > selA && selB >= first && selA < first+n {
			a, b := int(max(selA, first)-first), int(min(selB, first+n-1)-first)
			rect(t.Accent.Selection, v.hexX(a), y, v.hexX(b)+2*v.cellW-v.hexX(a), v.cellH)
			rect(t.Accent.Selection, v.xText()+v.cellW*float32(a), y, v.cellW*float32(b-a+1), v.cellH)
		}
		if v.cursor >= first && v.cursor < first+n {
			c := int(v.cursor - first)
			ring := t.Border.Strong
			if v.focused {
				ring = t.Accent.Primary
			}
			for _, box := range []*canvas.Rectangle{
				rect(color.Transparent, v.hexX(c)-1, y, 2*v.cellW+2, v.cellH),
				rect(color.Transparent, v.xText()+v.cellW*float32(c), y, v.cellW, v.cellH),
			} {
				box.StrokeColor, box.StrokeWidth = ring, 1
			}
		}
		text(fmt.Sprintf("%0*x", digits, v.Base+uint64(first)), t.Text.Tertiary, Inset, y)
		// One text per class for the hex and one for the characters, blanks elsewhere: the
		// columns stay aligned, and a row costs at most a dozen texts.
		var hex, chars [nClass][]byte
		for k := range hex {
			hex[k] = []byte(strings.Repeat(" ", span))
			chars[k] = []byte(strings.Repeat(" ", per))
		}
		for j := 0; j < per && first+int64(j) < v.size; j++ {
			c, ok, err := v.pg.at(first + int64(j))
			k, h, ch := classOf(c), fmt.Sprintf("%02x", c), byte('.')
			switch {
			case !ok:
				k, h, ch = pending, "..", ' '
			case err != nil:
				k, h, ch = failed, "??", ' '
			case k == plain:
				ch = c
			}
			copy(hex[k][3*j+j/8:], h)
			chars[k][j] = ch
		}
		for k := range nClass {
			text(string(hex[k]), colours[k], v.xHex(), y)
			text(string(chars[k]), colours[k], v.xText(), y)
		}
	}
	// The scroll strip: a thumb the size of the screen's share of the data.
	if total := v.totalRows(); total > int64(v.rows) {
		rect(t.Border.Hairline, size.Width-barWidth+4, 0, 1, size.Height)
		th := max(size.Height*float32(v.rows)/float32(total), 24)
		pos := float32(float64(v.top) / float64(max(v.maxTop(), 1)))
		thumb := rect(t.Border.Strong, size.Width-barWidth+1, pos*(size.Height-th), barWidth-3, th)
		thumb.CornerRadius = (barWidth - 3) / 2
	}
	r.objects = objs
	r.bg.Refresh()
}
