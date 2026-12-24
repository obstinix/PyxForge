package shell

import (
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/termview"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// panelInset is the space beside what a panel shows: its text, its fields and its buttons begin under
// the mark of the panel's title and end as far from the other edge.
const panelInset = theme.Space3

// dockInset is the same in the bottom dock, whose panels begin on the terminal's column.
const dockInset = termview.Inset

// dockBar is the bar over a panel of the dock, what it says and its buttons, and the rule under it.
func dockBar(row fyne.CanvasObject) *fyne.Container {
	const side = dockInset - theme.Space2 // kit.Row's own is the rest
	return container.New(layout.NewCustomPaddedVBoxLayout(0),
		container.New(layout.NewCustomPaddedLayout(0, 0, side, side-theme.Space2), kit.Row(theme.TabBarHeight, row)), kit.NewRule(false))
}

// dockField gives a field at the foot of a dock panel its space.
func dockField(o fyne.CanvasObject) fyne.CanvasObject {
	return container.New(layout.NewCustomPaddedLayout(theme.Space1, theme.Space2, dockInset, dockInset), o)
}

// dockLine is a line of a panel that prints: a build, GDB, the log.
func dockLine() (*fyne.Container, *kit.Text) {
	t := kit.NewText("", kit.Mono, kit.Secondary)
	t.TextSize = theme.TextSmall
	return container.New(layout.NewCustomPaddedLayout(0, 0, dockInset, dockInset), t), t
}

// inset gives the controls at the top of a panel their space.
func inset(o fyne.CanvasObject) fyne.CanvasObject {
	return container.New(layout.NewCustomPaddedLayout(theme.Space2, theme.Space2, panelInset, panelInset), o)
}

// countedTitle is a heading over a group of rows, with their number.
func countedTitle(s string, n int) fyne.CanvasObject {
	return container.New(layout.NewCustomPaddedHBoxLayout(theme.Space2), kit.Title(s), kit.NewText(strconv.Itoa(n), kit.Label, kit.Tertiary))
}

// flushText takes away the space Fyne keeps around the words of its text widgets, so that they begin
// where other text does.
func flushText(o fyne.CanvasObject) *fyne.Container {
	return container.New(layout.NewCustomPaddedLayout(-textPad, -textPad, -textPad, -textPad), o)
}

// flushCheck does the same for a check box.
func flushCheck(c *widget.Check) *fyne.Container {
	return container.New(layout.NewCustomPaddedLayout(0, 0, 2-textPad, 0), c)
}

// listRow is one row of a panel's list: a title, a line under it, and an icon; or a heading over the
// rows that follow, with their number.
type listRow struct {
	title, detail string
	icon          icons.Name
	indent        int // levels in, for a row under another
	heading       bool
	tap           func() // what a click does, where the list has no onTap
}

// rowList is a list of rows; a click runs onTap, and with onRemove each row has a ×.
type rowList struct {
	rows     []listRow
	list     *widget.List
	low      map[int]bool // the rows with a heading's height
	empty    fyne.CanvasObject
	box      *fyne.Container
	onTap    func(i int)
	onRemove func(i int)
	resized  func() // told when it has more or fewer rows to show
}

// full is the height of all rows, 0 for the empty state.
func (l *rowList) full() float32 {
	h := float32(0)
	for i := range l.rows {
		if l.low[i] {
			h += listHeadH + listGap
		} else {
			h += listRowH + listGap
		}
	}
	return h
}

// listGap is what Fyne's list leaves between rows, and after the last one here.
const listGap = theme.Space1

const (
	listRowH    float32 = 36 // two lines; the list leaves 4 px between rows
	listHeadH   float32 = 24
	listRemoveW float32 = 24
)

func newRowList(empty fyne.CanvasObject, onTap, onRemove func(i int)) *rowList {
	l := &rowList{empty: empty, onTap: onTap, onRemove: onRemove, low: map[int]bool{}}
	l.list = widget.NewList(func() int { return len(l.rows) }, l.create, func(i widget.ListItemID, o fyne.CanvasObject) {
		l.update(i, o.(*fyne.Container))
	})
	l.list.HideSeparators = true
	l.list.OnSelected = func(i widget.ListItemID) {
		l.list.UnselectAll()
		switch {
		case i >= len(l.rows) || l.rows[i].heading:
		case l.rows[i].tap != nil:
			l.rows[i].tap()
		case l.onTap != nil:
			l.onTap(i)
		}
	}
	l.box = container.NewStack(l.list, empty)
	l.set(nil)
	return l
}

func (l *rowList) create() fyne.CanvasObject {
	title := kit.NewText("", kit.Body, kit.Primary)
	detail := kit.NewText("", kit.Body, kit.Tertiary)
	detail.TextSize = theme.TextSmall
	title.Fit, detail.Fit = true, true
	objs := []fyne.CanvasObject{kit.NewIcon(icons.File, kit.Secondary), title, detail}
	if l.onRemove != nil {
		x := headerButton(icons.X, "Remove", nil)
		x.Side = listRemoveW
		objs = append(objs, x)
	}
	return container.New(&listRowLayout{}, objs...)
}

func (l *rowList) update(i int, c *fyne.Container) {
	r := l.rows[i]
	icon, title, detail := c.Objects[0].(*kit.Icon), c.Objects[1].(*kit.Text), c.Objects[2].(*kit.Text)
	c.Layout.(*listRowLayout).row = r
	if icon.Hidden = r.heading; !r.heading {
		icon.Name = r.icon
		icon.Refresh()
	}
	title.Face, title.Role = kit.Body, kit.Primary
	if r.heading {
		title.Face, title.Role = kit.Label, kit.Secondary
	}
	title.SetText(r.title)
	detail.Hidden = r.detail == ""
	detail.SetText(r.detail)
	if l.onRemove != nil {
		x := c.Objects[3].(*kit.IconButton)
		x.Hidden = r.heading
		x.OnTapped = func() { l.onRemove(i) }
	}
	c.Refresh()
}

// set shows rows, or the empty state when there are none.
func (l *rowList) set(rows []listRow) {
	before := len(l.rows)
	l.rows = rows
	for i := range l.low {
		if i >= len(rows) || !rows[i].heading {
			delete(l.low, i)
			l.list.SetItemHeight(i, listRowH)
		}
	}
	for i, r := range rows {
		if r.heading && !l.low[i] {
			l.low[i] = true
			l.list.SetItemHeight(i, listHeadH)
		}
	}
	if len(rows) == 0 {
		l.list.Hide()
		l.empty.Show()
	} else {
		l.empty.Hide()
		l.list.Show()
	}
	l.list.Refresh()
	if l.resized != nil && len(rows) != before {
		l.resized()
	}
}

// listRowLayout places a row's icon, title, detail and ×.
type listRowLayout struct{ row listRow }

func (l *listRowLayout) Layout(o []fyne.CanvasObject, s fyne.Size) {
	x, right := panelInset+float32(l.row.indent)*theme.Space3, s.Width-panelInset
	title, detail := o[1].(*kit.Text), o[2].(*kit.Text)
	th, dh := title.MinSize().Height, detail.MinSize().Height
	if l.row.heading { // the number beside the words
		title.Move(fyne.NewPos(x, s.Height-th-2))
		title.Resize(fyne.NewSize(min(title.Width()+1, max(right-x, 0)), th))
		x += title.Size().Width + theme.Space2
		detail.Move(fyne.NewPos(x, s.Height-dh-2))
		detail.Resize(fyne.NewSize(max(right-x, 0), dh))
		return
	}
	is := theme.IconSize
	o[0].Move(fyne.NewPos(x, (s.Height-is)/2))
	o[0].Resize(fyne.NewSquareSize(is))
	x += is + theme.Space2
	if len(o) > 3 { // the × in line with the buttons of the panel's title
		right = s.Width - theme.Space2 - listRemoveW
		o[3].Move(fyne.NewPos(right, (s.Height-listRemoveW)/2))
		o[3].Resize(fyne.NewSquareSize(listRemoveW))
		right -= theme.Space1
	}
	if !detail.Visible() {
		dh = 0
	}
	y := (s.Height - th - dh) / 2
	title.Move(fyne.NewPos(x, y))
	title.Resize(fyne.NewSize(max(right-x, 0), th))
	detail.Move(fyne.NewPos(x, y+th))
	detail.Resize(fyne.NewSize(max(right-x, 0), dh))
}

func (l *listRowLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(2*panelInset+theme.IconSize+theme.Space2+40, listRowH)
}
