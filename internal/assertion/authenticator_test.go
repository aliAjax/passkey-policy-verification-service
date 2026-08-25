package assertion

import (
	"crypto/sha256"
	"encoding/binary"
	"testing"
)

func TestParseAuthenticatorData(t *testing.T) {
	hash := sha256.Sum256([]byte("example.test"))
	raw := make([]byte, 37)
	copy(raw[:32], hash[:])
	raw[32] = FlagUserPresent | FlagUserVerified
	binary.BigEndian.PutUint32(raw[33:], 42)
	data, err := ParseAuthenticatorData(raw)
	if err != nil {
		t.Fatal(err)
	}
	if data.SignCount != 42 || !data.UserPresent() || !data.UserVerified() {
		t.Fatalf("unexpected data: %+v", data)
	}
	if err := data.Validate(hash, true); err != nil {
		t.Fatal(err)
	}
}

func TestRejectShortAuthenticatorData(t *testing.T) {
	if _, err := ParseAuthenticatorData(make([]byte, 36)); err == nil {
		t.Fatal("expected length error")
	}
}
