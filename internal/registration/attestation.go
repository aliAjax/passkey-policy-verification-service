package registration

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"

	"github.com/example/webauthn-verification-service/internal/platform"
)

type AttestedCredentialData struct {
	AAGUID       [16]byte `json:"aaguid"`
	CredentialID []byte   `json:"credential_id"`
	PublicKey    []byte   `json:"public_key"`
}

func ParseAttestedCredentialData(raw []byte) (AttestedCredentialData, error) {
	if len(raw) < 18 {
		return AttestedCredentialData{}, fmt.Errorf("attested data: %w", platform.ErrInvalid)
	}
	var data AttestedCredentialData
	copy(data.AAGUID[:], raw[:16])
	idLength := int(binary.BigEndian.Uint16(raw[16:18]))
	if idLength == 0 || idLength > 1024 || len(raw) < 18+idLength+1 {
		return AttestedCredentialData{}, fmt.Errorf("credential id length: %w", platform.ErrInvalid)
	}
	data.CredentialID = append([]byte(nil), raw[18:18+idLength]...)
	data.PublicKey = append([]byte(nil), raw[18+idLength:]...)
	return data, nil
}

func (d AttestedCredentialData) Fingerprint() string {
	h := sha256.New()
	h.Write(d.AAGUID[:])
	h.Write(d.CredentialID)
	h.Write(d.PublicKey)
	return fmt.Sprintf("%x", h.Sum(nil))
}

type AttestationStatement struct {
	Format      string            `json:"format"`
	Algorithm   int               `json:"algorithm"`
	Signature   []byte            `json:"signature"`
	Certificate [][]byte          `json:"certificate,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

func ValidateStatement(s AttestationStatement, allowedAlgorithms []int) error {
	if s.Format == "" || len(s.Signature) == 0 {
		return platform.ErrInvalid
	}
	allowed := false
	for _, algorithm := range allowedAlgorithms {
		if algorithm == s.Algorithm {
			allowed = true
			break
		}
	}
	if !allowed {
		return fmt.Errorf("algorithm %d: %w", s.Algorithm, platform.ErrUnauthorized)
	}
	if len(s.Certificate) > 8 {
		return fmt.Errorf("certificate chain too deep: %w", platform.ErrInvalid)
	}
	return nil
}
