package rp

import (
	"context"
	"fmt"
	"github.com/example/webauthn-verification-service/internal/platform"
	"strings"
)

type Service struct {
	repo  Repository
	clock platform.Clock
}

func NewService(repo Repository, clock platform.Clock) *Service {
	return &Service{repo: repo, clock: clock}
}
func (s *Service) Create(ctx context.Context, c Config) (Config, error) {
	if strings.TrimSpace(c.TenantID) == "" || strings.TrimSpace(c.RPID) == "" || len(c.Origins) == 0 {
		return Config{}, platform.ErrInvalid
	}
	c.ID = platform.NewID("rp")
	c.Version = 1
	c.Enabled = true
	c.CreatedAt = s.clock.Now()
	if err := s.repo.Save(ctx, c); err != nil {
		return Config{}, fmt.Errorf("create rp: %w", err)
	}
	return c, nil
}
func (s *Service) ValidateOrigin(ctx context.Context, tenant, rpID, origin string) error {
	list, err := s.repo.List(ctx, tenant)
	if err != nil {
		return err
	}
	for _, c := range list {
		if c.RPID == rpID && c.Enabled && c.AllowsOrigin(origin) {
			return nil
		}
	}
	return fmt.Errorf("origin %s: %w", origin, platform.ErrUnauthorized)
}
