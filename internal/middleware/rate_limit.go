package middleware

import (
	"sync"
	"time"
)

type RateLimiter struct {
	mu      sync.Mutex
	limit   int
	buckets map[string]rateBucket
}

type rateBucket struct {
	windowStart time.Time
	count       int
}

func NewRateLimiter(limit int) *RateLimiter {
	return &RateLimiter{limit: limit, buckets: make(map[string]rateBucket)}
}

func (l *RateLimiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now().UTC()
	bucket := l.buckets[key]
	if now.Sub(bucket.windowStart) >= time.Minute {
		bucket = rateBucket{windowStart: now}
	}
	bucket.count++
	l.buckets[key] = bucket
	l.prune(now)
	return bucket.count <= l.limit
}

func (l *RateLimiter) prune(now time.Time) {
	for key, bucket := range l.buckets {
		if now.Sub(bucket.windowStart) > time.Minute {
			delete(l.buckets, key)
		}
	}
}
