package platform

import (
	"os"
	"time"
)

type Config struct {
	HTTPAddr     string
	AuthToken    string
	LogLevel     string
	ChallengeTTL time.Duration
	SessionTTL   time.Duration
}

func LoadConfig() Config {
	c := Config{HTTPAddr: ":8080", AuthToken: "dev-token", LogLevel: "info", ChallengeTTL: 5 * time.Minute, SessionTTL: 15 * time.Minute}
	if v := os.Getenv("HTTP_ADDR"); v != "" {
		c.HTTPAddr = v
	}
	if v := os.Getenv("AUTH_TOKEN"); v != "" {
		c.AuthToken = v
	}
	if v := os.Getenv("LOG_LEVEL"); v != "" {
		c.LogLevel = v
	}
	return c
}
