package asciiart

import (
	"image"
	"image/color"
	"math"
	"strings"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"github.com/obstinix/PyxForge/internal/ui/brand"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// turnTime is how long the block takes to turn once.
const turnTime = 1500 * time.Millisecond

// Block is the logo's block made of characters: each side in its own colour, printed with a
// text, the way the website prints it with PyxForge's source. Turn turns it once, a click does
// the same.
type Block struct {
	widget.BaseWidget
	// Side is the block's room, in units.
	Side fyne.Size
	// Dispatch runs work on the UI thread; nil means fyne.Do.
	Dispatch func(func())
	// Moves says whether it may turn: not with motion reduced. Nil means it may.
	Moves func() bool

	// OnShown turns it once when it is first shown.
	OnShown bool

	text    string
	turning atomic.Bool
	raster  *canvas.Raster
	print   *blockPrint // as it is shown
}

// NewBlock is the block in a room w by h units, printed with text in capitals, which have more ink.
func NewBlock(w, h float32, text string) *Block {
	b := &Block{Side: fyne.NewSize(w, h), text: strings.ToUpper(strings.Join(strings.Fields(text), ""))}
	b.raster = canvas.NewRaster(b.draw)
	b.raster.ScaleMode = canvas.ImageScalePixels
	b.ExtendBaseWidget(b)
	return b
}

var (
	_ fyne.Tappable      = (*Block)(nil)
	_ desktop.Cursorable = (*Block)(nil)
)

// AccessibilityLabel names it for a screen reader.
func (b *Block) AccessibilityLabel() string { return "PyxForge's logo" }

// Tapped turns the block.
func (b *Block) Tapped(*fyne.PointEvent) { b.Turn() }

// Cursor shows that it can be clicked.
func (b *Block) Cursor() desktop.Cursor { return desktop.PointerCursor }

// CreateRenderer implements fyne.Widget.
func (b *Block) CreateRenderer() fyne.WidgetRenderer { return &blockRenderer{b: b} }

type blockRenderer struct{ b *Block }

func (r *blockRenderer) Layout(s fyne.Size) {
	r.b.raster.Resize(r.b.Side)
	r.b.raster.Move(fyne.NewPos((s.Width-r.b.Side.Width)/2, (s.Height-r.b.Side.Height)/2))
}
func (r *blockRenderer) MinSize() fyne.Size { return r.b.Side }
func (r *blockRenderer) Refresh() {
	r.b.print = nil // the theme may have changed
	r.b.raster.Refresh()
}
func (r *blockRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.b.raster} }
func (r *blockRenderer) Destroy()                     {}

// draw is what the raster shows: the block as it stands, or the last picture of it turning.
func (b *Block) draw(w, h int) image.Image {
	if w < 1 || h < 1 {
		return image.NewRGBA(image.Rect(0, 0, 1, 1))
	}
	if b.print == nil || b.print.front.Rect.Dx() != w || b.print.front.Rect.Dy() != h {
		b.print = newBlockPrint(w, h, float64(w)/float64(b.Side.Width), b.text, theme.Current())
		b.print.turn(brand.LogoYaw)
		b.print.swap()
		if b.OnShown {
			b.OnShown = false
			b.Turn()
		}
	}
	return b.print.front
}

// Turn turns the block once about its upright axis, on a worker, at most thirty pictures a second.
// It does nothing while the block is turning or may not move.
func (b *Block) Turn() {
	if b.print == nil || b.Moves != nil && !b.Moves() || !b.turning.CompareAndSwap(false, true) {
		return
	}
	dispatch := b.Dispatch
	if dispatch == nil {
		dispatch = fyne.Do
	}
	p := b.print
	go func() {
		defer b.turning.Store(false)
		for began := time.Now(); ; {
			at := time.Now()
			f := min(float64(at.Sub(began))/float64(turnTime), 1)
			changed := p.turn(brand.LogoYaw + 2*math.Pi*smooth(0, 1, f))
			goOn := make(chan bool, 1)
			dispatch(func() {
				if b.print != p { // resized, or another theme: that one stands already
					goOn <- false
					return
				}
				if changed {
					p.swap()
					b.raster.Refresh()
				}
				goOn <- b.Visible() && f < 1
			})
			if !<-goOn {
				return
			}
			time.Sleep(frameTime - time.Since(at))
		}
	}()
}

// blockPrint is the block printed at one size. front is on view, back is printed on.
type blockPrint struct {
	cols, rows  int
	letters     *letters
	text        []uint8 // the character each cell has when a side fills it
	inks        [4]color.NRGBA
	front, back *image.RGBA
	now         []blockCell // what is printed on back
	shown       []blockCell // and on front
}

// blockCell is a cell: a character, by its place in all, and the side it belongs to, 0 for none.
type blockCell struct {
	char   uint8
	side   brand.Side
	inside bool // in shadow
}

func newBlockPrint(w, h int, scale float64, text string, t theme.Tokens) *blockPrint {
	cw, ch := max(3, int(math.Round(float64(SmallCellW)*scale))), max(5, int(math.Round(float64(SmallCellH)*scale)))
	p := &blockPrint{cols: w / cw, rows: h / ch, letters: lettersOf(cw, ch)}
	r := image.Rect(0, 0, w, h)
	p.front, p.back = image.NewRGBA(r), image.NewRGBA(r)
	n := p.cols * p.rows
	p.now, p.shown, p.text = make([]blockCell, n), make([]blockCell, n), make([]uint8, n)
	if text == "" {
		text = "#"
	}
	for i := range p.text {
		p.text[i] = place(text[i%len(text)])
	}
	top := t.Accent.Primary
	top.A = 0x7a // the top is in shadow
	p.inks = [4]color.NRGBA{brand.SideP: t.Text.Primary, brand.SideF: t.Accent.Primary, brand.SideTop: top}
	return p
}

// place is where a character is in all; one that is not there is printed as a full one.
func place(c byte) uint8 {
	if i := strings.IndexByte(typed, c); i >= 0 {
		return uint8(len(all) + i)
	}
	return uint8(strings.IndexByte(all, '#'))
}

// turn prints the block as it is seen turned by yaw on the back, cell by cell where it changed,
// and says whether anything did.
func (p *blockPrint) turn(yaw float64) bool {
	const down, across = 6, 4 // points looked at in a cell: two for each sixth of it, each way
	gw, gh := p.cols*across, p.rows*down
	// The logo is 16 units wide and 14.5 high; turned it is a little wider. It stands in the middle.
	cw, ch := float64(p.letters.w), float64(p.letters.h)
	unit := min(float64(p.cols)*cw/17.2, float64(p.rows)*ch/15.4)
	faces := brand.Faces(yaw, nil)
	seen := brand.Seen(faces, gw, gh,
		brand.Point{X: unit * across / cw, Y: unit * down / ch}, brand.Point{X: float64(gw) / 2, Y: float64(gh)/2 + 0.75*unit*down/ch})
	copy(p.back.Pix, p.front.Pix)
	changed := false
	for row := range p.rows {
		for col := range p.cols {
			var by [4]int
			var c six
			in := 0
			for y := range down {
				for x := range across {
					n := seen[(row*down+y)*gw+col*across+x]
					if n == 0 {
						by[0]++
						continue
					}
					f := &faces[n-1]
					by[f.Side]++
					c[y*3/down+x*2/across*3] += 6.0 / (down * across)
					if f.Inside {
						in++
					}
				}
			}
			i := row*p.cols + col
			var m blockCell
			if by[0] < down*across*4/5 {
				m.side, m.inside = brand.SideP, in*2 > down*across-by[0]
				for s := brand.SideF; s <= brand.SideTop; s++ {
					if by[s] > by[m.side] {
						m.side = s
					}
				}
				if m.char = p.text[i]; by[0] > down*across/6 { // an edge: the character shaped like what is there
					m.char, _ = choose(c, 0.5)
				}
			}
			p.now[i] = m
			if m == p.shown[i] {
				continue
			}
			changed = true
			x, y := col*p.letters.w, row*p.letters.h
			clearRect(p.back, image.Rect(x, y, x+p.letters.w, y+p.letters.h))
			if m.side != 0 {
				ink := p.inks[m.side]
				if m.inside {
					ink.A = uint8(int(ink.A) * 2 / 5)
				}
				p.letters.print(p.back, x, y, m.char, ink)
			}
		}
	}
	return changed
}

// swap puts what was printed on view.
func (p *blockPrint) swap() {
	p.front, p.back = p.back, p.front
	p.now, p.shown = p.shown, p.now
}
