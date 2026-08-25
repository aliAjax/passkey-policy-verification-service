package challenge

import (
	"fmt"
	"time"

	"github.com/example/webauthn-verification-service/internal/platform"
)

type Policy struct {
	RegistrationTTL    time.Duration
	AuthenticationTTL  time.Duration
	MaximumOutstanding int
}

func DefaultPolicy() Policy {
	return Policy{RegistrationTTL: 5 * time.Minute, AuthenticationTTL: 2 * time.Minute, MaximumOutstanding: 8}
}

func (p Policy) TTL(kind Kind) (time.Duration, error) {
	switch kind {
	case Registration:
		return p.RegistrationTTL, nil
	case Authentication:
		return p.AuthenticationTTL, nil
	default:
		return 0, fmt.Errorf("challenge kind %q: %w", kind, platform.ErrInvalid)
	}
}

func (p Policy) Validate() error {
	if p.RegistrationTTL <= 0 || p.AuthenticationTTL <= 0 || p.MaximumOutstanding <= 0 {
		return platform.ErrInvalid
	}
	return nil
}
