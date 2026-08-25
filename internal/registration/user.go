package registration

import (
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/example/webauthn-verification-service/internal/platform"
)

type UserEntity struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
}

func (u UserEntity) Validate() error {
	if strings.TrimSpace(u.ID) == "" || strings.TrimSpace(u.Name) == "" {
		return platform.ErrInvalid
	}
	if len(u.ID) > 128 || len(u.Name) > 256 || len(u.DisplayName) > 256 {
		return platform.ErrInvalid
	}
	return nil
}

func (u UserEntity) WebAuthnID() string { return base64.RawURLEncoding.EncodeToString([]byte(u.ID)) }

func DecodeUserHandle(value string) (string, error) {
	b, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return "", fmt.Errorf("decode user handle: %w", err)
	}
	if len(b) == 0 || len(b) > 128 {
		return "", platform.ErrInvalid
	}
	return string(b), nil
}

type ExcludedCredential struct {
	ID         string   `json:"id"`
	Type       string   `json:"type"`
	Transports []string `json:"transports,omitempty"`
}

func BuildExclusions(ids []string, transports []string) []ExcludedCredential {
	result := make([]ExcludedCredential, 0, len(ids))
	for _, id := range ids {
		if strings.TrimSpace(id) == "" {
			continue
		}
		result = append(result, ExcludedCredential{ID: id, Type: "public-key", Transports: append([]string(nil), transports...)})
	}
	return result
}
