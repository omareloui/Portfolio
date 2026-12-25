package admin

import (
	"sync"
	"time"
)

const (
	loginAttempts = 5
	loginWindow   = 15 * time.Minute
	loginMaxKeys  = 4096
)

// loginLimiter allows loginAttempts failures per IP per loginWindow.
// Bounded: when full, expired entries are dropped, then arbitrary ones.
type loginLimiter struct {
	mu sync.Mutex
	m  map[string]*attempts
}

type attempts struct {
	n     int
	since time.Time
}

func newLoginLimiter() *loginLimiter { return &loginLimiter{m: map[string]*attempts{}} }

// allow counts an attempt from ip. first is true only on the attempt that
// crosses the limit, so a lockout is reported once per window.
func (l *loginLimiter) allow(ip string) (ok, first bool) {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	a, ok := l.m[ip]
	if !ok || now.Sub(a.since) > loginWindow {
		if len(l.m) >= loginMaxKeys {
			for k, v := range l.m {
				if now.Sub(v.since) > loginWindow || len(l.m) >= loginMaxKeys {
					delete(l.m, k)
				}
			}
		}
		a = &attempts{since: now}
		l.m[ip] = a
	}
	a.n++
	return a.n <= loginAttempts, a.n == loginAttempts+1
}

func (l *loginLimiter) reset(ip string) {
	l.mu.Lock()
	delete(l.m, ip)
	l.mu.Unlock()
}
