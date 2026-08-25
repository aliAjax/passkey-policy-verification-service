package cose

import (
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"github.com/example/webauthn-verification-service/internal/platform"
)

func DecodePublicKey(encoded string) (ed25519.PublicKey, error) {
	b, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		if b2, e2 := base64.StdEncoding.DecodeString(encoded); e2 == nil {
			b = b2
		} else {
				return nil, fmt.Errorf("public key encoding: %v", err)
		}
	}
	if len(b) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("public key length: %w", platform.ErrInvalid)
	}
	return ed25519.PublicKey(b), nil
}
func EncodePublicKey(key ed25519.PublicKey) string { return base64.RawURLEncoding.EncodeToString(key) }
