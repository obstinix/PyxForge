//go:build !windows

package shell

// SharpenIcon is Windows': elsewhere the desktop entry's icon is shown.
func (s *Shell) SharpenIcon() {}
