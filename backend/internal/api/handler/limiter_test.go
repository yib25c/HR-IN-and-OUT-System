package handlers

import (
	"testing"
	"time"
)

func TestFailureLimiter(t *testing.T) {
	now := time.Unix(0, 0)
	l := newFailureLimiter(2, time.Minute)
	l.now = func() time.Time { return now }

	if !l.reserve("a") || !l.reserve("a") || l.reserve("a") {
		t.Fatal("limit should be 2")
	}
	if !l.reserve("b") {
		t.Fatal("keys must be independent")
	}
	l.release("a")
	if !l.reserve("a") {
		t.Fatal("release should free a slot")
	}
	now = now.Add(2 * time.Minute)
	if !l.reserve("a") {
		t.Fatal("window should expire")
	}
	if _, ok := l.entries["b"]; ok {
		t.Fatal("expired keys should be swept")
	}
}
