package audit

import (
	"context"
	"github.com/example/webauthn-verification-service/internal/platform"
	"sync"
	"time"
)

type Event struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	UserID    string    `json:"user_id,omitempty"`
	Kind      string    `json:"kind"`
	Success   bool      `json:"success"`
	Reason    string    `json:"reason,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}
type Service struct {
	mu     sync.RWMutex
	events []Event
	clock  platform.Clock
}

func NewService(clock platform.Clock) *Service { return &Service{clock: clock, events: []Event{}} }
func (s *Service) Record(_ context.Context, e Event) Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	e.ID = platform.NewID("audit")
	e.CreatedAt = s.clock.Now()
	s.events = append(s.events, e)
	return e
}
func (s *Service) List(_ context.Context, tenant string) []Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := s.events[:0]
	for _, e := range s.events {
		if e.TenantID == tenant {
			out = append(out, e)
		}
	}
	return out
}
