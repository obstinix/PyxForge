package shell

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
	"github.com/obstinix/PyxForge/internal/buildinfo"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/update"
)

// TestCheckForUpdates drives Help > Check for Updates… against a GitHub-shaped server: with
// nothing newer it says so; with a newer release it shows the notes, downloads the installer
// (checked against the release's SHA256SUMS) and, on Windows, starts it only after asking.
func TestCheckForUpdates(t *testing.T) {
	data := t.TempDir()
	t.Setenv("LOCALAPPDATA", data)
	t.Setenv("XDG_DATA_HOME", data)
	setup := []byte("the new installer")
	sum := sha256.Sum256(setup)
	newer := false
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/repos/"):
			var rels []update.Release
			if newer {
				rel := update.Release{Tag: "v99.0.0", Notes: "Much faster builds.", Published: time.Now().Add(time.Hour), Page: srv.URL + "/page"}
				for _, n := range []string{"PyxForge-Setup-99.0.0.exe", "PyxForge-99.0.0-linux-x64.deb"} {
					rel.Assets = append(rel.Assets, update.Asset{Name: n, URL: srv.URL + "/dl/" + n, Size: int64(len(setup))})
				}
				rel.Assets = append(rel.Assets, update.Asset{Name: "SHA256SUMS.txt", URL: srv.URL + "/dl/sums"},
					update.Asset{Name: "SHA256SUMS-linux.txt", URL: srv.URL + "/dl/sums"})
				rels = append(rels, rel)
			}
			json.NewEncoder(w).Encode(rels)
		case r.URL.Path == "/dl/sums":
			for _, n := range []string{"PyxForge-Setup-99.0.0.exe", "PyxForge-99.0.0-linux-x64.deb"} {
				w.Write([]byte(hex.EncodeToString(sum[:]) + "  " + n + "\n"))
			}
		default:
			w.Write(setup)
		}
	}))
	defer srv.Close()
	old := update.API
	update.API = srv.URL
	t.Cleanup(func() { update.API = old })
	oldVersion := buildinfo.Version
	buildinfo.Version = "3.0.0"
	t.Cleanup(func() { buildinfo.Version = oldVersion })

	q := make(queue, 1024)
	s := NewWithOptions(test.NewTempApp(t), t.TempDir(), Options{Dispatch: q.post})
	noToastExpiry(s)
	t.Cleanup(s.Shutdown)
	page := func() string { return strings.Join(texts(s.updates.body), "\n") }

	s.Commands().Run("help.updates")
	q.pumpUntil(t, "the check", func() bool { return strings.Contains(page(), "No newer release") })
	s.updates.d.Hide()

	newer = true
	s.Commands().Run("help.updates")
	q.pumpUntil(t, "the update", func() bool { return strings.Contains(page(), "PyxForge 99.0.0 is available") })
	if !strings.Contains(page(), "Much faster builds.") {
		t.Errorf("the notes are not shown:\n%s", page())
	}
	b := findButton(s.updates.body, "Download (0 MB)")
	if b == nil {
		t.Fatalf("no Download button:\n%s", page())
	}
	test.Tap(b)
	q.pumpUntil(t, "the download", func() bool { return strings.Contains(page(), "checked against the release's SHA-256") })

	if runtime.GOOS != "windows" {
		if !strings.Contains(page(), "sudo apt install") {
			t.Errorf("no install instructions:\n%s", page())
		}
		return
	}
	var started string
	s.startInstaller = func(p string) error { started = p; return nil }
	test.Tap(findButton(s.updates.body, "Install and Restart"))
	if started != "" {
		t.Fatal("the installer started without asking")
	}
	tapInDialog(t, s, "Install")
	if b, err := os.ReadFile(started); err != nil || string(b) != string(setup) {
		t.Errorf("started %q (%v)", started, err)
	}
}

// TestWeeklyUpdateCheck: PyxForge asks about updates on its own only once the user turns the
// setting on, then at most once a week, and a newer release becomes a notification.
func TestWeeklyUpdateCheck(t *testing.T) {
	a := test.NewTempApp(t)
	q := make(queue, 64)
	s := NewWithOptions(a, "", Options{Dispatch: q.post})
	var asked atomic.Int32 // the check runs off the UI thread
	s.updateCheck = func(context.Context, update.Current) (update.Release, bool, error) {
		asked.Add(1)
		return update.Release{Tag: "v9.9.9"}, true, nil
	}
	s.autoCheckForUpdates()
	if asked.Load() != 0 {
		t.Fatal("checked with the setting off")
	}
	a.Preferences().SetBool(PrefUpdateCheck, true)
	s.autoCheckForUpdates()
	q.pumpUntil(t, "the notification", func() bool { return logged(s, "PyxForge 9.9.9 is available") })
	s.autoCheckForUpdates() // the same week
	for len(q) > 0 {
		(<-q)()
	}
	if n := asked.Load(); n != 1 {
		t.Errorf("asked %d times in a week", n)
	}
	a.Preferences().SetString(prefUpdateLastCheck, time.Now().Add(-8*24*time.Hour).Format(time.RFC3339))
	s.autoCheckForUpdates()
	q.pumpUntil(t, "the next week's check", func() bool { return asked.Load() == 2 })
}

// TestStoreCopyLeavesUpdatesToTheStore: a copy installed from the Microsoft Store (an MSIX
// package) neither checks GitHub nor offers an installer, by hand or weekly; it says the Store
// keeps it up to date, and the weekly switch is off limits. Store policy has apps updated only
// through the Store.
func TestStoreCopyLeavesUpdatesToTheStore(t *testing.T) {
	old := storeCopy
	t.Cleanup(func() { storeCopy = old })
	storeCopy = func() bool { return true }
	a := test.NewTempApp(t)
	q := make(queue, 64)
	s := NewWithOptions(a, "", Options{Dispatch: q.post})
	var asked atomic.Int32
	s.updateCheck = func(context.Context, update.Current) (update.Release, bool, error) {
		asked.Add(1)
		return update.Release{Tag: "v9.9.9"}, true, nil
	}
	a.Preferences().SetBool(PrefUpdateCheck, true)
	s.autoCheckForUpdates()
	s.checkForUpdates()
	for len(q) > 0 {
		(<-q)()
	}
	if asked.Load() != 0 || s.updates != nil {
		t.Errorf("a Store copy checked GitHub (%d) or opened the updater (%v)", asked.Load(), s.updates != nil)
	}
	if !logged(s, "Updates come from the Microsoft Store") {
		t.Errorf("Check for Updates did not say the Store updates it: %v", s.logLines)
	}
	s.OpenSettingsAt("general")
	var sw *kit.Switch
	for _, o := range test.LaidOutObjects(s.settingsUI.scroll.Content) {
		if k, ok := o.(*kit.Switch); ok && k.Label == "Check for updates automatically" {
			sw = k
		}
	}
	if sw == nil || !sw.Disabled() {
		t.Error("the weekly-check switch is on offer in a Store copy")
	}
}
