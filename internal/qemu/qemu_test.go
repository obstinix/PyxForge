package qemu

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/obstinix/PyxForge/internal/config"
	"github.com/obstinix/PyxForge/internal/toolchain"
)

func qemuConfig(t *testing.T, toml string) *config.Config {
	t.Helper()
	c, err := config.Parse("[project]\nname = \"os\"\n" + toml)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// The first four cases port the tests of the 2.x core's qemu.rs (removed in D19).
func TestArgs(t *testing.T) {
	root := filepath.FromSlash("/Projects/my-os")
	c := qemuConfig(t, "[qemu]\nboot_image = \"build/boot.bin\"\n")
	args := Args(c.Qemu, root, true, "127.0.0.1:4444", Defaults{})
	want := []string{"-machine", "pc", "-m", "128M", "-drive", "format=raw,file=" + filepath.Join(root, "build", "boot.bin"),
		"-gdb", "tcp:127.0.0.1:1234", "-S", "-qmp", "tcp:127.0.0.1:4444,server=on,wait=off"}
	if !slices.Equal(args, want) {
		t.Errorf("default:\n got %q\nwant %q", args, want)
	}

	c = qemuConfig(t, "[qemu]\nboot_image = \"build/boot.bin\"\n[qemu.debug]\ngdb_port = 5678\n")
	args = Args(c.Qemu, root, true, "", Defaults{})
	if !slices.Contains(args, "-gdb") || !slices.Contains(args, "tcp:127.0.0.1:5678") || !slices.Contains(args, "-S") {
		t.Errorf("custom port: %q", args)
	}
	if slices.Contains(args, "-qmp") {
		t.Errorf("QMP without an address: %q", args)
	}

	if args := Args(c.Qemu, root, false, "", Defaults{}); slices.Contains(args, "-S") || slices.Contains(args, "-gdb") {
		t.Errorf("without debug: %q", args)
	}

	c = qemuConfig(t, "[qemu]\nmemory = \"256M\"\nkernel = \"build/kernel.elf\"\nextra_args = [\"-serial\", \"stdio\"]\n")
	args = Args(c.Qemu, root, true, "", Defaults{})
	if slices.Contains(args, "-drive") || !slices.Contains(args, filepath.Join(root, "build", "kernel.elf")) ||
		!slices.Contains(args, "256M") || !slices.Contains(args, "stdio") {
		t.Errorf("kernel boot: %q", args)
	}

	c = qemuConfig(t, "[qemu]\nboot_image = \"b.bin\"\n[qemu.debug]\nenabled = false\n")
	if args := Args(c.Qemu, root, true, "", Defaults{}); slices.Contains(args, "-S") {
		t.Errorf("debug disabled in the file still paused: %q", args)
	}
}

// fakeQMP serves the QMP handshake and a few commands on a loopback port.
func fakeQMP(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		id := 0
		w := func(s string) { // a reply carries the id of its command, as QEMU's do
			if strings.HasPrefix(s, `{"return"`) || strings.HasPrefix(s, `{"error"`) {
				s = fmt.Sprintf(`{"id": %d, `, id) + s[1:]
			}
			_, _ = c.Write([]byte(s + "\r\n"))
		}
		w(`{"QMP": {"version": {"qemu": {"major": 11, "minor": 1, "micro": 0}}, "capabilities": []}}`)
		sc := bufio.NewScanner(c)
		running := true
		for sc.Scan() {
			var m struct {
				ID        int               `json:"id"`
				Execute   string            `json:"execute"`
				Arguments map[string]string `json:"arguments"`
			}
			_ = json.Unmarshal(sc.Bytes(), &m)
			id = m.ID
			switch m.Execute {
			case "slow":
				time.Sleep(300 * time.Millisecond)
				w(`{"return": {"status": "late", "running": true}}`)
			case "qmp_capabilities":
				w(`{"return": {}}`)
			case "query-status":
				st := "paused"
				if running {
					st = "running"
				}
				w(`{"return": {"status": "` + st + `", "running": ` + map[bool]string{true: "true", false: "false"}[running] + `}}`)
			case "stop":
				running = false
				w(`{"timestamp": {"seconds": 1, "microseconds": 2}, "event": "STOP"}`)
				w(`{"return": {}}`)
			case "human-monitor-command":
				w(`{"return": "EAX=00000000 ` + m.Arguments["command-line"] + `\r\n"}`)
			default:
				w(`{"error": {"class": "CommandNotFound", "desc": "The command ` + m.Execute + ` has not been found"}}`)
			}
		}
	}()
	return l.Addr().String()
}

func TestQMPClient(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	q, err := DialQMP(ctx, fakeQMP(t))
	if err != nil {
		t.Fatal(err)
	}
	defer q.Close()
	if st, running, err := q.Status(ctx); err != nil || st != "running" || !running {
		t.Errorf("Status = %q %v %v", st, running, err)
	}
	if err := q.Execute(ctx, "stop", nil, nil); err != nil {
		t.Fatal(err)
	}
	select {
	case ev := <-q.Events():
		if ev.Name != "STOP" {
			t.Errorf("event %+v", ev)
		}
	case <-time.After(5 * time.Second):
		t.Error("no STOP event")
	}
	if st, running, _ := q.Status(ctx); st != "paused" || running {
		t.Errorf("after stop: %q %v", st, running)
	}
	if out, err := q.HMP(ctx, "info registers"); err != nil || !strings.Contains(out, "EAX=") {
		t.Errorf("HMP = %q, %v", out, err)
	}
	if err := q.Execute(ctx, "nonsense", nil, nil); err == nil || !strings.Contains(err.Error(), "has not been found") {
		t.Errorf("unknown command: %v", err)
	}
	q.Close()
	if err := q.Execute(ctx, "query-status", nil, nil); err == nil {
		t.Error("a command succeeded after Close")
	}
}

// bootSector is a hand-assembled 512-byte sector: it writes "OK\n" to COM1 and halts.
//
//	mov dx, 0x3f8 / mov al, 'O' / out dx, al / mov al, 'K' / out dx, al / mov al, 10 /
//	out dx, al / cli / hlt / jmp $-1
func bootSector() []byte {
	b := make([]byte, 512)
	copy(b, []byte{0xBA, 0xF8, 0x03, 0xB0, 'O', 0xEE, 0xB0, 'K', 0xEE, 0xB0, 0x0A, 0xEE, 0xFA, 0xF4, 0xEB, 0xFD})
	b[510], b[511] = 0x55, 0xAA
	return b
}

// writeImage writes bootSector to a new folder as boot.bin and returns the folder.
func writeImage(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "boot.bin"), bootSector(), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func needQEMU(t *testing.T) {
	t.Helper()
	if _, err := toolchain.LookPath("qemu-system-x86_64"); err != nil {
		t.Skip("qemu-system-x86_64 is not installed")
	}
}

func TestLaunchRunsTheMachine(t *testing.T) {
	needQEMU(t)
	root := writeImage(t)
	c := qemuConfig(t, "[qemu]\nmemory = \"16M\"\nboot_image = \"boot.bin\"\nextra_args = [\"-serial\", \"stdio\", \"-display\", \"none\", \"-no-reboot\"]\n")
	var mu sync.Mutex
	var out string
	inst, err := Launch(context.Background(), c.Qemu, Options{Root: root, OnOutput: func(s string) {
		mu.Lock()
		out += s
		mu.Unlock()
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Kill()
	deadline := time.Now().Add(10 * time.Second)
	for {
		mu.Lock()
		ok := strings.Contains(out, "OK\n")
		mu.Unlock()
		if ok {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("no serial output; got %q", out)
		}
		time.Sleep(20 * time.Millisecond)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, running, err := inst.QMP.Status(ctx); err != nil || !running {
		t.Errorf("status: running %v, %v", running, err)
	}
	regs, err := inst.QMP.HMP(ctx, "info registers")
	if err != nil || !strings.Contains(regs, "EIP=") {
		t.Errorf("info registers: %v\n%s", err, regs)
	}
	if err := inst.QMP.Execute(ctx, "stop", nil, nil); err != nil {
		t.Fatal(err)
	}
	if st, running, _ := inst.QMP.Status(ctx); running || st != "paused" {
		t.Errorf("after stop: %q", st)
	}
	inst.Stop()
	select {
	case <-inst.Done():
	default:
		t.Error("QEMU still running after Stop")
	}
}

func TestLaunchReportsProblems(t *testing.T) {
	root := t.TempDir()
	c := qemuConfig(t, "[qemu]\nboot_image = \"build/boot.bin\"\n")
	if _, err := Launch(context.Background(), c.Qemu, Options{Root: root}); err == nil || !strings.Contains(err.Error(), "build the project first") {
		t.Errorf("missing image: %v", err)
	}
	root = writeImage(t)
	c = qemuConfig(t, "[qemu]\nexecutable = \"qemu-system-nonesuch\"\nboot_image = \"boot.bin\"\n")
	if _, err := Launch(context.Background(), c.Qemu, Options{Root: root}); err == nil || !strings.Contains(err.Error(), "not installed") {
		t.Errorf("missing QEMU: %v", err)
	}
	needQEMU(t)
	c = qemuConfig(t, "[qemu]\nboot_image = \"boot.bin\"\nextra_args = [\"-no-such-option\"]\n")
	if _, err := Launch(context.Background(), c.Qemu, Options{Root: root}); err == nil || !strings.Contains(err.Error(), "no-such-option") {
		t.Errorf("bad option: %v", err)
	}
}

// TestLaunchReportsQEMUsOwnRefusal: QEMU that rejects its kernel exits while PyxForge connects;
// its own message must be the error, not the broken connection (a 64-bit ELF given to -kernel).
func TestLaunchReportsQEMUsOwnRefusal(t *testing.T) {
	needQEMU(t)
	root := t.TempDir()
	elf64 := make([]byte, 64)
	copy(elf64, "\x7fELF\x02\x01\x01")
	elf64[18] = 0x3e // EM_X86_64
	if err := os.WriteFile(filepath.Join(root, "kernel.elf"), elf64, 0o644); err != nil {
		t.Fatal(err)
	}
	c := qemuConfig(t, "[qemu]\nmemory = \"16M\"\nkernel = \"kernel.elf\"\nextra_args = [\"-display\", \"none\"]\n")
	_, err := Launch(context.Background(), c.Qemu, Options{Root: root})
	if err == nil || !strings.HasPrefix(err.Error(), "QEMU exited at once") {
		t.Errorf("error %v", err)
	}
}

// TestDefaultsArgs: the settings every project shares (Settings › Machine) add an accelerator
// and no window, unless the project's own extra_args choose them.
func TestDefaultsArgs(t *testing.T) {
	both := Defaults{Accel: AccelWHPX, Display: DisplayNone}
	for _, c := range []struct {
		project []string
		d       Defaults
		want    string
	}{
		{nil, Defaults{}, ""},
		{nil, both, "-accel whpx -display none"},
		{[]string{"-accel", "tcg"}, both, "-display none"},
		{[]string{"-enable-kvm"}, Defaults{Accel: AccelKVM}, ""},
		{[]string{"-machine", "q35,accel=kvm"}, Defaults{Accel: AccelKVM}, ""},
		{[]string{"-nographic"}, both, "-accel whpx"},
		{[]string{"-display", "gtk"}, Defaults{Display: DisplayNone}, ""},
		{[]string{"-serial", "stdio"}, Defaults{Accel: AccelKVM}, "-accel kvm"},
	} {
		if got := strings.Join(c.d.Args(c.project), " "); got != c.want {
			t.Errorf("%+v with %q: %q, want %q", c.d, c.project, got, c.want)
		}
	}
	// In the command line: after the project's arguments, before the debug stub's.
	cfg, err := config.Parse("[project]\nname = \"x\"\n[qemu]\nboot_image = \"b.bin\"\nextra_args = [\"-serial\", \"stdio\"]\n")
	if err != nil {
		t.Fatal(err)
	}
	line := strings.Join(Args(cfg.Qemu, t.TempDir(), true, "", both), " ")
	if !strings.Contains(line, "-serial stdio -accel whpx -display none -gdb tcp:127.0.0.1:1234 -S") {
		t.Errorf("command line: %s", line)
	}
}

// TestImagePathWithAComma: QEMU ends an option at a comma, so one in a path is written twice.
func TestImagePathWithAComma(t *testing.T) {
	c := qemuConfig(t, "[qemu]\nboot_image = \"boot.bin\"\n")
	root := filepath.FromSlash("/a,b/os")
	want := "format=raw,file=" + strings.ReplaceAll(filepath.Join(root, "boot.bin"), ",", ",,")
	if args := Args(c.Qemu, root, false, "", Defaults{}); !slices.Contains(args, want) {
		t.Errorf("%q lacks %q", args, want)
	}
}

// TestQMPLateReply: the reply to a command nobody waits for any more is not taken for the next
// command's.
func TestQMPLateReply(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	q, err := DialQMP(ctx, fakeQMP(t))
	if err != nil {
		t.Fatal(err)
	}
	defer q.Close()
	short, stop := context.WithTimeout(ctx, 50*time.Millisecond)
	defer stop()
	if err := q.Execute(short, "slow", nil, nil); err == nil {
		t.Fatal("the slow command did not time out")
	}
	for range 3 {
		if st, _, err := q.Status(ctx); err != nil || st != "running" {
			t.Errorf("Status after it = %q, %v", st, err)
		}
	}
}

// TestPumpKeepsReading: output with no line end, however long, is handed on as it comes and
// never stops the reading, which would stop the machine.
func TestPumpKeepsReading(t *testing.T) {
	pr, pw := io.Pipe()
	got := make(chan string, 1024)
	i := &Instance{}
	done := make(chan struct{})
	go func() { defer close(done); i.pump(pr, func(s string) { got <- s }) }()
	_, _ = pw.Write([]byte("login: "))
	select {
	case s := <-got:
		if s != "login: " {
			t.Errorf("got %q", s)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a prompt is not shown until its line ends")
	}
	go func() {
		_, _ = pw.Write([]byte(strings.Repeat("x", 3<<20)))
		_, _ = pw.Write([]byte("\nqemu: the end\n"))
		pw.Close()
	}()
	n := 0
	for open := true; open; {
		select {
		case s := <-got:
			n += len(s)
		case <-done:
			open = false
		case <-time.After(5 * time.Second):
			t.Fatalf("the reading stopped after %d bytes", n)
		}
	}
	if tail := i.tailText(); !strings.HasSuffix(tail, "\nqemu: the end") || len(tail) > tailBytes+2 {
		t.Errorf("the tail is %d bytes, ending %q", len(tail), tail[max(0, len(tail)-20):])
	}
}

// TestSerialInOrder: what is typed arrives in the order it was typed, and a machine that reads
// nothing does not hold up who types.
func TestSerialInOrder(t *testing.T) {
	pr, pw := io.Pipe()
	i := &Instance{stdin: pw, typed: make(chan []byte, 256), done: make(chan struct{})}
	go i.typeSerial()
	want := ""
	for n := range 200 {
		s := fmt.Sprintf("%d ", n)
		want += s
		if err := i.SendSerial([]byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	got := make([]byte, len(want))
	if _, err := io.ReadFull(pr, got); err != nil || string(got) != want {
		t.Errorf("read %q, %v", got, err)
	}
	var err error
	for n := 0; n < 1000 && err == nil; n++ {
		err = i.SendSerial([]byte("x"))
	}
	if err == nil {
		t.Error("typing at a machine that reads nothing never fails")
	}
	close(i.done)
}
