package kit

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// NavItem is one entry of a NavList, or a section heading when Heading is set.
type NavItem struct {
	ID      string
	Label   string
	Icon    icons.Name
	Heading bool // a section heading ("Options"): not selectable
}

// navRowHeight is an item's height; headings are as tall, with more space above them. In a compact
// list a heading is a rule, navRuleHeight with the space around it.
const (
	navRowHeight  float32 = 32
	navRuleHeight float32 = 9
)

// NavList is a vertical list of pages under section headings: an
// icon and a label per item, the selected one on a Raised rounded fill. With keyboard focus,
// Up and Down move a cursor (hover wash and focus ring on that row) and Enter or Space selects
// it; a click selects at once.
type NavList struct {
	widget.BaseWidget
	Clicks
	Items      []NavItem
	OnSelected func(id string)
	// Compact draws icons only, each with its label as a tooltip beside it, and no headings
	// but a rule in their place: the workbench's ribbon when collapsed.
	Compact bool
	// IconSize is the icons' size; 0 means theme.IconSize. The ribbon's are 20 px.
	IconSize float32

	selected, cursor int
	hovered          int
	focused          bool
	r                *navListRenderer
}

var _ desktop.Hoverable = (*NavList)(nil)

// Mark shows id as selected without reporting it: the list follows a choice made elsewhere.
// "" marks nothing.
func (l *NavList) Mark(id string) {
	l.selected = -1
	for i, it := range l.Items {
		if it.ID == id && id != "" && !it.Heading {
			l.selected = i
		}
	}
	l.Refresh()
}

// Marked is the ID of the item shown as selected, or "".
func (l *NavList) Marked() string {
	if l.selected < 0 || l.selected >= len(l.Items) {
		return ""
	}
	return l.Items[l.selected].ID
}

// MouseIn implements desktop.Hoverable.
func (l *NavList) MouseIn(e *desktop.MouseEvent) { l.MouseMoved(e) }

// MouseMoved washes the row under the pointer and, compact, shows its label.
func (l *NavList) MouseMoved(e *desktop.MouseEvent) {
	i := l.rowAt(e.Position.Y)
	if i == l.hovered {
		return
	}
	l.hovered = i
	l.Refresh()
	if r := l.r; r != nil && l.Compact {
		for _, row := range r.rows {
			if row.icon != nil {
				Unhover(row.icon)
			}
		}
		if i >= 0 && r.rows[i].icon != nil {
			HoverBeside(r.rows[i].icon, l.Items[i].Label)
		}
	}
}

// MouseOut implements desktop.Hoverable.
func (l *NavList) MouseOut() {
	if r := l.r; r != nil && l.hovered >= 0 && l.hovered < len(r.rows) && r.rows[l.hovered].icon != nil {
		Unhover(r.rows[l.hovered].icon)
	}
	l.hovered = -1
	l.Refresh()
}

var (
	_ fyne.Tappable  = (*NavList)(nil)
	_ fyne.Focusable = (*NavList)(nil)
)

// NewNavList returns a list; the first selectable item is selected.
func NewNavList(items []NavItem, selected func(id string)) *NavList {
	l := &NavList{Items: items, OnSelected: selected, selected: -1, hovered: -1}
	for i, it := range items {
		if !it.Heading {
			l.selected, l.cursor = i, i
			break
		}
	}
	l.ExtendBaseWidget(l)
	return l
}

// Selected is the selected item's ID.
func (l *NavList) Selected() string {
	if l.selected < 0 {
		return ""
	}
	return l.Items[l.selected].ID
}

// Select selects the item with id and reports it.
func (l *NavList) Select(id string) {
	for i, it := range l.Items {
		if it.ID == id && !it.Heading {
			l.selected, l.cursor = i, i
			l.Refresh()
			if l.OnSelected != nil {
				l.OnSelected(id)
			}
			return
		}
	}
}

// rowTop is where row i starts, and its height. The row after the last starts at the list's end.
func (l *NavList) rowTop(i int) (y, h float32) {
	for k := 0; k <= i; k++ {
		y += h
		h = navRowHeight
		if k < len(l.Items) && l.Items[k].Heading && l.Compact {
			h = navRuleHeight
		}
	}
	return y, h
}

// rowAt is the index of the row under y, or -1.
func (l *NavList) rowAt(y float32) int {
	for i, it := range l.Items {
		if top, h := l.rowTop(i); y >= top && y < top+h && !it.Heading {
			return i
		}
	}
	return -1
}

func (l *NavList) Tapped(e *fyne.PointEvent) {
	if i := l.rowAt(e.Position.Y); i >= 0 {
		if l.r != nil && l.r.rows[i].icon != nil {
			Unhover(l.r.rows[i].icon) // its name would cover what the click shows
		}
		l.Select(l.Items[i].ID)
	}
}

// DragEnd is a click whose pointer moved (kit.Clicks).
func (l *NavList) DragEnd() { l.Click(l, l.Tapped) }

// moveCursor moves the keyboard cursor to the next selectable item in direction dir.
func (l *NavList) moveCursor(dir int) {
	for i := l.cursor + dir; i >= 0 && i < len(l.Items); i += dir {
		if !l.Items[i].Heading {
			l.cursor = i
			l.Refresh()
			return
		}
	}
}

func (l *NavList) FocusGained() { l.focused = true; l.cursor = max(l.selected, 0); l.Refresh() }
func (l *NavList) FocusLost()   { l.focused = false; l.Refresh() }
func (l *NavList) TypedRune(r rune) {
	if r == ' ' {
		l.Select(l.Items[l.cursor].ID)
	}
}
func (l *NavList) TypedKey(e *fyne.KeyEvent) {
	switch e.Name {
	case fyne.KeyUp:
		l.moveCursor(-1)
	case fyne.KeyDown:
		l.moveCursor(1)
	case fyne.KeyReturn, fyne.KeyEnter:
		l.Select(l.Items[l.cursor].ID)
	}
}

// Cursor is the item the keyboard cursor is on; for tests.
func (l *NavList) Cursor() string { return l.Items[l.cursor].ID }

func (l *NavList) CreateRenderer() fyne.WidgetRenderer {
	r := &navListRenderer{l: l, fill: canvas.NewRectangle(nil), wash: canvas.NewRectangle(nil), ring: canvas.NewRectangle(nil)}
	for _, it := range l.Items {
		row := navRow{label: NewText(it.Label, Body, Secondary)}
		if it.Heading {
			row.label.Face, row.label.Role = Label, Tertiary
			row.rule = NewRule(false)
		} else if it.Icon != "" {
			row.icon = NewIcon(it.Icon, Secondary)
			row.icon.IconSize = l.iconSize()
		}
		r.rows = append(r.rows, row)
	}
	l.r = r
	r.Refresh()
	return r
}

type navRow struct {
	icon  *Icon
	label *Text
	rule  *Rule // a heading's, in a compact list
}

type navListRenderer struct {
	l                *NavList
	fill, wash, ring *canvas.Rectangle
	rows             []navRow
}

func (r *navListRenderer) Refresh() {
	t := theme.Current()
	l := r.l
	r.fill.FillColor, r.fill.CornerRadius = t.Surface.Raised, theme.RadiusControl
	r.fill.StrokeColor, r.fill.StrokeWidth = t.Border.Hairline, 1
	r.fill.Hidden = l.selected < 0
	r.wash.FillColor, r.wash.CornerRadius = t.State.Hover, theme.RadiusControl
	r.wash.Hidden = !(l.focused && l.cursor != l.selected) && !(l.hovered >= 0 && l.hovered != l.selected)
	styleRing(r.ring, t)
	r.ring.Hidden = !l.focused
	for i, row := range r.rows {
		if l.Items[i].Heading {
			// Only primary text sits on bare glass (TestGlassContrast): on Liquid Glass the
			// list's labels, heading included, are primary; the selected item keeps its fill.
			row.label.Role = Tertiary
			if theme.GlassOn() {
				row.label.Role = Primary
			}
			row.label.Refresh()
			continue
		}
		role := Secondary
		if i == l.selected || theme.GlassOn() {
			role = Primary
		}
		row.label.Role = role
		row.label.Refresh()
		if row.icon != nil {
			row.icon.Role = role
			row.icon.Refresh()
		}
	}
	r.fill.Refresh()
	r.wash.Refresh()
	r.ring.Refresh()
	r.Layout(l.Size())
}

func (l *NavList) iconSize() float32 {
	if l.IconSize > 0 {
		return l.IconSize
	}
	return theme.IconSize
}

func (r *navListRenderer) Layout(s fyne.Size) {
	isz := r.l.iconSize()
	at := func(rect *canvas.Rectangle, i int) {
		if i < 0 {
			return
		}
		y, _ := r.l.rowTop(i)
		rect.Move(fyne.NewPos(0, y+2))
		rect.Resize(fyne.NewSize(s.Width, navRowHeight-4))
	}
	at(r.fill, r.l.selected)
	washAt := r.l.cursor
	if !r.l.focused && r.l.hovered >= 0 {
		washAt = r.l.hovered
	}
	at(r.wash, washAt)
	at(r.ring, r.l.cursor)
	for i, row := range r.rows {
		y, _ := r.l.rowTop(i)
		x := theme.Space3
		if row.rule != nil {
			row.rule.Hidden = !r.l.Compact
			row.rule.Move(fyne.NewPos(theme.Space1, y+navRuleHeight/2-0.5))
			row.rule.Resize(fyne.NewSize(max(s.Width-2*theme.Space1, 0), 1))
		}
		if r.l.Compact {
			row.label.Hide()
			if r.l.Items[i].Heading {
				continue
			}
			if row.icon != nil {
				row.icon.Move(fyne.NewPos((s.Width-isz)/2, y+(navRowHeight-isz)/2))
				row.icon.Resize(fyne.NewSquareSize(isz))
			}
			continue
		}
		row.label.Show()
		if row.icon != nil {
			row.icon.Move(fyne.NewPos(x, y+(navRowHeight-isz)/2))
			row.icon.Resize(fyne.NewSquareSize(isz))
			x += isz + theme.Space3
		}
		m := row.label.MinSize()
		if r.l.Items[i].Heading {
			x = theme.Space3
			y += navRowHeight - m.Height - theme.Space1 // headings sit low, near their items
		} else {
			y += (navRowHeight - m.Height) / 2
		}
		row.label.Move(fyne.NewPos(x, y))
		row.label.Resize(m)
	}
}

func (r *navListRenderer) MinSize() fyne.Size {
	h, _ := r.l.rowTop(len(r.rows))
	if r.l.Compact {
		return fyne.NewSize(r.l.iconSize()+2*theme.Space2, h)
	}
	w := float32(0)
	for _, row := range r.rows {
		w = max(w, row.label.MinSize().Width+r.l.iconSize()+3*theme.Space3)
	}
	return fyne.NewSize(w, h)
}

func (r *navListRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.fill, r.wash}
	for _, row := range r.rows {
		if row.icon != nil {
			objs = append(objs, row.icon)
		}
		if row.rule != nil {
			objs = append(objs, row.rule)
		}
		objs = append(objs, row.label)
	}
	return append(objs, r.ring)
}

func (r *navListRenderer) Destroy() {}
