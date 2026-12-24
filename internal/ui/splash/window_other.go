//go:build !windows

package splash

import "github.com/obstinix/PyxForge/internal/ui/theme"

// ownWindow is Windows' (window_windows.go); elsewhere the toolkit's window is used.
func ownWindow(theme.Tokens, Options) screen { return nil }
