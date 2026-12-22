package textbuf

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// BenchmarkLoad50MB reads a 50 MB log, the largest file opened for editing.
func BenchmarkLoad50MB(b *testing.B) {
	p := filepath.Join(b.TempDir(), "big.log")
	line := strings.Repeat("0123456789abcdef", 6) + "\n"
	if err := os.WriteFile(p, []byte(strings.Repeat(line, 50<<20/len(line))), 0o644); err != nil {
		b.Fatal(err)
	}
	b.SetBytes(50 << 20)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Load(p); err != nil {
			b.Fatal(err)
		}
	}
}
