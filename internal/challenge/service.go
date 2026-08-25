package challenge

import (
	"context"
	"fmt"
	"github.com/example/webauthn-verification-service/internal/platform"
	"time"
)

type Service struct {
	repo  Repository
	clock platform.Clock
	ttl   time.Duration
}

func NewService(repo Repository, clock platform.Clock, ttl time.Duration) *Service {
	return &Service{repo: repo, clock: clock, ttl: ttl}
}
func (s *Service) Issue(ctx context.Context, tenant, user, rp string, kind Kind) (Challenge, error) {
	if tenant == "" || rp == "" {
		return Challenge{}, platform.ErrInvalid
	}
	c := Challenge{ID: platform.NewID("ch"), TenantID: tenant, UserID: user, RPId: rp, Value: platform.NewChallenge(), Kind: kind, ExpiresAt: s.clock.Now().Add(s.ttl)}
	if err := s.repo.Save(ctx, c); err != nil {
		return Challenge{}, fmt.Errorf("issue challenge: %w", err)
	}
	return c, nil
}
func (s *Service) Consume(ctx context.Context, value string, kind Kind, tenant string) (Challenge, error) {
	c, err := s.repo.Consume(ctx, value, kind, tenant)
	if err != nil {
		return Challenge{}, fmt.Errorf("consume challenge: %w", err)
	}
	return c, nil
}
