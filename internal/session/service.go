package session

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"github.com/example/webauthn-verification-service/internal/platform"
	"sync"
	"time"
)

type Token struct {
	Value     string    `json:"token"`
	TenantID  string    `json:"tenant_id"`
	UserID    string    `json:"user_id"`
	ExpiresAt time.Time `json:"expires_at"`
	Revoked   bool      `json:"revoked"`
}
type Service struct {
	mu     sync.Mutex
	ttl    time.Duration
	tokens map[string]Token
}

func NewService(ttl time.Duration) *Service { return &Service{ttl: ttl, tokens: map[string]Token{}} }
func (s *Service) Issue(_ context.Context, tenant, user string) (Token, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return Token{}, fmt.Errorf("token random: %w", err)
	}
	t := Token{Value: base64.RawURLEncoding.EncodeToString(b), TenantID: tenant, UserID: user, ExpiresAt: time.Now().UTC().Add(s.ttl)}
	s.mu.Lock()
	s.tokens[t.Value] = t
	s.mu.Unlock()
	return t, nil
}
func (s *Service) Revoke(_ context.Context, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tokens[value]
	if !ok {
		return platform.ErrNotFound
	}
	t.Revoked = true
	s.tokens[value] = t
	return nil
}
func (s *Service) Validate(_ context.Context, value string) (Token, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tokens[value]
	if !ok || t.Revoked || !time.Now().Before(t.ExpiresAt) {
		return Token{}, platform.ErrUnauthorized
	}
	return t, nil
}
