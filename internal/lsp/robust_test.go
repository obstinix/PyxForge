package lsp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/obstinix/PyxForge/internal/proc"
)

// TestMain lets the test binary be a language server that answers initialize and then does what
// PYXFORGE_LSP_FAKE says.
func TestMain(m *testing.M) {
	if mode := os.Getenv("PYXFORGE_LSP_FAKE"); mode != "" {
		fakeServer(mode)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func fakeServer(mode string) {
	if mode == "sleep" {
		time.Sleep(time.Minute)
		return
	}
	if mode == "child" { // as npm's launchers do: the server is a child that outlives a killed parent
		c := exec.Command(os.Args[0])
		c.Env = append(os.Environ(), "PYXFORGE_LSP_FAKE=sleep")
		c.Stdout, c.Stderr = os.Stdout, os.Stderr
		if err := c.Start(); err != nil {
			return
		}
		_ = os.WriteFile(os.Getenv("PYXFORGE_LSP_PID"), []byte(strconv.Itoa(c.Process.Pid)), 0o600)
	}
	in := bufio.NewReader(os.Stdin)
	send := func(body string) { fmt.Printf("Content-Length: %d\r\n\r\n%s", len(body), body) }
	last, asked := "", 0
	for {
		n := 0
		for {
			line, err := in.ReadString('\n')
			if err != nil {
				return
			}
			if line = strings.TrimSpace(line); line == "" {
				break
			}
			n, _ = strconv.Atoi(strings.TrimPrefix(line, "Content-Length: "))
		}
		body := make([]byte, n)
		if _, err := io.ReadFull(in, body); err != nil {
			return
		}
		var msg struct {
			ID     int
			Method string
			Params struct {
				ContentChanges []struct{ Text string }
			}
		}
		_ = json.Unmarshal(body, &msg)
		switch msg.Method {
		case "initialize":
			send(fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":{"capabilities":{}}}`, msg.ID))
		case "initialized":
			switch mode {
			case "hang": // stops reading: its input pipe fills up
				time.Sleep(time.Minute)
			case "huge":
				fmt.Print("Content-Length: 99999999999\r\n\r\n")
			case "negative":
				fmt.Print("Content-Length: -5\r\n\r\n")
			case "nonsense":
				fmt.Print("Content-Length: x\r\n\r\n")
			}
		case "textDocument/didChange":
			last = msg.Params.ContentChanges[0].Text
		case "test/last": // the text the server has
			b, _ := json.Marshal(last)
			send(fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":%s}`, msg.ID, b))
		case "textDocument/hover":
			asked++
			if mode == "changing" || mode == "loading" && asked < 3 {
				send(fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"error":{"code":-32801,"message":"content modified"}}`, msg.ID))
				continue
			}
			send(fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":{"contents":"asked %d times"}}`, msg.ID, asked))
		case "shutdown":
			if mode != "child" {
				send(fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":null}`, msg.ID))
			}
		case "exit":
			return
		}
	}
}

func startFake(t *testing.T, mode string) *Client {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PYXFORGE_LSP_FAKE", mode)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	c, err := Start(ctx, t.TempDir(), []string{exe}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		c.Kill()
		<-c.Done
	})
	return c
}

// within fails the test when f takes longer than d.
func within(t *testing.T, d time.Duration, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { f(); close(done) }()
	select {
	case <-done:
	case <-time.After(d):
		t.Fatalf("%s took more than %v", what, d)
	}
}

// TestAHungServerNeverBlocksTheCaller: with a server that has stopped reading, telling it about
// edits returns at once, however large the document: the editor does it on the UI thread.
func TestAHungServerNeverBlocksTheCaller(t *testing.T) {
	c := startFake(t, "hang")
	text := strings.Repeat("a line of text\n", 1<<16) // far more than a pipe holds
	within(t, 5*time.Second, "50 changes", func() {
		for v := range 50 {
			if err := c.DidChange("file:///a.c", v, text); err != nil {
				t.Error(err)
			}
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	within(t, 5*time.Second, "a request with a deadline", func() {
		if _, err := c.Hover(ctx, "file:///a.c", Position{}); err == nil {
			t.Error("a hung server answered")
		}
	})
	for v := range 20 { // typing asks for completions between the changes
		_ = c.DidChange("file:///a.c", 50+v, text)
		ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
		_, _ = c.Completion(ctx, "file:///a.c", Position{})
		cancel()
	}
	if n := c.queued(); n > 4 {
		t.Errorf("%d messages wait for the server: superseded changes pile up", n)
	}
}

// TestChangesArriveInOrder: the server ends up with the last text, sent before the request that
// asks about it.
func TestChangesArriveInOrder(t *testing.T) {
	c := startFake(t, "ok")
	for v := range 200 {
		if err := c.DidChange("file:///a.c", v, fmt.Sprintf("text %d", v)); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := Context()
	defer cancel()
	var last string
	if err := c.Call(ctx, "test/last", nil, &last); err != nil || last != "text 199" {
		t.Errorf("the server has %q, %v", last, err)
	}
}

// TestARequestPutOffIsAskedAgain: a server still loading the project answers "content modified";
// the request is asked again until it is answered, and given up when the document changes, as
// its position is then another place.
func TestARequestPutOffIsAskedAgain(t *testing.T) {
	ctx, cancel := Context()
	defer cancel()
	c := startFake(t, "loading")
	if got, err := c.Hover(ctx, "file:///a.c", Position{}); err != nil || got != "asked 3 times" {
		t.Errorf("hover while loading: %q, %v", got, err)
	}
	c = startFake(t, "changing")
	time.AfterFunc(askAgainAfter/2, func() { _ = c.DidChange("file:///a.c", 1, "x") })
	within(t, 3*time.Second, "a request about text that has changed", func() {
		if got, err := c.Hover(ctx, "file:///a.c", Position{}); err == nil {
			t.Errorf("hover answered %q", got)
		}
	})
}

// TestBrokenServerIsGivenUp: a server whose messages cannot be framed is stopped with an error;
// a length it makes up is never allocated.
func TestBrokenServerIsGivenUp(t *testing.T) {
	for _, mode := range []string{"huge", "negative", "nonsense"} {
		t.Run(mode, func(t *testing.T) {
			c := startFake(t, mode)
			select {
			case <-c.Done:
			case <-time.After(10 * time.Second):
				t.Fatal("still running")
			}
			if err := c.Err(); err == nil || !strings.Contains(err.Error(), "Content-Length") {
				t.Errorf("stopped with %v", err)
			}
		})
	}
}

// TestShutdownEndsTheServersChildren: ending a server that ignores shutdown also ends what it
// started, and does not wait for a child that holds its output open.
func TestShutdownEndsTheServersChildren(t *testing.T) {
	pidFile := t.TempDir() + "/pid"
	t.Setenv("PYXFORGE_LSP_PID", pidFile)
	c := startFake(t, "child")
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	within(t, 15*time.Second, "Shutdown", func() { c.Shutdown(ctx) })
	data, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatal(err)
	}
	pid, _ := strconv.Atoi(string(data))
	for end := time.Now().Add(5 * time.Second); proc.Alive(pid); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			_ = proc.Terminate(pid)
			t.Fatal("the server's child outlived it")
		}
	}
}
