package challenge

import "time"

type Kind string

const (
	Registration   Kind = "registration"
	Authentication Kind = "authentication"
)

type Challenge struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	UserID    string    `json:"user_id"`
	RPId      string    `json:"rp_id"`
	Value     string    `json:"challenge"`
	Kind      Kind      `json:"kind"`
	ExpiresAt time.Time `json:"expires_at"`
	Consumed  bool      `json:"consumed"`
}
