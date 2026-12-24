package shell

import (
	"fyne.io/fyne/v2"

	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// familyFlow lays cards out in columns that fill the width, in groups, each under its heading. A group
// that fits in what is left of a row stands beside the one before it, so the themes that are alone in
// their family share a row. Its container holds, for each group, the heading and then the cards; a
// group without a heading has only cards.
type familyFlow struct {
	groups   []flowGroup
	least    float32 // the narrowest a card gets; cards grow to fill the row
	height   float32 // a card's
	relayout func()  // the page must be laid out again: the rows take another height at this width

	width float32 // as last laid out
}

type flowGroup struct {
	heading bool
	cards   int
}

const (
	cardGap     = theme.Space2
	cardHeading = theme.Space6
)

// place calls put with each object's place in a width, and returns the height of it all.
func (l *familyFlow) place(w float32, put func(i int, x, y, w, h float32)) float32 {
	cols := max(int((w+cardGap)/(l.least+cardGap)), 1)
	card := (w - float32(cols-1)*cardGap) / float32(cols)
	at := func(col int) float32 { return float32(col) * (card + cardGap) }
	i, col := 0, 0
	y, row := float32(0), float32(0) // where the row of groups starts, and its height
	for _, g := range l.groups {
		if col > 0 && col+g.cards > cols {
			y, col, row = y+row+theme.Space2, 0, 0
		}
		top := y
		if g.heading {
			put(i, at(col), y, float32(min(g.cards, cols))*(card+cardGap)-cardGap, cardHeading)
			i++
			top += cardHeading
		}
		for c := range g.cards {
			put(i, at(col+c%cols), top+float32(c/cols)*(l.height+cardGap), card, l.height)
			i++
		}
		lines := (g.cards + cols - 1) / cols
		row = max(row, top-y+float32(lines)*(l.height+cardGap))
		col += g.cards
	}
	return y + row - cardGap
}

func (l *familyFlow) Layout(o []fyne.CanvasObject, s fyne.Size) {
	before := l.MinSize(o).Height
	l.width = s.Width
	h := l.place(s.Width, func(i int, x, y, w, h float32) {
		o[i].Move(fyne.NewPos(x, y))
		o[i].Resize(fyne.NewSize(w, h))
	})
	if h != before && l.relayout != nil {
		l.relayout()
	}
}

func (l *familyFlow) MinSize([]fyne.CanvasObject) fyne.Size {
	w := l.width
	if w <= 0 {
		w = 4 * (l.least + cardGap) // not laid out yet; the first layout corrects it
	}
	return fyne.NewSize(l.least, l.place(w, func(int, float32, float32, float32, float32) {}))
}
