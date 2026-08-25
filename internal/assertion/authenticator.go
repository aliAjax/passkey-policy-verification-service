package assertion

import (
	"encoding/binary"
	"fmt"
)

const (
	FlagUserPresent    byte = 1 << 0
	FlagUserVerified   byte = 1 << 2
	FlagBackupEligible byte = 1 << 3
	FlagBackupState    byte = 1 << 4
	FlagAttestedData   byte = 1 << 6
	FlagExtensions     byte = 1 << 7
)

type AuthenticatorData struct {
	RPIDHash  [32]byte `json:"rp_id_hash"`
	Flags     byte     `json:"flags"`
	SignCount uint32   `json:"sign_count"`
	Remainder []byte   `json:"-"`
}

func ParseAuthenticatorData(raw []byte) (AuthenticatorData, error) {
	if len(raw) < 37 {
		return AuthenticatorData{}, fmt.Errorf("authenticator data length: expected at least 37, got %d", len(raw))
	}
	var data AuthenticatorData
	copy(data.RPIDHash[:], raw[:32])
	data.Flags = raw[32]
	data.SignCount = binary.BigEndian.Uint32(raw[33:37])
	if len(raw) > 37 {
		data.Remainder = append([]byte(nil), raw[37:]...)
	}
	return data, nil
}

func (d AuthenticatorData) UserPresent() bool     { return d.Flags&FlagUserPresent != 0 }
func (d AuthenticatorData) UserVerified() bool    { return d.Flags&FlagUserVerified != 0 }
func (d AuthenticatorData) BackupEligible() bool  { return d.Flags&FlagBackupEligible != 0 }
func (d AuthenticatorData) BackupState() bool     { return d.Flags&FlagBackupState != 0 }
func (d AuthenticatorData) HasAttestedData() bool { return d.Flags&FlagAttestedData != 0 }
func (d AuthenticatorData) HasExtensions() bool   { return d.Flags&FlagExtensions != 0 }

func (d AuthenticatorData) Validate(expectedRPIDHash [32]byte, requireVerification bool) error {
	if d.RPIDHash != expectedRPIDHash {
		return fmt.Errorf("rp id hash mismatch")
	}
	if !d.UserPresent() {
		return fmt.Errorf("user presence required")
	}
	if requireVerification && !d.UserVerified() {
		return fmt.Errorf("user verification required")
	}
	if d.BackupState() && !d.BackupEligible() {
		return fmt.Errorf("backup state without eligibility")
	}
	return nil
}
