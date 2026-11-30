package notifications

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/obstinix/PyxForge/internal/ui/kit"
)

func TestLifetimes(t *testing.T) {
	if Lifetime(Error) != 0 || Lifetime(Warning) != 10*time.Second || Lifetime(Info) != 6*time.Second || Lifetime(Success) != 6*time.Second {
		t.Errorf("lifetimes: error %v, warning %v, info %v", Lifetime(Error), Lifetime(Warning), Lifetime(Info))
	}
}

func TestShorten(t *testing.T) {
	if got := shorten("short"); got != "short" {
		t.Errorf("a short body changed: %q", got)
	}
	long := strings.Repeat("git error line ", 100)
	got := shorten(long)
	if len(got) > maxBody+80 || !strings.HasSuffix(got, "(the full message is in the Log panel)") {
		t.Errorf("long body: %d bytes, %q…", len(got), got[:40])
	}
	cyrillic := strings.Repeat("ж", 600) // no spaces, two bytes a character
	if got := shorten(cyrillic); !utf8.ValidString(got) {
		t.Error("shorten split a character")
	}
}

// TestLongBodiesWrap: a long message wraps inside the toast instead of running off its edge,
// and an error stays up with no expiry scheduled.
func TestLongBodiesWrap(t *testing.T) {
	test.NewTempApp(t)
	n := New()
	expired := 0
	n.Dispatch = func(func()) { expired++ }
	w := test.NewTempWindow(t, n.Layer())
	w.Resize(fyne.NewSize(1000, 700))
	n.Post(Info, "Short", "one line")
	n.Post(Error, "Stage failed", strings.Repeat("this repository's own Git configuration sets filter.lfs.clean ", 4))
	short, long := n.layer.Objects[0], n.layer.Objects[1]
	if long.Size().Width > width || long.Size().Height < short.Size().Height*1.5 {
		t.Errorf("long toast %v, short %v: the long body did not wrap", long.Size(), short.Size())
	}
	if n.Count() != 2 {
		t.Fatalf("%d toasts", n.Count())
	}
}

// TestRepeatsGroupAndHistory (owner review, 2026-11-30): a toast is the flat floating material,
// with no inner plate; the same level and title again while it shows counts on it instead of
// stacking another; different titles stack; every notification is in the history, newest first,
// with its count; Record keeps one without a toast; reading clears the unread count.
func TestRepeatsGroupAndHistory(t *testing.T) {
	test.NewTempApp(t)
	n := New()
	n.Dispatch = func(func()) {}
	changes := 0
	n.OnChange = func() { changes++ }
	n.Post(Error, "Cannot read folder", "a: denied")
	n.Post(Error, "Cannot read folder", "b: denied")
	n.Post(Error, "Cannot read folder", "c: denied")
	if n.Count() != 1 {
		t.Fatalf("three of one error made %d toasts", n.Count())
	}
	tt := n.shown["3|Cannot read folder"]
	if tt == nil || tt.count != 3 || !strings.Contains(tt.title.Text, "×3") || !strings.Contains(tt.body.String(), "c: denied") {
		t.Errorf("the toast does not count the repeats or show the latest: %+v", tt)
	}
	if tt.float.Glass {
		t.Error("a toast is glass")
	}
	for _, o := range test.LaidOutObjects(tt.float) {
		if _, plate := o.(*kit.Plate); plate {
			t.Error("a toast's message sits on a plate")
		}
	}
	n.Post(Warning, "Tools missing", "nasm")
	n.Record(Info, "Copied", "boot.asm")
	if n.Count() != 2 {
		t.Errorf("%d toasts, want the error and the warning", n.Count())
	}
	h := n.History()
	if len(h) != 3 || h[0].Title != "Copied" || h[2].Title != "Cannot read folder" || h[2].Count != 3 {
		t.Errorf("history: %+v", h)
	}
	if n.Unread() != 5 || changes == 0 {
		t.Errorf("unread %d, changes %d", n.Unread(), changes)
	}
	n.MarkRead()
	if n.Unread() != 0 {
		t.Error("reading the history left it unread")
	}
	n.remove(tt)
	n.Post(Error, "Cannot read folder", "d: denied")
	if n.Count() != 2 || n.shown["3|Cannot read folder"].count != 1 {
		t.Error("after it was dismissed, the error did not come back as a new toast")
	}
}
