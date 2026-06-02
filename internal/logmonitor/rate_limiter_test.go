package logmonitor

import (
	"testing"
	"time"
)

func TestPathRateLimiterBlocksWithinCooldown(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	limiter := NewPathRateLimiter(5, time.Minute, 10*time.Second)

	if !limiter.AllowAt("/checkout", start) {
		t.Fatal("first AllowAt() = false, want true")
	}
	if limiter.AllowAt("/checkout", start.Add(5*time.Second)) {
		t.Fatal("second AllowAt() inside cooldown = true, want false")
	}
	if !limiter.AllowAt("/checkout", start.Add(10*time.Second)) {
		t.Fatal("AllowAt() after cooldown = false, want true")
	}
}

func TestPathRateLimiterBlocksAtWindowLimitPerPath(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	limiter := NewPathRateLimiter(2, time.Minute, 0)

	if !limiter.AllowAt("/api", start) {
		t.Fatal("first /api AllowAt() = false, want true")
	}
	if !limiter.AllowAt("/api", start.Add(time.Second)) {
		t.Fatal("second /api AllowAt() = false, want true")
	}
	if limiter.AllowAt("/api", start.Add(2*time.Second)) {
		t.Fatal("third /api AllowAt() = true, want false")
	}
	if !limiter.AllowAt("/other", start.Add(2*time.Second)) {
		t.Fatal("/other AllowAt() = false, want true")
	}
}

func TestPathRateLimiterAllowsAfterWindow(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	limiter := NewPathRateLimiter(1, time.Minute, 0)

	if !limiter.AllowAt("/api", start) {
		t.Fatal("first AllowAt() = false, want true")
	}
	if limiter.AllowAt("/api", start.Add(30*time.Second)) {
		t.Fatal("AllowAt() inside window = true, want false")
	}
	if !limiter.AllowAt("/api", start.Add(61*time.Second)) {
		t.Fatal("AllowAt() after window = false, want true")
	}
}
