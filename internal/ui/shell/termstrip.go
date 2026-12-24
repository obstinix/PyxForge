package shell

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/termview"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// termHeadH is the height of the line above a pane and of the session list's header, so that the
// rules under them make one line.
const termHeadH = theme.TabBarHeight

// paneStrip is the line above a pane. With two panes each has one, which names its session, and the
// active pane's is underlined as an active tab is. With one pane there is a strip only when there
// is something to say: the session ended or is read only, or its shell has no command blocks.
//
// It starts and ends where the pane's text does. What it says wraps when it is long, and goes on a
// line of its own when there is no room beside the name.
type paneStrip struct {
	box    *fyne.Container // what is on the window
	icon   *kit.Icon
	title  *kit.Text        // the session's name; "" with one pane
	note   *widget.RichText // what there is to say, or nil
	brief  bool             // the note says nothing its tool does not: left out when there is no room
	words  *kit.Text        // names the tool, left out when there is no room; or nil
	tools  []fyne.CanvasObject
	rule   *canvas.Rectangle
	mark   *canvas.Rectangle
	active bool
	accent bool    // the terminal is where the keyboard is
	least  float32 // as high as the strip beside it
}

func newPaneStrip(icon icons.Name, title string) *paneStrip {
	p := &paneStrip{icon: kit.NewIcon(icon, kit.Secondary), title: kit.NewText(title, kit.Body, kit.Secondary),
		rule: canvas.NewRectangle(nil), mark: canvas.NewRectangle(nil)}
	p.title.Fit = true
	return p
}

// say sets the strip's words.
func (p *paneStrip) say(text string, r kit.Role) *paneStrip {
	p.note = kit.NewParagraph(text, r)
	return p
}

// object is the strip, once it has everything it shows.
func (p *paneStrip) object() *fyne.Container {
	objs := []fyne.CanvasObject{p.rule, p.mark, p.icon, p.title}
	if p.note != nil {
		objs = append(objs, p.note)
	}
	if p.words != nil {
		objs = append(objs, p.words)
	}
	p.box = &fyne.Container{Layout: p, Objects: append(objs, p.tools...)}
	p.paint()
	return p.box
}

// setActive marks the strip of the pane that keys go to.
func (p *paneStrip) setActive(active, accent bool) {
	if p.active == active && p.accent == accent {
		return
	}
	p.active, p.accent = active, accent
	p.paint()
	p.box.Refresh()
}

func (p *paneStrip) paint() {
	t := theme.Current()
	p.rule.FillColor = t.Border.Hairline
	p.mark.FillColor, p.mark.Hidden = t.Text.Primary, !p.active
	p.title.Role = kit.Secondary
	switch {
	case p.active && p.accent:
		p.mark.FillColor, p.title.Role = t.Accent.Primary, kit.Accent
	case p.active:
		p.title.Role = kit.Primary
	}
	if p.icon.Role != kit.Warning {
		p.icon.Role = p.title.Role
	}
}

// textPad is the space Fyne's text widgets keep around their words.
const textPad = theme.Space2

// place lays the strip out in a width and returns its height, without its rule.
func (p *paneStrip) place(w float32) float32 {
	const gap = theme.Space2
	mid := func(o fyne.CanvasObject, x, width float32) {
		h := o.MinSize().Height
		o.Move(fyne.NewPos(x, (termHeadH-h)/2))
		o.Resize(fyne.NewSize(width, h))
	}
	left, right := termview.Inset, w-termview.Inset
	mid(p.icon, left, theme.IconSize)
	left += theme.IconSize + gap

	x := right
	for i := len(p.tools) - 1; i >= 0; i-- {
		tw := p.tools[i].MinSize().Width
		x -= tw
		mid(p.tools[i], x, tw)
		x -= theme.Space1
	}
	if len(p.tools) > 0 {
		right = x + theme.Space1 - gap
	}
	title := float32(0)
	if p.title.Text != "" {
		title = p.title.Width() + gap
	}
	one := float32(0) // the note on one line
	if p.note != nil {
		p.note.Wrapping = fyne.TextWrapOff
		one = p.note.MinSize().Width - 2*textPad
		p.note.Wrapping = fyne.TextWrapWord
	}
	if p.words != nil {
		ww := p.words.MinSize().Width
		room := title + ww + gap
		if p.brief {
			room += one
		}
		if p.words.Hidden = left+room > right; !p.words.Hidden {
			mid(p.words, right-ww, ww)
			right -= ww + gap
		}
	}
	title = min(title, right-left)
	mid(p.title, left, max(title-gap, 0)+1)
	if p.note == nil {
		return termHeadH
	}
	const line = theme.Space4 // about a line of the note's text
	free := right - left - title
	p.note.Hidden = p.brief && one > free
	if p.note.Hidden {
		return termHeadH
	}
	nx, ny, nw := left+title, float32(0), free
	if one > free && free < 200 && title > 0 { // under the name, over the whole width
		nx, ny, nw = left, termHeadH-theme.Space1, w-termview.Inset-left
	}
	p.note.Move(fyne.NewPos(nx-textPad, ny))
	p.note.Resize(fyne.NewSize(max(nw, line)+2*textPad+1, p.note.Size().Height))
	h := p.note.MinSize().Height
	p.note.Resize(fyne.NewSize(p.note.Size().Width, h))
	if ny > 0 {
		p.note.Move(fyne.NewPos(nx-textPad, ny-textPad))
		return ny - textPad + h
	}
	if h <= termHeadH+line/2 { // one line: in the middle, as the name is
		p.note.Move(fyne.NewPos(nx-textPad, (termHeadH-h)/2))
		return termHeadH
	}
	return h
}

func (p *paneStrip) Layout(_ []fyne.CanvasObject, s fyne.Size) {
	p.place(s.Width)
	p.rule.Move(fyne.NewPos(0, s.Height-1))
	p.rule.Resize(fyne.NewSize(s.Width, 1))
	p.mark.Move(fyne.NewPos(0, s.Height-1-2))
	p.mark.Resize(fyne.NewSize(p.title.Position().X+p.title.Size().Width+termview.Inset, 2))
}

// heightAt is how high the strip is in a width.
func (p *paneStrip) heightAt(w float32) float32 { return max(p.place(w)+1, p.least) }

func (p *paneStrip) MinSize([]fyne.CanvasObject) fyne.Size {
	w := 2*termview.Inset + theme.IconSize
	for _, o := range p.tools {
		w += o.MinSize().Width + theme.Space1
	}
	h := termHeadH + 1
	if p.box != nil && p.box.Size().Width > 0 {
		h = p.heightAt(p.box.Size().Width)
	}
	return fyne.NewSize(w, h)
}

// stripFor is the strip a pane needs for what it shows, or nil.
func (t *terminalHost) stripFor(ts *termSession) *paneStrip {
	if ts == nil {
		return nil
	}
	title := ""
	if len(t.panes) > 1 {
		title = t.sessionTitle(ts)
	}
	switch {
	case ts.done: // the output stays, under a line saying how it ended
		why, failed := ts.ending()
		if rest, ok := strings.CutPrefix(why, ts.who()+" "); ok && title != "" { // the title names it
			why = strings.ToUpper(rest[:1]) + rest[1:]
		}
		return endedStrip(t.sessionIcon(ts), title, why+".", failed, func() { t.restartSession(ts) })
	case ts.kind == kindSerial || ts.kind == kindGDB:
		return t.inputStrip(title, ts)
	case ts.plainShell && !t.s.noBlocksNoted:
		return t.noBlocksStrip(title, ts)
	case title != "":
		return newPaneStrip(t.sessionIcon(ts), title)
	}
	return nil
}

// endedStrip says how a session ended, with Restart.
func endedStrip(icon icons.Name, title, text string, failed bool, restart func()) *paneStrip {
	p := newPaneStrip(icon, title).say(text, kit.Secondary)
	if failed && title == "" {
		p.icon = kit.NewIcon(icons.TriangleAlert, kit.Warning)
	}
	b := kit.NewButton("Restart", restart)
	b.Compact = true
	p.tools = []fyne.CanvasObject{b}
	return p
}

// inputStrip is for a serial or GDB session: read only, or sending what is typed.
func (t *terminalHost) inputStrip(title string, ts *termSession) *paneStrip {
	p := newPaneStrip(ts.kind.icon(), title)
	p.brief = true
	if ts.sendInput {
		p.say("Sends what you type", kit.Tertiary)
	} else {
		p.say("Read only", kit.Tertiary)
	}
	sw := kit.NewSwitch(ts.sendInput, func(on bool) {
		ts.sendInput = on
		t.sync()
		t.focus()
	})
	sw.Label = "Send input"
	p.words = kit.NewText("Send input", kit.Body, kit.Secondary)
	p.tools = []fyne.CanvasObject{sw}
	return p
}

// noBlocksStrip says why a session of cmd.exe or WSL has no command blocks.
func (t *terminalHost) noBlocksStrip(title string, ts *termSession) *paneStrip {
	why := "Command blocks need PowerShell, bash, zsh or fish."
	if sh := ts.shell; sh != nil && sh.Kind() == "wsl" || sh == nil && t.s.terminalShell().Kind() == "wsl" {
		why = "Command blocks do not work in a WSL shell."
	}
	p := newPaneStrip(icons.Info, title).say(why, kit.Secondary)
	if title != "" {
		p.icon.Name = icons.Terminal
	}
	open := kit.NewButton("Terminal settings", func() { t.s.openSettingsAt("terminal") })
	open.Variant, open.Compact = kit.ButtonGhost, true
	dismiss := headerButton(icons.X, "Dismiss", func() { t.s.noBlocksNoted = true; t.sync() })
	p.tools = []fyne.CanvasObject{open, dismiss}
	return p
}
