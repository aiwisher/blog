package chat

import (
	"testing"
	"time"
)

func TestUserLimiter(t *testing.T) {
	now := time.Unix(1000, 0)
	limiter := NewUserLimiter(1, 5)
	limiter.now = func() time.Time { return now }

	for i := 0; i < 5; i++ {
		if !limiter.Allow(1) {
			t.Fatalf("burst message %d should be allowed", i+1)
		}
	}
	if limiter.Allow(1) {
		t.Fatal("6th message should be rate limited")
	}
	now = now.Add(time.Second)
	if !limiter.Allow(1) {
		t.Fatal("message after refill should be allowed")
	}
	if !limiter.Allow(2) {
		t.Fatal("another user should have independent bucket")
	}
}

func TestConnLimiter(t *testing.T) {
	limiter := NewConnLimiter(2)
	if !limiter.Acquire("1.1.1.1") || !limiter.Acquire("1.1.1.1") {
		t.Fatal("first two connections should be allowed")
	}
	if limiter.Acquire("1.1.1.1") {
		t.Fatal("third connection from same IP should be rejected")
	}
	if !limiter.Acquire("2.2.2.2") {
		t.Fatal("other IP should be allowed")
	}
	limiter.Release("1.1.1.1")
	if !limiter.Acquire("1.1.1.1") {
		t.Fatal("connection should be allowed after release")
	}
}
