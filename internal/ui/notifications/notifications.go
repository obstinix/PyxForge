// Package notifications shows toasts in the bottom-right corner and keeps their history. They live in a layer of
// the main window content, not in a canvas overlay, so the workspace stays clickable around
// them. Information goes after a few seconds; an error stays until it is dismissed, so it can
// be read whole (PXF-DEF-006, PXF-DEF-021).
package notifications

import (
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// Level is a notification's severity.
type Level int

const (
	Info Level = iota
	Success
	Warning
	Error
)

const (
	maxVisible = 4
	width      = 360
	// maxBody is how much of a body a toast shows; the shell writes the whole of every
	// notification to its Log panel.
	maxBody = 480
)

// Lifetime is how long a toast of a level stays up; 0 means until it is dismissed.
func Lifetime(l Level) time.Duration {
	switch l {
	case Error:
		return 0
	case Warning:
		return 10 * time.Second
	}
	return 6 * time.Second
}

// shorten cuts a long body at a word boundary and says where the rest is.
func shorten(body string) string {
	if len(body) <= maxBody {
		return body
	}
	cut := strings.LastIndexAny(body[:maxBody], " \n")
	if cut < maxBody/2 {
		cut = maxBody
		for cut > 0 && !utf8.RuneStart(body[cut]) { // never split a character
			cut--
		}
	}
	return strings.TrimSpace(body[:cut]) + "… (the full message is in the Log panel)"
}

// Entry is one notification as the history keeps it: the latest body, and how many times the
// same level and title came while it was the latest.
type Entry struct {
	Level       Level
	Title, Body string
	At          time.Time
	Count       int
}

// maxHistory is how many notifications the history keeps.
const maxHistory = 100

// Center owns the toast layer and the history.
type Center struct {
	layer *fyne.Container
	// Margin keeps toasts clear of the status bar.
	Margin float32
	// Dispatch runs a toast's expiry on the UI thread; nil means fyne.Do. Tests pass their own,
	// because Fyne's test driver runs fyne.Do on the timer's goroutine.
	Dispatch func(func())
	// OnChange runs after the history changes (the status bar's count).
	OnChange func()

	history []Entry
	unread  int
	shown   map[string]*toast // the toasts showing, by level and title
}

// toast is one toast on screen.
type toast struct {
	float *kit.Float
	title *kit.Text
	body  *widget.RichText
	count int
	gen   int // bumped by a repeat, so the older expiry leaves it up
	key   string
}

// New returns an empty notification layer.
func New() *Center {
	n := &Center{Margin: theme.StatusBarHeight + theme.Space4, shown: map[string]*toast{}}
	n.layer = container.New(&stackLayout{n: n})
	return n
}

// Layer is the object to stack above the workspace.
func (n *Center) Layer() fyne.CanvasObject { return n.layer }

// Count reports how many toasts are showing.
func (n *Center) Count() int { return len(n.layer.Objects) }

// History is every notification kept, newest first.
func (n *Center) History() []Entry {
	out := make([]Entry, len(n.history))
	for i, e := range n.history {
		out[len(n.history)-1-i] = e
	}
	return out
}

// Unread is how many notifications came since the history was last read.
func (n *Center) Unread() int { return n.unread }

// MarkRead says the history has been read.
func (n *Center) MarkRead() {
	n.unread = 0
	n.changed()
}

// Clear empties the history.
func (n *Center) Clear() {
	n.history, n.unread = nil, 0
	n.changed()
}

func (n *Center) changed() {
	if n.OnChange != nil {
		n.OnChange()
	}
}

// Record keeps a notification in the history without a toast: routine information the shell
// shows in the status bar. A repeat of the latest entry (the same level and title) counts on it.
// It must be called on the UI goroutine.
func (n *Center) Record(l Level, title, body string) {
	if k := len(n.history) - 1; k >= 0 && n.history[k].Level == l && n.history[k].Title == title {
		e := &n.history[k]
		e.Body, e.At = body, time.Now()
		e.Count++
	} else {
		n.history = append(n.history, Entry{Level: l, Title: title, Body: body, At: time.Now(), Count: 1})
		if len(n.history) > maxHistory {
			n.history = n.history[len(n.history)-maxHistory:]
		}
	}
	n.unread++
	n.changed()
}

// Post records a notification and shows it as a toast. A toast of the same level and title
// already showing takes the new body and counts the repeat instead of stacking another: a
// background task that fails the same way again does not bury the window. It must be called on
// the UI goroutine (use fyne.Do from elsewhere).
func (n *Center) Post(l Level, title, body string) {
	n.Record(l, title, body)
	key := strconv.Itoa(int(l)) + "|" + title
	if t, ok := n.shown[key]; ok {
		t.count++
		t.gen++
		t.title.SetText(title + "  ×" + strconv.Itoa(t.count))
		t.body.Segments[0].(*widget.TextSegment).Text = shorten(body)
		t.body.Refresh()
		n.layer.Refresh()
		n.expire(l, t)
		return
	}
	t := &toast{count: 1, key: key}
	closeBtn := kit.NewIconButton(icons.X, "Dismiss notification", func() { n.remove(t) })
	closeBtn.Side = 24
	t.title = kit.NewText(title, kit.Strong, kit.Primary)
	// The message's rich text is inset by the theme's inner padding: the title is too, so they
	// share a left edge.
	text := container.NewVBox(container.New(layout.NewCustomPaddedLayout(0, 0, theme.Space2, 0), t.title))
	// Wrapped to the toast's width, not cut off at one line. On the toast's own opaque body: a
	// plate under it on glass showed as a dark band (owner review, 2026-11-30).
	t.body = widget.NewRichText(&widget.TextSegment{Text: shorten(body),
		Style: widget.RichTextStyle{ColorName: fynetheme.ColorNamePlaceHolder}})
	t.body.Wrapping = fyne.TextWrapWord
	if body == "" {
		t.body.Hide()
	}
	text.Add(t.body)
	icon, role := levelIcon(l)
	// A toast is the flat floating material: one opaque body, rounded with its rim and shadow.
	t.float = kit.NewFloat(container.NewBorder(nil, nil,
		container.NewVBox(kit.NewIcon(icon, role)),
		container.NewVBox(closeBtn), text))
	t.float.Padding = theme.Space3

	if len(n.layer.Objects) >= maxVisible {
		if old := n.toastOf(n.layer.Objects[0]); old != nil {
			n.remove(old)
		}
	}
	n.shown[key] = t
	n.layer.Add(t.float)
	t.float.Opened()
	n.expire(l, t)
}

// expire takes the toast down after its level's lifetime, unless a repeat came meanwhile.
func (n *Center) expire(l Level, t *toast) {
	life := Lifetime(l)
	if life == 0 {
		return // an error stays until dismissed
	}
	do := n.Dispatch
	if do == nil {
		do = fyne.Do
	}
	gen := t.gen
	time.AfterFunc(life, func() {
		do(func() {
			if t.gen == gen {
				n.remove(t)
			}
		})
	})
}

func (n *Center) toastOf(o fyne.CanvasObject) *toast {
	for _, t := range n.shown {
		if t.float == o {
			return t
		}
	}
	return nil
}

func (n *Center) remove(t *toast) {
	if n.shown[t.key] == t {
		delete(n.shown, t.key)
	}
	n.layer.Remove(t.float)
}

func levelIcon(l Level) (icons.Name, kit.Role) {
	switch l {
	case Success:
		return icons.CircleCheck, kit.Success
	case Warning:
		return icons.TriangleAlert, kit.Warning
	case Error:
		return icons.CircleX, kit.Error
	}
	return icons.Info, kit.Secondary
}

// stackLayout stacks toasts upward from the bottom-right corner, newest at the bottom.
type stackLayout struct{ n *Center }

func (l *stackLayout) Layout(objs []fyne.CanvasObject, s fyne.Size) {
	w := min(float32(width), s.Width-2*theme.Space4)
	y := s.Height - l.n.Margin
	for i := len(objs) - 1; i >= 0; i-- {
		objs[i].Resize(fyne.NewSize(w, objs[i].MinSize().Height)) // let wrapped text settle at w
		h := objs[i].MinSize().Height
		y -= h
		objs[i].Resize(fyne.NewSize(w, h))
		objs[i].Move(fyne.NewPos(s.Width-w-theme.Space4, y))
		y -= theme.Space2
	}
}

func (l *stackLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }
