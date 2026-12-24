package toolchain

import (
	"path/filepath"
	"slices"
	"strings"
)

// MissingError says that a program is not installed, or nowhere PyxForge looks. What reports it can
// offer to install the program: ToolFor finds what PyxForge knows of it.
type MissingError struct {
	Program string // as it was asked for
}

func (e *MissingError) Error() string {
	msg := e.Program + " is not installed or not on PATH"
	if t, ok := ToolFor(e.Program); ok {
		if h := (Status{Tool: t}).Hint(); h != "" {
			msg += "; install: " + h
		}
	}
	return msg
}

// ToolFor is the tool a program is, by its name with or without a folder and .exe.
func ToolFor(program string) (Tool, bool) {
	base := strings.TrimSuffix(filepath.Base(program), ".exe")
	for _, t := range Tools {
		if slices.Contains(t.Candidates, base) {
			return t, true
		}
	}
	return Tool{}, false
}
