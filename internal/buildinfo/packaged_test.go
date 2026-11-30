package buildinfo

import "testing"

// TestNotPackaged: a test binary, run from the build cache, has no package identity, so the
// copy's own update check stays on. (The packaged answer is checked by registering the MSIX
// layout, tools/msixpkg.)
func TestNotPackaged(t *testing.T) {
	if Packaged() {
		t.Error("a test binary reports a package identity")
	}
}
