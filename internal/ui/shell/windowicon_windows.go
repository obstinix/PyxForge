package shell

import (
	"fyne.io/fyne/v2/driver"

	"github.com/obstinix/PyxForge/internal/ui/brand"
)

// SharpenIcon gives the shown window its icon at the sizes Windows shows it at.
func (s *Shell) SharpenIcon() {
	if w, ok := s.win.(driver.NativeWindow); ok {
		w.RunNative(func(c any) {
			if c, ok := c.(driver.WindowsWindowContext); ok && c.HWND != 0 {
				brand.SetWindowIcon(c.HWND)
			}
		})
	}
}
