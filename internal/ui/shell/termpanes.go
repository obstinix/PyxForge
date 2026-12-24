package shell

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"github.com/obstinix/PyxForge/internal/term"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
	"github.com/obstinix/PyxForge/internal/ui/termview"
)

// termPane is one of the panel's (at most two) side-by-side views and the session it shows.
type termPane struct {
	h       *terminalHost
	view    *termview.View
	session *termSession
	strip   *paneStrip // the line above the view, or nil
	box     *fyne.Container
}

// addPane makes a pane with its own view.
func (t *terminalHost) addPane() *termPane {
	s := t.s
	p := &termPane{h: t, view: termview.New()}
	v := p.view
	v.SetTextSize(s.textSize(prefTerminalTextSize))
	s.applyTermLook(v)
	v.ShellTakes = s.takesFromTerminal
	v.OnShortcut = func(sc fyne.Shortcut) { s.runChord(sc) }
	v.Dispatch = s.dispatch
	v.OnFocus = func(on bool) {
		if on {
			t.activate(p)
			s.activate(regionPanel)
		}
	}
	v.Input = func(b []byte) {
		if p.session != nil {
			p.session.write(b)
		}
	}
	v.OnResize = func(cols, rows int) {
		switch {
		case p.session == nil:
		case p.session.t != nil:
			p.session.t.Resize(cols, rows)
		default: // a serial or GDB console: its screen takes the pane's size
			p.session.screen.Resize(cols, rows)
		}
	}
	v.ResolveLink = s.resolveTerminalLink
	v.OnOpenLink = func(path string, line, col int) { s.openAt(path, max(line-1, 0), max(col-1, 0)) }
	v.OnSendToProblems = func(b term.Block, out string) { s.sendBlockToProblems(b, out) }
	p.box = container.New(&paneLayout{p: p}, v)
	t.panes = append(t.panes, p)
	if len(t.panes) == 1 {
		t.view = v
	}
	return p
}

// activate makes a pane the one keys and the rail act on.
func (t *terminalHost) activate(p *termPane) {
	i := slices.Index(t.panes, p)
	if i < 0 || i == t.active && t.view == p.view {
		return
	}
	t.active, t.view, t.current = i, p.view, p.session
	t.markPanes()
	t.rail.refresh()
}

// markPanes marks the active pane of two.
func (t *terminalHost) markPanes() {
	for i, p := range t.panes {
		if p.strip != nil {
			p.strip.setActive(len(t.panes) > 1 && i == t.active, t.s.active == regionPanel)
		}
	}
}

func (t *terminalHost) pane() *termPane { return t.panes[t.active] }

// splitRight shows a second pane to the right of the first: the given session, another one
// no pane shows, or a new shell. There are at most two.
func (t *terminalHost) splitRight(ts *termSession) {
	if len(t.panes) >= 2 {
		t.s.Notify(notifications.Info, "The terminal is split already", "It shows two sessions at most; close one first.")
		return
	}
	if len(t.sessions) == 0 {
		t.newSession()
	}
	p := t.addPane()
	t.active, t.view = len(t.panes)-1, p.view
	switch {
	case ts != nil && ts != t.panes[0].session:
		t.showSession(ts)
	case t.unshown() != nil:
		t.showSession(t.unshown())
	default:
		t.newSession()
	}
	if p.session == nil { // the shell did not start
		t.closePane(1)
	}
	t.sync()
}

// closePane removes the second pane; its session keeps running, listed in the rail.
func (t *terminalHost) closePane(i int) {
	if i <= 0 || i >= len(t.panes) {
		return
	}
	t.panes = slices.Delete(t.panes, i, i+1)
	t.active = min(t.active, len(t.panes)-1)
	t.view, t.current = t.pane().view, t.pane().session
	t.sync()
}

// unsplit closes the second pane.
func (t *terminalHost) unsplit() { t.closePane(1) }

// dragSplit moves the line between the two panes.
func (t *terminalHost) dragSplit(dx float32) {
	if w := t.body.Size().Width; w > 0 {
		t.split = min(max(t.split+dx/w, 0.2), 0.8)
		t.body.Refresh()
	}
}

// Layouts

// terminalLayout puts the rail on the right: 180 px, or 40 px of icons when the panel is
// narrower than 700 px.
type terminalLayout struct{ t *terminalHost }

const (
	railWide, railNarrow = 180, 40
	railBreakpoint       = 700
)

func (l *terminalLayout) Layout(objs []fyne.CanvasObject, s fyne.Size) {
	w := float32(railWide)
	narrow := s.Width < railBreakpoint
	if narrow {
		w = railNarrow
	}
	l.t.rail.setNarrow(narrow)
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(fyne.NewSize(s.Width-w-1, s.Height))
	objs[1].Move(fyne.NewPos(s.Width-w-1, 0))
	objs[1].Resize(fyne.NewSize(1, s.Height))
	objs[2].Move(fyne.NewPos(s.Width-w, 0))
	objs[2].Resize(fyne.NewSize(w, s.Height))
}

func (l *terminalLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(railNarrow+120, max(objs[0].MinSize().Height, objs[2].MinSize().Height))
}

// splitLayout puts two panes side by side with a sash between them, and gives their strips one
// height, so that their text starts on the same line.
type splitLayout struct{ t *terminalHost }

func (l *splitLayout) Layout(objs []fyne.CanvasObject, s fyne.Size) {
	left := float32(int(s.Width * l.t.split))
	widths := []float32{left, s.Width - left - 1}
	least := float32(0)
	for i, p := range l.t.panes {
		if p.strip != nil {
			p.strip.least = 0
			least = max(least, p.strip.heightAt(widths[i]))
		}
	}
	for i, p := range l.t.panes {
		if p.strip != nil {
			p.strip.least = least
		}
		objs[i].Move(fyne.NewPos(float32(i)*(left+1), 0))
		objs[i].Resize(fyne.NewSize(widths[i], s.Height))
		p.box.Layout.Layout(p.box.Objects, p.box.Size()) // the size may be the same, and the strip's height not
	}
	objs[2].Move(fyne.NewPos(left-sashHalfWidth, 0))
	objs[2].Resize(fyne.NewSize(kit.SashGrip, s.Height))
}

func (l *splitLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	a, b := objs[0].MinSize(), objs[1].MinSize()
	return fyne.NewSize(a.Width+b.Width+1, max(a.Height, b.Height))
}

// paneLayout lays out a pane: its strip, if any, and the view under it.
type paneLayout struct{ p *termPane }

func (l *paneLayout) Layout(_ []fyne.CanvasObject, s fyne.Size) {
	y := float32(0)
	if st := l.p.strip; st != nil {
		y = st.heightAt(s.Width)
		st.box.Move(fyne.NewPos(0, 0))
		st.box.Resize(fyne.NewSize(s.Width, y))
	}
	l.p.view.Move(fyne.NewPos(0, y))
	l.p.view.Resize(fyne.NewSize(s.Width, max(s.Height-y, 0)))
}

func (l *paneLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	ms := l.p.view.MinSize()
	if st := l.p.strip; st != nil {
		m := st.box.MinSize()
		ms = fyne.NewSize(max(ms.Width, m.Width), ms.Height+m.Height)
	}
	return ms
}
