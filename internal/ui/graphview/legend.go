package graphview

import (
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// legend says which group each colour stands for, at the graph's lower left: the groups with nodes
// on view, largest first.
type legend struct {
	v   *View
	box *fyne.Container
}

// legendRows is how many groups are named; the rest are counted together.
const legendRows = 8

func newLegend(v *View) *legend {
	return &legend{v: v, box: container.New(layout.NewCustomPaddedVBoxLayout(theme.Space1))}
}

func (l *legend) show() {
	v := l.v
	l.box.RemoveAll()
	if v.g == nil {
		return
	}
	count := make([]int, len(v.names))
	other := 0
	for i, on := range v.vis {
		switch gi := v.group[i]; {
		case !on:
		case gi < 0:
			other++
		default:
			count[gi]++
		}
	}
	rows := 0
	for gi, n := range count {
		switch {
		case n == 0:
		case rows == legendRows:
			other += n
		default:
			rows++
			l.row(v.cols.group(gi), v.names[gi], n)
		}
	}
	if rows > 0 && other > 0 {
		l.row(v.cols.Other, "other", other)
	}
	if rows < 2 && other == 0 {
		l.box.RemoveAll() // one colour needs no legend
	}
	l.box.Refresh()
}

func (l *legend) row(c interface{ RGBA() (r, g, b, a uint32) }, name string, n int) {
	dot := canvas.NewCircle(c)
	t := canvas.NewText(name, l.v.cols.Label)
	t.TextSize = theme.TextSmall
	k := kit.NewText(strconv.Itoa(n), kit.Label, kit.Tertiary)
	l.box.Add(container.New(layout.NewCustomPaddedHBoxLayout(theme.Space2),
		container.NewCenter(container.NewGridWrap(fyne.NewSize(8, 8), dot)), t, k))
}
