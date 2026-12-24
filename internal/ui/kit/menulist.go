package kit

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// MenuList is a menu's rows as PyxForge draws them: a name, its key at the right, a check on the
// chosen one, a line between groups. The pointer or the arrow keys move a wash through the rows. A
// greyed-out row says why under either, and choosing it does no more than that. It draws no surface
// of its own: the shell puts it on the floating material.
type MenuList struct {
	widget.BaseWidget
	Clicks
	Items []*fyne.MenuItem
	// Keys is an item's key as the keymap writes it, "" for none.
	Keys func(*fyne.MenuItem) string
	// Why is why an item is greyed out.
	Why func(*fyne.MenuItem) string
	// OnChosen gets the item that a click or Enter chose; OnRefused one that is greyed out.
	OnChosen, OnRefused func(*fyne.MenuItem)
	// OnMoved gets the top and the bottom of the row the keys moved to, to bring it into view.
	OnMoved func(top, bottom float32)

	at int // the row under the pointer or the keys, or -1
	r  *menuListRenderer
}

const (
	menuRow  float32 = 28 // a row, as in the lists around it
	menuLine float32 = 9  // a line between groups, with its space
)

var (
	_ fyne.Tappable     = (*MenuList)(nil)
	_ desktop.Hoverable = (*MenuList)(nil)
)

// NewMenuList returns the rows of a menu.
func NewMenuList(items []*fyne.MenuItem) *MenuList {
	l := &MenuList{Items: items, at: -1}
	l.ExtendBaseWidget(l)
	return l
}

func (l *MenuList) keys(it *fyne.MenuItem) string {
	if l.Keys == nil {
		return ""
	}
	return l.Keys(it)
}

func (l *MenuList) why(it *fyne.MenuItem) string {
	if l.Why == nil || !it.Disabled {
		return ""
	}
	return l.Why(it)
}

// At is the item under the pointer or the keys, or nil.
func (l *MenuList) At() *fyne.MenuItem {
	if l.at < 0 {
		return nil
	}
	return l.Items[l.at]
}

// top is where row i starts.
func (l *MenuList) top(i int) float32 {
	y := theme.Space1
	for _, it := range l.Items[:i] {
		y += rowHeight(it)
	}
	return y
}

func rowHeight(it *fyne.MenuItem) float32 {
	if it.IsSeparator {
		return menuLine
	}
	return menuRow
}

// rowAt is the row under y, or -1.
func (l *MenuList) rowAt(y float32) int {
	at := theme.Space1
	for i, it := range l.Items {
		if h := rowHeight(it); y >= at && y < at+h {
			if it.IsSeparator {
				return -1
			}
			return i
		} else {
			at += h
		}
	}
	return -1
}

// move puts the wash on row i, -1 for none, and shows why that row is greyed out if it is: at once
// for the keys, after a moment for the pointer and in a menu that is only opening, whose rows have
// no place on the window before they are drawn.
func (l *MenuList) move(i int, keys bool) {
	if i == l.at {
		return
	}
	if l.r != nil && l.at >= 0 {
		Unhover(l.r.rows[l.at].hit)
	}
	l.at = i
	l.Refresh()
	if l.r == nil || i < 0 {
		return
	}
	if why := l.why(l.Items[i]); why != "" {
		if hit := l.r.rows[i].hit; keys && fyne.CurrentApp().Driver().CanvasForObject(hit) != nil {
			l.say(i)
		} else {
			HoverBeside(hit, why)
		}
	}
	if keys && l.OnMoved != nil {
		l.OnMoved(l.top(i), l.top(i)+menuRow)
	}
}

// say shows now why row i is greyed out.
func (l *MenuList) say(i int) {
	if why := l.why(l.Items[i]); why != "" && active != nil && l.r != nil {
		active.beside = true
		active.say(l.r.rows[i].hit, why)
	}
}

// Step moves the keys' row by one, up for -1 and down for 1, past the lines and round the ends.
func (l *MenuList) Step(step int) {
	i := l.at
	if i < 0 && step < 0 {
		i = 0
	}
	for range l.Items {
		i = (i + step + len(l.Items)) % len(l.Items)
		if !l.Items[i].IsSeparator {
			l.move(i, true)
			return
		}
	}
}

// First and Last move the keys to an end of the menu.
func (l *MenuList) First() { l.move(-1, false); l.Step(1) }
func (l *MenuList) Last()  { l.move(-1, false); l.Step(-1) }

// Choose chooses the row under the pointer or the keys.
func (l *MenuList) Choose() {
	if l.at < 0 {
		return
	}
	it := l.Items[l.at]
	if it.Disabled {
		l.say(l.at)
		if l.OnRefused != nil {
			l.OnRefused(it)
		}
		return
	}
	if l.OnChosen != nil {
		l.OnChosen(it)
	}
}

func (l *MenuList) Tapped(e *fyne.PointEvent) {
	l.move(l.rowAt(e.Position.Y), false)
	l.Choose()
}

// DragEnd is a click whose pointer moved (kit.Clicks).
func (l *MenuList) DragEnd() { l.Click(l, l.Tapped) }

func (l *MenuList) MouseIn(e *desktop.MouseEvent)    { l.MouseMoved(e) }
func (l *MenuList) MouseMoved(e *desktop.MouseEvent) { l.move(l.rowAt(e.Position.Y), false) }
func (l *MenuList) MouseOut()                        { l.Leave() }

// Leave takes the wash and a reason that shows away: the pointer left, or the menu closed.
func (l *MenuList) Leave() { l.move(-1, false) }

// AccessibilityLabel is the row the keys are on.
func (l *MenuList) AccessibilityLabel() string {
	it := l.At()
	if it == nil {
		return "Menu"
	}
	if it.Disabled {
		return it.Label + " (unavailable)"
	}
	return it.Label
}

// AccessibilityRole is a button's: Fyne 2.8 has no menu role.
func (l *MenuList) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

func (l *MenuList) CreateRenderer() fyne.WidgetRenderer {
	r := &menuListRenderer{l: l, wash: canvas.NewRectangle(nil)}
	for _, it := range l.Items {
		row := menuListRow{hit: canvas.NewRectangle(color.Transparent)}
		if it.IsSeparator {
			row.line = canvas.NewRectangle(nil)
		} else {
			row.label = NewText(it.Label, Body, Primary)
			if it.Checked {
				row.check = NewIcon(icons.Check, Primary)
				r.checks = true
			}
			if k := l.keys(it); k != "" {
				row.keys = NewText(k, Mono, Primary)
				row.keys.TextSize = theme.TextSmall
			}
		}
		r.rows = append(r.rows, row)
	}
	l.r = r
	r.Refresh()
	return r
}

type menuListRow struct {
	hit, line   *canvas.Rectangle
	label, keys *Text
	check       *Icon
}

type menuListRenderer struct {
	l      *MenuList
	wash   *canvas.Rectangle
	rows   []menuListRow
	checks bool // a row is checked: every name leaves room for the mark
}

func (r *menuListRenderer) Refresh() {
	t := theme.Current()
	r.wash.FillColor, r.wash.CornerRadius = t.State.Hover, theme.RadiusControl
	r.wash.Hidden = r.l.at < 0
	for i, row := range r.rows {
		if row.line != nil {
			row.line.FillColor = t.Border.Hairline
			row.line.Refresh()
			continue
		}
		// Only primary text sits on bare glass (TestGlassContrast); flat, the keys stand back.
		name, keys := Primary, Tertiary
		if theme.GlassOn() {
			keys = Primary
		}
		if r.l.Items[i].Disabled {
			name, keys = Disabled, Disabled
		}
		row.label.Role = name
		row.label.Refresh()
		if row.keys != nil {
			row.keys.Role = keys
			row.keys.Refresh()
		}
		if row.check != nil {
			row.check.Role = name
			row.check.Refresh()
		}
	}
	r.Layout(r.l.Size())
	r.wash.Refresh()
}

// lead is how far a name is from its row's left edge.
func (r *menuListRenderer) lead() float32 {
	if r.checks {
		return theme.Space2 + theme.IconSize + theme.Space2
	}
	return theme.Space2
}

func (r *menuListRenderer) Layout(s fyne.Size) {
	x, y, w := theme.Space1, theme.Space1, s.Width-2*theme.Space1
	for i, row := range r.rows {
		h := rowHeight(r.l.Items[i])
		row.hit.Move(fyne.NewPos(x, y))
		row.hit.Resize(fyne.NewSize(w, h))
		if row.line != nil {
			row.line.Move(fyne.NewPos(0, y+(h-1)/2))
			row.line.Resize(fyne.NewSize(s.Width, 1))
		} else {
			put := func(o fyne.CanvasObject, at float32) {
				m := o.MinSize()
				o.Resize(m)
				o.Move(fyne.NewPos(at, y+(h-m.Height)/2))
			}
			put(row.label, x+r.lead())
			if row.keys != nil {
				put(row.keys, x+w-theme.Space2-row.keys.MinSize().Width)
			}
			if row.check != nil {
				row.check.Resize(fyne.NewSquareSize(theme.IconSize))
				row.check.Move(fyne.NewPos(x+theme.Space2, y+(h-theme.IconSize)/2))
			}
		}
		if i == r.l.at {
			r.wash.Move(row.hit.Position())
			r.wash.Resize(row.hit.Size())
		}
		y += h
	}
}

func (r *menuListRenderer) MinSize() fyne.Size {
	var names, keys, h float32
	for i, row := range r.rows {
		h += rowHeight(r.l.Items[i])
		if row.label != nil {
			names = max(names, row.label.MinSize().Width)
		}
		if row.keys != nil {
			keys = max(keys, row.keys.MinSize().Width+theme.Space6)
		}
	}
	return fyne.NewSize(2*theme.Space1+r.lead()+names+keys+theme.Space2, h+2*theme.Space1)
}

func (r *menuListRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.wash}
	for _, row := range r.rows {
		objs = append(objs, row.hit)
		if row.line != nil {
			objs = append(objs, row.line)
			continue
		}
		objs = append(objs, row.label)
		if row.keys != nil {
			objs = append(objs, row.keys)
		}
		if row.check != nil {
			objs = append(objs, row.check)
		}
	}
	return objs
}

func (r *menuListRenderer) Destroy() {}
