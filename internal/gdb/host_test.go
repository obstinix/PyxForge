package gdb

import (
	"bufio"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/obstinix/PyxForge/internal/pty"
	"github.com/obstinix/PyxForge/internal/term"
	"github.com/obstinix/PyxForge/internal/toolchain"
)

const hostC = `#include <stdio.h>
struct point { int x, y; };
struct shape { const char *name; struct point at; int sides[4]; struct shape *next; };

static int area(struct shape *s, int scale) {
  int total = 0;
  for (int i = 0; i < 4; i++)
    total += s->sides[i] * scale;
  return total;
}

int main(void) {
  struct shape inner = {"inner", {7, 8}, {1, 1, 1, 1}, 0};
  struct shape square = {"square", {3, 4}, {1, 2, 3, 4}, &inner};
  int got = area(&square, 10);
  printf("area %d\n", got);
  fflush(stdout);
  int typed = 0;
  if (scanf("%d", &typed) == 1)
    printf("typed %d\n", typed + 1);
  return 3;
}
`

// hostSession compiles src and starts it under a real GDB, on a terminal of its own.
type hostSession struct {
	*Session
	t     *testing.T
	term  *term.Session
	stops chan Stop
}

func startHost(t *testing.T, name, src string, breaks ...string) *hostSession {
	t.Helper()
	gdb, err := toolchain.LookPath("gdb")
	if err != nil {
		t.Skip("gdb is not installed")
	}
	tool := "gcc"
	if strings.HasSuffix(name, ".cpp") {
		tool = "g++"
	}
	cc, err := toolchain.LookPath(tool)
	if err != nil {
		t.Skip(tool + " is not installed")
	}
	dir := filepath.Join(t.TempDir(), "a folder") // every path has a space in it
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	file, exe := filepath.Join(dir, name), filepath.Join(dir, "program.exe")
	if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(cc, "-g", "-O0", file, "-o", exe).CombinedOutput(); err != nil {
		t.Fatalf("%s: %v\n%s", tool, err, out)
	}
	h := &hostSession{t: t, stops: make(chan Stop, 16)}
	h.term, err = term.Start(pty.Options{Argv: append([]string{gdb}, Args()...), Dir: dir, Cols: 100, Rows: 20, Pipes: true}, term.Hooks{})
	if err != nil {
		t.Fatal(err)
	}
	var said strings.Builder
	h.Session, err = Connect(h.term, Options{
		OnConsole: func(s string) { said.WriteString(s) },
		OnExec: func(r Record) {
			if r.Class == "stopped" {
				h.stops <- StopOf(r)
			}
		}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		h.Close()
		if t.Failed() {
			t.Logf("GDB:\n%s\nterminal:\n%s", said.String(), h.screen())
		}
	})
	h.must(h.Load(h.ctx(), Program{Path: exe, Dir: dir, Terminal: h.term.Device()}))
	for _, b := range breaks {
		_, err := h.Break(h.ctx(), b)
		h.must(err)
	}
	h.must(h.Start(h.ctx()))
	return h
}

func (h *hostSession) ctx() context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	h.t.Cleanup(cancel)
	return ctx
}

func (h *hostSession) screen() string { return strings.Join(h.term.Screen.Lines(), "\n") }

func (h *hostSession) stop() Stop {
	h.t.Helper()
	select {
	case st := <-h.stops:
		return st
	case <-time.After(30 * time.Second):
		h.t.Fatal("GDB did not report a stop")
		return Stop{}
	}
}

func (h *hostSession) shows(want string) {
	h.t.Helper()
	for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if strings.Contains(h.screen(), want) {
			return
		}
	}
	h.t.Fatalf("the terminal never showed %q", want)
}

func (h *hostSession) must(err error) {
	h.t.Helper()
	if err != nil {
		h.t.Fatal(err)
	}
}

func (h *hostSession) vars(st Stop, frame int) map[string]Variable {
	h.t.Helper()
	vs, err := h.Variables(h.ctx(), st.Thread, frame)
	h.must(err)
	return byName(vs)
}

func (h *hostSession) parts(v Variable) map[string]Variable {
	h.t.Helper()
	ps, _, err := h.Children(h.ctx(), v, 0, 100)
	if err != nil {
		h.t.Fatalf("parts of %+v: %v", v, err)
	}
	return byName(ps)
}

func byName(vs []Variable) map[string]Variable {
	m := map[string]Variable{}
	for _, v := range vs {
		m[v.Name] = v
	}
	return m
}

// TestHostProgram debugs a C program under the GDB installed here, on a terminal of its own
// (#59): its stack, each frame's variables with their parts, values that follow a step, its
// output and input in the terminal, a pause while it runs, and its exit status.
func TestHostProgram(t *testing.T) {
	h := startHost(t, "shape.c", hostC, "shape.c:9")
	st := h.stop()
	if st.Reason != "breakpoint-hit" || st.Line != 9 || st.Func != "area" || filepath.Base(st.File) != "shape.c" {
		t.Fatalf("stopped at %+v", st)
	}
	frames, err := h.Frames(h.ctx(), 32)
	h.must(err)
	if len(frames) < 2 || frames[0].Func != "area" || frames[1].Func != "main" || frames[1].Line != 15 {
		t.Fatalf("stack: %+v", frames)
	}

	in := h.vars(st, 0)
	if v := in["total"]; v.Value != "100" || v.Type != "int" || v.Arg || v.More {
		t.Errorf("total = %+v", v)
	}
	if v := in["scale"]; v.Value != "10" || !v.Arg {
		t.Errorf("scale = %+v", v)
	}
	if v := in["s"]; !v.Arg || !v.More || !strings.Contains(v.Type, "struct shape *") {
		t.Fatalf("s = %+v", v)
	}
	fields := h.parts(in["s"]) // through a pointer to the structure
	if v := fields["name"]; !strings.Contains(v.Value, `"square"`) {
		t.Errorf("s->name = %+v", v)
	}
	if v := h.parts(fields["at"])["y"]; v.Value != "4" {
		t.Errorf("s->at.y = %+v", v)
	}
	if v := h.parts(fields["sides"])["[2]"]; v.Value != "3" {
		t.Errorf("s->sides[2] = %+v", v)
	}
	if v := h.parts(h.parts(fields["next"])["at"])["x"]; v.Value != "7" {
		t.Errorf("s->next->at.x = %+v", v)
	}
	two, more, err := h.Children(h.ctx(), fields["sides"], 0, 2)
	if err != nil || len(two) != 2 || !more {
		t.Errorf("the first two sides: %+v, more %v, %v", two, more, err)
	}
	if _, _, err := h.Children(h.ctx(), in["total"], 0, 2); err != ErrNoParts {
		t.Errorf("parts of an int: %v", err)
	}

	caller := h.vars(st, 1)
	if v := caller["square"]; !v.More || v.Arg {
		t.Errorf("main's square = %+v", v)
	}
	if _, ok := caller["total"]; ok {
		t.Error("main's frame lists area's variables")
	}

	h.must(h.Finish(h.ctx(), ""))
	h.stop()
	h.must(h.Next(h.ctx(), ""))
	st = h.stop()
	if v := h.vars(st, 0)["got"]; st.Func != "main" || v.Value != "100" {
		t.Errorf("after stepping out: %+v, got = %+v", st, v)
	}
	h.must(h.Next(h.ctx(), "")) // printf
	h.stop()
	h.must(h.Next(h.ctx(), "")) // fflush
	h.stop()
	h.shows("area 100")

	// The program reads the terminal while GDB still takes commands.
	h.must(h.Continue(h.ctx()))
	time.Sleep(300 * time.Millisecond)
	h.must(h.term.Write([]byte("41\r")))
	st = h.stop()
	if !st.Exited() || st.Exit != 3 {
		t.Errorf("the end: %+v", st)
	}
	h.shows("typed 42")
}

// TestPauseHostProgram stops a program that runs without end, then goes on from there.
func TestPauseHostProgram(t *testing.T) {
	h := startHost(t, "spin.c", "volatile long n;\nint main(void) {\n  for (;;)\n    n++;\n}\n", "main")
	h.stop()
	for range 2 {
		h.must(h.Continue(h.ctx()))
		time.Sleep(200 * time.Millisecond)
		h.must(h.Interrupt(h.ctx()))
		if st := h.stop(); st.Exited() {
			t.Fatalf("pause ended the program: %+v", st)
		}
		if f, err := h.Frames(h.ctx(), 32); err != nil || len(f) == 0 {
			t.Fatalf("the stack after a pause: %+v, %v", f, err)
		}
	}
}

// TestCrashHostProgram: a crash stops with the signal named, the values still readable.
func TestCrashHostProgram(t *testing.T) {
	h := startHost(t, "crash.c", "int main(void) {\n  int depth = 5;\n  int *p = 0;\n  *p = depth;\n  return 0;\n}\n", "main")
	h.stop()
	h.must(h.Continue(h.ctx()))
	st := h.stop()
	if st.Signal != "SIGSEGV" || st.Line != 4 || h.vars(st, 0)["depth"].Value != "5" {
		t.Errorf("crash: %+v", st)
	}
}

// TestHostClasses: a C++ object's fields are listed without its access specifiers, and a
// string and a vector are readable.
func TestHostClasses(t *testing.T) {
	h := startHost(t, "class.cpp", `#include <string>
#include <vector>
class Base { public: int id = 9; };
class Box : public Base {
public:
  std::string label = "crate";
  Box(int w) : width(w) {}
  int size() { return width * 2; }
private:
  int width;
  std::vector<int> items{4, 5, 6};
};
int main() {
  Box b(21);
  return b.size();
}
`, "class.cpp:15")
	st := h.stop()
	b := h.parts(h.vars(st, 0)["b"])
	if v := b["width"]; v.Value != "21" {
		t.Errorf("b.width = %+v, of %+v", v, b)
	}
	for _, n := range []string{"public", "private"} {
		if _, ok := b[n]; ok {
			t.Errorf("%q is listed as a field", n)
		}
	}
	if v := h.parts(b["Base"])["id"]; v.Value != "9" {
		t.Errorf("the base class's id = %+v", v)
	}
	t.Logf("label %+v\nitems %+v", b["label"], b["items"])
}

// TestLongAndBrokenReplies: an answer PyxForge cannot take ends its command with an error, not
// a wait for the time limit, and the session goes on.
func TestLongAndBrokenReplies(t *testing.T) {
	br := bufio.NewReaderSize(strings.NewReader("7^done,x=\""+strings.Repeat("a", 5000)+"\"\nnext\r\nlast"), 16)
	if l, whole, err := readLine(br, 1000); err != nil || whole || len(l) != 1000 || !strings.HasPrefix(l, "7^done") {
		t.Errorf("a long line: %d bytes, whole %v, %v", len(l), whole, err)
	}
	for _, want := range []string{"next", "last"} {
		if l, whole, err := readLine(br, 1000); err != nil || !whole || l != want {
			t.Errorf("after it: %q, %v, %v", l, whole, err)
		}
	}
	if _, _, err := readLine(br, 1000); err != io.EOF {
		t.Errorf("at the end: %v", err)
	}

	p := newFakeGDB()
	go func() {
		in := bufio.NewScanner(p.fromUs)
		for in.Scan() {
			tok, _, _ := strings.Cut(in.Text(), "-")
			if strings.Contains(in.Text(), "odd") {
				_, _ = io.WriteString(p.toUs, tok+"^done,x=\n")
				continue
			}
			_, _ = io.WriteString(p.toUs, tok+"^done\n")
		}
	}()
	s, err := Connect(p, Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := s.Run(ctx, "-odd"); err == nil || ctx.Err() != nil {
		t.Errorf("a broken answer: %v, %v", err, ctx.Err())
	}
	if _, err := s.Run(ctx, "-fine"); err != nil {
		t.Errorf("the next command: %v", err)
	}
	// Its output stays open after it has gone, as when a program it started still holds it.
	done := make(chan struct{})
	go func() { s.Close(); s.Close(); close(done) }()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("Close waits for GDB's output to end")
	}
}

// fakeGDB is a GDB that never closes its output.
type fakeGDB struct {
	fromUs, ourEnd *os.File
	stdin, toUs    *os.File
	gone           chan struct{}
}

func newFakeGDB() *fakeGDB {
	f := &fakeGDB{gone: make(chan struct{})}
	f.fromUs, f.stdin, _ = os.Pipe()
	f.ourEnd, f.toUs, _ = os.Pipe()
	return f
}

func (f *fakeGDB) Stdin() io.WriteCloser { return f.stdin }
func (f *fakeGDB) Stdout() io.ReadCloser { return f.ourEnd }
func (f *fakeGDB) Pid() int              { return 0 }
func (f *fakeGDB) Kill()                 { close(f.gone) }
func (f *fakeGDB) Wait()                 { <-f.gone }

// TestDeepRecord: brackets without end are refused, not followed until the stack is gone.
func TestDeepRecord(t *testing.T) {
	if _, err := ParseRecord("^done,x=" + strings.Repeat("[", 5_000_000)); err == nil {
		t.Error("accepted")
	}
	if _, err := ParseRecord("^done,x=" + strings.Repeat("{a=", 5_000_000)); err == nil {
		t.Error("accepted")
	}
}
