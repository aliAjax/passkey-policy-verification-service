package rp

import "time"

type Config struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	RPID        string    `json:"rp_id"`
	Origins     []string  `json:"origins"`
	DisplayName string    `json:"display_name"`
	Version     int64     `json:"version"`
	Enabled     bool      `json:"enabled"`
	CreatedAt   time.Time `json:"created_at"`
}

func (c Config) AllowsOrigin(origin string) bool {
	for _, v := range c.Origins {
		if v == origin {
			return true
		}
	}
	return false
}
