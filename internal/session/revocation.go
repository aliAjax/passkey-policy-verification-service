package session

import (
	"sync"
	"time"
)

type Revocation struct {
	TokenID   string    `json:"token_id"`
	Reason    string    `json:"reason"`
	RevokedAt time.Time `json:"revoked_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

type RevocationStore struct {
	mu     sync.RWMutex
	values map[string]Revocation
}

func NewRevocationStore() *RevocationStore { return &RevocationStore{values: map[string]Revocation{}} }

func (s *RevocationStore) Revoke(item Revocation) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[item.TokenID] = item
}

func (s *RevocationStore) IsRevoked(tokenID string, now time.Time) bool {
	s.mu.RLock()
	item, ok := s.values[tokenID]
	s.mu.RUnlock()
	return ok && now.Before(item.ExpiresAt)
}

func (s *RevocationStore) Cleanup(now time.Time) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	removed := 0
	for id, item := range s.values {
		if !now.Before(item.ExpiresAt) {
			delete(s.values, id)
			removed++
		}
	}
	return removed
}
