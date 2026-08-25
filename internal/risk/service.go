package risk

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"
)

type Signal struct {
	TenantID  string    `json:"tenant_id"`
	UserID    string    `json:"user_id"`
	IPHash    string    `json:"ip_hash"`
	UAHash    string    `json:"ua_hash"`
	Region    string    `json:"region"`
	Score     int       `json:"score"`
	CreatedAt time.Time `json:"created_at"`
}
type Service struct {
	mu      sync.Mutex
	signals []Signal
}

func NewService() *Service { return &Service{signals: []Signal{}} }
func Hash(v string) string { h := sha256.Sum256([]byte(v)); return hex.EncodeToString(h[:8]) }
func (s *Service) Record(_ context.Context, tenant, user, ip, ua, region string, score int) Signal {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := Signal{TenantID: tenant, UserID: user, IPHash: Hash(ip), UAHash: Hash(ua), Region: region, Score: score, CreatedAt: time.Now().UTC()}
	s.signals = append(s.signals, v)
	return v
}
func (s *Service) List(_ context.Context, tenant string) []Signal {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.signals[:0]
	for _, v := range s.signals {
		if v.TenantID == tenant {
			out = append(out, v)
		}
	}
	return out
}
