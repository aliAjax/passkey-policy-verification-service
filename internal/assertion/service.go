package assertion

import (
	"context"
	"fmt"
	"github.com/example/webauthn-verification-service/internal/challenge"
	"github.com/example/webauthn-verification-service/internal/cose"
	"github.com/example/webauthn-verification-service/internal/credential"
	"github.com/example/webauthn-verification-service/internal/platform"
)

type Service struct {
	challenges  *challenge.Service
	credentials credential.Repository
	clock       platform.Clock
}

func NewService(c *challenge.Service, r credential.Repository, clock platform.Clock) *Service {
	return &Service{challenges: c, credentials: r, clock: clock}
}
func (s *Service) Options(ctx context.Context, tenant, user, rpID string) (challenge.Challenge, error) {
	return s.challenges.Issue(ctx, tenant, user, rpID, challenge.Authentication)
}
func (s *Service) Verify(ctx context.Context, tenant, user, value, credentialID, clientData, authenticator, signature string) (credential.Credential, error) {
	if value == "" || credentialID == "" {
		return credential.Credential{}, platform.ErrInvalid
	}
	if _, err := s.challenges.Consume(ctx, value, challenge.Authentication, tenant); err != nil {
		return credential.Credential{}, err
	}
	cr, err := s.credentials.Get(ctx, tenant, credentialID)
	if err != nil {
		return credential.Credential{}, err
	}
	if cr.Revoked {
		return credential.Credential{}, fmt.Errorf("credential revoked: %w", platform.ErrUnauthorized)
	}
	if cr.UserID != user {
		return credential.Credential{}, platform.ErrUnauthorized
	}
	if err := cose.Verify(cr.PublicKey, []byte(clientData), []byte(authenticator), signature); err != nil {
		return credential.Credential{}, fmt.Errorf("assertion: %w", err)
	}
	cr.SignCount++
	now := s.clock.Now()
	cr.LastUsedAt = &now
	if err := s.credentials.Update(ctx, cr); err != nil {
		return credential.Credential{}, fmt.Errorf("update counter: %w", err)
	}
	return cr, nil
}
