//go:build windows

package pty

import (
	"os"
	"testing"
	"time"
)

// TestOutputEndsWhenTheConsoleLingers: once the program has exited, a read on a console output
// pipe that nothing will ever close (an older ConPTY that keeps the console alive, as a Windows
// runner's did) still ends, and the Terminal tab sees the end.
func TestOutputEndsWhenTheConsoleLingers(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close() // the console's side stays open throughout, as the lingering console's did
	done := make(chan error, 1)
	go func() {
		buf := make([]byte, 64)
		_, err := r.Read(buf)
		done <- err
	}()
	select {
	case err := <-done:
		t.Fatalf("the read ended before the pipe was closed: %v", err)
	case <-time.After(200 * time.Millisecond):
	}
	endOutputAfter(r, 100*time.Millisecond)
	select {
	case err := <-done:
		if err == nil {
			t.Error("the read ended without an error")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the read is still waiting 10 s after the output was ended")
	}
}
