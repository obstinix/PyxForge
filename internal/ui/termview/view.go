// Package termview is the Terminal panel's widget (D17): it draws an emulated screen
// (internal/vt) in the theme's colours and turns keys, pastes and the mouse into what a
// terminal program reads. Which program, and its pseudo-terminal, are the caller's.
package termview

import (
	"image/color"
	"runtime"
	"strings"
	"sync/atomic"
	"time"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"github.com/obstinix/PyxForge/internal/term"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
	"github.com/obstinix/PyxForge/internal/vt"
)

// View shows one terminal screen and sends what is typed into it to Input.
type View struct {
	widget.BaseWidget

	// Input receives what the user types, pastes or clicks, encoded for the program.
	Input func([]byte)
	// OnResize is called when the view's size in cells changes.
	OnResize func(cols, rows int)
	// ShellTakes reports a shortcut as PyxForge's own, which OnShortcut then runs instead
	// of the program getting it (the K2 key policy: Ctrl+Shift chords, Ctrl+Tab).
	ShellTakes func(fyne.Shortcut) bool
	OnShortcut func(fyne.Shortcut)
	OnFocus    func(bool)
	// Dispatch runs a function on the UI goroutine; Changed uses it. fyne.Do when nil.
	Dispatch func(func())

	screen       *vt.Screen
	textSize     float32
	cellW, cellH float32
	cols, rows   int
	back         int // lines scrolled back into the history
	lastHistory  int
	focused      bool
	noCursor     bool // the program ended: no cursor is drawn
	pending      atomic.Bool
	cursor       *canvas.Rectangle // drawn on its own so a blink redraws nothing else
	cursorChar   *canvas.Text      // the character under a block cursor
	blinkAnim    *fyne.Animation
	cursorAlpha  float32
	inSplit      bool // one of two panes side by side
	activePane   bool // the pane keys go to

	selecting   bool
	selA, selB  vt.Pos // the selection, absolute lines; empty when equal
	mouseButton int    // the button a program is told is down, -1 none

	// BlocksOn draws command blocks (D24, blocks.go).
	BlocksOn bool
	// The cursor: its shape, and whether it blinks while focused. It is
	// drawn in the theme's accent.
	CursorShape CursorShape
	Blink       bool
	// BoldBright draws bold text in the bright ANSI colours too, as old terminals did; off, bold
	// is weight alone.
	BoldBright bool
	// ResolveLink turns a path:line's path, as output names it, into a file in the project
	// (cwd is the folder of the command that printed it); ok false is no link.
	ResolveLink func(cwd, path string) (string, bool)
	// OnOpenLink opens a link Ctrl+clicked.
	OnOpenLink func(path string, line, col int)
	// OnSendToProblems is the block action Send to Problems.
	OnSendToProblems func(b term.Block, output string)

	disp        display // what is on view, from the last Refresh
	lastTotal   int
	blocks      []term.Block
	blockKey    [3]uint64
	blockScreen *vt.Screen
	collapsedBy map[*vt.Screen]map[uint64]bool
	sticky      uint64 // the block whose command is pinned at the top, 0 none
	hdr         *header
	hoverSeq    uint64 // the block under the pointer, 0 none
	links       []link
	linkCache   map[string]linkTarget
	linkSeq     uint64
	hoverLink   int // index in links, -1 none
	search      string
	matches     []match
	matchAt     int
}

// New is a view with no screen yet.
func New() *View {
	v := &View{textSize: 13, mouseButton: -1, hoverLink: -1, matchAt: -1, Blink: true, cursorAlpha: 1}
	v.cursor = canvas.NewRectangle(color.Transparent)
	v.cursorChar = canvas.NewText("", color.Transparent)
	v.hdr = newHeader(v)
	v.hdr.Hide()
	v.measure()
	v.ExtendBaseWidget(v)
	return v
}

// SetScreen shows a screen (nil: none), at its end, and fits it to the view.
func (v *View) SetScreen(s *vt.Screen) {
	v.screen = s
	v.back, v.selA, v.selB, v.selecting = 0, vt.Pos{}, vt.Pos{}, false
	v.hoverSeq, v.hoverLink, v.links, v.matches, v.matchAt, v.search = 0, -1, nil, nil, -1, ""
	v.hdr.Hide()
	if s != nil {
		v.lastHistory = s.View(0).History
		if v.cols > 0 && v.OnResize != nil {
			v.OnResize(v.cols, v.rows)
		}
	}
	v.Refresh()
}

// SetCursorShown draws the cursor, or not: an ended program has none.
func (v *View) SetCursorShown(on bool) {
	if v.noCursor != !on {
		v.noCursor = !on
		v.Refresh()
	}
}

// Screen is the screen shown.
func (v *View) Screen() *vt.Screen { return v.screen }

// SetTextSize sets the font size.
func (v *View) SetTextSize(size float32) {
	v.textSize = size
	v.measure()
	v.fit(v.Size())
	v.Refresh()
}

// CellSize is the size of one character cell.
func (v *View) CellSize() fyne.Size { return fyne.NewSize(v.cellW, v.cellH) }

// GridSize is the view's size in cells.
func (v *View) GridSize() (cols, rows int) { return v.cols, v.rows }

func (v *View) measure() {
	m, _ := fyne.CurrentApp().Driver().RenderedTextSize("M", v.textSize, fyne.TextStyle{Monospace: true}, theme.TerminalFont(false, false))
	v.cellW, v.cellH = m.Width, m.Height+2
}

// fit works out the size in cells and reports a change.
func (v *View) fit(s fyne.Size) {
	o := origin()
	cols := max(int((s.Width-o.X-Inset)/v.cellW), 2)
	rows := max(int((s.Height-2*InsetY)/v.cellH), 1)
	if s.Width <= 0 || s.Height <= 0 || (cols == v.cols && rows == v.rows) {
		return
	}
	v.cols, v.rows = cols, rows
	if v.OnResize != nil && v.screen != nil {
		v.OnResize(cols, rows)
	}
}

// Changed is called from any goroutine when the screen's content changed: the view redraws
// once on the UI goroutine, however many calls arrive meanwhile.
func (v *View) Changed() {
	if !v.pending.CompareAndSwap(false, true) {
		return
	}
	do := v.Dispatch
	if do == nil {
		do = fyne.Do
	}
	do(func() {
		v.pending.Store(false)
		v.Refresh()
	})
}

// ScrolledBack is how many lines the view is scrolled back into the history.
func (v *View) ScrolledBack() int { return v.back }

// ScrollBy scrolls the view by n lines, back into the history for positive n.
func (v *View) ScrollBy(n int) {
	if v.screen == nil {
		return
	}
	d := v.compute()
	v.back = max(0, min(v.back+n, d.total-len(d.rows)))
	v.lastTotal = d.total // a scroll asked for, not output arriving under the view
	v.Refresh()
}

// send gives the program bytes, returning the view to the screen's end.
func (v *View) send(b []byte) {
	if len(b) == 0 || v.Input == nil || v.screen == nil {
		return
	}
	if v.back != 0 || v.hasSelection() {
		v.back, v.selA, v.selB = 0, vt.Pos{}, vt.Pos{}
		v.Refresh()
	}
	v.Input(b)
}

func (v *View) modes() vt.Modes {
	if v.screen == nil {
		return vt.Modes{}
	}
	return v.screen.Modes()
}

// Keys and shortcuts

// AcceptsTab keeps Tab for the program rather than moving focus.
func (v *View) AcceptsTab() bool { return true }

func (v *View) FocusGained() {
	v.focused = true
	v.startBlink()
	v.Refresh()
	if v.OnFocus != nil {
		v.OnFocus(true)
	}
	if v.modes().FocusEvents && v.Input != nil {
		v.Input([]byte("\x1b[I"))
	}
}

func (v *View) FocusLost() {
	v.focused = false
	v.stopBlink()
	v.Refresh()
	if v.OnFocus != nil {
		v.OnFocus(false)
	}
	if v.modes().FocusEvents && v.Input != nil {
		v.Input([]byte("\x1b[O"))
	}
}

// Focused reports whether the view has keyboard focus.
func (v *View) Focused() bool { return v.focused }

func (v *View) TypedRune(r rune) {
	v.ResetBlink()
	var b [4]byte
	n := encodeRune(b[:], r)
	v.send(b[:n])
}

func currentModifiers() fyne.KeyModifier {
	if a := fyne.CurrentApp(); a != nil {
		if d, ok := a.Driver().(desktop.Driver); ok {
			return d.CurrentKeyModifiers()
		}
	}
	return 0
}

func (v *View) TypedKey(e *fyne.KeyEvent) {
	v.ResetBlink()
	m := currentModifiers()
	if m&fyne.KeyModifierShift != 0 {
		switch e.Name {
		case fyne.KeyPageUp:
			v.ScrollBy(max(v.rows-1, 1))
			return
		case fyne.KeyPageDown:
			v.ScrollBy(-max(v.rows-1, 1))
			return
		case fyne.KeyInsert:
			v.paste()
			return
		}
	}
	v.send(keyBytes(e.Name, m, v.modes()))
}

func (v *View) TypedShortcut(sc fyne.Shortcut) {
	if v.ShellTakes != nil && v.ShellTakes(sc) {
		if v.OnShortcut != nil {
			v.OnShortcut(sc)
		}
		return
	}
	switch s := sc.(type) {
	case *fyne.ShortcutCopy: // Ctrl+C: copy a selection, else interrupt
		if v.hasSelection() {
			v.copySelection()
			return
		}
		v.send([]byte{0x03})
	case *fyne.ShortcutPaste:
		if runtime.GOOS == "windows" { // Ctrl+V pastes in Windows' terminals
			v.paste()
			return
		}
		v.send([]byte{0x16})
	case *fyne.ShortcutCut:
		v.send([]byte{0x18})
	case *fyne.ShortcutSelectAll:
		v.send([]byte{0x01})
	case *fyne.ShortcutUndo:
		v.send([]byte{0x1a})
	case *fyne.ShortcutRedo:
		v.send([]byte{0x19})
	case *desktop.CustomShortcut:
		v.custom(s)
	}
}

func (v *View) custom(s *desktop.CustomShortcut) {
	ctrl := s.Modifier&(fyne.KeyModifierControl|fyne.KeyModifierSuper) != 0
	shift := s.Modifier&fyne.KeyModifierShift != 0
	alt := s.Modifier&fyne.KeyModifierAlt != 0
	switch {
	case ctrl && shift && s.KeyName == fyne.KeyC:
		v.copySelection()
		return
	case ctrl && shift && s.KeyName == fyne.KeyV:
		v.paste()
		return
	case ctrl && alt:
		return // AltGr on Windows: its character arrives as a rune
	}
	if b := keyBytes(s.KeyName, s.Modifier, v.modes()); b != nil {
		v.send(b)
		return
	}
	if ctrl {
		if b, ok := ctrlBytes(s.KeyName, alt); ok {
			v.send(b)
		}
		return
	}
	if alt {
		if b, ok := altBytes(s.KeyName, shift); ok {
			v.send(b)
		}
	}
}

func (v *View) paste() {
	a := fyne.CurrentApp()
	if a == nil {
		return
	}
	if text := a.Clipboard().Content(); text != "" {
		v.send(pasteBytes(text, v.modes().BracketedPaste))
	}
}

// Selection and the mouse

func (v *View) hasSelection() bool { return v.selA != v.selB }

// SelectedText is the selection's text.
func (v *View) SelectedText() string {
	if v.screen == nil || !v.hasSelection() {
		return ""
	}
	return v.screen.Text(v.selA, v.selB)
}

func (v *View) copySelection() {
	if text := v.SelectedText(); text != "" {
		if a := fyne.CurrentApp(); a != nil {
			a.Clipboard().SetContent(text)
		}
	}
}

// cellAt is the absolute cell under a point, and its column and row on the view.
func (v *View) cellAt(p fyne.Position) (vt.Pos, int, int) {
	p = p.Subtract(origin())
	col := max(0, min(int(p.X/v.cellW+0.5), v.cols))
	row := max(0, min(int(p.Y/v.cellH), v.rows-1))
	ln := row
	if row < len(v.disp.rows) {
		ln = v.disp.rows[row].abs
	} else if v.screen != nil {
		ln = v.screen.View(v.back).First + row
	}
	return vt.Pos{Line: ln, Col: col}, max(0, min(int(p.X/v.cellW), v.cols-1)), row
}

// reporting is whether a program has the mouse: it asked for it and Shift is not held, which
// keeps selecting (xterm's way).
func (v *View) reporting(m fyne.KeyModifier) bool {
	return v.modes().Mouse != vt.MouseOff && m&fyne.KeyModifierShift == 0
}

func buttonOf(b desktop.MouseButton) int {
	switch b {
	case desktop.MouseButtonTertiary:
		return 1
	case desktop.MouseButtonSecondary:
		return 2
	}
	return 0
}

func (v *View) MouseDown(e *desktop.MouseEvent) {
	if c := fyne.CurrentApp().Driver().CanvasForObject(v); c != nil {
		c.Focus(v)
	}
	if v.reporting(e.Modifier) {
		_, x, y := v.cellAt(e.Position)
		v.mouseButton = buttonOf(e.Button)
		v.send(mouseBytes(v.mouseButton, x, y, false, v.modes().SGRMouse, e.Modifier))
		return
	}
	if e.Button == desktop.MouseButtonPrimary && e.Modifier&(fyne.KeyModifierControl|fyne.KeyModifierSuper) != 0 {
		if l, ok := v.linkAt(e.Position); ok && v.OnOpenLink != nil {
			v.OnOpenLink(l.path, l.line, l.col)
			return
		}
	}
	if e.Button == desktop.MouseButtonPrimary {
		p, _, _ := v.cellAt(e.Position)
		v.selA, v.selB, v.selecting = p, p, true
		v.Refresh()
	}
}

func (v *View) MouseUp(e *desktop.MouseEvent) {
	if v.mouseButton >= 0 {
		_, x, y := v.cellAt(e.Position)
		v.send(mouseBytes(v.mouseButton, x, y, true, v.modes().SGRMouse, e.Modifier))
		v.mouseButton = -1
		return
	}
	v.selecting = false
}

func (v *View) Dragged(e *fyne.DragEvent) {
	if v.mouseButton >= 0 {
		if v.modes().Mouse >= vt.MouseDrag {
			_, x, y := v.cellAt(e.Position)
			v.send(mouseBytes(v.mouseButton+32, x, y, false, v.modes().SGRMouse, 0))
		}
		return
	}
	if !v.selecting {
		return
	}
	switch {
	case e.Position.Y < 0:
		v.ScrollBy(1)
	case e.Position.Y > v.Size().Height:
		v.ScrollBy(-1)
	}
	v.selB, _, _ = v.cellAt(e.Position)
	v.Refresh()
}

// DragEnd ends a selection. Fyne takes the keyboard from the view when the pointer is let go outside
// it: the view takes it back.
func (v *View) DragEnd() {
	v.selecting = false
	v.Tapped(nil)
}

// Tapped focuses the view; a click without a drag leaves no selection.
func (v *View) Tapped(*fyne.PointEvent) {
	if c := fyne.CurrentApp().Driver().CanvasForObject(v); c != nil {
		c.Focus(v)
	}
}

// DoubleTapped selects the word under the pointer.
func (v *View) DoubleTapped(e *fyne.PointEvent) {
	if v.screen == nil || v.reporting(0) {
		return
	}
	p, _, row := v.cellAt(e.Position)
	if row >= len(v.disp.rows) || v.disp.rows[row].summary >= 0 {
		return
	}
	cells := v.disp.rows[row].line.Cells
	word := func(i int) bool {
		if i < 0 || i >= len(cells) {
			return false
		}
		r := cells[i].R
		return r != 0 && (unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("_-./\\:~@+%#", r))
	}
	at := min(p.Col, len(cells)-1)
	if !word(at) {
		return
	}
	a, b := at, at
	for word(a - 1) {
		a--
	}
	for word(b + 1) {
		b++
	}
	v.selA, v.selB = vt.Pos{Line: p.Line, Col: a}, vt.Pos{Line: p.Line, Col: b + 1}
	v.Refresh()
}

// TappedSecondary copies the selection, or pastes when there is none (as Windows Terminal).
func (v *View) TappedSecondary(*fyne.PointEvent) {
	if v.hasSelection() {
		v.copySelection()
		v.selA, v.selB = vt.Pos{}, vt.Pos{}
		v.Refresh()
		return
	}
	v.paste()
}

// Scrolled scrolls the history, or tells a program that has the mouse about the wheel; on a
// full-screen program's screen without the mouse, the wheel is arrow keys.
func (v *View) Scrolled(e *fyne.ScrollEvent) {
	lines := int(e.Scrolled.DY / v.cellH * 1.5)
	if lines == 0 && e.Scrolled.DY != 0 {
		lines = 1
		if e.Scrolled.DY < 0 {
			lines = -1
		}
	}
	m := v.modes()
	switch {
	case v.reporting(0):
		_, x, y := v.cellAt(e.Position)
		button := 64
		if lines < 0 {
			button = 65
		}
		for range min(abs(lines), 5) {
			v.send(mouseBytes(button, x, y, false, m.SGRMouse, 0))
		}
	case m.AltScreen:
		key := fyne.KeyUp
		if lines < 0 {
			key = fyne.KeyDown
		}
		for range min(abs(lines), 5) {
			v.send(keyBytes(key, 0, m))
		}
	default:
		v.ScrollBy(lines)
	}
}

func (v *View) Cursor() desktop.Cursor {
	if v.hoverLink >= 0 {
		return desktop.PointerCursor
	}
	return desktop.TextCursor
}

// MouseIn, MouseMoved and MouseOut track the block and the link under the pointer.
func (v *View) MouseIn(e *desktop.MouseEvent)    { v.hover(e.Position) }
func (v *View) MouseMoved(e *desktop.MouseEvent) { v.hover(e.Position) }
func (v *View) MouseOut() {
	if v.hoverSeq != 0 || v.hoverLink >= 0 {
		v.hoverSeq, v.hoverLink = 0, -1
		v.Refresh()
	}
}

func (v *View) hover(p fyne.Position) {
	seq, li := uint64(0), -1
	_, _, row := v.cellAt(p)
	if row < len(v.disp.rows) && len(v.blocks) > 0 {
		r := v.disp.rows[row]
		bi := r.summary
		if bi < 0 {
			bi = blockAt(v.blocks, r.abs)
		}
		if bi >= 0 {
			seq = v.blocks[bi].Seq
		}
	}
	if l, ok := v.linkAt(p); ok {
		for i := range v.links {
			if v.links[i] == l {
				li = i
			}
		}
	}
	// Keep the header while the pointer is on it.
	if seq == 0 && v.hoverSeq != 0 && v.hdr.Visible() {
		hp, hs := v.hdr.Position(), v.hdr.Size()
		if p.X >= hp.X && p.X <= hp.X+hs.Width && p.Y >= hp.Y && p.Y <= hp.Y+hs.Height {
			seq = v.hoverSeq
		}
	}
	if seq != v.hoverSeq || li != v.hoverLink {
		v.hoverSeq, v.hoverLink = seq, li
		v.Refresh()
	}
}

// linkAt is the link under a point.
func (v *View) linkAt(p fyne.Position) (link, bool) {
	q := p.Subtract(origin())
	row, col := int(q.Y/v.cellH), int(q.X/v.cellW)
	for _, l := range v.links {
		if l.row == row && col >= l.from && col < l.to {
			return l, true
		}
	}
	return link{}, false
}

// HoveredBlock is the block whose header shows; for tests.
func (v *View) HoveredBlock() (term.Block, bool) {
	if v.hoverSeq == 0 {
		return term.Block{}, false
	}
	return v.blockBySeq(v.hoverSeq)
}

// HoverAt moves the pointer over a point of the view; for tests and review renders.
func (v *View) HoverAt(p fyne.Position) { v.hover(p) }

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func encodeRune(b []byte, r rune) int {
	s := string(r)
	return copy(b, s)
}

// Drawing

func (v *View) CreateRenderer() fyne.WidgetRenderer {
	r := &renderer{v: v, bg: canvas.NewRectangle(color.Transparent)}
	return r
}

type renderer struct {
	v       *View
	bg      *canvas.Rectangle
	objects []fyne.CanvasObject
}

func (r *renderer) Layout(s fyne.Size) {
	r.bg.Resize(s)
	r.v.fit(s)
}

func (r *renderer) MinSize() fyne.Size { return fyne.NewSize(r.v.cellW*10, r.v.cellH*2) }

func (r *renderer) Objects() []fyne.CanvasObject {
	if r.objects == nil {
		return []fyne.CanvasObject{r.bg}
	}
	return r.objects
}

func (r *renderer) Destroy() {}

// colours resolves a cell's foreground and background in the theme.
type colours struct {
	fg, bg color.NRGBA
	pal    [16]color.NRGBA
}

func (c *colours) of(col vt.Color, def color.NRGBA) color.NRGBA {
	if i, ok := col.Index(); ok {
		if i < 16 {
			return c.pal[i]
		}
		return xterm256(i)
	}
	if rr, g, b, ok := col.RGB(); ok {
		return color.NRGBA{R: rr, G: g, B: b, A: 0xff}
	}
	return def
}

func (r *renderer) Refresh() {
	v := r.v
	t := theme.Current()
	size := v.Size()
	cs := colours{fg: theme.Over(t.Text.Primary, t.Surface.Base), bg: t.Surface.Base, pal: Palette(t)}
	r.bg.FillColor = theme.Plate(cs.bg) // near-solid under glass: the terminal is text (D26)
	r.bg.Resize(size)
	objs := []fyne.CanvasObject{r.bg}
	if v.screen == nil {
		v.disp, v.links = display{}, nil
		v.hdr.Hide()
		r.objects = append(objs, v.hdr)
		r.bg.Refresh()
		return
	}
	// Keep the same lines on view while output arrives under a scrolled-back view.
	v.blocksNow()
	d := v.compute()
	if v.back > 0 && d.total > v.lastTotal && v.lastTotal > 0 {
		v.back += d.total - v.lastTotal
		d = v.compute()
	}
	v.lastTotal = d.total
	v.back = d.back
	v.disp = d
	o := origin()
	selA, selB := v.selA, v.selB
	if selB.Line < selA.Line || (selB.Line == selA.Line && selB.Col < selA.Col) {
		selA, selB = selB, selA
	}
	for i, rw := range d.rows {
		if rw.summary >= 0 {
			continue // drawn by decorate
		}
		y := o.Y + float32(i)*v.cellH
		abs := rw.abs
		cells := rw.line.Cells
		// Backgrounds, then text runs of one style.
		for x := 0; x < len(cells); {
			c := cells[x]
			fgc := c.FG
			if v.BoldBright && c.A&vt.Bold != 0 {
				if i, ok := fgc.Index(); ok && i < 8 {
					fgc = vt.Indexed(i + 8)
				}
			}
			fg, bg := cs.of(fgc, cs.fg), cs.of(c.BG, cs.bg)
			if c.A&vt.Inverse != 0 {
				fg, bg = bg, fg
			}
			end := x + 1
			for end < len(cells) && sameStyle(cells[end], c) {
				end++
			}
			if bg != cs.bg {
				objs = append(objs, rect(bg, o.X+float32(x)*v.cellW, y, float32(end-x)*v.cellW, v.cellH))
			}
			if c.A&vt.Hidden == 0 {
				if c.A&vt.Faint != 0 {
					fg = mix(fg, bg, 0.45)
				}
				objs = v.textRun(objs, cells[x:end], x, y, fg, c.A)
			}
			x = end
		}
		// Search matches, then the selection, over the text.
		for mi, m := range v.matches {
			if m.line == abs {
				c := t.Accent.Muted
				if mi == v.matchAt {
					c = t.Accent.Selection
				}
				objs = append(objs, rect(c, o.X+float32(m.from)*v.cellW, y, float32(m.to-m.from)*v.cellW, v.cellH))
			}
		}
		if v.hasSelection() && abs >= selA.Line && abs <= selB.Line {
			from, to := 0, len(cells)
			if abs == selA.Line {
				from = selA.Col
			}
			if abs == selB.Line {
				to = selB.Col
			}
			if to > from {
				objs = append(objs, rect(t.Accent.Selection, o.X+float32(from)*v.cellW, y, float32(to-from)*v.cellW, v.cellH))
			}
		}
	}
	objs = v.decorate(objs, t, d, size.Width)
	// Links: underlined while the pointer is on one.
	v.links = v.findLinks(d)
	if v.hoverLink >= len(v.links) {
		v.hoverLink = -1
	}
	if v.hoverLink >= 0 {
		l := v.links[v.hoverLink]
		objs = append(objs, rect(t.Accent.Primary, o.X+float32(l.from)*v.cellW, o.Y+float32(l.row+1)*v.cellH-2, float32(l.to-l.from)*v.cellW, 1))
	}
	// The cursor: its shape in the accent while focused, an outline of the cell otherwise.
	if d.cursorVisible && !v.noCursor && d.cursorRow >= 0 && d.cursorRow < len(d.rows) {
		x, y := o.X+float32(d.cursorX)*v.cellW, o.Y+float32(d.cursorRow)*v.cellH
		v.placeCursor(t, x, y, d)
		objs = append(objs, v.cursor, v.cursorChar)
	}
	// In a split: the active pane outlined in the accent at 60 %, 1.5 px,
	// with no glow (D18); the other dimmed to 85 %.
	if v.inSplit {
		if v.activePane {
			ring := canvas.NewRectangle(color.Transparent)
			ring.StrokeColor, ring.StrokeWidth, ring.CornerRadius = withAlpha(t.Accent.Primary, 0.6), 1.5, theme.RadiusControl
			ring.Move(fyne.NewPos(1, 1))
			ring.Resize(fyne.NewSize(size.Width-2, size.Height-2))
			objs = append(objs, ring)
		} else {
			objs = append(objs, rect(withAlpha(t.Surface.Base, 0.15), 0, 0, size.Width, size.Height))
		}
	}
	// Scrolled back: where in the history, on the right edge.
	if d.back > 0 && d.total > len(d.rows) {
		total := float32(d.total)
		h := max(size.Height*float32(len(d.rows))/total, 12)
		hist := float32(d.total - len(d.rows))
		top := (size.Height - h) * (hist - float32(d.back)) / hist
		objs = append(objs, rect(t.Border.Strong, size.Width-4, top, 3, h))
	}
	// The hovered block's header, at the top right of its first row on view.
	v.hdr.Hide()
	if b, ok := v.HoveredBlock(); ok && v.BlocksOn {
		for i, rw := range d.rows {
			bi := rw.summary
			if bi < 0 {
				bi = blockAt(v.blocks, rw.abs)
			}
			if bi >= 0 && v.blocks[bi].Seq == b.Seq {
				v.hdr.show(b)
				hs := v.hdr.MinSize()
				y := o.Y + float32(i)*v.cellH
				if i == 0 && v.sticky == b.Seq {
					y = o.Y + v.cellH + 2 // under the pinned command
				}
				x := max(o.X, size.Width-Inset-hs.Width)
				hy := y - hs.Height + v.cellH
				// Over the command's own text: up a line, clear of it.
				if text := rowText(rw.line); i > 0 && rw.summary < 0 && o.X+float32(len(strings.TrimRight(string(text), " ")))*v.cellW > x {
					hy = y - hs.Height
				}
				v.hdr.Move(fyne.NewPos(x, max(0, hy)))
				v.hdr.Resize(hs)
				v.hdr.Show()
				break
			}
		}
	}
	r.objects = append(objs, v.hdr)
	r.bg.Refresh()
}

func sameStyle(a, b vt.Cell) bool {
	return a.FG == b.FG && a.BG == b.BG && a.A == b.A && a.Width == 1 && b.Width == 1
}

// textRun draws cells of one style starting at column x. A wide character is drawn on its
// own, at its cell, so the font's width for it cannot shift what follows.
func (v *View) textRun(objs []fyne.CanvasObject, cells []vt.Cell, x int, y float32, fg color.NRGBA, a vt.Attr) []fyne.CanvasObject {
	var b strings.Builder
	for i, c := range cells {
		if c.Width == 0 {
			continue
		}
		if arms := armsOf(c.R); arms != 0 {
			// Drawn as lines that reach the cell's edges, so borders join up; a glyph is
			// shorter than the row.
			objs = v.boxChar(objs, arms, origin().X+float32(x+i)*v.cellW, y, fg)
			b.WriteByte(' ')
			continue
		}
		if c.R == 0 {
			b.WriteByte(' ')
		} else {
			b.WriteRune(c.R)
		}
	}
	s := b.String()
	if strings.TrimSpace(s) != "" {
		tx := canvas.NewText(strings.TrimRight(s, " "), fg)
		tx.TextSize = v.textSize
		tx.TextStyle = fyne.TextStyle{Monospace: true, Bold: a&vt.Bold != 0, Italic: a&vt.Italic != 0}
		tx.FontSource = theme.TerminalFont(a&vt.Bold != 0, a&vt.Italic != 0)
		tx.Move(fyne.NewPos(origin().X+float32(x)*v.cellW, y+1))
		objs = append(objs, tx)
	}
	w := float32(len(cells)) * v.cellW
	if cells[0].Width == 2 {
		w = 2 * v.cellW
	}
	if a&vt.Underline != 0 {
		objs = append(objs, rect(fg, origin().X+float32(x)*v.cellW, y+v.cellH-2, w, 1))
	}
	if a&vt.Strike != 0 {
		objs = append(objs, rect(fg, origin().X+float32(x)*v.cellW, y+v.cellH/2, w, 1))
	}
	return objs
}

// Box-drawing arms: which edges of its cell a light line character reaches.
const (
	armUp = 1 << iota
	armDown
	armLeft
	armRight
)

var boxArms = map[rune]int{
	'─': armLeft | armRight, '│': armUp | armDown,
	'┌': armDown | armRight, '┐': armDown | armLeft, '└': armUp | armRight, '┘': armUp | armLeft,
	'├': armUp | armDown | armRight, '┤': armUp | armDown | armLeft,
	'┬': armDown | armLeft | armRight, '┴': armUp | armLeft | armRight,
	'┼': armUp | armDown | armLeft | armRight,
	'╭': armDown | armRight, '╮': armDown | armLeft, '╰': armUp | armRight, '╯': armUp | armLeft,
}

// armsOf is the arms of a box-drawing character, 0 for any other: nearly every cell is another,
// and is told by its range alone.
func armsOf(r rune) int {
	if r < 0x2500 || r > 0x257f {
		return 0
	}
	return boxArms[r]
}

// boxChar draws a light box-drawing character in the cell at x, y.
func (v *View) boxChar(objs []fyne.CanvasObject, arms int, x, y float32, c color.NRGBA) []fyne.CanvasObject {
	w := max(float32(1), float32(int(v.textSize/12)))
	cx, cy := x+float32(int(v.cellW/2)), y+float32(int(v.cellH/2))
	if arms&armLeft != 0 {
		objs = append(objs, rect(c, x, cy, cx-x+w, w))
	}
	if arms&armRight != 0 {
		objs = append(objs, rect(c, cx, cy, x+v.cellW-cx, w))
	}
	if arms&armUp != 0 {
		objs = append(objs, rect(c, cx, y, w, cy-y+w))
	}
	if arms&armDown != 0 {
		objs = append(objs, rect(c, cx, cy, w, y+v.cellH-cy))
	}
	return objs
}

func rect(c color.Color, x, y, w, h float32) *canvas.Rectangle {
	b := canvas.NewRectangle(c)
	b.Move(fyne.NewPos(x, y))
	b.Resize(fyne.NewSize(w, h))
	return b
}

// mix is a at weight 1-f over b.
func mix(a, b color.NRGBA, f float32) color.NRGBA {
	m := func(x, y uint8) uint8 { return uint8(float32(x)*(1-f) + float32(y)*f) }
	return color.NRGBA{R: m(a.R, b.R), G: m(a.G, b.G), B: m(a.B, b.B), A: 0xff}
}

// CursorShape is how the cursor is drawn.
type CursorShape int

const (
	CursorBeam      CursorShape = iota // a 2 px bar before the cell (the default)
	CursorBlock                        // the whole cell, its character in the text colour
	CursorUnderline                    // a 2 px bar under the cell
)

// placeCursor puts the cursor at the cell at x, y in the shape chosen, in the accent at the
// blink's current alpha. Unfocused, it is an outline of the cell and does not blink.
func (v *View) placeCursor(t theme.Tokens, x, y float32, d display) {
	c, ch := v.cursor, v.cursorChar
	ch.Text = ""
	c.StrokeWidth, c.StrokeColor = 0, color.Transparent
	if !v.focused {
		c.FillColor = color.Transparent
		c.StrokeColor, c.StrokeWidth = withAlpha(t.Accent.Primary, 0.6), 1
		c.Move(fyne.NewPos(x, y))
		c.Resize(fyne.NewSize(v.cellW, v.cellH))
		return
	}
	c.FillColor = withAlpha(t.Accent.Primary, v.cursorAlpha)
	switch v.CursorShape {
	case CursorBlock:
		c.Move(fyne.NewPos(x, y))
		c.Resize(fyne.NewSize(v.cellW, v.cellH))
		if cells := d.rows[d.cursorRow].line.Cells; d.cursorX < len(cells) {
			if cell := cells[d.cursorX]; cell.R != 0 && cell.R != ' ' {
				ch.Text, ch.TextSize = string(cell.R), v.textSize
				ch.TextStyle = fyne.TextStyle{Monospace: true, Bold: cell.A&vt.Bold != 0}
				ch.FontSource = theme.TerminalFont(cell.A&vt.Bold != 0, false)
				ch.Color = withAlpha(t.Accent.OnPrimary, v.cursorAlpha)
				ch.Move(fyne.NewPos(x, y+v.lead()))
			}
		}
	case CursorUnderline:
		c.Move(fyne.NewPos(x, y+v.cellH-2))
		c.Resize(fyne.NewSize(v.cellW, 2))
	default:
		c.Move(fyne.NewPos(x, y))
		c.Resize(fyne.NewSize(2, v.cellH))
	}
}

// lead is how far below a cell's top its text is drawn.
func (v *View) lead() float32 { return 1 }

func withAlpha(c color.NRGBA, a float32) color.NRGBA {
	c.A = uint8(float32(c.A) * max(min(a, 1), 0))
	return c
}

// blinkPeriod is one blink: on, a short fade, off, a short fade back.
const blinkPeriod = 1100 * time.Millisecond

// startBlink starts the cursor's blink while the view has focus: a smooth fade between on and
// off, which redraws only the cursor and only while it is fading. Reduce Motion keeps it still.
func (v *View) startBlink() {
	v.stopBlink()
	v.cursorAlpha = 1
	if !v.Blink || (kit.ReduceMotion != nil && kit.ReduceMotion()) {
		return
	}
	last := float32(-1)
	v.blinkAnim = fyne.NewAnimation(blinkPeriod, func(p float32) {
		// On for 45 %, a 10 % fade out, off for 35 %, a 10 % fade in.
		var a float32
		switch {
		case p < 0.45:
			a = 1
		case p < 0.55:
			a = 1 - (p-0.45)/0.10
		case p < 0.90:
			a = 0
		default:
			a = (p - 0.90) / 0.10
		}
		a = float32(int(a*8+0.5)) / 8 // eight steps: enough for the eye, few redraws
		if a == last {
			return
		}
		last = a
		v.cursorAlpha = a
		v.cursor.FillColor = withAlpha(theme.Current().Accent.Primary, a)
		v.cursor.Refresh()
		if v.cursorChar.Text != "" {
			v.cursorChar.Color = withAlpha(theme.Current().Accent.OnPrimary, a)
			v.cursorChar.Refresh()
		}
	})
	v.blinkAnim.Curve = fyne.AnimationLinear
	v.blinkAnim.RepeatCount = fyne.AnimationRepeatForever
	v.blinkAnim.Start()
}

func (v *View) stopBlink() {
	if v.blinkAnim != nil {
		v.blinkAnim.Stop()
		v.blinkAnim = nil
	}
	v.cursorAlpha = 1
}

// ResetBlink shows the cursor at once and starts its blink again: what was typed is seen.
func (v *View) ResetBlink() {
	if v.focused {
		v.startBlink()
	}
}

// SetSplit says whether the view is one of two panes, and whether it is the active one.
func (v *View) SetSplit(inSplit, active bool) {
	if v.inSplit == inSplit && v.activePane == active {
		return
	}
	v.inSplit, v.activePane = inSplit, active
	v.Refresh()
}
