package session

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/example/webauthn-verification-service/internal/platform"
)

type Claims struct {
	TenantID     string   `json:"tenant_id"`
	UserID       string   `json:"user_id"`
	CredentialID string   `json:"credential_id"`
	Audience     []string `json:"audience"`
	IssuedAt     int64    `json:"issued_at"`
	ExpiresAt    int64    `json:"expires_at"`
	TokenID      string   `json:"token_id"`
}

func NewClaims(tenant, user, credentialID string, audience []string, now time.Time, ttl time.Duration) Claims {
	return Claims{TenantID: tenant, UserID: user, CredentialID: credentialID, Audience: append([]string(nil), audience...), IssuedAt: now.Unix(), ExpiresAt: now.Add(ttl).Unix(), TokenID: platform.NewID("session")}
}

func (c Claims) Validate(now time.Time, audience string) error {
	if c.TenantID == "" || c.UserID == "" || c.TokenID == "" {
		return platform.ErrInvalid
	}
	if now.Unix() >= c.ExpiresAt {
		return platform.ErrExpired
	}
	for _, allowed := range c.Audience {
		if allowed == audience {
			return nil
		}
	}
	return platform.ErrUnauthorized
}

func EncodeClaims(c Claims) (string, error) {
	b, err := json.Marshal(c)
	if err != nil {
		return "", fmt.Errorf("marshal claims: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func DecodeClaims(value string) (Claims, error) {
	b, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(value))
	if err != nil {
		return Claims{}, fmt.Errorf("decode claims: %w", err)
	}
	var c Claims
	if err := json.Unmarshal(b, &c); err != nil {
		return Claims{}, fmt.Errorf("unmarshal claims: %w", err)
	}
	return c, nil
}
