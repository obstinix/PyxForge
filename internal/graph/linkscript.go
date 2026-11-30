package graph

import (
	"path"
	"regexp"
	"strings"
)

// Linker scripts (Phase 12): a GNU ld script names the files it reads (INCLUDE, INPUT,
// GROUP), the objects its sections are filled from (*boot.o(.text)), and where the program
// starts (ENTRY). Each becomes a link: to the file, to the source an object is compiled from,
// and to the entry's symbol when symbols are on. An object the project has no single source
// for is listed as unresolved, never guessed.

var (
	ldComment = regexp.MustCompile(`(?s)/\*.*?\*/`)
	ldInclude = regexp.MustCompile(`\bINCLUDE\s+"?([^\s";)]+)"?`)
	ldInput   = regexp.MustCompile(`\b(?:INPUT|GROUP)\s*\(([^)]*)\)`)
	ldEntry   = regexp.MustCompile(`\bENTRY\s*\(\s*([A-Za-z_.$][\w.$]*)\s*\)`)
	// An input-section description's file pattern: boot.o( or *boot.o( or path/boot.o (.
	ldObject = regexp.MustCompile(`([A-Za-z0-9_.*/\\-]*[A-Za-z0-9_-]\.o(?:bj)?)\s*\(`)
)

// parseLD reads a linker script's references.
func parseLD(src string) []ref {
	src = ldComment.ReplaceAllString(src, " ")
	var out []ref
	for _, m := range ldInclude.FindAllStringSubmatch(src, -1) {
		out = append(out, ref{ref: m[1], kind: "include", lang: "ld"})
	}
	for _, m := range ldInput.FindAllStringSubmatch(src, -1) {
		for _, f := range strings.FieldsFunc(m[1], func(r rune) bool { return r == ' ' || r == ',' || r == '\t' || r == '\n' }) {
			if f == "AS_NEEDED" || strings.HasPrefix(f, "-l") || strings.HasPrefix(f, "AS_NEEDED(") {
				continue // a library from the search path: not the project's
			}
			kind := "input"
			if strings.HasSuffix(f, ".o") || strings.HasSuffix(f, ".obj") {
				kind = "object"
			}
			out = append(out, ref{ref: f, kind: kind, lang: "ld"})
		}
	}
	for _, m := range ldObject.FindAllStringSubmatch(src, -1) {
		out = append(out, ref{ref: strings.TrimLeft(m[1], "*"), kind: "object", lang: "ld"})
	}
	for _, m := range ldEntry.FindAllStringSubmatch(src, -1) {
		out = append(out, ref{ref: m[1], kind: "entry", lang: "ld"})
	}
	return out
}

// sourceExts are the files an object can be compiled from.
var sourceExts = map[string]bool{"c": true, "cc": true, "cpp": true, "cxx": true, "s": true, "asm": true, "nasm": true, "rs": true, "go": true}

// resolveLD ties a linker script's reference to a file, or for an entry to a symbol node.
func (e *env) resolveLD(from string, r ref) (string, bool) {
	dir := dirOf(from)
	switch r.kind {
	case "include", "input":
		for _, d := range []string{dir, ""} {
			if id, ok := clean(d, r.ref); ok && e.has(id) {
				return id, true
			}
		}
	case "object":
		// boot.o, kernel.c.o or obj/boot.o: the source with that stem. One in the project is
		// it; several, the one beside the script; otherwise none.
		stem := strings.TrimSuffix(strings.TrimSuffix(path.Base(strings.ReplaceAll(r.ref, `\`, "/")), ".obj"), ".o")
		if ext := path.Ext(stem); ext != "" && sourceExts[strings.ToLower(ext[1:])] {
			stem = strings.TrimSuffix(stem, ext)
		}
		var found []string
		for ext := range sourceExts {
			found = append(found, e.byBase[strings.ToLower(stem+"."+ext)]...)
		}
		switch {
		case len(found) == 1:
			return found[0], true
		case len(found) > 1:
			var near []string
			for _, f := range found {
				if dirOf(f) == dir {
					near = append(near, f)
				}
			}
			if len(near) == 1 {
				return near[0], true
			}
		}
	case "entry":
		if ids := e.symbols[r.ref]; len(ids) == 1 {
			return ids[0], true
		}
	}
	return "", false
}
