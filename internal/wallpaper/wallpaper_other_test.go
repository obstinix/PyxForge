//go:build !windows

package wallpaper

import "testing"

// TestFromURI reads gsettings' quoted file URIs and refuses others.
func TestFromURI(t *testing.T) {
	for in, want := range map[string]string{
		"'file:///usr/share/backgrounds/warty-final-ubuntu.png'\n": "/usr/share/backgrounds/warty-final-ubuntu.png",
		"'file:///home/a/My%20Pictures/sky.jpg'":                   "/home/a/My Pictures/sky.jpg",
		"'https://example.com/a.png'":                              "",
		"''":                                                       "",
	} {
		if got := fromURI(in); got != want {
			t.Errorf("fromURI(%q) = %q, want %q", in, got, want)
		}
	}
}
