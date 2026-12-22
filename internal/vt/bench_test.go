package vt

import (
	"strings"
	"testing"
)

// flood is about a megabyte of program output: plain lines as cat prints them, or lines as a
// compiler colours them, with an erase and a colour change or two in each.
func flood(coloured bool) []byte {
	line := strings.Repeat("0123456789abcdef", 6) + "\r\n"
	if coloured {
		line = "\x1b[1msrc/kernel/main.c:\x1b[32m42\x1b[0m:\x1b[38;5;203m7\x1b[0m: \x1b[38;2;120;180;240mnote\x1b[0m: in expansion of macro\x1b[K\r\n"
	}
	return []byte(strings.Repeat(line, 1<<20/len(line)))
}

func benchmarkWrite(b *testing.B, out []byte) {
	s := New(200, 50)
	for range 12 { // a full history: the pace of a long flood, not of its first lines
		s.Write(out)
	}
	b.SetBytes(int64(len(out)))
	b.ReportAllocs()
	for b.Loop() {
		s.Write(out)
	}
}

func BenchmarkWritePlain(b *testing.B)    { benchmarkWrite(b, flood(false)) }
func BenchmarkWriteColoured(b *testing.B) { benchmarkWrite(b, flood(true)) }

// BenchmarkView is what the terminal view asks for once a frame.
func BenchmarkView(b *testing.B) {
	s := New(200, 50)
	s.Write(flood(true))
	b.ReportAllocs()
	for b.Loop() {
		s.View(0)
	}
}
