package shell

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/ui/asciiart"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// placeholder is an empty state: a low-poly medallion with the panel's icon, what is
// missing, and what would fill it.
func placeholder(icon icons.Name, title, detail string) fyne.CanvasObject {
	return placeholderWith(kit.NewFacet(icon), title, detail)
}

// placeholderWith is a placeholder with a picture of its own.
func placeholderWith(i fyne.CanvasObject, title, detail string) fyne.CanvasObject {
	return container.New(&column{max: 360}, container.NewVBox(append([]fyne.CanvasObject{i}, emptyWords(title, detail)...)...))
}

// emptyWords are an empty state's title and what is under it.
func emptyWords(title, detail string) []fyne.CanvasObject {
	t := kit.NewText(title, kit.Strong, kit.Secondary)
	t.Align = fyne.TextAlignCenter
	d := widget.NewRichText(&widget.TextSegment{Text: detail, Style: widget.RichTextStyle{
		Alignment: fyne.TextAlignCenter, ColorName: fynetheme.ColorNamePlaceHolder}})
	d.Wrapping = fyne.TextWrapWord
	return []fyne.CanvasObject{t, d}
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

// isEmptyState says o is an empty state made by placeholder or newHero.
func isEmptyState(o fyne.CanvasObject) bool {
	c, ok := o.(*fyne.Container)
	if !ok {
		return false
	}
	switch c.Layout.(type) {
	case *column, *heroLayout:
		return true
	}
	return false
}

// medallion is an empty state's low-poly medallion, if o is an empty state.
func medallion(o fyne.CanvasObject) *kit.Facet {
	if c, ok := o.(*fyne.Container); ok && len(c.Objects) > 0 {
		f, _ := c.Objects[0].(*kit.Facet)
		return f
	}
	return nil
}

// newHero is what a whole area shows when it has nothing else, the editor and the terminal: words,
// and a small still piece of the compass in characters, very quiet, over them or, where the area is
// too low for that, beside them. With ASCII artwork off the words stand alone. wide is how wide the
// words may be; leading puts both at one left edge instead of in the middle.
func (s *Shell) newHero(side, wide float32, leading bool, words fyne.CanvasObject) fyne.CanvasObject {
	return container.New(&heroLayout{wide: wide, leading: leading, art: func() bool { return ASCIIArt(s.app) }},
		asciiart.NewPiece(side), words)
}

// heroLayout places the piece, its first object, and the words, its second.
type heroLayout struct {
	wide    float32
	leading bool
	art     func() bool
}

const heroGap = theme.Space3

func (l *heroLayout) Layout(o []fyne.CanvasObject, s fyne.Size) {
	piece, words := o[0], o[1]
	p := piece.MinSize()
	w := max(min(l.wide, s.Width-2*theme.Space4), 0)
	words.Resize(fyne.NewSize(w, words.MinSize().Height)) // let wrapped text settle at this width
	h := words.MinSize().Height
	x, y := (s.Width-w)/2, (s.Height-h)/2
	over := s.Height >= p.Height+heroGap+h+2*theme.Space3
	beside := !l.leading && s.Height >= p.Height+2*theme.Space2 && s.Width >= p.Width+theme.Space6+w+2*theme.Space6
	if !l.art() || s.Width < compactWidth || !over && !beside {
		piece.Hide()
	} else {
		piece.Show()
		at := fyne.NewPos((s.Width-p.Width)/2, (s.Height-p.Height-heroGap-h)/2)
		switch {
		case !over:
			at = fyne.NewPos((s.Width-p.Width-theme.Space6-w)/2, (s.Height-p.Height)/2)
			x = at.X + p.Width + theme.Space6
		case l.leading:
			at.X = x + theme.Space2
			fallthrough
		default:
			y = at.Y + p.Height + heroGap
		}
		piece.Move(at)
		piece.Resize(p)
	}
	words.Move(fyne.NewPos(x, max(y, theme.Space3))) // never above the top: a header is there
	words.Resize(fyne.NewSize(w, h))
}

// MinSize is the words': the piece gives way rather than asking for room.
func (l *heroLayout) MinSize(o []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(120, o[1].MinSize().Height+2*theme.Space3)
}

// sidePanel is the inspector's frame, docked at the window's right or, below DockBreakpoint,
// floating over the editor. One widget, so nothing is re-parented when the window is resized.
type sidePanel struct {
	widget.BaseWidget
	surface  *kit.Float
	content  fyne.CanvasObject // the surface, in its region
	floating bool
}

func newSidePanel(surface *kit.Float, content fyne.CanvasObject) *sidePanel {
	p := &sidePanel{surface: surface, content: content}
	p.ExtendBaseWidget(p)
	return p
}

// setFloating docks the panel, or lets it float: only then it has round corners and a shadow.
func (p *sidePanel) setFloating(on bool) {
	p.floating = on
	p.surface.Flush, p.surface.Padding = !on, 0
	if on {
		p.surface.Padding = theme.Space1
	}
	p.surface.Refresh()
}

func (p *sidePanel) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(p.content)
}

// statusItem is a compact status-bar fact. It is not interactive; statusAction is.
type statusItem struct {
	widget.BaseWidget
	icon                      *kit.Icon
	text                      *kit.Text
	hovered, pressed, focused bool            // set by statusAction
	bar                       *fyne.Container // the status bar, laid out again when the text changes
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
	r := &statusItemRenderer{s: s, wash: canvas.NewRectangle(color.Transparent), ring: kit.NewFocusRing()}
	r.Refresh()
	return r
}

// statusAction is a status item that runs an action: clickable, and reachable with Tab and
// activated with Space or Enter like every other control.
type statusAction struct {
	statusItem
	kit.Clicks
	tip   string // what a click does
	onTap func()
}

func newStatusAction(icon icons.Name, text, tip string, onTap func()) *statusAction {
	a := &statusAction{tip: tip, onTap: onTap}
	a.init(icon, text)
	a.ExtendBaseWidget(a)
	return a
}

func (a *statusAction) Tapped(*fyne.PointEvent) { kit.Unhover(a); a.onTap() }

// DragEnd is a click whose pointer moved (kit.Clicks).
func (a *statusAction) DragEnd() { a.Click(a, a.Tapped) }
func (a *statusAction) MouseIn(*desktop.MouseEvent) {
	a.hovered = true
	a.Refresh()
	kit.Hover(a, a.tip)
}
func (a *statusAction) MouseMoved(*desktop.MouseEvent) {}
func (a *statusAction) MouseOut()                      { a.hovered, a.pressed = false, false; a.Refresh(); kit.Unhover(a) }
func (a *statusAction) MouseDown(*desktop.MouseEvent)  { a.pressed = true; a.Refresh() }
func (a *statusAction) MouseUp(*desktop.MouseEvent)    { a.pressed = false; a.Refresh() }
func (a *statusAction) FocusGained()                   { a.focused = true; a.Refresh() }
func (a *statusAction) FocusLost()                     { a.focused = false; a.Refresh() }
func (a *statusAction) TypedRune(r rune)               { activateKey(r, nil, a.Tapped) }
func (a *statusAction) TypedKey(e *fyne.KeyEvent)      { activateKey(0, e, a.Tapped) }

type statusItemRenderer struct {
	s          *statusItem
	wash, ring *canvas.Rectangle
	size       fyne.Size
}

// statusPad is the space beside a status item's icon and words.
const statusPad = theme.Space2

func (r *statusItemRenderer) Refresh() {
	r.wash.FillColor = color.Transparent
	switch st := theme.Current().State; {
	case r.s.pressed:
		r.wash.FillColor = st.Pressed
	case r.s.hovered:
		r.wash.FillColor = st.Hover
	}
	r.wash.Refresh()
	kit.StyleFocusRing(r.ring, r.s.focused)
	if r.s.icon != nil {
		r.s.icon.Refresh()
	}
	r.s.text.Refresh()
	r.Layout(r.size)
}

func (r *statusItemRenderer) Layout(s fyne.Size) {
	r.size = s
	r.wash.Resize(s)
	r.ring.Move(fyne.NewPos(1, 1))
	r.ring.Resize(fyne.NewSize(s.Width-2, s.Height-2))
	x := statusPad
	for _, o := range r.parts() {
		m := o.MinSize()
		o.Resize(m)
		o.Move(fyne.NewPos(x, (s.Height-m.Height)/2))
		x += m.Width + theme.Space1
	}
}

// parts are the icon, if there is one, and the words, if there are any.
func (r *statusItemRenderer) parts() []fyne.CanvasObject {
	var out []fyne.CanvasObject
	if r.s.icon != nil {
		out = append(out, r.s.icon)
	}
	if r.s.text.Text != "" {
		out = append(out, r.s.text)
	}
	return out
}

func (r *statusItemRenderer) MinSize() fyne.Size {
	w := 2*statusPad - theme.Space1
	for _, o := range r.parts() {
		w += o.MinSize().Width + theme.Space1
	}
	return fyne.NewSize(w, theme.StatusBarHeight)
}

func (r *statusItemRenderer) Objects() []fyne.CanvasObject {
	return append(append([]fyne.CanvasObject{r.wash}, r.parts()...), r.ring)
}
func (r *statusItemRenderer) Destroy() {}
