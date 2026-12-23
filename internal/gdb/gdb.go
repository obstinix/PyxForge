package gdb

import (
	"bufio"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/obstinix/PyxForge/internal/proc"
	"github.com/obstinix/PyxForge/internal/toolchain"
)

// Options control a GDB session.
type Options struct {
	Executable string // "gdb" by default
	// OnConsole receives GDB's console and log output (what a terminal GDB would print).
	OnConsole func(text string)
	// OnExec receives execution state changes: *stopped and *running records.
	OnExec func(Record)
}

// Session is one GDB process speaking GDB/MI.
type Session struct {
	p    Process
	opts Options

	wmu     sync.Mutex // one command at a time
	pmu     sync.Mutex
	next    int
	pending map[int]chan Record
	console strings.Builder // console text of the command in flight
	done    chan struct{}
	err     error

	regNames []string
	closing  sync.Once
	objects  []string // the variable objects Variables made
}

// Process is a running GDB, spoken to over its standard input and output.
type Process interface {
	Stdin() io.WriteCloser
	Stdout() io.ReadCloser
	Pid() int
	Kill()
	Wait() // returns once it has exited
}

// command is a GDB started here, on pipes alone.
type command struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout io.ReadCloser
}

func (c *command) Stdin() io.WriteCloser { return c.stdin }
func (c *command) Stdout() io.ReadCloser { return c.stdout }
func (c *command) Pid() int              { return c.cmd.Process.Pid }
func (c *command) Kill()                 { _ = c.cmd.Process.Kill() }
func (c *command) Wait()                 { _, _ = c.cmd.Process.Wait() }

// Args are the arguments that start GDB for Connect: its machine interface, without any
// .gdbinit (-nx).
func Args() []string { return []string{"--interpreter=mi", "-q", "-nx"} }

// Start runs GDB with the MI interpreter, without any .gdbinit (-nx).
func Start(o Options) (*Session, error) {
	exe := o.Executable
	if exe == "" {
		exe = "gdb"
	}
	path, err := toolchain.LookPath(exe)
	if err != nil {
		return nil, fmt.Errorf("%s is not installed or not on PATH; pyxforge doctor shows how to install GDB", exe)
	}
	cmd := exec.Command(path, Args()...)
	proc.Bind(cmd)
	proc.NoWindow(cmd)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start %s: %w", exe, err)
	}
	return Connect(&command{cmd, stdin, stdout}, o)
}

// Connect speaks to a GDB already started with Args. It ends that GDB when it does not answer.
func Connect(p Process, o Options) (*Session, error) {
	s := &Session{p: p, opts: o, next: 1, pending: map[int]chan Record{}, done: make(chan struct{})}
	go s.read(p.Stdout())
	// A first start can be slow: on Windows, an antivirus scan of a newly installed GDB took over
	// ten seconds on CI's runner, and sometimes more than thirty; a user's first session after
	// installing GDB meets the same scan.
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	for _, c := range []string{"-gdb-set confirm off", "-gdb-set pagination off", "-gdb-set width 0", "-gdb-set height 0"} {
		if _, err := s.Run(ctx, c); err != nil {
			s.Close()
			return nil, err
		}
	}
	// Asynchronous execution, set before any target: GDB then keeps reading commands while the
	// target runs, so Interrupt (Pause, and the pause for a breakpoint change, #20) reaches it.
	// Synchronously, GDB read nothing until the target stopped by itself, and -exec-interrupt
	// timed out. GDB before 7.8 names the setting target-async.
	if _, err := s.Run(ctx, "-gdb-set mi-async on"); err != nil {
		_, _ = s.Run(ctx, "-gdb-set target-async on")
	}
	return s, nil
}

func (s *Session) read(r io.Reader) {
	defer func() {
		s.pmu.Lock()
		if s.err == nil {
			s.err = errors.New("GDB exited")
		}
		for _, ch := range s.pending {
			close(ch)
		}
		s.pending = map[int]chan Record{}
		s.pmu.Unlock()
		close(s.done)
	}()
	br := bufio.NewReaderSize(r, 64*1024)
	for {
		line, whole, err := readLine(br, maxLine)
		if err != nil {
			return
		}
		if !whole { // its command still gets an answer, and GDB goes on
			if tok, ok := resultToken(line); ok {
				s.reply(tok, errorRecord(tok, "GDB's answer is too long to read"))
			}
			continue
		}
		if strings.HasPrefix(line, "(gdb)") || strings.TrimSpace(line) == "" {
			continue
		}
		rec, err := ParseRecord(line)
		if err != nil {
			if tok, ok := resultToken(line); ok {
				s.reply(tok, errorRecord(tok, "GDB's answer cannot be read: "+err.Error()))
				continue
			}
			if s.opts.OnConsole != nil {
				s.opts.OnConsole(line + "\n") // the program's own output, or something MI did not frame
			}
			continue
		}
		switch rec.Kind {
		case '^':
			s.reply(rec.Token, rec)
		case '~', '@', '&':
			s.pmu.Lock()
			if len(s.pending) > 0 {
				s.console.WriteString(rec.Text)
			}
			s.pmu.Unlock()
			if s.opts.OnConsole != nil {
				s.opts.OnConsole(rec.Text)
			}
		case '*':
			if s.opts.OnExec != nil {
				s.opts.OnExec(rec)
			}
		}
	}
}

// reply hands a result to the command waiting for it.
func (s *Session) reply(token int, rec Record) {
	s.pmu.Lock()
	ch := s.pending[token]
	delete(s.pending, token)
	s.pmu.Unlock()
	if ch != nil {
		ch <- rec
	}
}

func errorRecord(token int, msg string) Record {
	return Record{Token: token, Kind: '^', Class: "error", Results: map[string]any{"msg": msg}}
}

// resultToken is the token of a result record ("12^done…"), from the start of its line.
func resultToken(line string) (int, bool) {
	n, _, ok := strings.Cut(line, "^")
	if !ok || len(n) > 9 {
		return 0, false
	}
	tok, err := strconv.Atoi(n)
	return tok, err == nil
}

// maxLine bounds a line of GDB's output; the largest are its answers about large memory reads.
const maxLine = 8 << 20

// readLine reads a line without its end. Of one longer than limit it returns the start, with
// whole false, and drops the rest. The last line needs no end.
func readLine(r *bufio.Reader, limit int) (line string, whole bool, err error) {
	var b []byte
	whole = true
	for {
		part, err := r.ReadSlice('\n')
		if keep := limit - len(b); len(part) > keep {
			part, whole = part[:keep], false
		}
		b = append(b, part...)
		switch {
		case err == bufio.ErrBufferFull:
		case err != nil && len(b) == 0:
			return "", false, err
		default:
			return strings.TrimRight(string(b), "\r\n"), whole, nil
		}
	}
}

// Error is GDB's ^error reply.
type Error struct{ Msg string }

func (e *Error) Error() string { return e.Msg }

// Run sends one MI command and waits for its result. The console text GDB printed while it ran
// is in the result's Text.
func (s *Session) Run(ctx context.Context, command string) (Record, error) {
	s.wmu.Lock()
	defer s.wmu.Unlock()
	s.pmu.Lock()
	if s.pending == nil || isClosed(s.done) {
		s.pmu.Unlock()
		return Record{}, errors.New("GDB is not running")
	}
	tok := s.next
	s.next++
	ch := make(chan Record, 1)
	s.pending[tok] = ch
	s.console.Reset()
	s.pmu.Unlock()
	if _, err := io.WriteString(s.p.Stdin(), strconv.Itoa(tok)+command+"\n"); err != nil {
		return Record{}, fmt.Errorf("send to GDB: %w", err)
	}
	select {
	case rec, ok := <-ch:
		if !ok {
			return Record{}, s.exitErr()
		}
		s.pmu.Lock()
		rec.Text = s.console.String()
		s.pmu.Unlock()
		if rec.Class == "error" {
			return rec, &Error{Msg: Str(rec.Results, "msg")}
		}
		return rec, nil
	case <-ctx.Done():
		s.pmu.Lock()
		delete(s.pending, tok)
		s.pmu.Unlock()
		return Record{}, fmt.Errorf("GDB: %s: %w", command, ctx.Err())
	}
}

func (s *Session) exitErr() error {
	s.pmu.Lock()
	defer s.pmu.Unlock()
	return s.err
}

func isClosed(c chan struct{}) bool {
	select {
	case <-c:
		return true
	default:
		return false
	}
}

// Console runs a command as typed at GDB's prompt and returns what it printed.
func (s *Session) Console(ctx context.Context, line string) (string, error) {
	rec, err := s.Run(ctx, "-interpreter-exec console "+quote(line))
	return rec.Text, err
}

func quote(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`)
	return `"` + r.Replace(s) + `"`
}

// Pid is GDB's process ID.
func (s *Session) Pid() int { return s.p.Pid() }

// Done is closed when GDB exits.
func (s *Session) Done() <-chan struct{} { return s.done }

// Close ends GDB: -gdb-exit, then a kill if it has not gone within two seconds. A program GDB
// started can hold GDB's output open after GDB has gone; Close does not wait for that.
func (s *Session) Close() {
	s.closing.Do(func() {
		if !isClosed(s.done) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			asked := make(chan struct{})
			go func() { // aside: it waits its turn behind a command still being answered
				_, _ = s.Run(ctx, "-gdb-exit")
				close(asked)
			}()
			select {
			case <-asked:
			case <-ctx.Done():
			}
		}
		_ = s.p.Stdin().Close()
		gone := make(chan struct{})
		go func() { s.p.Wait(); close(gone) }()
		select {
		case <-gone:
		case <-time.After(2 * time.Second):
			s.p.Kill()
			<-gone
		}
		select {
		case <-s.done:
		case <-time.After(time.Second):
		}
		_ = s.p.Stdout().Close() // ends a read still waiting
		<-s.done
	})
}

// Attach loads symbols from file when given, connects to a remote stub such as QEMU's (target
// "localhost:1234"), then sets the architecture GDB decodes instructions for. The order
// matters: QEMU describes its registers when GDB connects, and an architecture set before
// that (i8086 against qemu-system-x86_64) makes GDB reject the register packet.
func (s *Session) Attach(ctx context.Context, arch, file, target string) error {
	if file != "" {
		if _, err := s.Run(ctx, "-file-symbol-file "+quote(file)); err != nil {
			return err
		}
	}
	if _, err := s.Run(ctx, "-target-select remote "+target); err != nil {
		return err
	}
	if arch != "" && arch != "auto" {
		if _, err := s.Console(ctx, "set architecture "+arch); err != nil {
			return err
		}
	}
	return nil
}

// Register is one register's name and value.
type Register struct {
	Name  string
	Value string // hexadecimal, as GDB formats it ("0x7c00"); flags and vectors as GDB prints them
}

// Registers reads every general register GDB knows for the target.
func (s *Session) Registers(ctx context.Context) ([]Register, error) {
	if s.regNames == nil {
		rec, err := s.Run(ctx, "-data-list-register-names")
		if err != nil {
			return nil, err
		}
		for _, n := range List(rec.Results, "register-names") {
			name, _ := n.(string)
			s.regNames = append(s.regNames, name)
		}
	}
	rec, err := s.Run(ctx, "-data-list-register-values --skip-unavailable x")
	if err != nil {
		return nil, err
	}
	var out []Register
	for _, v := range List(rec.Results, "register-values") {
		n, err := strconv.Atoi(Str(v, "number"))
		if err != nil || n < 0 || n >= len(s.regNames) || s.regNames[n] == "" {
			continue
		}
		out = append(out, Register{Name: s.regNames[n], Value: Str(v, "value")})
	}
	return out, nil
}

// ReadMemory reads n bytes at addr.
func (s *Session) ReadMemory(ctx context.Context, addr uint64, n int) ([]byte, error) {
	rec, err := s.Run(ctx, fmt.Sprintf("-data-read-memory-bytes 0x%x %d", addr, n))
	if err != nil {
		return nil, err
	}
	var out []byte
	for _, blk := range List(rec.Results, "memory") {
		b, err := hex.DecodeString(Str(blk, "contents"))
		if err != nil {
			return nil, err
		}
		out = append(out, b...)
	}
	return out, nil
}

// Evaluate returns the value of a C expression in the stopped program, as GDB prints it (the
// Watch panel).
func (s *Session) Evaluate(ctx context.Context, expr string) (string, error) {
	rec, err := s.Run(ctx, "-data-evaluate-expression "+quote(expr))
	if err != nil {
		return "", err
	}
	return Str(rec.Results, "value"), nil
}

// Instruction is one disassembled instruction.
type Instruction struct {
	Addr uint64
	Text string // mnemonic and operands
	Func string // the enclosing symbol, if any, with offset
}

// Disassemble decodes the instructions in [start, end).
func (s *Session) Disassemble(ctx context.Context, start, end uint64) ([]Instruction, error) {
	rec, err := s.Run(ctx, fmt.Sprintf("-data-disassemble -s 0x%x -e 0x%x -- 0", start, end))
	if err != nil {
		return nil, err
	}
	var out []Instruction
	for _, in := range List(rec.Results, "asm_insns") {
		addr, _ := strconv.ParseUint(strings.TrimPrefix(Str(in, "address"), "0x"), 16, 64)
		ins := Instruction{Addr: addr, Text: strings.Join(strings.Fields(Str(in, "inst")), " ")}
		if f := Str(in, "func-name"); f != "" {
			ins.Func = f + "+" + Str(in, "offset")
		}
		out = append(out, ins)
	}
	return out, nil
}

// Frame is one stack frame.
type Frame struct {
	Level int
	Addr  uint64
	Func  string
	File  string
	Line  int
}

// Frames lists the call stack, innermost first, at most limit frames of it.
func (s *Session) Frames(ctx context.Context, limit int) ([]Frame, error) {
	return s.FramesOf(ctx, "", limit)
}

// FramesOf is Frames for a stopped thread; "" is the one GDB has selected.
func (s *Session) FramesOf(ctx context.Context, thread string, limit int) ([]Frame, error) {
	at := ""
	if thread != "" {
		at = "--thread " + thread + " "
	}
	rec, err := s.Run(ctx, fmt.Sprintf("-stack-list-frames %s0 %d", at, limit-1))
	if err != nil {
		return nil, err
	}
	var out []Frame
	for _, f := range List(rec.Results, "stack") {
		fr := Frame{Func: Str(f, "func"), File: Str(f, "fullname")}
		fr.Level, _ = strconv.Atoi(Str(f, "level"))
		fr.Addr, _ = strconv.ParseUint(strings.TrimPrefix(Str(f, "addr"), "0x"), 16, 64)
		fr.Line, _ = strconv.Atoi(Str(f, "line"))
		out = append(out, fr)
	}
	return out, nil
}

// Breakpoint is a breakpoint GDB set.
type Breakpoint struct {
	Number   string
	Location string // what it was set at ("*0x7c00", "kmain")
	Addr     string
}

// Break sets a breakpoint at a location GDB understands: "*0x7c00", "kmain", "boot.asm:20".
func (s *Session) Break(ctx context.Context, location string) (Breakpoint, error) {
	return s.insert(ctx, "", location)
}

func (s *Session) insert(ctx context.Context, options, location string) (Breakpoint, error) {
	arg := location
	if !strings.HasPrefix(arg, `"`) { // one argument to MI, so a path may hold spaces (#24)
		arg = miQuote(arg)
	}
	rec, err := s.Run(ctx, "-break-insert "+options+arg)
	if err != nil {
		return Breakpoint{}, err
	}
	return Breakpoint{Number: Str(rec.Results, "bkpt", "number"), Location: location, Addr: Str(rec.Results, "bkpt", "addr")}, nil
}

// BreakAt sets a breakpoint at a line of a source file, as GDB names it: a path GDB matches
// against the end of each source file's name ("boot.asm", "kernel/main.c"). The location is
// quoted, so a path with spaces stays whole.
func (s *Session) BreakAt(ctx context.Context, file string, line int) (Breakpoint, error) {
	loc := fmt.Sprintf("%s:%d", file, line)
	rec, err := s.Run(ctx, "-break-insert "+miQuote(loc))
	if err != nil {
		return Breakpoint{}, err
	}
	return Breakpoint{Number: Str(rec.Results, "bkpt", "number"), Location: loc, Addr: Str(rec.Results, "bkpt", "addr")}, nil
}

// miQuote writes s as a GDB/MI c-string.
func miQuote(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

// Delete removes a breakpoint by number.
func (s *Session) Delete(ctx context.Context, number string) error {
	_, err := s.Run(ctx, "-break-delete "+number)
	return err
}

// Continue, Interrupt and the steps return once GDB accepts them; the stop that follows
// arrives through Options.OnExec as a *stopped record.
func (s *Session) Continue(ctx context.Context) error { return s.exec(ctx, "-exec-continue") }

// Interrupt stops a running target.
func (s *Session) Interrupt(ctx context.Context) error { return s.exec(ctx, "-exec-interrupt") }

// StepInstruction runs one machine instruction, into calls.
func (s *Session) StepInstruction(ctx context.Context) error {
	return s.exec(ctx, "-exec-step-instruction")
}

// NextInstruction runs one machine instruction, over calls.
func (s *Session) NextInstruction(ctx context.Context) error {
	return s.exec(ctx, "-exec-next-instruction")
}

func (s *Session) exec(ctx context.Context, cmd string) error {
	_, err := s.Run(ctx, cmd)
	return err
}

// Stop is a *stopped record in plain terms.
type Stop struct {
	Reason string // breakpoint-hit, end-stepping-range, signal-received…
	Addr   uint64
	Func   string
	File   string // the source file of the stopped frame, absolute; "" without debug information
	Line   int    // its line, from 1; 0 without debug information
	Thread string // the thread that stopped, or ""
	// Signal and Meaning name the signal a program received ("SIGSEGV", "Segmentation fault").
	Signal, Meaning string
	Exit            int // the program's exit status, when Exited
}

// Exited reports that the program has ended rather than stopped.
func (s Stop) Exited() bool { return strings.HasPrefix(s.Reason, "exited") }

// StopOf reads a *stopped record.
func StopOf(r Record) Stop {
	st := Stop{Reason: Str(r.Results, "reason"), Func: Str(r.Results, "frame", "func"), File: Str(r.Results, "frame", "fullname")}
	st.Addr, _ = strconv.ParseUint(strings.TrimPrefix(Str(r.Results, "frame", "addr"), "0x"), 16, 64)
	st.Line, _ = strconv.Atoi(Str(r.Results, "frame", "line"))
	st.Thread = Str(r.Results, "thread-id")
	st.Signal, st.Meaning = Str(r.Results, "signal-name"), Str(r.Results, "signal-meaning")
	if code, err := strconv.ParseInt(Str(r.Results, "exit-code"), 8, 64); err == nil { // GDB writes it in octal
		st.Exit = int(int32(code))
	}
	return st
}
