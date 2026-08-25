package challenge

import (
	"sync"
	"time"
)

type Attempt struct {
	TenantID string    `json:"tenant_id"`
	UserID   string    `json:"user_id"`
	Kind     Kind      `json:"kind"`
	Success  bool      `json:"success"`
	At       time.Time `json:"at"`
}

type AttemptLog struct {
	mu       sync.RWMutex
	attempts []Attempt
}

func (l *AttemptLog) Append(a Attempt) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.attempts = append(l.attempts, a)
}

func (l *AttemptLog) Recent(tenant, user string, since time.Time) []Attempt {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := make([]Attempt, 0)
	for _, a := range l.attempts {
		if a.TenantID == tenant && a.UserID == user && !a.At.Before(since) {
			out = append(out, a)
		}
	}
	return out
}

func (l *AttemptLog) FailureCount(tenant, user string, since time.Time) int {
	n := 0
	for _, a := range l.Recent(tenant, user, since) {
		if !a.Success {
			n++
		}
	}
	return n
}
