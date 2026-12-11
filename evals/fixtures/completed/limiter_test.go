package ratelimit

import (
	"testing"
	"time"
)

func TestAllow(t *testing.T) {
	limiter := New(time.Minute)
	now := time.Unix(0, 0)
	if !limiter.Allow("a", now) {
		t.Fatal("first request was rejected")
	}
	if limiter.Allow("a", now.Add(time.Second)) {
		t.Fatal("second request within the interval was allowed")
	}
	if !limiter.Allow("a", now.Add(2*time.Minute)) {
		t.Fatal("request after the interval was rejected")
	}
}
