package shell

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// placeholder is an empty state: a low-poly medallion with the panel's icon (Phase 9), what is
// missing, and what would fill it.
func placeholder(icon icons.Name, title, detail string) fyne.CanvasObject {
	i := kit.NewFacet(icon)
	t := kit.NewText(title, kit.Strong, kit.Secondary)
	t.Align = fyne.TextAlignCenter
	d := widget.NewRichText(&widget.TextSegment{Text: detail, Style: widget.RichTextStyle{
		Alignment: fyne.TextAlignCenter, ColorName: fynetheme.ColorNamePlaceHolder}})
	d.Wrapping = fyne.TextWrapWord
	return container.New(&column{max: 360}, container.NewVBox(i, t, d))
}

// column centres one object in a column at most max wide, so wrapped text keeps a readable
// measure in wide panels and still fits narrow ones. In a narrow space (a sidebar section, under
// compactWidth) an empty state is compact: no medallion, set at the top with a small inset, so
// it takes the height of its words and no more. Wider, the medallion shows when there is room
// for it, and the block is centred; in a short dock the words and the action come first.
type column struct{ max float32 }

// compactWidth is the width under which an empty state is compact.
const compactWidth = 420

func (l *column) Layout(objs []fyne.CanvasObject, s fyne.Size) {
	w := max(min(l.max, s.Width-2*theme.Space4), 0)
	o := objs[0]
	compact := s.Width < compactWidth
	if f := medallion(o); f != nil {
		f.Show()
		o.Resize(fyne.NewSize(w, o.MinSize().Height))
		if compact || o.MinSize().Height > s.Height-2*theme.Space2 {
			f.Hide()
		}
	}
	o.Resize(fyne.NewSize(w, o.MinSize().Height)) // let wrapped text settle at this width
	h := o.MinSize().Height
	o.Resize(fyne.NewSize(w, h))
	y := max((s.Height-h)/2, theme.Space3) // never above the top: the header is there
	if compact {
		y = theme.Space3
	}
	o.Move(fyne.NewPos((s.Width-w)/2, y))
}

func (l *column) MinSize(objs []fyne.CanvasObject) fyne.Size {
	h := objs[0].MinSize().Height
	if f := medallion(objs[0]); f != nil && f.Visible() {
		h -= f.MinSize().Height + theme.Space1 // it gives way rather than asking for room
	}
	return fyne.NewSize(120, h+2*theme.Space3)
}

// isEmptyState says o is an empty state made by placeholder.
func isEmptyState(o fyne.CanvasObject) bool {
	c, ok := o.(*fyne.Container)
	if !ok {
		return false
	}
	_, ok = c.Layout.(*column)
	return ok
}

// medallion is an empty state's low-poly medallion, if o is an empty state.
func medallion(o fyne.CanvasObject) *kit.Facet {
	if c, ok := o.(*fyne.Container); ok && len(c.Objects) > 0 {
		f, _ := c.Objects[0].(*kit.Facet)
		return f
	}
	return nil
}

// sidePanel is the inspector's frame. Docked, it is a flush surface with a leading hairline;
// below DockBreakpoint it floats over the editor (Section 11.6). One widget, two
// appearances, so nothing is re-parented when the window is resized.
type sidePanel struct {
	widget.BaseWidget
	content  fyne.CanvasObject
	floating bool
}

func newSidePanel(content fyne.CanvasObject) *sidePanel {
	p := &sidePanel{content: content}
	p.ExtendBaseWidget(p)
	return p
}

func (p *sidePanel) CreateRenderer() fyne.WidgetRenderer {
	r := &sidePanelRenderer{p: p, body: canvas.NewRectangle(nil), edge: canvas.NewRectangle(nil)}
	r.Refresh()
	return r
}

type sidePanelRenderer struct {
	p          *sidePanel
	body, edge *canvas.Rectangle
}

func (r *sidePanelRenderer) Refresh() {
	t := theme.Current()
	if r.p.floating {
		kit.StyleFloat(r.body)
		r.edge.FillColor = color.Transparent
	} else {
		// Docked, it is a pane of the frame like the explorer, with a hairline on its edge.
		r.body.FillColor, r.body.StrokeColor, r.body.StrokeWidth = theme.Pane(t.Surface.Base), color.Transparent, 0
		r.body.CornerRadius = 0
		r.body.Shadow = canvas.Shadow{}
		r.edge.FillColor = t.Border.Hairline
	}
	r.body.Refresh()
	r.edge.Refresh()
	r.p.content.Refresh()
}

func (r *sidePanelRenderer) Layout(s fyne.Size) {
	r.body.Resize(s)
	if r.p.floating {
		// Content inset inside the rim.
		r.p.content.Move(fyne.NewPos(theme.Space1, theme.Space1))
		r.p.content.Resize(fyne.NewSize(s.Width-2*theme.Space1, s.Height-2*theme.Space1))
		return
	}
	// Docked: a hairline on the leading edge, content flush beside it.
	r.edge.Move(fyne.NewPos(0, 0))
	r.edge.Resize(fyne.NewSize(1, s.Height))
	r.p.content.Move(fyne.NewPos(1, 0))
	r.p.content.Resize(fyne.NewSize(s.Width-1, s.Height))
}

func (r *sidePanelRenderer) MinSize() fyne.Size { return r.p.content.MinSize() }
func (r *sidePanelRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.body, r.p.content, r.edge}
}
func (r *sidePanelRenderer) Destroy() {}

// statusItem is a compact status-bar fact. It is not interactive; statusAction is.
type statusItem struct {
	widget.BaseWidget
	icon             *kit.Icon
	text             *kit.Text
	hovered, focused bool            // set by statusAction
	bar              *fyne.Container // the status bar, laid out again when the text changes
}

func newStatusItem(icon icons.Name, text string) *statusItem {
	s := &statusItem{}
	s.init(icon, text)
	s.ExtendBaseWidget(s)
	return s
}

func (s *statusItem) init(icon icons.Name, text string) {
	s.text = kit.NewText(text, kit.Body, kit.Secondary)
	s.text.TextSize = theme.TextSmall
	if icon != "" {
		s.icon = kit.NewIcon(icon, kit.Secondary)
		s.icon.IconSize = 14
	}
}

// SetText changes the item's text and lays the status bar out again, since its width changes.
func (s *statusItem) SetText(t string) {
	s.text.SetText(t)
	s.Refresh()
	if s.bar != nil {
		s.bar.Refresh()
	}
}

func (s *statusItem) CreateRenderer() fyne.WidgetRenderer {
	row := container.NewHBox(s.text)
	if s.icon != nil {
		row.Objects = append([]fyne.CanvasObject{s.icon}, row.Objects...)
	}
	r := &statusItemRenderer{s: s, wash: canvas.NewRectangle(color.Transparent), ring: kit.NewFocusRing(), row: row}
	r.Refresh()
	return r
}

// statusAction is a status item that runs an action: clickable, and reachable with Tab and
// activated with Space or Enter like every other control.
type statusAction struct {
	statusItem
	onTap func()
}

func newStatusAction(icon icons.Name, text string, onTap func()) *statusAction {
	a := &statusAction{onTap: onTap}
	a.init(icon, text)
	a.ExtendBaseWidget(a)
	return a
}

func (a *statusAction) Tapped(*fyne.PointEvent)        { a.onTap() }
func (a *statusAction) MouseIn(*desktop.MouseEvent)    { a.hovered = true; a.Refresh() }
func (a *statusAction) MouseMoved(*desktop.MouseEvent) {}
func (a *statusAction) MouseOut()                      { a.hovered = false; a.Refresh() }
func (a *statusAction) FocusGained()                   { a.focused = true; a.Refresh() }
func (a *statusAction) FocusLost()                     { a.focused = false; a.Refresh() }
func (a *statusAction) TypedRune(r rune)               { activateKey(r, nil, a.Tapped) }
func (a *statusAction) TypedKey(e *fyne.KeyEvent)      { activateKey(0, e, a.Tapped) }

type statusItemRenderer struct {
	s          *statusItem
	wash, ring *canvas.Rectangle
	row        *fyne.Container
}

func (r *statusItemRenderer) Refresh() {
	r.wash.FillColor = color.Transparent
	if r.s.hovered {
		r.wash.FillColor = theme.Current().State.Hover
	}
	r.wash.Refresh()
	kit.StyleFocusRing(r.ring, r.s.focused)
	r.row.Refresh()
}

func (r *statusItemRenderer) Layout(s fyne.Size) {
	r.wash.Resize(s)
	r.ring.Move(fyne.NewPos(1, 1))
	r.ring.Resize(fyne.NewSize(s.Width-2, s.Height-2))
	m := r.row.MinSize()
	r.row.Resize(m)
	r.row.Move(fyne.NewPos(theme.Space2, (s.Height-m.Height)/2))
}

func (r *statusItemRenderer) MinSize() fyne.Size {
	m := r.row.MinSize()
	return fyne.NewSize(m.Width+2*theme.Space2, theme.StatusBarHeight)
}

func (r *statusItemRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.wash, r.row, r.ring}
}
func (r *statusItemRenderer) Destroy() {}
