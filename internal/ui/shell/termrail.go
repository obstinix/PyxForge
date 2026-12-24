package shell

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/pty"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// sessionRail is the terminal panel's list of sessions, on its right: a header with a + button and
// a chevron for the kind of session, then a row for each with its kind's icon, its name, how it is
// and, once it ended, its exit code and duration. A row's right-click menu renames, restarts,
// splits, closes and closes every exited session. In a panel narrower than 700 px it is 40 px of
// icons.
type sessionRail struct {
	t      *terminalHost
	box    *fyne.Container
	list   *fyne.Container
	head   *fyne.Container
	title  *kit.Text
	newBtn *kit.IconButton
	kinds  *kit.IconButton
	narrow bool
	rows   []*railRow
}

func newSessionRail(t *terminalHost) *sessionRail {
	r := &sessionRail{t: t}
	r.newBtn = t.s.newCommandButton(icons.Plus, "New terminal", "terminal.new")
	r.kinds = kit.NewIconButton(icons.ChevronDown, "New terminal in another shell…", r.kindMenu)
	for _, b := range []*kit.IconButton{r.newBtn, r.kinds} {
		b.Side = theme.IconButtonSmall
	}
	r.title = panelTitle("Sessions")
	r.head = container.New(&railHead{r: r}, r.title, r.newBtn, r.kinds)
	r.list = container.New(layout.NewCustomPaddedVBoxLayout(theme.Space1))
	list := container.NewVScroll(container.New(layout.NewCustomPaddedLayout(theme.Space1, theme.Space1, theme.Space1, theme.Space1), r.list))
	r.box = container.NewStack(kit.NewPane(kit.Raised, nil), // glass, as the panels around it
		container.NewBorder(container.New(layout.NewCustomPaddedVBoxLayout(0), r.head, kit.NewRule(false)), nil, nil, nil, list))
	return r
}

// railHead lays out the list's header: its title and buttons, or, narrow, the + button alone over
// the icons.
type railHead struct{ r *sessionRail }

func (l *railHead) Layout(_ []fyne.CanvasObject, s fyne.Size) {
	r := l.r
	b := r.newBtn.MinSize()
	y := (s.Height - b.Height) / 2
	r.newBtn.Resize(b)
	r.kinds.Resize(b)
	if r.narrow {
		r.newBtn.Move(fyne.NewPos((s.Width-b.Width)/2, y))
		return
	}
	h := r.title.MinSize().Height
	r.title.Move(fyne.NewPos(theme.Space3, (s.Height-h)/2))
	r.title.Resize(fyne.NewSize(max(s.Width-theme.Space3-theme.Space1-2*b.Width, 0), h))
	r.newBtn.Move(fyne.NewPos(s.Width-theme.Space1-2*b.Width, y))
	r.kinds.Move(fyne.NewPos(s.Width-theme.Space1-b.Width, y))
}

func (l *railHead) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(railNarrow, termHeadH) }

// CreateRenderer-free: the rail is a container.
func (r *sessionRail) object() fyne.CanvasObject { return r.box }

// kindMenu offers the kinds of session: each shell found on the machine, and the machine's
// serial port and GDB console when they exist.
func (r *sessionRail) kindMenu() {
	t := r.t
	var items []*fyne.MenuItem
	for _, sh := range pty.Shells() {
		items = append(items, fyne.NewMenuItem(sh.Name, func() { t.newShellOf(sh) }))
	}
	for _, ts := range t.sessions {
		if ts.kind == kindSerial || ts.kind == kindGDB {
			items = append(items, fyne.NewMenuItem(ts.name, func() { t.selectSession(ts) }))
		}
	}
	at := fyne.CurrentApp().Driver().AbsolutePositionForObject(r.kinds).AddXY(0, r.kinds.Size().Height)
	t.s.showMenuAt(fyne.NewMenu("", items...), at)
}

// setNarrow switches between the full rail and its icons.
func (r *sessionRail) setNarrow(n bool) {
	if n == r.narrow {
		return
	}
	r.narrow = n
	r.refresh()
}

// refresh rebuilds the rows from the sessions.
func (r *sessionRail) refresh() {
	if r == nil || r.list == nil {
		return
	}
	r.title.Hidden, r.kinds.Hidden = r.narrow, r.narrow
	r.rows = r.rows[:0]
	var objs []fyne.CanvasObject
	for _, ts := range r.t.sessions {
		row := newRailRow(r, ts)
		r.rows = append(r.rows, row)
		objs = append(objs, row)
	}
	r.list.Objects = objs
	r.list.Refresh()
	r.head.Refresh()
}

// railRow is one session in the rail.
type railRow struct {
	widget.BaseWidget
	kit.Clicks
	r       *sessionRail
	ts      *termSession
	hovered bool
}

func newRailRow(r *sessionRail, ts *termSession) *railRow {
	row := &railRow{r: r, ts: ts}
	row.ExtendBaseWidget(row)
	return row
}

func (row *railRow) Tapped(*fyne.PointEvent) { row.r.t.selectSession(row.ts) }

// DragEnd is a click whose pointer moved (kit.Clicks).
func (row *railRow) DragEnd() { row.Click(row, row.Tapped) }

// TappedSecondary opens the session's menu.
func (row *railRow) TappedSecondary(e *fyne.PointEvent) {
	t := row.r.t
	ts := row.ts
	split := fyne.NewMenuItem("Split right", func() { t.splitRight(ts) })
	t.s.grey(split, t.s.whyNot("terminal.split"))
	exited := fyne.NewMenuItem("Close ended", t.closeExited)
	t.s.grey(exited, t.s.whyNot("terminal.closeExited"))
	m := fyne.NewMenu("",
		fyne.NewMenuItem("Rename…", func() { t.renameSession(ts) }),
		fyne.NewMenuItem("Restart", func() { t.restartSession(ts) }),
		split,
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem("Close", func() { t.closeSession(ts) }),
		exited,
	)
	t.s.showMenuAt(m, e.AbsolutePosition)
}

func (row *railRow) MouseIn(*desktop.MouseEvent) {
	row.hovered = true
	row.Refresh()
	kit.Hover(row, row.ts.name+" · "+row.ts.kind.label()+" · "+sessionState(row.ts))
}
func (row *railRow) MouseMoved(*desktop.MouseEvent) {}
func (row *railRow) MouseOut() {
	row.hovered = false
	row.Refresh()
	kit.Unhover(row)
}

// shown reports whether a pane shows the row's session, and whether it is the active pane's.
func (row *railRow) shown() (bool, bool) {
	t := row.r.t
	for i, p := range t.panes {
		if p.session == row.ts {
			return true, i == t.active
		}
	}
	return false, false
}

// sessionShape is how a session's state is drawn, in shape as well as colour: a filled dot while it
// runs, a check for exit 0, a cross for another status, a hollow ring for a console no longer
// attached.
type sessionShape int

const (
	shapeRunning sessionShape = iota
	shapeSucceeded
	shapeFailed
	shapeDetached
)

func statusShape(ts *termSession) sessionShape {
	switch {
	case !ts.done:
		return shapeRunning
	case ts.kind == kindSerial || ts.kind == kindGDB:
		return shapeDetached
	case ts.status == 0:
		return shapeSucceeded
	}
	return shapeFailed
}

// statusDot is a session's colour: quiet while it runs, success for exit 0, error for another
// status, tertiary for a console no longer attached. The accent is red in half the themes and would
// read as an error.
func statusDot(t theme.Tokens, ts *termSession) color.NRGBA {
	switch {
	case !ts.done:
		return t.Text.Secondary
	case ts.kind == kindSerial || ts.kind == kindGDB:
		return t.Text.Tertiary
	case ts.status == 0:
		return t.Status.Success
	}
	return t.Status.Error
}

func (row *railRow) CreateRenderer() fyne.WidgetRenderer {
	rr := &railRowRenderer{row: row, bg: canvas.NewRectangle(color.Transparent), dot: canvas.NewCircle(color.Transparent),
		icon: kit.NewIcon(row.r.t.sessionIcon(row.ts), kit.Secondary), name: kit.NewText("", kit.Body, kit.Secondary),
		state: kit.NewText("", kit.Label, kit.Tertiary), glyph: kit.NewIcon(icons.Check, kit.Secondary)}
	rr.name.Fit, rr.state.Fit = true, true
	rr.bg.CornerRadius = theme.RadiusControl
	rr.Refresh()
	return rr
}

type railRowRenderer struct {
	row         *railRow
	bg          *canvas.Rectangle
	dot         *canvas.Circle
	glyph       *kit.Icon // the check or the cross of an ended session
	icon        *kit.Icon
	name, state *kit.Text
}

// railRowH is a row's height: its name, and under it how the session ended.
const railRowH = 36

func (rr *railRowRenderer) Refresh() {
	t := theme.Current()
	row := rr.row
	shown, active := row.shown()
	// The selected wash is on the active pane's session. The other pane's has the lighter one.
	rr.bg.FillColor = color.Transparent
	switch {
	case active:
		rr.bg.FillColor = t.State.Selected
	case shown || row.hovered:
		rr.bg.FillColor = t.State.Hover
	}
	c := statusDot(t, row.ts)
	shape := statusShape(row.ts)
	rr.dot.FillColor, rr.dot.StrokeColor, rr.dot.StrokeWidth = c, color.Transparent, 0
	rr.dot.Hidden = shape == shapeSucceeded || shape == shapeFailed
	if shape == shapeDetached {
		rr.dot.FillColor, rr.dot.StrokeColor, rr.dot.StrokeWidth = color.Transparent, c, 1.5
	}
	rr.glyph.Hidden = !rr.dot.Hidden
	rr.glyph.Name, rr.glyph.Role = icons.Check, kit.Success
	if shape == shapeFailed {
		rr.glyph.Name, rr.glyph.Role = icons.X, kit.Error
	}
	role := kit.Secondary
	if shown || row.hovered {
		role = kit.Primary
	}
	rr.icon.Role, rr.name.Role = role, role
	rr.name.SetText(row.r.t.sessionTitle(row.ts))
	rr.state.SetText("")
	if row.ts.done {
		rr.state.SetText(sessionState(row.ts))
	}
	rr.name.Hidden, rr.state.Hidden = row.r.narrow, row.r.narrow || !row.ts.done
	for _, o := range []fyne.CanvasObject{rr.bg, rr.dot, rr.glyph, rr.icon, rr.name, rr.state} {
		o.Refresh()
	}
	rr.Layout(row.Size())
}

func (rr *railRowRenderer) Layout(s fyne.Size) {
	rr.bg.Resize(s)
	const is, d, g = theme.IconSize, float32(7), float32(12) // the icon, the dot, and the check or cross
	rr.icon.Move(fyne.NewPos(theme.Space2, (s.Height-is)/2))
	rr.icon.Resize(fyne.NewSquareSize(is))
	mid := fyne.NewPos(s.Width-theme.Space2-g/2, s.Height/2) // the middle of the state
	if rr.row.r.narrow {
		mid = fyne.NewPos(theme.Space2+is+d/2, (s.Height-is)/2-1) // at the icon's corner, clear of it
	}
	rr.dot.Move(mid.SubtractXY(d/2, d/2))
	rr.dot.Resize(fyne.NewSquareSize(d))
	rr.glyph.Move(mid.SubtractXY(g/2, g/2))
	rr.glyph.Resize(fyne.NewSquareSize(g))
	x := theme.Space2 + is + theme.Space2
	w := max(s.Width-x-theme.Space2-g-theme.Space1, 0)
	nh, sh := rr.name.MinSize().Height, float32(0)
	if rr.row.ts.done {
		sh = rr.state.MinSize().Height
	}
	top := (s.Height - nh - sh) / 2
	rr.name.Move(fyne.NewPos(x, top))
	rr.name.Resize(fyne.NewSize(w, nh))
	rr.state.Move(fyne.NewPos(x, top+nh))
	rr.state.Resize(fyne.NewSize(w, sh))
}

func (rr *railRowRenderer) MinSize() fyne.Size {
	return fyne.NewSize(railNarrow-2*theme.Space1, railRowH)
}

func (rr *railRowRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{rr.bg, rr.icon, rr.name, rr.state, rr.dot, rr.glyph}
}

func (rr *railRowRenderer) Destroy() {}
