package shell

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"

	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// pyxDialog is PyxForge's dialog: the floating material over a scrim, a header row
// like a panel's (the title, a close button) over a hairline, the body on a plate, and the
// buttons right-aligned beneath. It replaces Fyne's dialog frame, whose centred title and
// buttons matched nothing else, and keeps the methods of Fyne's dialog.Dialog, so the code that
// shows dialogs, and Esc and Enter (modal.go), are unchanged.
type pyxDialog struct {
	win      fyne.Window
	layer    *fyne.Container // scrim, then the float
	float    *kit.Float
	title    *kit.Text
	close    *kit.IconButton
	foot     *fyne.Container
	footRow  fyne.CanvasObject
	want     fyne.Size // set by Resize: the dialog's size, within the window
	onClosed func()
	cancel   func() // what the close button does: Hide, or the wrapper's own Hide
	shown    bool
}

var _ dialog.Dialog = (*pyxDialog)(nil)

// dialogMinW is a dialog's least width: wrapped text in it reads as a paragraph, not a column.
const dialogMinW = 420

func newPyxDialog(title string, content fyne.CanvasObject, win fyne.Window) *pyxDialog {
	d := &pyxDialog{win: win}
	d.title = kit.NewText(title, kit.Strong, kit.Primary)
	d.title.TextSize = theme.TextLarge
	d.cancel = d.Hide
	d.close = kit.NewIconButton(icons.X, "Close", func() { d.cancel() })
	d.close.Side = theme.IconButtonSmall
	head := container.New(layout.NewCustomPaddedLayout(0, 0, theme.Space2, theme.Space2), // with the row's own, as the body
		kit.Row(44, container.NewHBox(d.title, layout.NewSpacer(), d.close)))
	body := container.New(layout.NewCustomPaddedLayout(theme.Space4, theme.Space4, theme.Space4, theme.Space4), content)
	d.foot = container.NewHBox(layout.NewSpacer())
	d.footRow = container.New(layout.NewCustomPaddedLayout(0, theme.Space4, theme.Space4, theme.Space4), d.foot)
	d.footRow.Hide()
	plate := kit.NewPlate(body)
	plate.Inset = theme.Space2 // clear of the dialog's rounded corners and its rim
	d.float = kit.NewGlassFloat(container.NewBorder(container.NewVBox(head, kit.NewRule(false)), d.footRow, nil, nil, plate))
	d.float.Padding = 0
	d.layer = container.New(&dialogLayout{d: d}, newScrim(func() {}), d.float)
	return d
}

// Show puts the dialog over the window.
func (d *pyxDialog) Show() {
	if d.shown {
		return
	}
	d.shown = true
	d.float.Refract(d.win.Canvas())
	d.win.Canvas().Overlays().Add(d.layer)
	d.float.Opened()
}

// Hide takes the dialog away and tells OnClosed.
func (d *pyxDialog) Hide() {
	if !d.shown {
		return
	}
	d.shown = false
	d.win.Canvas().Overlays().Remove(d.layer)
	if d.onClosed != nil {
		d.onClosed()
	}
}

// Dismiss is Hide.
func (d *pyxDialog) Dismiss() { d.Hide() }

// SetOnClosed adds what runs when the dialog closes, however it closes. As in Fyne, a second
// call adds to the first rather than replacing it: present (modal.go) sets one after the
// dialog's owner may have.
func (d *pyxDialog) SetOnClosed(f func()) {
	before := d.onClosed
	d.onClosed = func() {
		f()
		if before != nil {
			before()
		}
	}
}

// SetDismissText does nothing: a pyxDialog's buttons are the caller's (SetButtons).
func (d *pyxDialog) SetDismissText(string) {}

// SetButtons puts buttons at the foot, right-aligned, the default action last.
func (d *pyxDialog) SetButtons(buttons []fyne.CanvasObject) {
	d.foot.Objects = append([]fyne.CanvasObject{layout.NewSpacer()}, buttons...)
	d.foot.Refresh()
	d.footRow.Show()
	d.layer.Refresh()
}

// SetCloseable shows or hides the header's close button: hidden while work that cannot be
// stopped is under way.
func (d *pyxDialog) SetCloseable(on bool) {
	if on {
		d.close.Show()
	} else {
		d.close.Hide()
	}
}

// Resize asks for a size; the window's edges still bound it.
func (d *pyxDialog) Resize(s fyne.Size) {
	d.want = s
	d.layer.Refresh()
}

// MinSize is the dialog's smallest size.
func (d *pyxDialog) MinSize() fyne.Size {
	m := d.float.MinSize()
	return fyne.NewSize(max(m.Width, dialogMinW), m.Height)
}

// Refresh redraws the dialog.
func (d *pyxDialog) Refresh() { d.layer.Refresh() }

// dialogLayout covers the window with the scrim and centres the dialog: as wide as its content
// needs, dialogMinW at least, or what Resize asked; as tall as its content then needs; never
// past the window less a margin.
type dialogLayout struct{ d *pyxDialog }

func (l *dialogLayout) Layout(objs []fyne.CanvasObject, s fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(s)
	f := objs[1]
	margin := float32(theme.Space6)
	maxW, maxH := max(s.Width-2*margin, 0), max(s.Height-2*margin, 0)
	w := min(max(f.MinSize().Width, dialogMinW, l.d.want.Width), maxW)
	f.Resize(fyne.NewSize(w, f.MinSize().Height)) // wrapped text finds its height at this width
	h := min(max(f.MinSize().Height, l.d.want.Height), maxH)
	f.Resize(fyne.NewSize(w, h))
	f.Move(fyne.NewPos((s.Width-w)/2, (s.Height-h)/2))
}

func (l *dialogLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, 0) }
