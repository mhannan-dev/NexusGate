// Package config reads control-plane settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"os"
	"time"
)

// Database holds what every command needs to reach PostgreSQL.
type Database struct {
	URL string
}

// Server holds settings for the HTTP API.
type Server struct {
	Addr      string
	JWTSecret []byte
	TokenTTL  time.Duration
}

// MinJWTSecretBytes is the shortest accepted HMAC signing secret.
const MinJWTSecretBytes = 32

// LoadDatabase reads NEXUSGATE_DATABASE_URL.
func LoadDatabase() (Database, error) {
	url := os.Getenv("NEXUSGATE_DATABASE_URL")
	if url == "" {
		return Database{}, errors.New("NEXUSGATE_DATABASE_URL is required, for example postgres://nexusgate:nexusgate@127.0.0.1:55432/nexusgate?sslmode=disable")
	}
	return Database{URL: url}, nil
}

// LoadServer reads the API listener, signing secret and token lifetime.
func LoadServer() (Server, error) {
	secret := os.Getenv("NEXUSGATE_JWT_SECRET")
	if len(secret) < MinJWTSecretBytes {
		return Server{}, fmt.Errorf("NEXUSGATE_JWT_SECRET must be at least %d bytes; generate one with: openssl rand -base64 48", MinJWTSecretBytes)
	}

	addr := os.Getenv("NEXUSGATE_CP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8081"
	}

	ttl := 15 * time.Minute
	if raw := os.Getenv("NEXUSGATE_TOKEN_TTL"); raw != "" {
		parsed, err := time.ParseDuration(raw)
		if err != nil || parsed < time.Minute || parsed > 24*time.Hour {
			return Server{}, fmt.Errorf("NEXUSGATE_TOKEN_TTL must be a duration between 1m and 24h, got %q", raw)
		}
		ttl = parsed
	}

	return Server{Addr: addr, JWTSecret: []byte(secret), TokenTTL: ttl}, nil
}
