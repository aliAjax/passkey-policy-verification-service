package registration

import (
	"context"
	"fmt"
	"github.com/example/webauthn-verification-service/internal/challenge"
	"github.com/example/webauthn-verification-service/internal/cose"
	"github.com/example/webauthn-verification-service/internal/credential"
	"github.com/example/webauthn-verification-service/internal/platform"
	"github.com/example/webauthn-verification-service/internal/rp"
	"strings"
)

type Service struct {
	rps         *rp.Service
	challenges  *challenge.Service
	credentials credential.Repository
	clock       platform.Clock
}

func NewService(r *rp.Service, c *challenge.Service, cr credential.Repository, clock platform.Clock) *Service {
	return &Service{rps: r, challenges: c, credentials: cr, clock: clock}
}
func (s *Service) Options(ctx context.Context, tenant, user, userName, rpID string) (challenge.Challenge, error) {
	if err := s.rps.ValidateOrigin(ctx, tenant, rpID, "https://"+rpID); err != nil {
		return challenge.Challenge{}, fmt.Errorf("rp validation: %w", err)
	}
	return s.challenges.Issue(ctx, tenant, user, rpID, challenge.Registration)
}
func (s *Service) Verify(ctx context.Context, tenant, user, challengeValue, origin, credentialID, publicKeyEncoded, device string) (credential.Credential, error) {
	if strings.TrimSpace(origin) == "" || credentialID == "" {
		return credential.Credential{}, platform.ErrInvalid
	}
	ch, err := s.challenges.Consume(ctx, challengeValue, challenge.Registration, tenant)
	if err != nil {
		return credential.Credential{}, err
	}
	if !strings.HasPrefix(origin, "https://") && origin != "http://localhost" {
		return credential.Credential{}, platform.ErrUnauthorized
	}
	if err := s.rps.ValidateOrigin(ctx, tenant, ch.RPId, origin); err != nil {
		return credential.Credential{}, fmt.Errorf("registration origin: %w", err)
	}
	key, err := cose.DecodePublicKey(publicKeyEncoded)
	if err != nil {
		return credential.Credential{}, err
	}
	cr := credential.Credential{ID: credentialID, TenantID: tenant, UserID: user, DeviceName: device, PublicKey: key, CreatedAt: s.clock.Now()}
	if err := s.credentials.Save(ctx, cr); err != nil {
		return credential.Credential{}, fmt.Errorf("save credential: %w", err)
	}
	return cr, nil
}
