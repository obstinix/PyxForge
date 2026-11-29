package kit

import (
	"hash/fnv"
	"image"
	"image/color"
	"math"
	"math/rand/v2"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// Facet is an empty state's illustration (Phase 9): a low-poly medallion, a hexagon cut into
// eighteen flat-shaded facets lit from the top left in the theme's own tones, one facet leaning
// toward the accent, with the panel's icon in the middle. The facets are laid out from the icon's
// name, so each kind of empty state has its own stone, and drawn the same way as the backdrop
// behind the glass (internal/ui/ambience): no gradients, no glow.
type Facet struct {
	widget.BaseWidget
	Name    icons.Name
	Side    float32 // the medallion's width; 0 means FacetSide
	Leading float32 // set: the medallion sits this far from the leading edge instead of centred
}

// FacetSide is an empty state's medallion width; the hero on the empty editor is twice that.
const FacetSide float32 = 64

// NewFacet returns the medallion for an icon.
func NewFacet(n icons.Name) *Facet {
	f := &Facet{Name: n}
	f.ExtendBaseWidget(f)
	return f
}

func (f *Facet) side() float32 {
	if f.Side > 0 {
		return f.Side
	}
	return FacetSide
}

// MinSize is the medallion's box: a pointy-top hexagon is 2/√3 as tall as it is wide.
func (f *Facet) MinSize() fyne.Size {
	s := f.side()
	return fyne.NewSize(s+f.Leading, float32(math.Ceil(float64(s)*2/math.Sqrt(3))))
}

func (f *Facet) CreateRenderer() fyne.WidgetRenderer {
	r := &facetRenderer{f: f, icon: NewIcon(f.Name, Secondary)}
	r.raster = canvas.NewRaster(r.draw)
	r.Refresh()
	return r
}

type facetRenderer struct {
	f      *Facet
	raster *canvas.Raster
	icon   *Icon
}

func (r *facetRenderer) Layout(s fyne.Size) {
	m := fyne.NewSize(r.f.side(), r.f.MinSize().Height) // the stone itself
	at := fyne.NewPos((s.Width-m.Width)/2, (s.Height-m.Height)/2)
	if r.f.Leading > 0 {
		at.X = r.f.Leading
	}
	r.raster.Move(at)
	r.raster.Resize(m)
	d := max(theme.IconSizeLarge, r.f.side()/3)
	r.icon.IconSize = d
	r.icon.Move(at.AddXY((m.Width-d)/2, (m.Height-d)/2))
	r.icon.Resize(fyne.NewSquareSize(d))
}

func (r *facetRenderer) MinSize() fyne.Size { return r.f.MinSize() }

func (r *facetRenderer) Refresh() {
	r.icon.Name = r.f.Name
	r.icon.Refresh()
	r.raster.Refresh()
}

func (r *facetRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.raster, r.icon}
}
func (r *facetRenderer) Destroy() {}

// draw renders the medallion at w×h device pixels, three samples a side per pixel so its edges
// are smooth.
func (r *facetRenderer) draw(w, h int) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	if w < 4 || h < 4 {
		return img
	}
	tris := FacetTriangles(string(r.f.Name), float64(w), float64(h))
	t := theme.Current()
	cols := make([]color.NRGBA, len(tris))
	for i, tr := range tris {
		cols[i] = facetColour(t, tr.Light, tr.Accent)
	}
	const ss = 3
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var rr, gg, bb, aa float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					px, py := float64(x)+(float64(sx)+0.5)/ss, float64(y)+(float64(sy)+0.5)/ss
					for i, tr := range tris {
						if tr.contains(px, py) {
							c := cols[i]
							rr, gg, bb, aa = rr+float64(c.R), gg+float64(c.G), bb+float64(c.B), aa+1
							break
						}
					}
				}
			}
			if aa == 0 {
				continue
			}
			n := float64(ss * ss)
			// Premultiplied by coverage: the edge pixels fade out instead of stepping.
			img.SetNRGBA(x, y, color.NRGBA{R: uint8(rr / aa), G: uint8(gg / aa), B: uint8(bb / aa), A: uint8(255 * aa / n)})
		}
	}
	return img
}

// facetColour moves the theme's raised surface toward its text by the facet's light: lit facets
// lighter on a dark theme, shaded ones darker on a light one, never so far that the icon on them
// loses contrast; the accent's facet leans toward the accent a little.
func facetColour(t theme.Tokens, light float64, accent bool) color.NRGBA {
	base, ink := t.Surface.Raised, t.Text.Primary
	f := 0.02 + 0.30*light
	if theme.Luminance(base) > 0.5 {
		f = 0.02 + 0.22*(1-light)
	}
	c := blend(base, ink, f)
	// The icon in the middle, a graphic, keeps 3:1 (with a margin) on whatever facet it covers:
	// a theme whose surfaces are already light gets a quieter stone.
	for f > 0 && theme.Contrast(t.Text.Secondary, c) < 3.2 {
		f -= 0.01
		c = blend(base, ink, max(f, 0))
	}
	if accent {
		c = blend(c, t.Accent.Primary, 0.28)
	}
	return c
}

func blend(a, b color.NRGBA, f float64) color.NRGBA {
	m := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*f)) }
	return color.NRGBA{R: m(a.R, b.R), G: m(a.G, b.G), B: m(a.B, b.B), A: 0xff}
}

// FacetTriangle is one facet: its corners, how lit it is (0 to 1) and whether it carries the
// accent.
type FacetTriangle struct {
	P      [3][2]float64
	Light  float64
	Accent bool
}

func (t FacetTriangle) contains(x, y float64) bool {
	s := func(a, b [2]float64) float64 { return (b[0]-a[0])*(y-a[1]) - (b[1]-a[1])*(x-a[0]) }
	d1, d2, d3 := s(t.P[0], t.P[1]), s(t.P[1], t.P[2]), s(t.P[2], t.P[0])
	return !((d1 < 0 || d2 < 0 || d3 < 0) && (d1 > 0 || d2 > 0 || d3 > 0))
}

// FacetTriangles lays out a medallion in a w×h box: a pointy-top hexagon, a ring of six points
// inside it and an apex, jittered by a seed from name, as a low pyramid; each facet is lit by
// its slope toward the top left.
func FacetTriangles(name string, w, h float64) []FacetTriangle {
	hs := fnv.New64a()
	hs.Write([]byte(name))
	rng := rand.New(rand.NewPCG(hs.Sum64(), 0x51ed2701))
	cx, cy := w/2, h/2
	R := min(w/2, h/2) * 0.98
	type pt struct{ x, y, z float64 }
	ring := func(r, z, jitter float64, turn float64) []pt {
		out := make([]pt, 6)
		for i := range out {
			a := -math.Pi/2 + float64(i)*math.Pi/3 + turn
			rr := r * (1 + (rng.Float64()-0.5)*jitter)
			out[i] = pt{cx + math.Cos(a)*rr, cy + math.Sin(a)*rr, z}
		}
		return out
	}
	outer := ring(R, 0, 0.0, 0)
	inner := ring(R*0.56, 0.55, 0.22, (rng.Float64()-0.5)*0.5)
	apex := pt{cx + (rng.Float64()-0.5)*R*0.18, cy + (rng.Float64()-0.5)*R*0.18, 1}
	lx, ly, lz := -0.55, -0.7, 0.9 // the light: from the top left, above
	ln := math.Sqrt(lx*lx + ly*ly + lz*lz)
	lit := func(a, b, c pt) float64 {
		ux, uy, uz := b.x-a.x, b.y-a.y, (b.z-a.z)*R*1.3
		vx, vy, vz := c.x-a.x, c.y-a.y, (c.z-a.z)*R*1.3
		nx, ny, nz := uy*vz-uz*vy, uz*vx-ux*vz, ux*vy-uy*vx
		if nz < 0 {
			nx, ny, nz = -nx, -ny, -nz
		}
		n := math.Sqrt(nx*nx + ny*ny + nz*nz)
		if n == 0 {
			return 0.5
		}
		return min(max((nx*lx+ny*ly+nz*lz)/(n*ln), 0), 1)
	}
	var out []FacetTriangle
	add := func(a, b, c pt) {
		out = append(out, FacetTriangle{P: [3][2]float64{{a.x, a.y}, {b.x, b.y}, {c.x, c.y}}, Light: lit(a, b, c)})
	}
	for i := range 6 {
		j := (i + 1) % 6
		add(apex, inner[i], inner[j])
		add(inner[i], outer[i], outer[j])
		add(inner[i], outer[j], inner[j])
	}
	// The accent goes to the most lit facet of the inner ring's outside band.
	best := -1.0
	at := 0
	for i := 1; i < len(out); i += 3 {
		if out[i].Light > best {
			best, at = out[i].Light, i
		}
	}
	out[at].Accent = true
	return out
}
