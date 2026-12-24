package asciiart

import (
	"image"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// Piece is a small still picture of the compass, for a place where there is nothing else to show: a
// round one, with nothing around it.
type Piece struct {
	widget.BaseWidget
	Side float32
}

const (
	// pieceRest is a piece's strength beside the ink's: it is quieter than a page.
	pieceRest = 0.9
	// The compass's bezel is this far from its middle, as a share of the picture's height.
	bezel = 0.4
)

// NewPiece is a piece side units wide and high.
func NewPiece(side float32) *Piece {
	p := &Piece{Side: side}
	p.ExtendBaseWidget(p)
	return p
}

// MinSize is the piece's own size.
func (p *Piece) MinSize() fyne.Size { return fyne.NewSquareSize(p.Side) }

// CreateRenderer implements fyne.Widget.
func (p *Piece) CreateRenderer() fyne.WidgetRenderer {
	r := &pieceRenderer{p: p}
	r.raster = canvas.NewRaster(r.draw)
	r.raster.ScaleMode = canvas.ImageScalePixels
	return r
}

type pieceRenderer struct {
	p      *Piece
	raster *canvas.Raster
	page   *Page
}

func (r *pieceRenderer) Layout(s fyne.Size) {
	r.raster.Resize(fyne.NewSquareSize(r.p.Side))
	r.raster.Move(fyne.NewPos((s.Width-r.p.Side)/2, (s.Height-r.p.Side)/2))
}

func (r *pieceRenderer) MinSize() fyne.Size           { return r.p.MinSize() }
func (r *pieceRenderer) Refresh()                     { r.raster.Refresh() }
func (r *pieceRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.raster} }
func (r *pieceRenderer) Destroy()                     {}

// draw prints the piece at the size it is shown at.
func (r *pieceRenderer) draw(w, h int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, max(w, 1), max(h, 1)))
	if r.page == nil || r.page.W != w || r.page.H != h {
		sc := float64(w) / float64(max(r.p.Side, 1))
		cw, ch := max(3, int(math.Round(float64(SmallCellW)*sc))), max(5, int(math.Round(float64(SmallCellH)*sc)))
		r.page = NewCompass(w, h, cw, ch, View{X: 0.5, Y: 0.5, Tall: 0.5 / bezel, Fade: func(x, y float64) float64 {
			return 1 - smooth(0.92, 1, 2*math.Hypot(x-0.5, y-0.5))
		}})
	}
	t := theme.Current()
	ink := InkFor(t, t.Surface.Base, t.Surface.Raised, t.Surface.Sunken)
	ink.Rest *= pieceRest
	r.page.Draw(img, 0, 0, ink)
	return img
}
