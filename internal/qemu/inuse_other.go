//go:build !windows

package qemu

// openElsewhere is Windows' question: elsewhere QEMU locks its images, and qemu-img check says so.
func openElsewhere(string) bool { return false }
