package shell

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/obstinix/PyxForge/internal/ui/kit"
)

// sashSplit places two parts of a dock panel side by side with the workbench's own sash between
// them: a hairline to drag, where Fyne's split draws a thick bar with a handle. A double click
// gives the parts their first widths back.
type sashSplit struct {
	at, first float32 // the left part's share of the width
	width     float32 // as last laid out
}

// newSashSplit returns a and b beside each other, a with this share of the width.
func newSashSplit(share float32, a, b fyne.CanvasObject) *fyne.Container {
	l := &sashSplit{at: share, first: share}
	var box *fyne.Container
	sash := kit.NewSash(true, func(dx float32) { l.drag(dx, a, b); box.Refresh() })
	sash.OnReset = func() { l.at = l.first; box.Refresh() }
	box = container.New(l, a, b, sash)
	return box
}

// drag moves the sash by dx, leaving each part its least width.
func (l *sashSplit) drag(dx float32, a, b fyne.CanvasObject) {
	if l.width <= 0 {
		return
	}
	l.at = l.left(l.at*l.width+dx, a, b) / l.width
}

// left is the left part's width when w is asked for.
func (l *sashSplit) left(w float32, a, b fyne.CanvasObject) float32 {
	return max(min(w, l.width-1-b.MinSize().Width), a.MinSize().Width)
}

func (l *sashSplit) Layout(objs []fyne.CanvasObject, s fyne.Size) {
	a, b, sash := objs[0], objs[1], objs[2]
	l.width = s.Width
	w := l.left(float32(int(s.Width*l.at)), a, b)
	a.Move(fyne.NewPos(0, 0))
	a.Resize(fyne.NewSize(w, s.Height))
	b.Move(fyne.NewPos(w+1, 0))
	b.Resize(fyne.NewSize(max(s.Width-w-1, 0), s.Height))
	sash.Move(fyne.NewPos(w-sashHalfWidth, 0))
	sash.Resize(fyne.NewSize(kit.SashGrip, s.Height))
}

func (l *sashSplit) MinSize(objs []fyne.CanvasObject) fyne.Size {
	a, b := objs[0].MinSize(), objs[1].MinSize()
	return fyne.NewSize(a.Width+b.Width+1, max(a.Height, b.Height))
}
