//go:build !windows

package buildinfo

// packaged is false off Windows: MSIX packages are Windows only.
func packaged() bool { return false }
