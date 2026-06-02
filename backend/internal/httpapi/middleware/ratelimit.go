package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/crucible/crucible/internal/httpapi/respond"
)

type bucket struct {
	tokens    float64
	lastCheck time.Time
}

// RateLimiter implements a token-bucket rate limiter keyed by IP address.
type RateLimiter struct {
	mu       sync.Mutex
	buckets  map[string]*bucket
	rate     float64 // tokens per second
	capacity float64
}

// NewRateLimiter creates a rate limiter with the given requests per minute.
func NewRateLimiter(requestsPerMinute int) *RateLimiter {
	rate := float64(requestsPerMinute) / 60.0
	return &RateLimiter{
		buckets:  make(map[string]*bucket),
		rate:     rate,
		capacity: float64(requestsPerMinute),
	}
}

// Allow checks if a request from the given IP should be allowed.
func (l *RateLimiter) Allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	b, ok := l.buckets[ip]
	if !ok {
		b = &bucket{tokens: l.capacity, lastCheck: time.Now()}
		l.buckets[ip] = b
	}

	now := time.Now()
	elapsed := now.Sub(b.lastCheck).Seconds()
	b.lastCheck = now
	b.tokens += elapsed * l.rate
	if b.tokens > l.capacity {
		b.tokens = l.capacity
	}

	if b.tokens < 1 {
		return false
	}

	b.tokens--
	return true
}

// Limit returns an HTTP middleware that rate-limits requests per IP.
func (l *RateLimiter) Limit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr
		if !l.Allow(ip) {
			w.Header().Set("Retry-After", "60")
			respond.Error(w, http.StatusTooManyRequests, "rate limit exceeded")
			return
		}
		next.ServeHTTP(w, r)
	})
}
