package wallpaper

import (
	"os"
	"testing"
)

// TestPath: what Path returns is a file that is there, or nothing.
func TestPath(t *testing.T) {
	p := Path()
	if p == "" {
		return
	}
	if fi, err := os.Stat(p); err != nil || fi.IsDir() {
		t.Errorf("Path gave %q, which is not a file: %v", p, err)
	}
}
