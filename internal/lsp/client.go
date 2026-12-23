// Package lsp is the language-server client of PyxForge's native editor: JSON-RPC 2.0 over a
// server's standard input and output (Language Server Protocol 3.17), with the requests the
// editor uses (completion, hover, definition, references, rename, formatting, code actions)
// and the diagnostics a server publishes. Servers are separate programs (clangd, gopls,
// pyright, rust-analyzer); PyxForge finds them, it does not bundle them.
package lsp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/obstinix/PyxForge/internal/proc"
)

// Position in a document as the server counts it: a line and a character offset in the
// position encoding agreed at initialisation (UTF-32 when the server offers it, else UTF-16).
type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

// Range in a document.
type Range struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

// Location is a range in a file.
type Location struct {
	URI   string `json:"uri"`
	Range Range  `json:"range"`
}

// Diagnostic is a problem a server reports. Severity: 1 error, 2 warning, 3 information, 4 hint.
type Diagnostic struct {
	Range    Range  `json:"range"`
	Severity int    `json:"severity"`
	Message  string `json:"message"`
	Source   string `json:"source"`
}

// CompletionItem is one completion offer.
type CompletionItem struct {
	Label      string    `json:"label"`
	Detail     string    `json:"detail"`
	Kind       int       `json:"kind"`
	InsertText string    `json:"insertText"`
	FilterText string    `json:"filterText"`
	SortText   string    `json:"sortText"`
	TextEdit   *TextEdit `json:"textEdit"`
}

// TextEdit replaces a range with text.
type TextEdit struct {
	Range   Range  `json:"range"`
	NewText string `json:"newText"`
}

// WorkspaceEdit is a set of edits per file, as rename and code actions return them.
type WorkspaceEdit struct {
	Changes         map[string][]TextEdit `json:"changes"`
	DocumentChanges []struct {
		TextDocument struct {
			URI string `json:"uri"`
		} `json:"textDocument"`
		Edits []TextEdit `json:"edits"`
	} `json:"documentChanges"`
}

// Files returns the edits by file URI, from whichever form the server used.
func (w WorkspaceEdit) Files() map[string][]TextEdit {
	out := map[string][]TextEdit{}
	for u, e := range w.Changes {
		out[u] = append(out[u], e...)
	}
	for _, d := range w.DocumentChanges {
		out[d.TextDocument.URI] = append(out[d.TextDocument.URI], d.Edits...)
	}
	return out
}

// CodeAction is a fix or refactoring a server offers for a range.
type CodeAction struct {
	Title string         `json:"title"`
	Kind  string         `json:"kind"`
	Edit  *WorkspaceEdit `json:"edit"`
}

// Client is one running language server.
type Client struct {
	cmd  *exec.Cmd
	in   io.WriteCloser
	root string

	mu      sync.Mutex
	nextID  int
	pending map[int]chan response
	changes int // how many document changes were sent
	closed  bool
	err     error

	// Messages go out from a goroutine of their own: the editor sends them on the UI thread, and
	// a server that has stopped reading must not stop the window.
	out  []outgoing
	wake *sync.Cond // on mu: out has grown, or the client has closed

	// Encoding is "utf-32" or "utf-16", the position encoding agreed with the server.
	Encoding string
	// Name and Version are what the server says it is.
	Name, Version string
	caps          map[string]json.RawMessage

	// settings answer the server's workspace/configuration requests (Configure).
	settings any
	onDiag   func(*Client, string, []Diagnostic)
	// Done is closed when the server's process has ended.
	Done chan struct{}
}

// outgoing is a message waiting to be written. One with a key replaces the last message in the
// queue when that has the same key: a document's newer text makes the older one pointless.
type outgoing struct {
	msg map[string]any
	key string
	id  int // a request's, 0 for the rest
}

type response struct {
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// Start runs a server in root and initialises it. ctx bounds the start-up: a server that
// does not answer initialize in time is stopped and an error returned. onDiag, which may be nil,
// receives every textDocument/publishDiagnostics, from the client's reading goroutine.
func Start(ctx context.Context, root string, argv []string, onDiag func(c *Client, uri string, diags []Diagnostic)) (*Client, error) {
	if len(argv) == 0 {
		return nil, errors.New("lsp: no server command")
	}
	root = Canonical(root)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = root
	proc.Bind(cmd) // ends with PyxForge (D10)
	proc.NoWindow(cmd)
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	// Its standard error stays nil, which is the null device: with a pipe to discard it, Wait
	// would last as long as any child of the server's that holds the pipe open.
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	c := &Client{cmd: cmd, in: in, root: root, pending: map[int]chan response{}, onDiag: onDiag, Done: make(chan struct{})}
	c.wake = sync.NewCond(&c.mu)
	go c.send()
	go func() {
		if err := c.read(bufio.NewReader(out)); err != nil { // what follows cannot be understood
			c.fail(err)
			c.Kill()
		}
	}()
	go func() {
		err := cmd.Wait()
		c.fail(fmt.Errorf("lsp: %s ended: %v", filepath.Base(argv[0]), err))
		close(c.Done)
	}()
	if err := c.initialize(ctx); err != nil {
		c.Kill()
		return nil, err
	}
	return c, nil
}

func (c *Client) initialize(ctx context.Context) error {
	params := map[string]any{
		"processId": nil,
		"rootUri":   URI(c.root),
		"workspaceFolders": []map[string]string{
			{"uri": URI(c.root), "name": filepath.Base(c.root)},
		},
		"clientInfo": map[string]string{"name": "PyxForge"},
		"capabilities": map[string]any{
			"general": map[string]any{"positionEncodings": []string{"utf-32", "utf-16"}},
			"textDocument": map[string]any{
				"synchronization":    map[string]any{"didSave": true},
				"publishDiagnostics": map[string]any{"relatedInformation": false},
				"completion": map[string]any{
					"completionItem": map[string]any{"snippetSupport": false},
				},
				"hover":          map[string]any{"contentFormat": []string{"plaintext", "markdown"}},
				"definition":     map[string]any{},
				"references":     map[string]any{},
				"rename":         map[string]any{"prepareSupport": false},
				"formatting":     map[string]any{},
				"codeAction":     map[string]any{"codeActionLiteralSupport": map[string]any{"codeActionKind": map[string]any{"valueSet": []string{"quickfix", "refactor", "source"}}}},
				"documentSymbol": map[string]any{"hierarchicalDocumentSymbolSupport": true},
			},
			"workspace": map[string]any{"workspaceFolders": true, "applyEdit": false},
		},
	}
	var res struct {
		Capabilities map[string]json.RawMessage `json:"capabilities"`
		ServerInfo   struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"serverInfo"`
	}
	if err := c.Call(ctx, "initialize", params, &res); err != nil {
		return fmt.Errorf("lsp: initialize: %w", err)
	}
	c.caps = res.Capabilities
	c.Name, c.Version = res.ServerInfo.Name, res.ServerInfo.Version
	c.Encoding = "utf-16"
	if raw, ok := res.Capabilities["positionEncoding"]; ok {
		var e string
		if json.Unmarshal(raw, &e) == nil && e == "utf-32" {
			c.Encoding = "utf-32"
		}
	}
	return c.Notify("initialized", map[string]any{})
}

// Supports reports whether the server announced a capability, such as "hoverProvider".
func (c *Client) Supports(capability string) bool {
	raw, ok := c.caps[capability]
	return ok && string(raw) != "false" && string(raw) != "null"
}

func (c *Client) fail(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return
	}
	c.closed, c.err, c.out = true, err, nil
	c.wake.Broadcast()
	for id, ch := range c.pending {
		close(ch)
		delete(c.pending, id)
	}
}

// Err is why the client stopped, or nil while it runs.
func (c *Client) Err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.err
}

// write queues a message for the server; send writes it. It never blocks.
func (c *Client) write(msg map[string]any, key string) error {
	msg["jsonrpc"] = "2.0"
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return c.err
	}
	if n := len(c.out); key != "" && n > 0 && c.out[n-1].key == key {
		c.out[n-1].msg = msg
		return nil
	}
	id, _ := msg["id"].(int) // a reply's is the server's own, as raw JSON
	c.out = append(c.out, outgoing{msg, key, id})
	c.wake.Signal()
	return nil
}

// unqueue forgets a request given up on, and reports whether it had not been sent yet. The
// document changes on either side of it in the queue may then be one.
func (c *Client) unqueue(id int) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.pending, id)
	i := slices.IndexFunc(c.out, func(m outgoing) bool { return m.id == id })
	if i < 0 {
		return false
	}
	from := i
	if i > 0 && i+1 < len(c.out) && c.out[i-1].key != "" && c.out[i-1].key == c.out[i+1].key {
		from--
	}
	c.out = slices.Delete(c.out, from, i+1)
	return true
}

// send writes queued messages, in order, until the client closes.
func (c *Client) send() {
	for {
		c.mu.Lock()
		for len(c.out) == 0 && !c.closed {
			c.wake.Wait()
		}
		if c.closed {
			c.mu.Unlock()
			return
		}
		m := c.out[0]
		c.out = c.out[1:]
		c.mu.Unlock()
		body, err := json.Marshal(m.msg)
		if err != nil {
			continue // a request then times out; only our own types are sent
		}
		if _, err = fmt.Fprintf(c.in, "Content-Length: %d\r\n\r\n", len(body)); err == nil {
			_, err = c.in.Write(body)
		}
		if err != nil {
			c.fail(fmt.Errorf("lsp: the server no longer reads: %w", err))
			c.Kill()
			return
		}
	}
}

// Notify sends a notification.
func (c *Client) Notify(method string, params any) error { return c.notify(method, params, "") }

func (c *Client) notify(method string, params any, key string) error {
	return c.write(map[string]any{"method": method, "params": params}, key)
}

// The answers that mean "ask again": what the server was working from changed while it worked
// (rust-analyzer says so for as long as it is loading a project), or it dropped the request.
const (
	contentModified = -32801
	serverCancelled = -32802
)

// askAgainAfter is the wait before a request is sent again.
const askAgainAfter = 200 * time.Millisecond

// Call sends a request and decodes its result into out (which may be nil). A request the server
// put off is sent again until it is answered or ctx ends, unless a document has changed
// meanwhile: its positions are then those of the text before.
func (c *Client) Call(ctx context.Context, method string, params any, out any) error {
	c.mu.Lock()
	changes := c.changes
	c.mu.Unlock()
	for {
		code, err := c.call(ctx, method, params, out)
		if code != contentModified && code != serverCancelled {
			return err
		}
		select {
		case <-time.After(askAgainAfter):
		case <-ctx.Done():
			return err
		}
		c.mu.Lock()
		changed := c.changes != changes
		c.mu.Unlock()
		if changed {
			return err
		}
	}
}

// call sends a request once. code is the server's error code, 0 when it gave none.
func (c *Client) call(ctx context.Context, method string, params any, out any) (code int, err error) {
	c.mu.Lock()
	if c.closed {
		defer c.mu.Unlock()
		return 0, c.err
	}
	c.nextID++
	id := c.nextID
	ch := make(chan response, 1)
	c.pending[id] = ch
	c.mu.Unlock()
	if err := c.write(map[string]any{"id": id, "method": method, "params": params}, ""); err != nil {
		return 0, err // closed meanwhile, which has emptied pending
	}
	select {
	case r, ok := <-ch:
		if !ok {
			return 0, c.Err()
		}
		if r.Error != nil {
			return r.Error.Code, fmt.Errorf("%s: %s (%d)", method, r.Error.Message, r.Error.Code)
		}
		if out != nil && len(r.Result) > 0 && string(r.Result) != "null" {
			return 0, json.Unmarshal(r.Result, out)
		}
		return 0, nil
	case <-ctx.Done():
		if !c.unqueue(id) {
			_ = c.Notify("$/cancelRequest", map[string]int{"id": id})
		}
		return 0, ctx.Err()
	}
}

// maxMessage is the longest message read from a server; the largest real ones (completion in a
// large project) are a few megabytes.
const maxMessage = 256 << 20

// read handles the server's messages until its output ends (nil) or stops making sense.
func (c *Client) read(r *bufio.Reader) error {
	for {
		n := -1
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return nil
			}
			line = strings.TrimSpace(line)
			if line == "" {
				break
			}
			if k, v, ok := strings.Cut(line, ":"); ok && strings.EqualFold(k, "Content-Length") {
				if n, err = strconv.Atoi(strings.TrimSpace(v)); err != nil || n < 0 || n > maxMessage {
					return fmt.Errorf("lsp: the server sent Content-Length:%s", v)
				}
			}
		}
		if n < 0 {
			continue
		}
		body := make([]byte, n)
		if _, err := io.ReadFull(r, body); err != nil {
			return nil
		}
		var msg struct {
			ID     *json.RawMessage `json:"id"`
			Method string           `json:"method"`
			Params json.RawMessage  `json:"params"`
			response
		}
		if json.Unmarshal(body, &msg) != nil {
			continue
		}
		switch {
		case msg.Method != "" && msg.ID != nil: // a request from the server
			c.answer(*msg.ID, msg.Method, msg.Params)
		case msg.Method == "textDocument/publishDiagnostics":
			var p struct {
				URI         string       `json:"uri"`
				Diagnostics []Diagnostic `json:"diagnostics"`
			}
			if json.Unmarshal(msg.Params, &p) == nil && c.onDiag != nil {
				c.onDiag(c, p.URI, p.Diagnostics)
			}
		case msg.ID != nil:
			var id int
			if json.Unmarshal(*msg.ID, &id) != nil {
				continue
			}
			c.mu.Lock()
			ch := c.pending[id]
			delete(c.pending, id)
			c.mu.Unlock()
			if ch != nil {
				ch <- msg.response
			}
		}
	}
}

// answer replies to the requests servers send clients: configuration gets empty settings,
// progress tokens and registrations are accepted, anything else is refused.
func (c *Client) answer(id json.RawMessage, method string, params json.RawMessage) {
	reply := map[string]any{"id": id}
	switch method {
	case "workspace/configuration": // each item's section from Settings, null when unset
		var p struct {
			Items []struct {
				Section string `json:"section"`
			} `json:"items"`
		}
		_ = json.Unmarshal(params, &p)
		c.mu.Lock()
		settings := c.settings
		c.mu.Unlock()
		out := make([]any, len(p.Items))
		for i, it := range p.Items {
			out[i] = section(settings, it.Section)
		}
		reply["result"] = out
	case "window/workDoneProgress/create", "client/registerCapability", "client/unregisterCapability":
		reply["result"] = nil
	case "workspace/workspaceFolders":
		reply["result"] = []map[string]string{{"uri": URI(c.root), "name": filepath.Base(c.root)}}
	default:
		reply["error"] = map[string]any{"code": -32601, "message": "not supported by PyxForge"}
	}
	_ = c.write(reply, "")
}

// Shutdown asks the server to exit and waits for it, killing it if it has not ended by the
// time ctx is done.
func (c *Client) Shutdown(ctx context.Context) {
	if c.Err() == nil {
		if c.Call(ctx, "shutdown", nil, nil) == nil {
			_ = c.Notify("exit", nil)
		}
	}
	select {
	case <-c.Done:
	case <-ctx.Done():
		c.Kill()
		select {
		case <-c.Done:
		case <-time.After(2 * time.Second): // the system has not ended it; do not hang with it
		}
	}
}

// Kill ends the server's process at once, and the processes it started: npm's launchers, for
// one, are a cmd.exe with the server as its child.
func (c *Client) Kill() {
	select {
	case <-c.Done:
		return // its process ID may be another program's by now
	default:
	}
	kids := proc.Descendants(c.cmd.Process.Pid)
	_ = c.cmd.Process.Kill()
	for _, pid := range kids {
		_ = proc.Terminate(pid)
	}
}

// URI is the file: URI of a path, spelled the one way a server sees it: absolute, with links
// resolved and Windows short (8.3) names spelled out. A server that met a file under two
// spellings reports it twice (clangd did, under a short temporary folder, on CI).
func URI(path string) string {
	p := Canonical(path)
	p = filepath.ToSlash(p)
	if runtime.GOOS == "windows" {
		p = "/" + p
	}
	return (&url.URL{Scheme: "file", Path: p}).String()
}

// Canonical is path made absolute, with links resolved and short names spelled out; a path that
// does not exist (yet) keeps its last element as given.
func Canonical(path string) string {
	p, err := filepath.Abs(path)
	if err != nil {
		p = path
	}
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	if dir := filepath.Dir(p); dir != p {
		if r, err := filepath.EvalSymlinks(dir); err == nil {
			return filepath.Join(r, filepath.Base(p))
		}
	}
	return p
}

// Path is the file path of a file: URI.
func Path(uri string) string {
	u, err := url.Parse(uri)
	if err != nil || u.Scheme != "file" {
		return ""
	}
	p := u.Path
	if runtime.GOOS == "windows" {
		p = strings.TrimPrefix(p, "/")
	}
	return filepath.FromSlash(p)
}

// timeout is how long one interactive request may take before the editor gives up on it.
const timeout = 5 * time.Second

// Context returns a context for one interactive request.
func Context() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), timeout)
}

// Configure gives the server its settings, and answers its later requests for them. nil does
// nothing.
func (c *Client) Configure(settings any) error {
	if settings == nil {
		return nil
	}
	c.mu.Lock()
	c.settings = settings
	c.mu.Unlock()
	return c.Notify("workspace/didChangeConfiguration", map[string]any{"settings": settings})
}

// section looks up a dotted section ("python.analysis") in nested settings maps.
func section(settings any, name string) any {
	cur := settings
	if name == "" {
		return cur
	}
	for _, part := range strings.Split(name, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[part]
	}
	return cur
}
