package antifraud

import (
	"fmt"
	"testing"
	"time"

	"wb_test/internal/benchdata"
)

func TestDeduperAllow(t *testing.T) {
	d, err := New(20*time.Second, 10*time.Second)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	now := time.Unix(100, 0)
	if !d.AllowAt("u1", "q1", now, now) {
		t.Fatalf("first event should pass")
	}
	if d.AllowAt("u1", "q1", now, now) {
		t.Fatalf("duplicate event should be blocked")
	}
	if !d.AllowAt("u2", "q1", now, now) {
		t.Fatalf("different user should pass")
	}

	now2 := now.Add(10 * time.Second)
	if !d.AllowAt("u1", "q1", now2, now2) {
		t.Fatalf("new bucket should pass")
	}
}

func TestDeduperWindowExpiry(t *testing.T) {
	d, err := New(20*time.Second, 10*time.Second)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	start := time.Unix(100, 0)
	now := start.Add(25 * time.Second)
	if d.AllowAt("u1", "q1", start, now) {
		t.Fatalf("event outside window should be rejected")
	}
}

func BenchmarkDeduperAllow(b *testing.B) {
	profiles := benchdata.Profiles()
	for _, profile := range profiles {
		b.Run(fmt.Sprintf("profile/%s", profile.Name), func(b *testing.B) {
			if testing.Short() && benchdata.IsHeavyProfile(profile) {
				b.Skip("skip heavy profile in short mode")
			}
			d, err := New(profile.Window, profile.Bucket)
			if err != nil {
				b.Fatalf("New() error = %v", err)
			}
			users := benchdata.GenerateUsers(benchdata.MinInt(1000, profile.Users))
			queries := benchdata.GenerateQueries(benchdata.MinInt(1000, profile.Queries))
			if len(users) == 0 || len(queries) == 0 {
				b.Skip("no data")
			}
			now := time.Now()

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				user := users[i%len(users)]
				query := queries[i%len(queries)]
				_ = d.AllowAt(user, query, now, now)
			}
		})
	}
}
