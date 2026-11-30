package kit

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// Surface paints one of the four surface levels behind its content. Panels are flush regions
// separated by Rules, never boxes inside boxes.
type Surface struct {
	widget.BaseWidget
	Role    SurfaceRole
	Content fyne.CanvasObject
	// Pane marks a pane of the workbench (ribbon, sidebars, dock, header, status bar, editor
	// area). With the Glass material it is the backdrop seen through a tint of its colour, with a
	// 1 px highlight on its top and left edges and a shade on its bottom and right (D26).
	Pane bool
	// ClearOnGlass leaves the surface unpainted when the Liquid Glass material is chosen, for
	// a region of a glass surface that shows the glass (the Settings page list).
	ClearOnGlass bool
}

// NewPane wraps a pane of the workspace frame in a surface.
func NewPane(r SurfaceRole, content fyne.CanvasObject) *Surface {
	s := NewSurface(r, content)
	s.Pane = true
	return s
}

// NewSurface wraps content in a surface.
func NewSurface(r SurfaceRole, content fyne.CanvasObject) *Surface {
	s := &Surface{Role: r, Content: content}
	s.ExtendBaseWidget(s)
	return s
}

func (s *Surface) CreateRenderer() fyne.WidgetRenderer {
	r := &surfaceRenderer{s: s, bg: canvas.NewRectangle(nil)}
	for i := range r.edges {
		r.edges[i] = canvas.NewRectangle(color.Transparent)
	}
	r.Refresh()
	return r
}

type surfaceRenderer struct {
	s     *Surface
	bg    *canvas.Rectangle
	edges [4]*canvas.Rectangle // top, left (highlight), bottom, right (shade)
}

func (r *surfaceRenderer) Refresh() {
	t := theme.Current()
	fill := r.s.Role.color(t)
	glass := r.s.Pane && theme.GlassOn()
	if glass {
		fill = theme.Pane(fill)
	}
	r.bg.FillColor = fill
	if r.s.ClearOnGlass && theme.GlassOn() {
		r.bg.FillColor = color.Transparent
	}
	r.bg.Refresh()
	h := float64(theme.GlassHighlight())
	var hi, sh color.NRGBA // transparent unless the pane is glass
	if glass && h > 0 {
		// Neutral, as Settings' rim is (the owner's review, 2026-11-30): white light on the top
		// and left edges, black shade on the others, both faint; never the theme's hue.
		hi = alpha(color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, 0.12*h)
		sh = alpha(color.NRGBA{A: 0xff}, 0.20*h)
		if t.Polarity == theme.Light {
			hi = alpha(color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, 0.70*h)
			sh = alpha(color.NRGBA{A: 0xff}, 0.08*h)
		}
	}
	for i, e := range r.edges {
		e.FillColor = hi
		if i >= 2 {
			e.FillColor = sh
		}
		e.Refresh()
	}
	if r.s.Content != nil {
		r.s.Content.Refresh()
	}
}

func (r *surfaceRenderer) Layout(sz fyne.Size) {
	r.bg.Resize(sz)
	r.edges[0].Move(fyne.NewPos(0, 0))
	r.edges[0].Resize(fyne.NewSize(sz.Width, 1))
	r.edges[1].Move(fyne.NewPos(0, 0))
	r.edges[1].Resize(fyne.NewSize(1, sz.Height))
	r.edges[2].Move(fyne.NewPos(0, sz.Height-1))
	r.edges[2].Resize(fyne.NewSize(sz.Width, 1))
	r.edges[3].Move(fyne.NewPos(sz.Width-1, 0))
	r.edges[3].Resize(fyne.NewSize(1, sz.Height))
	if r.s.Content != nil {
		r.s.Content.Resize(sz)
	}
}

func (r *surfaceRenderer) MinSize() fyne.Size {
	if r.s.Content == nil {
		return fyne.Size{}
	}
	return r.s.Content.MinSize()
}

func (r *surfaceRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.bg}
	if r.s.Content != nil {
		objs = append(objs, r.s.Content)
	}
	return append(objs, r.edges[0], r.edges[1], r.edges[2], r.edges[3])
}

func (r *surfaceRenderer) Destroy() {}

// Rule is a 1 px hairline divider.
type Rule struct {
	widget.BaseWidget
	Vertical bool
	Strong   bool
}

// NewRule returns a horizontal or vertical hairline.
func NewRule(vertical bool) *Rule {
	r := &Rule{Vertical: vertical}
	r.ExtendBaseWidget(r)
	return r
}

func (r *Rule) CreateRenderer() fyne.WidgetRenderer {
	rr := &ruleRenderer{r: r, line: canvas.NewRectangle(nil)}
	rr.Refresh()
	return rr
}

type ruleRenderer struct {
	r    *Rule
	line *canvas.Rectangle
}

func (rr *ruleRenderer) Refresh() {
	t := theme.Current()
	rr.line.FillColor = t.Border.Hairline
	if rr.r.Strong {
		rr.line.FillColor = t.Border.Strong
	}
	rr.line.Refresh()
}

func (rr *ruleRenderer) Layout(s fyne.Size) { rr.line.Resize(s) }

func (rr *ruleRenderer) MinSize() fyne.Size {
	if rr.r.Vertical {
		return fyne.NewSize(1, 0)
	}
	return fyne.NewSize(0, 1)
}

func (rr *ruleRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{rr.line} }
func (rr *ruleRenderer) Destroy()                     {}

func alpha(c color.NRGBA, a float64) color.NRGBA {
	c.A = uint8(a*255 + 0.5)
	return c
}
