package shell

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
)

// TestFamilyFlow: the cards fill the width in even columns; a family that fits beside the one before
// it stands there, one that does not begins a row, and none overlap at any width.
func TestFamilyFlow(t *testing.T) {
	l := &familyFlow{groups: []flowGroup{{true, 7}, {true, 3}, {true, 2}, {true, 1}, {true, 1}}, least: 100, height: 50}
	var o []fyne.CanvasObject
	for range 14 + 5 {
		o = append(o, canvas.NewRectangle(nil))
	}
	for _, w := range []float32{90, 100, 330, 532, 700, 1100} {
		l.Layout(o, fyne.NewSize(w, 1000))
		h := l.MinSize(o).Height
		end := float32(0)
		for i, a := range o {
			p, s := a.Position(), a.Size()
			end = max(end, p.X+s.Width)
			if p.X < 0 || p.X+s.Width > w+0.5 && w >= 100 || p.Y+s.Height > h+0.5 {
				t.Errorf("%v wide: object %d is at %v, %v of %v high", w, i, p, s, h)
			}
			for j, b := range o[:i] {
				q, r := b.Position(), b.Size()
				if p.X+0.5 < q.X+r.Width && q.X+0.5 < p.X+s.Width && p.Y+0.5 < q.Y+r.Height && q.Y+0.5 < p.Y+s.Height {
					t.Errorf("%v wide: objects %d and %d overlap", w, j, i)
				}
			}
		}
		if end < w-0.5 {
			t.Errorf("%v wide: the rows end at %v", w, end)
		}
	}
	asked := 0
	l.relayout = func() { asked++ }
	l.Layout(o, fyne.NewSize(1100, 1000))
	l.Layout(o, fyne.NewSize(1101, 1000))
	if asked != 0 {
		t.Error("the page is laid out again though no row was added")
	}
	l.Layout(o, fyne.NewSize(330, 1000))
	if asked != 1 {
		t.Errorf("more rows, and the page was asked to lay out again %d times", asked)
	}
	l.Layout(o, fyne.NewSize(532, 1000)) // five columns: 5+2, then 3+2, then 1+1
	first := func(group int) fyne.Position {
		i := 0
		for _, g := range l.groups[:group] {
			i += 1 + g.cards
		}
		return o[i].Position()
	}
	if first(1).Y == first(0).Y || first(2).Y != first(1).Y || first(3).Y == first(2).Y || first(4).Y != first(3).Y {
		t.Errorf("the families begin at %v %v %v %v %v", first(0), first(1), first(2), first(3), first(4))
	}
}
