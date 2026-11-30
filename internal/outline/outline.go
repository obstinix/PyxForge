// Package outline finds the definitions in a source file without a language server: functions,
// types, classes, assembly labels and Markdown headings, by a pattern per language. The Outline
// panel shows them when no server answers, and the project graph's symbol nodes are made from
// them (Phase 12). Best effort and static: nothing is run.
package outline

import (
	"path/filepath"
	"regexp"
	"strings"
)

// Item is one definition: its name, what it is ("function", "type", "class", "label",
// "heading"), its 0-based line, and how deep it sits (a heading's level).
type Item struct {
	Name  string
	Kind  string
	Line  int
	Depth int
}

// patterns find definitions by extension: the name is the last group.
var patterns = map[string][]struct {
	kind string
	re   *regexp.Regexp
}{
	".c": {{"function", regexp.MustCompile(`^[A-Za-z_][\w \t\*]*?\b([A-Za-z_]\w*)\s*\([^;]*\)\s*\{?\s*$`)}},
	".go": {{"function", regexp.MustCompile(`^func\s+(?:\([^)]*\)\s*)?([A-Za-z_]\w*)`)},
		{"type", regexp.MustCompile(`^type\s+([A-Za-z_]\w*)`)}},
	".rs": {{"function", regexp.MustCompile(`^\s*(?:pub(?:\([^)]*\))?\s+)?(?:async\s+)?fn\s+([A-Za-z_]\w*)`)},
		{"type", regexp.MustCompile(`^\s*(?:pub\s+)?(?:struct|enum|trait)\s+([A-Za-z_]\w*)`)}},
	".py": {{"function", regexp.MustCompile(`^\s*(?:async\s+)?def\s+([A-Za-z_]\w*)`)},
		{"class", regexp.MustCompile(`^\s*class\s+([A-Za-z_]\w*)`)}},
	".asm": {{"label", regexp.MustCompile(`^([A-Za-z_.$][\w.$@]*):`)}},
	".md":  {{"heading", regexp.MustCompile(`^(#{1,6}\s+.+)$`)}},
}

func init() {
	for _, alias := range [][2]string{{".h", ".c"}, {".cpp", ".c"}, {".cc", ".c"}, {".hpp", ".c"},
		{".s", ".asm"}, {".S", ".asm"}, {".nasm", ".asm"}, {".markdown", ".md"}} {
		patterns[alias[0]] = patterns[alias[1]]
	}
}

var cKeywords = map[string]bool{"if": true, "for": true, "while": true, "switch": true, "return": true, "sizeof": true}

// Scan lists the definitions in text, a file at path (the extension picks the patterns).
func Scan(path, text string) []Item {
	pats := patterns[strings.ToLower(filepath.Ext(path))]
	if pats == nil {
		pats = patterns[filepath.Ext(path)]
	}
	if pats == nil {
		return nil
	}
	var out []Item
	for i, line := range strings.Split(text, "\n") {
		for _, p := range pats {
			m := p.re.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			name := m[len(m)-1]
			if cKeywords[name] {
				continue
			}
			depth := 0
			if p.kind == "heading" {
				depth = max(strings.Index(name, " ")-1, 0)
				name = strings.TrimLeft(name, "# ")
			}
			out = append(out, Item{Name: name, Kind: p.kind, Line: i, Depth: depth})
			break
		}
	}
	return out
}
