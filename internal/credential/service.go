package credential

import (
	"context"
	"fmt"
	"strings"

	"github.com/example/webauthn-verification-service/internal/platform"
)

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) Rename(ctx context.Context, tenant, id, name string) (Credential, error) {
	if strings.TrimSpace(name) == "" || len(name) > 100 {
		return Credential{}, platform.ErrInvalid
	}
	c, err := s.repo.Get(ctx, tenant, id)
	if err != nil {
		return Credential{}, fmt.Errorf("get credential: %w", err)
	}
	c.DeviceName = strings.TrimSpace(name)
	if err := s.repo.Update(ctx, c); err != nil {
		return Credential{}, fmt.Errorf("rename credential: %w", err)
	}
	return c, nil
}

func (s *Service) Revoke(ctx context.Context, tenant, id string) (Credential, error) {
	c, err := s.repo.Get(ctx, tenant, id)
	if err != nil {
		return Credential{}, fmt.Errorf("get credential: %w", err)
	}
	if c.Revoked {
		return c, nil
	}
	c.Revoked = true
	if err := s.repo.Update(ctx, c); err != nil {
		return Credential{}, fmt.Errorf("revoke credential: %w", err)
	}
	return c, nil
}

func (s *Service) Restore(ctx context.Context, tenant, id string) (Credential, error) {
	c, err := s.repo.Get(ctx, tenant, id)
	if err != nil {
		return Credential{}, fmt.Errorf("get credential: %w", err)
	}
	c.Revoked = false
	c.CounterAnomaly = false
	if err := s.repo.Update(ctx, c); err != nil {
		return Credential{}, fmt.Errorf("restore credential: %w", err)
	}
	return c, nil
}

func (s *Service) BatchRevoke(ctx context.Context, tenant string, ids []string) (int, []string) {
	count := 0
	failed := make([]string, 0)
	for _, id := range ids {
		if _, err := s.Revoke(ctx, tenant, id); err != nil {
			failed = append(failed, id)
			continue
		}
		count++
	}
	return count, failed
}
