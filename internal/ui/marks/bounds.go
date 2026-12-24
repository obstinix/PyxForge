package marks

import "golang.org/x/image/math/fixed"

// bounds is a path's left edge and its foot.
type bounds struct{ x0, y1 float64 }

func (b *bounds) add(ps ...fixed.Point26_6) {
	for _, p := range ps {
		b.x0, b.y1 = min(b.x0, float64(p.X)/64), max(b.y1, float64(p.Y)/64)
	}
}

// Start implements rasterx.Adder, as the rest do. A curve's control points count: they lie close.
func (b *bounds) Start(a fixed.Point26_6)            { b.add(a) }
func (b *bounds) Line(p fixed.Point26_6)             { b.add(p) }
func (b *bounds) QuadBezier(p, q fixed.Point26_6)    { b.add(p, q) }
func (b *bounds) CubeBezier(p, q, r fixed.Point26_6) { b.add(p, q, r) }
func (b *bounds) Stop(bool)                          {}
