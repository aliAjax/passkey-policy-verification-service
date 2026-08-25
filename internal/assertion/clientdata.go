package assertion

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/example/webauthn-verification-service/internal/platform"
)

type ClientData struct {
	Type        string `json:"type"`
	Challenge   string `json:"challenge"`
	Origin      string `json:"origin"`
	CrossOrigin bool   `json:"crossOrigin,omitempty"`
}

func ParseClientData(encoded string) (ClientData, []byte, error) {
	raw, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return ClientData{}, nil, fmt.Errorf("decode client data: %w", err)
	}
	if len(raw) == 0 || len(raw) > 64<<10 {
		return ClientData{}, nil, fmt.Errorf("client data size: %w", platform.ErrInvalid)
	}
	var data ClientData
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	if err := decoder.Decode(&data); err != nil {
		return ClientData{}, nil, fmt.Errorf("parse client data: %w", err)
	}
	if data.Type == "" || data.Challenge == "" || data.Origin == "" {
		return ClientData{}, nil, fmt.Errorf("client data fields: %w", platform.ErrInvalid)
	}
	return data, raw, nil
}

func ValidateClientData(data ClientData, expectedType, challenge, origin string) error {
	if data.Type != expectedType {
		return fmt.Errorf("client data type: %w", platform.ErrInvalid)
	}
	if data.Challenge != challenge {
		return fmt.Errorf("client data challenge: %w", platform.ErrUnauthorized)
	}
	if data.Origin != origin {
		return fmt.Errorf("client data origin: %w", platform.ErrUnauthorized)
	}
	if data.CrossOrigin {
		return fmt.Errorf("cross origin assertion: %w", platform.ErrUnauthorized)
	}
	return nil
}

func HashClientData(raw []byte) [32]byte { return sha256.Sum256(raw) }
