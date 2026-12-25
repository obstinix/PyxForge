// Package buildinfo reports what this PyxForge binary is: its release, the toolchain that
// built it and the source revision, for `pyxforge version` and the About dialog.
package buildinfo

import (
	"runtime"
	"runtime/debug"
	"strings"
	"time"
)

// Version is the PyxForge release this build belongs to. Release builds set it with
// -ldflags "-X github.com/obstinix/PyxForge/internal/buildinfo.Version=…" (tools/release).
var Version = "3.2.0-dev"

// Channel names the kind of pre-release a version is ("Beta", "RC"), or "" for a release and for a
// build from source.
func Channel(version string) string {
	_, pre, _ := strings.Cut(version, "-")
	switch {
	case strings.HasPrefix(pre, "alpha"):
		return "Alpha"
	case strings.HasPrefix(pre, "beta"):
		return "Beta"
	case strings.HasPrefix(pre, "rc"):
		return "RC"
	}
	return ""
}

// Friendly is this build's version as people read it.
func Friendly() string { return FriendlyOf(Version) }

// Number is this build's version without the kind of release it is: "3.2".
func Number() string {
	n, _, _ := strings.Cut(Friendly(), " ")
	return n
}

// FriendlyOf is a version as people read it: 3.2.0-beta.1 is "3.2 Beta", 3.2.0 is "3.2".
func FriendlyOf(version string) string {
	version, _, _ = strings.Cut(version, "+")
	number, pre, _ := strings.Cut(version, "-")
	number = strings.TrimSuffix(number, ".0")
	if pre == "" {
		return number
	}
	name := Channel(version)
	if name == "" { // a build from source
		return number + " Dev"
	}
	if _, n, ok := strings.Cut(pre, "."); ok && n != "1" {
		name += " " + n
	}
	return number + " " + name
}

// Info describes one build.
type Info struct {
	Version  string `json:"version"`
	Go       string `json:"go"`
	Fyne     string `json:"fyne"`
	Revision string `json:"revision,omitempty"` // VCS commit, when built from a checkout
	Modified bool   `json:"modified,omitempty"` // the checkout had uncommitted changes
	// Time is when the commit it was built from was made; zero when unknown. The update check
	// offers only releases published after it.
	Time time.Time `json:"time,omitzero"`
	OS   string    `json:"os"`
	Arch string    `json:"arch"`
	// Packaged: installed as an MSIX package, such as the Microsoft Store's (Packaged).
	Packaged bool `json:"packaged,omitempty"`
}

// Read returns the running binary's build information. Fields the Go toolchain did not
// record (a test binary has no VCS stamp) are left empty.
func Read() Info {
	info := Info{Version: Version, Go: runtime.Version(), Fyne: "unknown", OS: runtime.GOOS, Arch: runtime.GOARCH, Packaged: Packaged()}
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return info
	}
	for _, d := range bi.Deps {
		if d.Path == "fyne.io/fyne/v2" {
			info.Fyne = d.Version
			if d.Replace != nil {
				info.Fyne = d.Replace.Version
			}
		}
	}
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			info.Revision = s.Value
		case "vcs.modified":
			info.Modified = s.Value == "true"
		case "vcs.time":
			info.Time, _ = time.Parse(time.RFC3339, s.Value)
		}
	}
	return info
}

// ShortRevision is the first 12 characters of the revision, or "" when unknown.
func (i Info) ShortRevision() string {
	if len(i.Revision) > 12 {
		return i.Revision[:12]
	}
	return i.Revision
}

// Packaged reports whether this copy runs as an installed MSIX package, such as the Microsoft
// Store's. The Store installs and updates such a copy itself, so PyxForge does not offer its own
// updates there (Microsoft Store policy: apps are updated through the Store).
func Packaged() bool { return packaged() }
