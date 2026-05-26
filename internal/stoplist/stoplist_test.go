package stoplist

import (
	"fmt"
	"testing"

	"wb_test/internal/benchdata"
)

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

func BenchmarkStoplistContains(b *testing.B) {
	profiles := benchdata.Profiles()
	for _, profile := range profiles {
		b.Run(fmt.Sprintf("profile/%s/hit", profile.Name), func(b *testing.B) {
			if testing.Short() && benchdata.IsHeavyProfile(profile) {
				b.Skip("skip heavy profile in short mode")
			}
			words := benchdata.GenerateQueries(benchdata.MinInt(1000, profile.Queries))
			s := New(words)
			if len(words) == 0 {
				b.Skip("no words")
			}
			word := words[len(words)/2]

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = s.Contains(word)
			}
		})

		b.Run(fmt.Sprintf("profile/%s/miss", profile.Name), func(b *testing.B) {
			if testing.Short() && benchdata.IsHeavyProfile(profile) {
				b.Skip("skip heavy profile in short mode")
			}
			words := benchdata.GenerateQueries(benchdata.MinInt(1000, profile.Queries))
			s := New(words)
			miss := "missing_word"

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = s.Contains(miss)
			}
		})
	}
}
