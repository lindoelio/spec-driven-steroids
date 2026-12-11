package ratelimit

import "time"

// Limiter allows one request per interval per client.
type Limiter struct {
	interval time.Duration
	last     map[string]time.Time
}

func New(interval time.Duration) *Limiter {
	return &Limiter{interval: interval, last: map[string]time.Time{}}
}

func (l *Limiter) Allow(client string, now time.Time) bool {
	previous, ok := l.last[client]
	if ok && now.Sub(previous) < l.interval {
		return false
	}
	l.last[client] = now
	return true
}
