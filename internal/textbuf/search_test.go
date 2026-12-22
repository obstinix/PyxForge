package textbuf

import (
	"fmt"
	"strings"
	"testing"
)

func TestSearch(t *testing.T) {
	at := func(r []Range) string {
		var s []string
		for _, r := range r {
			s = append(s, fmt.Sprintf("%d:%d-%d", r.Start.Line, r.Start.Col, r.End.Col))
		}
		return strings.Join(s, " ")
	}
	for _, c := range []struct {
		text, query string
		o           FindOptions
		want        string
	}{
		{"one Two one\nthree one", "one", FindOptions{MatchCase: true}, "0:0-3 0:8-11 1:6-9"},
		{"one Two one", "two", FindOptions{}, "0:4-7"},
		{"one Two one", "two", FindOptions{MatchCase: true}, ""},
		{"aaaa", "aa", FindOptions{}, "0:0-2 0:2-4"},
		{"cat concat cat_ cat", "cat", FindOptions{WholeWord: true}, "0:0-3 0:16-19"},
		{"été Été", "ÉTÉ", FindOptions{}, "0:0-3 0:4-7"},
		{"né nés né", "né", FindOptions{WholeWord: true}, "0:0-2 0:7-9"},
		// İ is one letter whose lower case, as a string, is two: the match after it stays put.
		{"İİİ foo", "foo", FindOptions{}, "0:4-7"},
		{"İİİ foo", "foo", FindOptions{WholeWord: true}, "0:4-7"},
		{"x", "", FindOptions{}, ""},
		{"a\nb", "a\nb", FindOptions{}, ""},
	} {
		if got := at(New(c.text).Search(c.query, c.o)); got != c.want {
			t.Errorf("%q in %q %+v: %s, want %s", c.query, c.text, c.o, got, c.want)
		}
	}
	bin := &Buffer{latin1: true, ReadOnly: true}
	bin.setData([]byte("\xe9t\xe9 abc"))
	if got := at(bin.Search("ÉT", FindOptions{})); got != "0:0-2" {
		t.Errorf("in a binary file: %s", got)
	}
}

// TestReplaceAll: every match goes in one undo step; a read-only document has none replaced and
// says so.
func TestReplaceAll(t *testing.T) {
	const text = "one Two one\nthree one"
	b := New(text)
	if n := b.ReplaceAll("one", "one!", FindOptions{MatchCase: true}); n != 3 || b.Text() != "one! Two one!\nthree one!" {
		t.Errorf("replaced %d: %q", n, b.Text())
	}
	if b.Undo(); b.Text() != text {
		t.Errorf("undo gave %q", b.Text())
	}
	b.ReadOnly = true
	if n := b.ReplaceAll("one", "x", FindOptions{}); n != 0 || b.Text() != text {
		t.Errorf("read-only: %d replaced, %q", n, b.Text())
	}
}

func BenchmarkSearch(b *testing.B) {
	buf := New(strings.Repeat("\tif err := s.explorer.Create(entry.Text, dir); err != nil {\n", 200000))
	b.SetBytes(int64(buf.Size()))
	for b.Loop() {
		if len(buf.Search("nothing here", FindOptions{})) != 0 {
			b.Fatal("found")
		}
	}
}
