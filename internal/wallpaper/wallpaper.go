// Package wallpaper finds the picture on the user's desktop, for the glass behind PyxForge's
// docked panels: Windows 11's Mica shows the wallpaper through a window's surfaces the same way.
// It reads where the system says the picture is and nothing else.
package wallpaper

import (
	"os"
	"strings"
)

// Path is the desktop picture's file, or "" when there is none or it cannot be found.
func Path() string {
	p := strings.TrimSpace(path())
	if p == "" {
		return ""
	}
	if fi, err := os.Stat(p); err != nil || fi.IsDir() {
		return ""
	}
	return p
}
