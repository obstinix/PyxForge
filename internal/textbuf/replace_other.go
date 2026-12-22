//go:build !windows

package textbuf

import "os"

// replaceFile puts tmp in path's place; its mode was set to the old file's already.
func replaceFile(tmp, path string, _ bool) error { return os.Rename(tmp, path) }
