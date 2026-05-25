package stoplist

import "testing"

func TestStoplistAddRemoveContains(t *testing.T) {
	s := New([]string{"  Hello  World "})
	if !s.Contains("hello world") {
		t.Fatalf("expected word to be present")
	}
	if !s.Contains("HELLO   WORLD") {
		t.Fatalf("expected normalized word to be present")
	}
	if s.Contains("missing") {
		t.Fatalf("unexpected word present")
	}

	added := s.Add("foo")
	if !added || !s.Contains("foo") {
		t.Fatalf("failed to add word")
	}
	if s.Add("FOO") {
		t.Fatalf("expected duplicate add to return false")
	}

	removed := s.Remove("foo")
	if !removed || s.Contains("foo") {
		t.Fatalf("failed to remove word")
	}
	if s.Remove("foo") {
		t.Fatalf("expected duplicate remove to return false")
	}
}

func TestStoplistList(t *testing.T) {
	s := New([]string{"b", "a", "c"})
	items := s.List()
	if len(items) != 3 {
		t.Fatalf("list len = %d, want 3", len(items))
	}
	if items[0] != "a" || items[1] != "b" || items[2] != "c" {
		t.Fatalf("list order = %v, want [a b c]", items)
	}
}
