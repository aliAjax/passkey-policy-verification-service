package credential

import "time"

type Credential struct {
	ID             string     `json:"id"`
	TenantID       string     `json:"tenant_id"`
	UserID         string     `json:"user_id"`
	DeviceName     string     `json:"device_name"`
	PublicKey      []byte     `json:"-"`
	SignCount      uint32     `json:"sign_count"`
	BackupEligible bool       `json:"backup_eligible"`
	BackupState    bool       `json:"backup_state"`
	Revoked        bool       `json:"revoked"`
	CounterAnomaly bool       `json:"counter_anomaly"`
	LastUsedAt     *time.Time `json:"last_used_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}
