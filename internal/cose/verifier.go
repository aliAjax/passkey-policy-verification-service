package cose

import (
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
)

func Verify(key ed25519.PublicKey, clientData, authenticator []byte, encodedSignature string) error {
	sig, err := base64.RawURLEncoding.DecodeString(encodedSignature)
	if err != nil {
		sig, err = base64.StdEncoding.DecodeString(encodedSignature)
	}
	if err != nil {
		return fmt.Errorf("signature encoding: %v", err)
	}
	payload := append(append([]byte{}, clientData...), authenticator...)
	if !ed25519.Verify(key, payload, sig) {
		return fmt.Errorf("signature invalid: %v", err)
	}
	return nil
}
