package graph

import (
	"os"
	"path/filepath"
	"regexp"

	"github.com/obstinix/PyxForge/internal/outline"
)

// Symbol nodes (Phase 12, Options.Symbols): each code file's definitions (functions, types,
// labels, as internal/outline finds them) become nodes under their file, joined to it by a
// "defines" edge; a file that calls a function or jumps to a label defined in another file is
// joined to that symbol by a "calls" edge. A name defined in more than one file links nowhere:
// which one is meant cannot be read from the text. Static and best effort, as the rest.

const (
	maxSymbolsPerFile = 300
	maxSymbols        = 50000
)

// symbolExts are the files whose definitions become symbols (Markdown headings do not).
var symbolExts = map[string]bool{"c": true, "h": true, "cc": true, "cpp": true, "hpp": true, "asm": true,
	"nasm": true, "s": true, "inc": true, "go": true, "rs": true, "py": true}

var (
	cCall   = regexp.MustCompile(`\b([A-Za-z_]\w*)\s*\(`)
	asmCall = regexp.MustCompile(`(?mi)^\s*(?:[A-Za-z_.$][\w.$@]*:\s*)?(?:call|jmp|j[a-z]{1,3})\s+(?:near\s+|far\s+|short\s+)?([A-Za-z_.$][\w.$@]*)\s*(?:;|$)`)
)

// addSymbols adds the code files' definitions as symbol nodes and indexes them by name. It runs
// after the walk, before references are parsed, so a linker script's ENTRY can find its symbol.
func (g *Graph) addSymbols() {
	g.env.symbols = map[string][]string{}
	g.env.symbolsOn = true
	files := len(g.Nodes)
	for i := 0; i < files && len(g.Nodes) < files+maxSymbols; i++ {
		n := g.Nodes[i]
		if n.Kind != File || !symbolExts[n.Ext] {
			continue
		}
		data, err := os.ReadFile(filepath.Join(g.Root, filepath.FromSlash(n.ID)))
		if err != nil || len(data) > 2<<20 {
			continue
		}
		added := 0
		for _, it := range outline.Scan(n.ID, string(data)) {
			if added == maxSymbolsPerFile || len(g.Nodes) >= files+maxSymbols {
				break
			}
			id := n.ID + "#" + it.Name
			if _, ok := g.index[id]; ok {
				continue
			}
			g.index[id] = len(g.Nodes)
			g.Nodes = append(g.Nodes, Node{ID: id, Kind: Symbol, Ext: n.Ext, Dir: n.Dir})
			g.env.symbols[it.Name] = append(g.env.symbols[it.Name], id)
			added++
		}
	}
}

// symbolEdges adds each file's "defines" edges to its symbols, and its "calls" edges to
// functions and labels defined in other files.
func (g *Graph) symbolEdges() {
	owner := func(sym int) int {
		id := g.Nodes[sym].ID
		for k := len(id) - 1; k >= 0; k-- {
			if id[k] == '#' {
				if f, ok := g.index[id[:k]]; ok {
					return f
				}
				break
			}
		}
		return -1
	}
	for j, n := range g.Nodes {
		if n.Kind != Symbol {
			continue
		}
		if f := owner(j); f >= 0 {
			g.out[f] = append(g.out[f], Edge{From: f, To: j, Kind: "defines"})
		}
	}
	for i, n := range g.Nodes {
		if n.Kind != File || !symbolExts[n.Ext] {
			continue
		}
		var re *regexp.Regexp
		switch n.Ext {
		case "c", "h", "cc", "cpp", "hpp":
			re = cCall
		case "asm", "nasm", "s", "inc":
			re = asmCall
		default:
			continue
		}
		data, err := os.ReadFile(filepath.Join(g.Root, filepath.FromSlash(n.ID)))
		if err != nil || len(data) > 2<<20 {
			continue
		}
		src := string(data)
		if re == cCall {
			src = stripCComments(src)
		}
		seen := map[int]bool{}
		for _, m := range re.FindAllStringSubmatch(src, -1) {
			ids := g.env.symbols[m[1]]
			if len(ids) != 1 {
				continue
			}
			j := g.index[ids[0]]
			if seen[j] || owner(j) == i {
				continue
			}
			seen[j] = true
			g.out[i] = append(g.out[i], Edge{From: i, To: j, Kind: "calls"})
		}
	}
}
