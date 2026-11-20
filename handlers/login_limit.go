package handlers

import (
	"errors"
	"strings"
	"sync"
	"time"
)

var ErrLoginRateLimited = errors.New("too many sign-in attempts; wait a minute and try again")

type loginWindow struct {
	count   int
	expires time.Time
}
type loginLimiter struct {
	mu      sync.Mutex
	entries map[string]loginWindow
}

var signInAttempts = loginLimiter{entries: make(map[string]loginWindow)}

// Account-level throttling does not trust a client-supplied proxy header.
func (l *loginLimiter) allow(email string, now time.Time) bool {
	key := strings.ToLower(strings.TrimSpace(email))
	l.mu.Lock()
	defer l.mu.Unlock()
	window, exists := l.entries[key]
	if !exists && len(l.entries) >= 10000 {
		for candidate, entry := range l.entries {
			if !entry.expires.After(now) {
				delete(l.entries, candidate)
			}
		}
		if len(l.entries) >= 10000 {
			return false
		}
	}
	if !window.expires.After(now) {
		window = loginWindow{expires: now.Add(time.Minute)}
	}
	if window.count >= 30 {
		return false
	}
	window.count++
	l.entries[key] = window
	return true
}
