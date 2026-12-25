// Package command is PyxForge's command registry: every action the user can run from the
// command palette, a keybinding or a menu is registered here once, by ID.
package command

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
)

// Command is one runnable action.
type Command struct {
	ID       string
	Title    string
	Also     string // another name that finds it, such as the one it had before
	Category string
	Keys     string // keybinding as shown to the user, e.g. "Ctrl+Shift+P"; empty if none
	Run      func()
}

// Label is the text the palette shows and matches against.
func (c Command) Label() string {
	if c.Category == "" {
		return c.Title
	}
	return c.Category + ": " + c.Title
}

// Registry holds commands in registration order.
type Registry struct {
	cmds []Command
	byID map[string]int
}

// Add registers a command. A duplicate or empty ID is a programming error and panics.
func (r *Registry) Add(c Command) {
	if c.ID == "" || c.Run == nil {
		panic(fmt.Sprintf("command: %q needs an ID and a Run func", c.Title))
	}
	if r.byID == nil {
		r.byID = map[string]int{}
	}
	if _, dup := r.byID[c.ID]; dup {
		panic("command: duplicate ID " + c.ID)
	}
	r.byID[c.ID] = len(r.cmds)
	r.cmds = append(r.cmds, c)
}

// Run executes a command by ID and reports whether it exists.
func (r *Registry) Run(id string) bool {
	i, ok := r.byID[id]
	if ok {
		r.cmds[i].Run()
	}
	return ok
}

// Get returns a command by ID.
func (r *Registry) Get(id string) (Command, bool) {
	i, ok := r.byID[id]
	if !ok {
		return Command{}, false
	}
	return r.cmds[i], true
}

// SetKeys changes the key a command shows (Settings > Hotkeys rebinds it).
func (r *Registry) SetKeys(id, keys string) {
	if i, ok := r.byID[id]; ok {
		r.cmds[i].Keys = keys
	}
}

// All returns every command in registration order.
func (r *Registry) All() []Command { return append([]Command(nil), r.cmds...) }

// Search returns the commands matching query, best first. An empty query returns all commands
// in registration order.
func (r *Registry) Search(query string) []Command {
	query = strings.TrimSpace(query)
	if query == "" {
		return r.All()
	}
	type hit struct {
		c     Command
		score int
	}
	var hits []hit
	for _, c := range r.cmds {
		if s, ok := Score(query, c.Title, c.Category, c.Also); ok {
			hits = append(hits, hit{c, s})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].score > hits[j].score })
	out := make([]Command, len(hits))
	for i, h := range hits {
		out[i] = h.c
	}
	return out
}

// groupPenalty ranks a match that needs an item's group (a command's category, a file's folder)
// below matches in titles alone, so "theme" finds "Change Theme" before the entries of the
// Theme group (Enter applied "Theme: System" by surprise).
const groupPenalty = 10

// Score ranks an item for query by its title, or by its group and title together at a
// penalty, whichever is better. Other names it is found by count as its title does. ok is false
// when none matches.
func Score(query, title, group string, also ...string) (score int, ok bool) {
	better := func(text string, penalty int) {
		if s, matches := Match(query, text); matches && (!ok || s-penalty > score) {
			score, ok = s-penalty, true
		}
	}
	for _, name := range append([]string{title}, also...) {
		if name == "" {
			continue
		}
		better(name, 0)
		if group != "" {
			better(group+" "+name, groupPenalty)
		}
	}
	return score, ok
}

// Positions returns the indexes of the runes in text that Match pairs with query, for
// highlighting. It is nil when query does not match.
func Positions(query, text string) []int {
	at, _ := pair([]rune(strings.ToLower(query)), []rune(text))
	return at
}

// Match scores query against text as a case-insensitive subsequence; ok is false when the
// query's runes do not all occur in order. Matches at the start of the text and of words, and
// runs of consecutive matches, score highest; gaps cost a little; shorter texts win ties.
func Match(query, text string) (score int, ok bool) {
	q, t := []rune(strings.ToLower(query)), []rune(text)
	if len(q) == 0 {
		return 0, true
	}
	at, score := pair(q, t)
	if at == nil {
		return 0, false
	}
	return score - len(t)/16, true
}

// pair finds q's runes in t and says what their places are worth: the first of each in order, or
// all of them in one run where t has that and it is worth more, so that "layout" is the word in
// "Apply a layout" and not the l of "Apply" and what follows. at is nil when they are not all there.
func pair(q, t []rune) (at []int, score int) {
	at = make([]int, 0, len(q))
	for i := 0; i < len(t) && len(at) < len(q); i++ {
		if unicode.ToLower(t[i]) == q[len(at)] {
			at = append(at, i)
		}
	}
	if len(q) == 0 || len(at) < len(q) {
		return nil, 0
	}
	score = worth(t, at)
	for from := at[0] + 1; from+len(q) <= len(t); from++ {
		k := 0
		for k < len(q) && unicode.ToLower(t[from+k]) == q[k] {
			k++
		}
		if k < len(q) {
			continue
		}
		run := make([]int, len(q))
		for i := range run {
			run[i] = from + i
		}
		if s := worth(t, run); s > score {
			at, score = run, s
		}
	}
	return at, score
}

// worth adds up what the places at in t are worth to Match.
func worth(t []rune, at []int) (score int) {
	for k, i := range at {
		s := 1
		switch {
		case i == 0:
			s += 8
		case wordStart(t[i-1], t[i]):
			s += 6
		}
		if k > 0 {
			if gap := i - at[k-1] - 1; gap == 0 {
				s += 5
			} else {
				s -= min(gap, 3)
			}
		}
		score += s
	}
	return score
}

func wordStart(before, at rune) bool {
	switch before {
	case ' ', '-', '_', '/', '.', ':', '&', '+':
		return true
	}
	return unicode.IsLower(before) && unicode.IsUpper(at)
}
