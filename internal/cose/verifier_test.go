package cose

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"testing"
)

func TestVerifyEd25519(t *testing.T) {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	clientData := []byte("client")
	authenticator := []byte("authenticator")
	payload := append(append([]byte{}, clientData...), authenticator...)
	signature := ed25519.Sign(private, payload)
	if err := Verify(public, clientData, authenticator, base64.RawURLEncoding.EncodeToString(signature)); err != nil {
		t.Fatal(err)
	}
	if err := Verify(public, []byte("wrong"), authenticator, base64.RawURLEncoding.EncodeToString(signature)); err == nil {
		t.Fatal("expected invalid signature")
	}
}

func TestPublicKeyRoundTrip(t *testing.T) {
	public, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodePublicKey(EncodePublicKey(public))
	if err != nil {
		t.Fatal(err)
	}
	if !public.Equal(decoded) {
		t.Fatal("public key mismatch")
	}
}
