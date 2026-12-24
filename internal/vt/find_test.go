package vt

import (
	"reflect"
	"testing"
)

// TestFind: a text is found in the history and on the screen, in any case unless asked, across a
// wrap, and after wide characters, which take two cells.
func TestFind(t *testing.T) {
	s := New(10, 3)
	feed(s, "an Error\r\n中中 error\r\n0123456error again\r\n")
	want := [][2]Pos{{{0, 3}, {0, 8}}, {{1, 5}, {1, 10}}, {{2, 7}, {3, 2}}}
	if got := s.Find("ERROR", false); !reflect.DeepEqual(got, want) {
		t.Errorf("found %v, want %v", got, want)
	}
	if got := s.Find("error", true); !reflect.DeepEqual(got, want[1:]) {
		t.Errorf("matching case: %v", got)
	}
	if got := s.Find("中 e", false); !reflect.DeepEqual(got, [][2]Pos{{{1, 2}, {1, 6}}}) {
		t.Errorf("a wide character: %v", got)
	}
	if got := s.Find("", false); got != nil {
		t.Errorf("nothing: %v", got)
	}
}
