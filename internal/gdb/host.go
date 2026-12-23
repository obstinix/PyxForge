package gdb

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

// Debugging a program on this machine (#59): start it stopped at its first breakpoint, step by
// source line, and read each stack frame's variables as a tree.

// Program is what to debug.
type Program struct {
	Path string
	Dir  string // its working folder
	// Terminal is the terminal the program reads and writes, on Unix ("/dev/pts/3"). On Windows
	// it is GDB's own console, whatever GDB's standard input and output are.
	Terminal string
}

// Load reads the program and sets where it runs. Breakpoints and Start follow.
func (s *Session) Load(ctx context.Context, p Program) error {
	cmds := []string{"-file-exec-and-symbols " + miQuote(p.Path)}
	if p.Dir != "" {
		cmds = append(cmds, "-environment-cd "+miQuote(p.Dir))
	}
	switch {
	case p.Terminal != "":
		cmds = append(cmds, "-inferior-tty-set "+miQuote(p.Terminal))
	case runtime.GOOS == "windows":
		// The program would inherit GDB's pipes and its output would end up among GDB's answers.
		cmds = append(cmds, "-exec-arguments < CONIN$ > CONOUT$ 2>&1")
	}
	for _, c := range cmds {
		if _, err := s.Run(ctx, c); err != nil {
			return err
		}
	}
	// A GDB too old for it, or built without Python, shows containers as their fields.
	_, _ = s.Run(ctx, "-enable-pretty-printing")
	_, _ = s.Run(ctx, "-gdb-set debuginfod enabled off") // offline first, and it can ask
	return nil
}

// BreakOnce sets a breakpoint that is gone once it has stopped the program.
func (s *Session) BreakOnce(ctx context.Context, location string) (Breakpoint, error) {
	return s.insert(ctx, "-t ", location)
}

// Start runs the program from its beginning; its first stop arrives through Options.OnExec.
func (s *Session) Start(ctx context.Context) error { return s.exec(ctx, "-exec-run") }

// EvaluateIn is Evaluate in a frame of a stopped thread.
func (s *Session) EvaluateIn(ctx context.Context, thread string, frame int, expr string) (string, error) {
	rec, err := s.Run(ctx, "-data-evaluate-expression "+inFrame(thread, frame)+miQuote(expr))
	if err != nil {
		return "", err
	}
	return Str(rec.Results, "value"), nil
}

// inFrame is the MI options that name a frame of a thread, with a space after them. GDB takes a
// frame only with a thread; "" is the program's first.
func inFrame(thread string, frame int) string {
	if thread == "" {
		thread = "1"
	}
	return fmt.Sprintf("--thread %s --frame %d ", thread, frame)
}

// Next runs a stopped thread to its next source line, over calls. Like Step and Finish it acts
// on the thread's innermost frame, whichever frame was read last.
func (s *Session) Next(ctx context.Context, thread string) error {
	return s.exec(ctx, "-exec-next "+inFrame(thread, 0))
}

// Step runs a stopped thread to its next source line, into calls.
func (s *Session) Step(ctx context.Context, thread string) error {
	return s.exec(ctx, "-exec-step "+inFrame(thread, 0))
}

// Finish runs until the function a stopped thread is in returns.
func (s *Session) Finish(ctx context.Context, thread string) error {
	return s.exec(ctx, "-exec-finish "+inFrame(thread, 0))
}

// Threads lists the program's threads by GDB's number for them, the oldest first.
func (s *Session) Threads(ctx context.Context) ([]string, error) {
	rec, err := s.Run(ctx, "-thread-info")
	if err != nil {
		return nil, err
	}
	var out []string
	for _, t := range List(rec.Results, "threads") {
		out = append(out, Str(t, "id"))
	}
	slices.SortFunc(out, func(a, b string) int {
		x, _ := strconv.Atoi(a)
		y, _ := strconv.Atoi(b)
		return x - y
	})
	return out, nil
}

// SelectThread makes a thread the one commands typed at GDB act on.
func (s *Session) SelectThread(ctx context.Context, thread string) error {
	return s.exec(ctx, "-thread-select "+thread)
}

// Variable is an argument, a local or a part of one.
type Variable struct {
	Name  string
	Type  string
	Value string
	Arg   bool // an argument of the function
	More  bool // it has parts: Children lists them

	object string // GDB's name for it, "" when it has none
}

// Variables reads the arguments and locals of a frame of a stopped thread, arguments first.
// Those read before, and their Children, are no longer valid.
func (s *Session) Variables(ctx context.Context, thread string, frame int) ([]Variable, error) {
	s.dropObjects(ctx)
	at := inFrame(thread, frame)
	rec, err := s.Run(ctx, "-stack-list-variables "+at+"--simple-values")
	if err != nil {
		return nil, err
	}
	var out []Variable
	seen := map[string]bool{}
	for _, v := range List(rec.Results, "variables") {
		x := Variable{Name: Str(v, "name"), Type: Str(v, "type"), Value: Str(v, "value"), Arg: Str(v, "arg") == "1"}
		// Of variables with one name, the innermost comes first and is the one the name means.
		if x.Name != "" && !seen[x.Name] {
			seen[x.Name] = true
			obj, err := s.Run(ctx, "-var-create "+at+"- * "+miQuote(x.Name))
			switch {
			case err == nil:
				x = variableOf(obj.Results, x)
				s.objects = append(s.objects, x.object)
			case ctx.Err() != nil:
				return nil, err
			case x.Value == "":
				x.Value = "not readable: " + err.Error()
			}
		} else if x.Value == "" {
			x.Value = "hidden by the inner " + x.Name
		}
		out = append(out, x)
	}
	slices.SortStableFunc(out, func(a, b Variable) int {
		switch {
		case a.Arg == b.Arg:
			return 0
		case a.Arg:
			return -1
		}
		return 1
	})
	return out, nil
}

func (s *Session) dropObjects(ctx context.Context) {
	for _, o := range s.objects {
		_, _ = s.Run(ctx, "-var-delete "+o)
	}
	s.objects = nil
}

// variableOf reads a variable object's description over what is known of it.
func variableOf(v any, x Variable) Variable {
	x.object = Str(v, "name")
	if t := Str(v, "type"); t != "" {
		x.Type = t
	}
	if m, ok := v.(map[string]any); ok && m["value"] != nil {
		x.Value = Str(v, "value")
	}
	// A pretty-printed container has no count of its parts, only whether there are more.
	n, _ := strconv.Atoi(Str(v, "numchild"))
	x.More = n > 0 || Str(v, "has_more") == "1" || (Str(v, "dynamic") == "1" && Str(v, "displayhint") != "string" && Str(v, "displayhint") != "")
	return x
}

// ErrNoParts means Children was asked of a variable that has none.
var ErrNoParts = errors.New("this value has no parts")

// Children lists the parts of a variable: a structure's fields, an array's elements, what a
// pointer points to. It starts at from and lists at most limit; more reports that there are
// others after them.
func (s *Session) Children(ctx context.Context, v Variable, from, limit int) (parts []Variable, more bool, err error) {
	if v.object == "" || !v.More {
		return nil, false, ErrNoParts
	}
	rec, err := s.Run(ctx, fmt.Sprintf("-var-list-children --all-values %s %d %d", miQuote(v.object), from, from+limit))
	if err != nil {
		return nil, false, err
	}
	for _, c := range List(rec.Results, "children") {
		x := variableOf(c, Variable{Name: Str(c, "exp")})
		// A C++ class lists "public", "private" and "protected" as if they were parts.
		if x.Type == "" && (x.Name == "public" || x.Name == "private" || x.Name == "protected") {
			inner, _, err := s.Children(ctx, x, 0, limit)
			if err != nil {
				return nil, false, err
			}
			parts = append(parts, inner...)
			continue
		}
		if _, err := strconv.Atoi(x.Name); err == nil && !strings.HasPrefix(x.Name, "[") {
			x.Name = "[" + x.Name + "]"
		}
		parts = append(parts, x)
	}
	if Str(rec.Results, "has_more") == "1" {
		return parts, true, nil
	}
	return parts, false, nil
}
