package antifraud

import (
	"testing"
	"time"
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
