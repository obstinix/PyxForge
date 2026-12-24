package termview

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"github.com/mattn/go-runewidth"

	"github.com/obstinix/PyxForge/internal/term"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
	"github.com/obstinix/PyxForge/internal/vt"
)

// At the right of a command stands how it ended and how long it took. While the pointer is on the
// command, what can be done with it stands before that: the bar. Both go where nothing is written,
// so that they hide no output.
//
// The view draws the bar and takes its clicks itself. Buttons of its own would take the pointer
// from the view, and the bar, which follows the pointer, would be gone as soon as one was reached.

// blockBar is the bar of the command under the pointer.
type blockBar struct {
	actions []barAction
	block   term.Block // the command it is of
	shown   bool
	pos     fyne.Position
	size    fyne.Size
	hover   int // the action under the pointer, or -1
	pressed int // the action the mouse button went down on, or -1
}

// barAction is a button of the bar.
type barAction struct {
	icon  icons.Name
	label string
	run   func(term.Block)
	place *canvas.Rectangle // where it is, and its wash under the pointer
}

const (
	barH    float32 = 22 // the bar, and the side of its buttons
	barIcon float32 = 14
	glyphW  float32 = 10 // the check or the cross of a status
)

func (v *View) newBar() blockBar {
	act := func(icon icons.Name, label string, run func(term.Block)) barAction {
		return barAction{icon: icon, label: label, run: run, place: canvas.NewRectangle(nil)}
	}
	return blockBar{hover: -1, pressed: -1, actions: []barAction{
		act(icons.Copy, "Copy command", v.CopyCommand),
		act(icons.FileText, "Copy output", v.CopyOutput),
		act(icons.Refresh, "Rerun", v.Rerun),
		act(icons.ChevronDown, "Collapse", v.ToggleCollapse),
		act(icons.TriangleAlert, "Send to Problems", func(b term.Block) {
			if v.OnSendToProblems != nil {
				v.OnSendToProblems(b, term.OutputText(v.screen, b))
			}
		}),
	}}
}

// statusText is how a command ended and how long it took, and the glyph for it: a check, a cross,
// or none when the shell gave no status.
func statusText(b term.Block) (string, icons.Name) {
	switch {
	case b.Running:
		return "running", icons.Circle
	case b.Exit == 0:
		return FormatDuration(b.Duration()), icons.Check
	case b.Exit > 0:
		return term.ExitWords(b.Exit) + " · " + FormatDuration(b.Duration()), icons.X
	}
	return FormatDuration(b.Duration()), ""
}

// statusW is a status's width with the space around it.
func statusW(b term.Block) float32 {
	label, glyph := statusText(b)
	w := fyne.MeasureText(label, theme.TextSmall, fyne.TextStyle{}).Width + 2*theme.Space2
	if glyph != "" {
		w += glyphW + theme.Space1
	}
	return w
}

// drawStatus draws a status that ends at right, centred on y.
func drawStatus(t theme.Tokens, b term.Block, right, y float32) []fyne.CanvasObject {
	label, glyph := statusText(b)
	tx := canvas.NewText(label, t.Text.Secondary)
	tx.TextSize, tx.FontSource = theme.TextSmall, theme.FontUI
	ts := tx.MinSize()
	x := right - theme.Space2 - ts.Width
	tx.Move(fyne.NewPos(x, y-ts.Height/2))
	out := []fyne.CanvasObject{tx}
	if glyph != "" {
		img := canvas.NewImageFromResource(icons.Get(glyph, statusColour(t, b)))
		img.Move(fyne.NewPos(x-theme.Space1-glyphW, y-glyphW/2))
		img.Resize(fyne.NewSquareSize(glyphW))
		out = append(out, img)
	}
	return out
}

// status draws how a command ended at the right of its command, where the pointer is not. A command
// that fills its line has none: the line in the margin still says how it ended.
func (v *View) status(t theme.Tokens, d display, b term.Block, right float32) []fyne.CanvasObject {
	if b.Running || b.Exit < 0 {
		return nil
	}
	w := statusW(b)
	h := min(v.cellH-2, fyne.MeasureText("0", theme.TextSmall, fyne.TextStyle{}).Height+2)
	i := v.rowFor(d, b, right, w, h, false)
	if i < 0 {
		return nil
	}
	y := v.rowMiddle(i)
	plate := rect(t.Surface.Raised, right-w, y-h/2, w, h)
	plate.CornerRadius = theme.RadiusControl
	return append([]fyne.CanvasObject{plate}, drawStatus(t, b, right, y)...)
}

func (v *View) rowMiddle(i int) float32 { return InsetY + (float32(i)+0.5)*v.cellH }

// rowFor is the row on view with room for something w wide and h high that ends at right and belongs
// to command b, or -1: the row the command was typed on, another of its own, or, anywhere, one of its
// output or the one above it.
func (v *View) rowFor(d display, b term.Block, right, w, h float32, anywhere bool) int {
	first := -1
	var typed, prompt, output []int
	for i, r := range d.rows {
		if bi := v.blockOf(r); bi < 0 || v.blocks[bi].Seq != b.Seq {
			continue
		}
		if first < 0 {
			first = i
		}
		switch {
		case i == 0 && v.sticky == b.Seq: // the pinned command
			typed = append(typed, i)
		case r.abs >= max(b.Output[0], b.TypedLine+1):
			output = append(output, i)
		case r.abs >= b.TypedLine:
			typed = append(typed, i)
		default:
			prompt = append(prompt, i)
		}
	}
	rows := append(typed, prompt...)
	if anywhere && first >= 0 {
		rows = append(append(rows, output...), first-1)
	}
	for _, i := range rows {
		if i >= 0 && v.room(d, i, right, w, h) {
			return i
		}
	}
	return -1
}

// room reports whether nothing is written where something w wide and h high, centred on row i and
// ending at right, would be.
func (v *View) room(d display, i int, right, w, h float32) bool {
	over := max(0, int((h-v.cellH)/2/v.cellH+0.9)) // how many rows it reaches into, above and below
	for k := max(0, i-over); k <= min(i+over, len(d.rows)-1); k++ {
		r := d.rows[k]
		var end int
		switch {
		case r.summary >= 0:
			end = runewidth.StringWidth(v.summary(v.blocks[r.summary]))
		case k == 0 && v.sticky != 0: // the pinned command is drawn over it
			end = runewidth.StringWidth(v.pinned)
		default:
			end = lineEnd(r.line)
		}
		if k == d.cursorRow && d.cursorVisible {
			end = max(end, d.cursorX+1)
		}
		if Inset+float32(end)*v.cellW+theme.Space2 > right-w {
			return false
		}
	}
	return true
}

// lineEnd is the column after the last character of a line.
func lineEnd(l vt.Line) int {
	for i := len(l.Cells) - 1; i >= 0; i-- {
		if c := l.Cells[i]; c.R != 0 && c.R != ' ' || c.BG != vt.Default || c.A&vt.Inverse != 0 {
			return i + 1
		}
	}
	return 0
}

// drawBar draws the bar of the command under the pointer. Where no row has room it stands on the
// command, and what it covers can be read again when the pointer leaves.
func (v *View) drawBar(objs []fyne.CanvasObject, t theme.Tokens, d display, width float32) []fyne.CanvasObject {
	v.bar.shown = false
	b, ok := v.HoveredBlock()
	if !ok || !v.BlocksOn {
		return objs
	}
	right := width - Inset
	buttons := float32(len(v.bar.actions)) * barH
	w := buttons + 1 + statusW(b)
	if w > right-Inset { // a pane too narrow for both
		w = buttons
	}
	i := v.rowFor(d, b, right, w, barH, true)
	for k := 0; i < 0 && k < len(d.rows); k++ {
		if bi := v.blockOf(d.rows[k]); bi >= 0 && v.blocks[bi].Seq == b.Seq {
			i = k
		}
	}
	if i < 0 {
		return objs
	}
	v.bar.block, v.bar.shown = b, true
	v.bar.size = fyne.NewSize(w, barH)
	v.bar.pos = fyne.NewPos(max(right-w, 0), max(v.rowMiddle(i)-barH/2, 0))
	plate := rect(t.Surface.Overlay, v.bar.pos.X, v.bar.pos.Y, w, barH)
	plate.StrokeColor, plate.StrokeWidth, plate.CornerRadius = t.Border.Strong, 1, theme.RadiusControl
	objs = append(objs, plate)
	for k := range v.bar.actions {
		a := &v.bar.actions[k]
		icon, col := a.icon, t.Text.Secondary
		if a.icon == icons.ChevronDown && v.Collapsed(b) {
			icon = icons.ChevronRight
		}
		a.place.FillColor, a.place.CornerRadius = noColour, theme.RadiusControl
		switch k {
		case v.bar.pressed:
			a.place.FillColor, col = t.State.Pressed, t.Text.Primary
		case v.bar.hover:
			a.place.FillColor, col = t.State.Hover, t.Text.Primary
		}
		at := v.bar.pos.AddXY(float32(k)*barH, 0)
		a.place.Move(at)
		a.place.Resize(fyne.NewSquareSize(barH))
		img := canvas.NewImageFromResource(icons.Get(icon, col))
		img.Move(at.AddXY((barH-barIcon)/2, (barH-barIcon)/2))
		img.Resize(fyne.NewSquareSize(barIcon))
		objs = append(objs, a.place, img)
	}
	if w > buttons {
		objs = append(objs, rect(t.Border.Hairline, v.bar.pos.X+buttons, v.bar.pos.Y+theme.Space1, 1, barH-2*theme.Space1))
		objs = append(objs, drawStatus(t, b, right, v.bar.pos.Y+barH/2)...)
	}
	return objs
}

// onBar reports whether a point is on the bar, and which of its actions it is on, or -1.
func (v *View) onBar(p fyne.Position) (bool, int) {
	q := p.Subtract(v.bar.pos)
	if !v.bar.shown || q.X < 0 || q.Y < 0 || q.X >= v.bar.size.Width || q.Y >= v.bar.size.Height {
		return false, -1
	}
	if k := int(q.X / barH); k < len(v.bar.actions) {
		return true, k
	}
	return true, -1
}

// barLabel is an action's name: Collapse opens a command that is folded.
func (v *View) barLabel(k int) string {
	if v.bar.actions[k].icon == icons.ChevronDown && v.Collapsed(v.bar.block) {
		return "Expand"
	}
	return v.bar.actions[k].label
}

// hoverBar puts the pointer on an action of the bar, -1 for none, and shows its name.
func (v *View) hoverBar(k int) bool {
	if k == v.bar.hover {
		return false
	}
	if v.bar.hover >= 0 {
		kit.Unhover(v.bar.actions[v.bar.hover].place)
	}
	v.bar.hover = k
	if k >= 0 {
		kit.Hover(v.bar.actions[k].place, v.barLabel(k))
	}
	return true
}
