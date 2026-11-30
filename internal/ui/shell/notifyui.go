package shell

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// Notifications (owner review, 2026-11-30: too many popups). Routine information and success
// show for a moment in the status bar; warnings and errors are toasts, an error staying until
// it is dismissed. A toast repeated while it shows counts the repeat instead of stacking. Every
// notification is kept in a history behind the status bar's bell, and written whole to the Log.

// noteLife is how long a routine notification stays in the status bar.
const noteLife = 6 * time.Second

// Notify reports something to the user, as its level deserves.
func (s *Shell) Notify(l notifications.Level, title, body string) {
	s.logf("%s %s", title, body)
	if l == notifications.Info || l == notifications.Success {
		s.notes.Record(l, title, body)
		s.flashStatus(l, title)
		return
	}
	s.notes.Post(l, title, body)
}

// flashStatus shows a routine notification's title in the status bar for noteLife.
func (s *Shell) flashStatus(l notifications.Level, title string) {
	if s.statusNote == nil {
		return
	}
	icon := icons.Info
	if l == notifications.Success {
		icon = icons.CircleCheck
	}
	s.statusNote.icon.Name = icon
	s.statusNote.icon.Refresh()
	s.statusNote.SetText(title)
	s.statusNote.Show()
	s.statusNote.bar.Refresh()
	s.noteGen++
	gen := s.noteGen
	if !s.timersAllowed() {
		return // a test shell without a queue: the note stays until the next
	}
	time.AfterFunc(noteLife, func() {
		s.dispatch(func() {
			if gen == s.noteGen {
				s.statusNote.Hide()
				s.statusNote.bar.Refresh()
			}
		})
	})
}

// syncBell shows the count of unread notifications on the status bar's bell.
func (s *Shell) syncBell() {
	if s.statusBell == nil {
		return
	}
	text := ""
	if n := s.notes.Unread(); n > 0 {
		text = strconv.Itoa(n)
	}
	s.statusBell.SetText(text)
}

// showNotificationHistory opens the history above the bell: newest first, each with its level,
// how many times it came, when, and its message.
func (s *Shell) showNotificationHistory() {
	s.notes.MarkRead()
	list := container.NewVBox()
	var pop *widget.PopUp
	fill := func() {
		list.RemoveAll()
		entries := s.notes.History()
		if len(entries) == 0 {
			list.Add(placeholder(icons.Bell, "No notifications", "What PyxForge reports is kept here until it closes."))
		}
		for i, e := range entries {
			if i > 0 {
				list.Add(kit.NewRule(false))
			}
			list.Add(historyRow(e))
		}
		list.Refresh()
	}
	fill()
	clear := kit.NewButton("Clear", func() { s.notes.Clear(); fill() })
	clear.Variant = kit.ButtonGhost
	head := container.New(layout.NewCustomPaddedLayout(theme.Space2, theme.Space2, theme.Space3, theme.Space2),
		container.NewBorder(nil, nil, kit.NewText("Notifications", kit.Strong, kit.Primary), clear))
	scroll := container.NewVScroll(container.New(layout.NewCustomPaddedLayout(theme.Space1, theme.Space2, theme.Space3, theme.Space3), list))
	scroll.SetMinSize(fyne.NewSize(380, 320))
	pop = widget.NewPopUp(container.NewBorder(container.NewVBox(head, kit.NewRule(false)), nil, nil, nil, scroll), s.win.Canvas())
	size := pop.MinSize()
	c := s.win.Canvas().Size()
	at := fyne.NewPos(c.Width-size.Width-theme.Space4, c.Height-size.Height-theme.StatusBarHeight-theme.Space2)
	pop.ShowAtPosition(at)
}

func historyRow(e notifications.Entry) fyne.CanvasObject {
	name, role := icons.Info, kit.Secondary
	switch e.Level {
	case notifications.Success:
		name, role = icons.CircleCheck, kit.Success
	case notifications.Warning:
		name, role = icons.TriangleAlert, kit.Warning
	case notifications.Error:
		name, role = icons.CircleX, kit.Error
	}
	title := e.Title
	if e.Count > 1 {
		title += fmt.Sprintf("  ×%d", e.Count)
	}
	when := kit.NewText(e.At.Format("15:04"), kit.Mono, kit.Tertiary)
	when.TextSize = theme.TextSmall
	text := container.NewVBox(container.NewBorder(nil, nil, nil, when, kit.NewText(title, kit.Strong, kit.Primary)))
	if e.Body != "" {
		b := widget.NewLabel(e.Body)
		b.Wrapping = fyne.TextWrapWord
		b.Importance = widget.LowImportance
		text.Add(b)
	}
	return container.NewBorder(nil, nil, container.NewVBox(kit.NewIcon(name, role)), nil, text)
}

// fileError says why a file could not be opened in words, not the system call's: a file that is
// gone is a warning naming where it was; one PyxForge may not read, or another failure, an error.
func (s *Shell) fileError(p string, err error) {
	name := filepath.Base(p)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		s.Notify(notifications.Warning, name+" is not there", p+" was moved or deleted.")
	case errors.Is(err, fs.ErrPermission):
		s.Notify(notifications.Error, "Cannot read "+name, "PyxForge is not allowed to read "+p+".")
	default:
		s.Notify(notifications.Error, "Cannot open "+name, err.Error())
	}
}

// timersNeedQueue is set by the tests: Fyne's test driver runs fyne.Do on the goroutine that
// calls it, so a timer or worker that posts UI work would run it beside the test's own. A test
// shell then starts such background UI work only when it has a queue to post through
// (Options.Dispatch); the backdrop and the status bar's note use it.
var timersNeedQueue bool

// timersAllowed says background UI work may be started.
func (s *Shell) timersAllowed() bool { return !timersNeedQueue || s.opts.Dispatch != nil }
