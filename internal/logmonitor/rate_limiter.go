package logmonitor

import (
	"sync"
	"time"
)

// PathRateLimiter limits alerts independently for each request path.
type PathRateLimiter struct {
	mu       sync.Mutex
	limit    int
	window   time.Duration
	cooldown time.Duration
	events   map[string][]time.Time
	last     map[string]time.Time
	now      func() time.Time
}

func NewPathRateLimiter(limit int, window time.Duration, cooldown time.Duration) *PathRateLimiter {
	if limit < 1 {
		limit = defaultAlertLimit
	}
	if window <= 0 {
		window = defaultAlertWindow
	}
	if cooldown < 0 {
		cooldown = defaultAlertCooldown
	}

	return &PathRateLimiter{
		limit:    limit,
		window:   window,
		cooldown: cooldown,
		events:   map[string][]time.Time{},
		last:     map[string]time.Time{},
		now:      time.Now,
	}
}

func (limiter *PathRateLimiter) Allow(path string) bool {
	return limiter.AllowAt(path, limiter.now())
}

func (limiter *PathRateLimiter) AllowAt(path string, now time.Time) bool {
	if path == "" {
		path = "/"
	}

	limiter.mu.Lock()
	defer limiter.mu.Unlock()

	if last, ok := limiter.last[path]; ok && limiter.cooldown > 0 && now.Sub(last) < limiter.cooldown {
		return false
	}

	cutoff := now.Add(-limiter.window)
	recent := limiter.events[path][:0]
	for _, eventTime := range limiter.events[path] {
		if !eventTime.Before(cutoff) {
			recent = append(recent, eventTime)
		}
	}
	limiter.events[path] = recent

	if len(recent) >= limiter.limit {
		return false
	}

	limiter.events[path] = append(limiter.events[path], now)
	limiter.last[path] = now
	return true
}
