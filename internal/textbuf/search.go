package textbuf

import (
	"bytes"
	"unicode"
	"unicode/utf8"
)

// FindOptions say how text is searched.
type FindOptions struct {
	MatchCase bool
	WholeWord bool
}

// Search lists every match of text in the document, in order and not overlapping. A match is
// within one line. Letters are compared one by one, so a letter whose lower case is longer than
// it is (İ) does not move the matches after it.
func (b *Buffer) Search(text string, o FindOptions) []Range {
	if text == "" || bytes.ContainsRune([]byte(text), '\n') {
		return nil
	}
	q := []rune(text)
	if !o.MatchCase {
		lower(q)
	}
	qb := []byte(string(q))
	ascii := isASCII(qb)
	var out []Range
	var low []byte
	for l, line := range b.lines {
		if b.latin1 || !isASCII(line) {
			if o.MatchCase && !b.latin1 && !bytes.Contains(line, qb) {
				continue
			}
			out = b.searchRunes(out, l, q, o)
			continue
		}
		if !ascii {
			continue
		}
		if !o.MatchCase {
			low = append(low[:0], line...)
			for i, c := range low {
				if 'A' <= c && c <= 'Z' {
					low[i] = c + 'a' - 'A'
				}
			}
			line = low
		}
		for at := 0; ; {
			i := bytes.Index(line[at:], qb)
			if i < 0 {
				break
			}
			i += at
			end := i + len(qb)
			if o.WholeWord && (i > 0 && isWord(rune(line[i-1])) || end < len(line) && isWord(rune(line[end]))) {
				at = i + 1
				continue
			}
			out = append(out, Range{Pos{l, i}, Pos{l, end}})
			at = end
		}
	}
	return out
}

// searchRunes is Search in one line that is not plain ASCII.
func (b *Buffer) searchRunes(out []Range, l int, q []rune, o FindOptions) []Range {
	line := b.Line(l)
	if !o.MatchCase {
		lower(line)
	}
next:
	for i := 0; i+len(q) <= len(line); i++ {
		for k, r := range q {
			if line[i+k] != r {
				continue next
			}
		}
		end := i + len(q)
		if o.WholeWord && (i > 0 && isWord(line[i-1]) || end < len(line) && isWord(line[end])) {
			continue
		}
		out = append(out, Range{Pos{l, i}, Pos{l, end}})
		i = end - 1
	}
	return out
}

func lower(r []rune) {
	for i, c := range r {
		r[i] = unicode.ToLower(c)
	}
}

func isASCII(b []byte) bool {
	for _, c := range b {
		if c >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

func isWord(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

// ReplaceAll replaces every match of text with with, as one undo step, and reports how many it
// replaced: none in a read-only document.
func (b *Buffer) ReplaceAll(text, with string, o FindOptions) int {
	if b.ReadOnly {
		return 0
	}
	all := b.Search(text, o)
	b.Seal()
	for i := len(all) - 1; i >= 0; i-- {
		b.Replace(all[i], with)
	}
	b.Seal()
	return len(all)
}
