package shell

import (
	"strings"
	"sync"
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// outputView is a scrolling list of output lines from a process (a build, QEMU's serial port,
// GDB). Lines may be added from any goroutine; they reach the list in batches on the UI thread
// and the list follows the end. Lines starting with "==> " are headings.
type outputView struct {
	s     *Shell
	max   int
	lines []string
	list  *logList
	frame *kit.FocusFrame

	mu      sync.Mutex
	pending []outputPiece
	queued  atomic.Bool
	open    bool // the last line has not ended: text that follows continues it

	// tee, if set, also gets every line as it reaches the list, on the UI thread: the
	// Terminal's QEMU serial and GDB sessions show the same output.
	tee func(lines ...string)
	// teeText, if set, gets text as AddText was given it, line ends and all.
	teeText func(text string)
}

// outputPiece is a whole line, or text as a program wrote it.
type outputPiece struct {
	s    string
	text bool
}

// maxOpenLine is where a line that never ends is broken.
const maxOpenLine = 4096

func newOutputView(s *Shell, maxLines int) *outputView {
	o := &outputView{s: s, max: maxLines}
	o.list = &logList{onFocus: func(on bool) {
		o.frame.SetFocused(on)
		if on {
			s.activate(regionPanel)
		}
	}}
	o.list.Length = func() int { return len(o.lines) }
	o.list.CreateItem = func() fyne.CanvasObject {
		t := kit.NewText("", kit.Mono, kit.Secondary)
		t.TextSize = theme.TextSmall
		return container.New(layout.NewCustomPaddedLayout(0, 0, theme.Space2, theme.Space2), t)
	}
	o.list.UpdateItem = func(i widget.ListItemID, c fyne.CanvasObject) {
		t := c.(*fyne.Container).Objects[0].(*kit.Text)
		line := o.lines[i]
		t.Role = kit.Secondary
		if strings.HasPrefix(line, "==> ") {
			t.Role = kit.Primary
		}
		t.SetText(line)
	}
	o.list.ExtendBaseWidget(o.list)
	o.list.HideSeparators = true // console output reads as one text, not as rows
	o.frame = kit.NewFocusFrame(o.list)
	return o
}

// Widget is the view to place in a panel.
func (o *outputView) Widget() fyne.CanvasObject { return o.frame }

// Add queues a line from any goroutine.
func (o *outputView) Add(line string) { o.queue(outputPiece{s: line}) }

// AddText queues text that need not end with a line, from any goroutine: what follows continues
// its last line.
func (o *outputView) AddText(text string) { o.queue(outputPiece{s: text, text: true}) }

func (o *outputView) queue(p outputPiece) {
	o.mu.Lock()
	o.pending = append(o.pending, p)
	o.mu.Unlock()
	if o.queued.Swap(true) {
		return
	}
	o.s.dispatch(o.Flush)
}

// Flush moves queued lines into the list, on the UI thread.
func (o *outputView) Flush() {
	o.queued.Store(false)
	o.mu.Lock()
	more := o.pending
	o.pending = nil
	o.mu.Unlock()
	if len(more) == 0 {
		return
	}
	for _, p := range more {
		if p.text {
			o.text(p.s)
		} else {
			o.whole(p.s)
		}
	}
	if over := len(o.lines) - o.max; over > 0 {
		o.lines = append(o.lines[:0], o.lines[over:]...)
	}
	o.list.Refresh()
	o.list.ScrollToBottom()
}

// AddNow appends lines on the UI thread, after anything queued.
func (o *outputView) AddNow(lines ...string) {
	o.Flush()
	o.whole(lines...)
	o.list.Refresh()
	o.list.ScrollToBottom()
}

// whole adds lines, after ending the one that is open.
func (o *outputView) whole(lines ...string) {
	if o.open {
		o.open = false
		if o.teeText != nil {
			o.teeText("\n")
		}
	}
	o.lines = append(o.lines, lines...)
	if o.tee != nil {
		o.tee(lines...)
	}
}

// text continues the last line, and starts one at each line end in it.
func (o *outputView) text(s string) {
	if o.teeText != nil {
		o.teeText(s)
	}
	for part := range strings.SplitAfterSeq(s, "\n") {
		if part == "" {
			continue
		}
		line, ended := strings.CutSuffix(part, "\n")
		if o.open {
			o.lines[len(o.lines)-1] += line
		} else {
			o.lines = append(o.lines, line)
		}
		last := &o.lines[len(o.lines)-1]
		if ended {
			*last = strings.TrimRight(*last, "\r")
		}
		o.open = !ended && len(*last) < maxOpenLine
	}
}

// retell gives the tees everything shown so far, for a session made after the first output.
func (o *outputView) retell() {
	o.Flush()
	n := len(o.lines)
	if o.open {
		n--
	}
	if o.tee != nil && n > 0 {
		o.tee(o.lines[:n]...)
	}
	if o.teeText != nil && o.open {
		o.teeText(o.lines[n])
	}
}

// Clear empties the view.
func (o *outputView) Clear() {
	o.mu.Lock()
	o.pending = nil
	o.mu.Unlock()
	o.lines, o.open = o.lines[:0], false
	o.list.Refresh()
}

// Lines returns the lines shown, for tests.
func (o *outputView) Lines() []string { return o.lines }
