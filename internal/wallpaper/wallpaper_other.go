//go:build !windows

package wallpaper

import (
	"context"
	"net/url"
	"os/exec"
	"strings"
	"time"
)

// path asks GNOME (and desktops that keep its settings) for the picture: the dark variant
// first, as GNOME shows it with a dark style, then the light one. Other desktops have none.
func path() string {
	for _, key := range []string{"picture-uri-dark", "picture-uri"} {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		out, err := exec.CommandContext(ctx, "gsettings", "get", "org.gnome.desktop.background", key).Output()
		cancel()
		if err != nil {
			continue
		}
		if p := fromURI(string(out)); p != "" {
			return p
		}
	}
	return ""
}

// fromURI reads gsettings' quoted file:// URI.
func fromURI(v string) string {
	v = strings.Trim(strings.TrimSpace(v), `'"`)
	u, err := url.Parse(v)
	if err != nil || u.Scheme != "file" {
		return ""
	}
	return u.Path
}
