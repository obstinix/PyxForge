package graphview

import (
	"fmt"
	"sort"
	"strings"

	"github.com/obstinix/PyxForge/internal/graph"
)

// Settings are everything the controls panel sets; a preset saves them by name.
type Settings struct {
	Query       string `json:"query"`
	Orphans     bool   `json:"orphans"`     // show nodes without links
	Attachments bool   `json:"attachments"` // show files that are not source or notes
	NotesOnly   bool   `json:"notesOnly"`
	// Symbols shows each code file's definitions and the calls between files. The
	// graph is built with them only while this is on (the host builds it again).
	Symbols     bool    `json:"symbols"`
	GroupBy     string  `json:"groupBy"` // "folder", "extension", "cluster", "query"
	Groups      []Group `json:"groups,omitempty"`
	Scheme      Scheme  `json:"scheme"`
	NodeSize    string  `json:"nodeSize"` // "uniform", "degree", "pagerank"
	SizeFactor  float64 `json:"sizeFactor"`
	LinkWidth   float64 `json:"linkWidth"`
	LinkOpacity float64 `json:"linkOpacity"`
	Arrows      bool    `json:"arrows"`
	LabelAt     float64 `json:"labelAt"` // the screen radius a node's label shows from
	Glow        string  `json:"glow"`    // "none", "hubs", "all"
	NodeCap     int     `json:"nodeCap"` // nodes shown before files gather into folders
	Forces      graph.Forces
}

// Group is a query whose matches take a colour (Groups > query).
type Group struct {
	Query  string `json:"query"`
	Colour int    `json:"colour"` // an index into the scheme's colours
}

// DefaultSettings are a new view's.
func DefaultSettings() Settings {
	return Settings{Orphans: false, Attachments: false, GroupBy: "folder", Scheme: SchemeSpectrum, NodeSize: "pagerank",
		SizeFactor: 1, LinkWidth: 1, LinkOpacity: 0.4, LabelAt: 7, Glow: "hubs", NodeCap: DefaultNodeCap, Forces: graph.DefaultForces}
}

// term is one word of a query.
type term struct {
	field, value string
	not          bool
}

// parseQuery splits a query into its words: path:x, ext:x, tag:x, a plain word (the name), and
// any of them with a leading - to exclude.
func parseQuery(q string) []term {
	var out []term
	for _, w := range strings.Fields(strings.ToLower(q)) {
		t := term{}
		if strings.HasPrefix(w, "-") && len(w) > 1 {
			t.not, w = true, w[1:]
		}
		if f, v, ok := strings.Cut(w, ":"); ok && (f == "path" || f == "ext" || f == "tag" || f == "file") {
			t.field, t.value = f, v
		} else {
			t.value = w
		}
		if t.field == "ext" {
			t.value = strings.TrimPrefix(t.value, ".")
		}
		if t.field == "tag" {
			t.value = strings.TrimPrefix(t.value, "#")
		}
		out = append(out, t)
	}
	return out
}

// matches reports whether a node fits every word of a query.
func matches(n graph.Node, terms []term) bool {
	for _, t := range terms {
		var hit bool
		switch t.field {
		case "path":
			hit = strings.Contains(strings.ToLower(n.ID), t.value)
		case "ext":
			hit = n.Ext == t.value
		case "tag":
			for _, tg := range n.Tags {
				if tg == t.value || strings.HasPrefix(tg, t.value+"/") {
					hit = true
				}
			}
		default: // the file name
			hit = strings.Contains(strings.ToLower(n.Name()), t.value)
		}
		if hit == t.not {
			return false
		}
	}
	return true
}

// sourceExt are files that state links (graph's parsers) or are text a project is made of:
// everything else is an attachment (images, binaries, archives), hidden unless asked for.
var sourceExt = map[string]bool{"c": true, "h": true, "cc": true, "cpp": true, "cxx": true, "hpp": true, "hh": true,
	"asm": true, "nasm": true, "s": true, "inc": true, "mac": true, "go": true, "rs": true, "py": true, "pyi": true,
	"js": true, "jsx": true, "ts": true, "tsx": true, "mjs": true, "cjs": true, "md": true, "markdown": true,
	"toml": true, "json": true, "yaml": true, "yml": true, "ld": true, "lds": true, "mod": true, "sum": true,
	"sh": true, "ps1": true, "txt": true, "html": true, "css": true, "lua": true, "zig": true, "java": true, "kt": true}

// Attachment reports whether a node is an attachment.
func Attachment(n graph.Node) bool { return n.Kind == graph.File && !sourceExt[n.Ext] }

// visible works out which nodes the settings show.
func visible(g *graph.Graph, m graph.Metrics, s Settings) []bool {
	terms := parseQuery(s.Query)
	out := make([]bool, len(g.Nodes))
	if len(g.Edges) == 0 {
		s.Orphans = true // nothing is linked: without them the graph would be empty
	}
	for i, n := range g.Nodes {
		switch {
		case s.NotesOnly && n.Kind != graph.Note:
		case !s.Symbols && n.Kind == graph.Symbol:
		case !s.Attachments && Attachment(n):
		case !s.Orphans && m.Degree[i] == 0:
		case !matches(n, terms):
		default:
			out[i] = true
		}
	}
	return out
}

// maxGroups is how many groups have a colour of their own: as many as a scheme has colours.
const maxGroups = 12

// groups gives each node its colour index under the settings (grouping).
func groups(g *graph.Graph, m graph.Metrics, s Settings) []int {
	out, _ := grouping(g, m, s)
	return out
}

// grouping gives each node the index of its group, and the groups their names. Folders,
// extensions and clusters are numbered by size, largest first, so the biggest groups get the
// scheme's first, most distinct colours; ties go by name. -1 is no group, or one past the
// scheme's colours.
func grouping(g *graph.Graph, m graph.Metrics, s Settings) ([]int, []string) {
	out := make([]int, len(g.Nodes))
	if s.GroupBy == "query" {
		var queries [][]term
		names := make([]string, maxGroups)
		for _, gr := range s.Groups {
			queries = append(queries, parseQuery(gr.Query))
			names[gr.Colour%maxGroups] = gr.Query
		}
		for i, n := range g.Nodes {
			out[i] = -1
			for qi, q := range queries {
				if len(q) > 0 && matches(n, q) {
					out[i] = s.Groups[qi].Colour % maxGroups
					break
				}
			}
		}
		return out, names
	}
	// Sizes count what the switches show, whatever is searched for: a search does not recolour.
	unsearched := s
	unsearched.Query = ""
	shown := visible(g, m, unsearched)
	var keys []string
	var title func(key string) string
	switch s.GroupBy {
	case "extension":
		for _, n := range g.Nodes {
			keys = append(keys, n.Ext)
		}
		title = func(k string) string {
			if k == "" {
				return "no extension"
			}
			return "." + k
		}
	case "cluster":
		top := map[string]int{} // a cluster goes by its most linked-to node
		for i := range g.Nodes {
			k := fmt.Sprintf("%09d", m.Cluster[i])
			keys = append(keys, k)
			if t, ok := top[k]; !ok || m.PageRank[i] > m.PageRank[t] {
				top[k] = i
			}
		}
		title = func(k string) string { return "around " + g.Nodes[top[k]].Name() }
	default:
		keys = folderKeys(g, shown)
		title = func(k string) string {
			if k == "." {
				return "project folder"
			}
			return k
		}
	}
	size := map[string]int{}
	for i, k := range keys {
		if shown[i] {
			size[k]++
		} else {
			size[k] += 0 // named, after those on view
		}
	}
	names := make([]string, 0, len(size))
	for k := range size {
		names = append(names, k)
	}
	sort.Slice(names, func(a, b int) bool {
		if size[names[a]] != size[names[b]] {
			return size[names[a]] > size[names[b]]
		}
		return names[a] < names[b]
	})
	rank := map[string]int{}
	for i, k := range names {
		rank[k] = i
		if i >= maxGroups {
			rank[k] = -1
		}
	}
	for i := range g.Nodes {
		out[i] = rank[keys[i]]
	}
	names = names[:min(len(names), maxGroups)]
	for i, k := range names {
		names[i] = title(k)
	}
	return out, names
}

// folderKeys puts each node in the folder it is told apart by: the top one, or, where one folder
// holds most of the project (internal/, src/), the folders in that one, and so on down. With the
// top folder alone nearly the whole graph had one colour.
func folderKeys(g *graph.Graph, shown []bool) []string {
	at := func(id string, depth int) string {
		parts := strings.Split(id, "/")
		if n := min(depth, len(parts)-1); n > 0 {
			return strings.Join(parts[:n], "/")
		}
		return "."
	}
	keys := make([]string, len(g.Nodes))
	size := map[string]int{}
	total := 0
	put := func(i int, key string) {
		keys[i] = key
		if shown[i] {
			size[key]++
		}
	}
	for i, n := range g.Nodes {
		put(i, at(n.ID, 1))
		if shown[i] {
			total++
		}
	}
	for depth := 2; depth <= 5; depth++ {
		split := ""
		for k, n := range size {
			if k != "." && n*5 > total*2 && (split == "" || n > size[split]) {
				split = k
			}
		}
		if split == "" {
			break
		}
		d := strings.Count(split, "/") + 2
		delete(size, split)
		for i, n := range g.Nodes {
			if keys[i] == split {
				put(i, at(n.ID, d))
			}
		}
		if size[split] > 0 && len(size) == 1 {
			break // its files lie in no further folder
		}
	}
	return keys
}
