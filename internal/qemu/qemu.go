// Package qemu launches the QEMU machine a pyxforge.toml describes, follows its serial
// output, and controls it over QMP (pause, resume, reset, monitor commands, quit).
package qemu

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/obstinix/PyxForge/internal/config"
	"github.com/obstinix/PyxForge/internal/proc"
	"github.com/obstinix/PyxForge/internal/toolchain"
)

// Args builds QEMU's command line from [qemu] (2.x parity: qemu.rs build_qemu_args). With
// debug, QEMU starts paused with its GDB stub on the configured port. qmp is the loopback
// address for the QMP server; "" leaves QMP out.
// d adds the settings every project shares (Settings › Machine) that the project does not set.
func Args(q *config.Qemu, root string, debug bool, qmp string, d Defaults) []string {
	return args(q, root, debug, qmp, "", d)
}

// Accelerators PyxForge offers, and what QEMU calls them.
const (
	AccelNone = ""     // QEMU's own emulation (TCG): works everywhere, single-steps exactly
	AccelWHPX = "whpx" // Windows Hypervisor Platform
	AccelKVM  = "kvm"  // Linux's KVM
)

// Displays PyxForge offers.
const (
	DisplayWindow = ""     // QEMU's own window, as QEMU chooses it
	DisplayNone   = "none" // no window: the serial port in the Terminal is the machine's output
)

// Defaults are the machine settings every project shares (Settings › Machine, Phase 14). A
// project that sets the same thing in [qemu] extra_args keeps its own.
type Defaults struct {
	Accel   string // AccelNone, AccelWHPX or AccelKVM
	Display string // DisplayWindow or DisplayNone
}

// Args are d's QEMU arguments for a project whose extra arguments are project.
func (d Defaults) Args(project []string) []string {
	sets := func(flags ...string) bool {
		for _, a := range project {
			for _, f := range flags {
				if a == f || strings.HasPrefix(a, f+"=") {
					return true
				}
			}
		}
		return false
	}
	var out []string
	if d.Accel != AccelNone && !sets("-accel", "-enable-kvm", "--enable-kvm") && !acceleratedMachine(project) {
		out = append(out, "-accel", d.Accel)
	}
	if d.Display == DisplayNone && !sets("-display", "-nographic", "-vnc", "-curses") {
		out = append(out, "-display", "none")
	}
	return out
}

// acceleratedMachine says the project's -machine names an accelerator itself (accel=…).
func acceleratedMachine(project []string) bool {
	for i, a := range project {
		if (a == "-machine" || a == "-M") && i+1 < len(project) && strings.Contains(project[i+1], "accel=") {
			return true
		}
	}
	return false
}

// args is Args, booting the image through overlay (a qcow2 file backed by it) when given.
func args(q *config.Qemu, root string, debug bool, qmp, overlay string, d Defaults) []string {
	args := []string{"-machine", q.Machine, "-m", q.Memory}
	switch {
	case q.BootImage != "" && overlay != "":
		args = append(args, "-drive", "format=qcow2,file="+optionValue(overlay))
	case q.BootImage != "":
		args = append(args, "-drive", "format=raw,file="+optionValue(filepath.Join(root, filepath.FromSlash(q.BootImage))))
	}
	if q.Kernel != "" {
		args = append(args, "-kernel", filepath.Join(root, filepath.FromSlash(q.Kernel)))
	}
	args = append(args, q.ExtraArgs...)
	args = append(args, d.Args(q.ExtraArgs)...)
	if debug && q.Debug.Enabled {
		// Never -s, or a port alone: both listen on every network interface, and whoever connects
		// controls the machine and, through GDB's monitor command, QEMU itself.
		args = append(args, "-gdb", "tcp:127.0.0.1:"+strconv.Itoa(int(q.Debug.GdbPort)), "-S")
	}
	if qmp != "" {
		args = append(args, "-qmp", "tcp:"+qmp+",server=on,wait=off")
	}
	return args
}

// optionValue is a value inside a QEMU option list, where a comma is written twice.
func optionValue(s string) string { return strings.ReplaceAll(s, ",", ",,") }

// Options control a launch.
type Options struct {
	Root  string // the project root; image paths are relative to it
	Debug bool   // start paused with the GDB stub
	// Overlay boots the image through this qcow2 overlay (PrepareOverlay), so machine
	// snapshots can be saved.
	Overlay string
	// Defaults are the settings every project shares (Settings › Machine).
	Defaults Defaults
	// OnOutput receives QEMU's output as it comes, in pieces that need not end with a line: the
	// serial port with -serial stdio, where a prompt has no line end, and QEMU's own messages.
	// It runs on a reader goroutine.
	OnOutput func(text string)
}

// Instance is a running QEMU.
type Instance struct {
	Path string   // the executable
	Args []string // its arguments
	QMP  *QMP     // the machine protocol connection; nil if it could not connect
	cmd  *exec.Cmd

	stdin   io.WriteCloser // the serial port's input, with -serial stdio
	typed   chan []byte    // what waits to be written to it, in order
	done    chan struct{}
	mu      sync.Mutex
	exitErr error
	tail    []byte // the end of the output, for failure messages
}

// Launch starts QEMU and connects to its QMP server. The image must exist: a missing boot
// image is reported before anything starts.
func Launch(ctx context.Context, q *config.Qemu, o Options) (*Instance, error) {
	if err := ctx.Err(); err != nil {
		return nil, err // nothing is started for a launch already called off
	}
	for _, img := range []string{q.BootImage, q.Kernel} {
		if img == "" {
			continue
		}
		p := filepath.Join(o.Root, filepath.FromSlash(img))
		if _, err := os.Stat(p); err != nil {
			return nil, fmt.Errorf("%s does not exist: build the project first", img)
		}
	}
	exe, err := toolchain.LookPath(q.Executable)
	if err != nil {
		return nil, errors.New(missing(q.Executable))
	}
	port, err := freePort()
	if err != nil {
		return nil, err
	}
	qmpAddr := "127.0.0.1:" + strconv.Itoa(port)
	inst := &Instance{Path: exe, Args: args(q, o.Root, o.Debug, qmpAddr, o.Overlay, o.Defaults),
		typed: make(chan []byte, 256), done: make(chan struct{})}
	cmd := exec.Command(exe, inst.Args...)
	cmd.Dir = o.Root
	proc.Bind(cmd)
	proc.NoWindow(cmd) // QEMU's display is a window of its own, not a console
	pr, pw, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	cmd.Stdout, cmd.Stderr = pw, pw
	// The serial port's input: what the Terminal's QEMU serial session sends with Send input.
	stdin, err := cmd.StdinPipe()
	if err != nil {
		pr.Close()
		pw.Close()
		return nil, err
	}
	inst.stdin = stdin
	if err := cmd.Start(); err != nil {
		pr.Close()
		pw.Close()
		return nil, fmt.Errorf("start %s: %w", filepath.Base(exe), err)
	}
	pw.Close()
	inst.cmd = cmd
	read := make(chan struct{})
	go func() {
		defer close(read)
		inst.pump(pr, o.OnOutput)
	}()
	go func() {
		err := cmd.Wait()
		<-read
		pr.Close()
		inst.mu.Lock()
		inst.exitErr = err
		inst.mu.Unlock()
		stdin.Close()
		close(inst.done)
	}()

	go inst.typeSerial()

	qctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	type dialed struct {
		q   *QMP
		err error
	}
	got := make(chan dialed, 1)
	go func() {
		c, err := DialQMP(qctx, qmpAddr)
		got <- dialed{c, err}
	}()
	select {
	case d := <-got:
		if d.err != nil {
			// QEMU that refuses its configuration exits while the connection is being made;
			// then its own message, not the connection error, says what is wrong.
			select {
			case <-inst.done:
				return nil, fmt.Errorf("QEMU exited at once%s%s", exitSuffix(inst.Err()), inst.tailText())
			case <-time.After(time.Second):
			}
			inst.Kill()
			return nil, fmt.Errorf("QEMU started but its QMP server did not answer: %w%s", d.err, inst.tailText())
		}
		inst.QMP = d.q
	case <-inst.done:
		cancel()
		return nil, fmt.Errorf("QEMU exited at once%s%s", exitSuffix(inst.Err()), inst.tailText())
	}
	return inst, nil
}

// tailBytes and tailLines bound the output quoted in a failure message.
const (
	tailBytes = 8 * 1024
	tailLines = 20
)

// pump hands on the output until QEMU closes it. It must keep reading whatever comes: a pipe
// nobody reads fills up and stops the machine at its next character.
func (i *Instance) pump(r io.Reader, on func(string)) {
	buf := make([]byte, 32*1024)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			i.mu.Lock()
			i.tail = append(i.tail, buf[:n]...)
			if over := len(i.tail) - tailBytes; over > 0 {
				i.tail = append(i.tail[:0], i.tail[over:]...)
			}
			i.mu.Unlock()
			if on != nil {
				on(string(buf[:n]))
			}
		}
		if err != nil {
			return
		}
	}
}

func (i *Instance) tailText() string {
	i.mu.Lock()
	defer i.mu.Unlock()
	text := strings.TrimSpace(strings.ReplaceAll(strings.ToValidUTF8(string(i.tail), ""), "\r\n", "\n"))
	if text == "" {
		return ""
	}
	lines := strings.Split(text, "\n")
	return ":\n" + strings.Join(lines[max(len(lines)-tailLines, 0):], "\n")
}

func exitSuffix(err error) string {
	if err == nil {
		return ""
	}
	return " (" + err.Error() + ")"
}

// Done is closed when QEMU exits.
func (i *Instance) Done() <-chan struct{} { return i.done }

// Err is how QEMU exited, once Done is closed.
func (i *Instance) Err() error {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.exitErr
}

// SendSerial types b into the machine's serial port (QEMU's -serial stdio), after what was typed
// before. It does not wait for the machine to read it. It fails once QEMU has exited, or when a
// machine that reads nothing has a great deal waiting.
func (i *Instance) SendSerial(b []byte) error {
	select {
	case <-i.done:
		return errors.New("QEMU has exited")
	default:
	}
	select {
	case i.typed <- append([]byte(nil), b...):
		return nil
	default:
		return errors.New("the machine is not reading its serial port")
	}
}

func (i *Instance) typeSerial() {
	for {
		select {
		case b := <-i.typed:
			if _, err := i.stdin.Write(b); err != nil {
				return
			}
		case <-i.done:
			return
		}
	}
}

// ExitCode is QEMU's exit status once it exited, -1 before or when unknown.
func (i *Instance) ExitCode() int {
	select {
	case <-i.done:
	default:
		return -1
	}
	if i.cmd.ProcessState == nil {
		return -1
	}
	return i.cmd.ProcessState.ExitCode()
}

// Pid is QEMU's process ID.
func (i *Instance) Pid() int { return i.cmd.Process.Pid }

// Stop asks QEMU to quit over QMP and waits up to two seconds, then kills it.
func (i *Instance) Stop() {
	if i.QMP != nil {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		_ = i.QMP.Execute(ctx, "quit", nil, nil)
		cancel()
	}
	select {
	case <-i.done:
	case <-time.After(2 * time.Second):
		i.Kill()
	}
	if i.QMP != nil {
		i.QMP.Close()
	}
}

// Kill ends QEMU at once and waits for it.
func (i *Instance) Kill() {
	_ = i.cmd.Process.Kill()
	<-i.done
	if i.QMP != nil {
		i.QMP.Close()
	}
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, fmt.Errorf("find a free port for QMP: %w", err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

func missing(exe string) string {
	msg := exe + " is not installed or not on PATH"
	for _, t := range toolchain.Tools {
		for _, c := range t.Candidates {
			if c == exe {
				if h := (toolchain.Status{Tool: t}).Hint(); h != "" {
					msg += "; install: " + h
				}
				return msg
			}
		}
	}
	return msg
}
