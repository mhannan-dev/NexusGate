// Package config reads management API settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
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

// MinJWTSecretDistinctBytes rejects long but trivially guessable secrets such as "AAAA..." or a
// repeated placeholder. Any random hex or base64 secret of the minimum length easily exceeds it.
const MinJWTSecretDistinctBytes = 10

// checkLoopbackAddr requires a numeric loopback host and a port. The management API has no rate
// limiting or TLS yet, so it must not be reachable from other machines.
func checkLoopbackAddr(addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil || port == "" {
		return fmt.Errorf("NEXUSGATE_CP_ADDR must be host:port, for example 127.0.0.1:8081, got %q", addr)
	}
	ip, err := netip.ParseAddr(host)
	if err != nil || !ip.IsLoopback() || ip.Is4In6() {
		return fmt.Errorf("NEXUSGATE_CP_ADDR must use a loopback IP such as 127.0.0.1 or [::1], got %q; the control plane is not ready to be exposed to a network", addr)
	}
	return nil
}

// checkJWTSecret validates the signing secret. Its errors never include the secret itself.
func checkJWTSecret(secret string) error {
	const hint = "generate one with: openssl rand -base64 48"
	if len(secret) < MinJWTSecretBytes {
		return fmt.Errorf("NEXUSGATE_JWT_SECRET must be at least %d bytes; %s", MinJWTSecretBytes, hint)
	}
	distinct := make(map[byte]struct{})
	for i := 0; i < len(secret); i++ {
		distinct[secret[i]] = struct{}{}
	}
	if len(distinct) < MinJWTSecretDistinctBytes {
		return fmt.Errorf("NEXUSGATE_JWT_SECRET is too predictable (only %d distinct characters); use a random value, %s", len(distinct), hint)
	}
	return nil
}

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
	if err := checkJWTSecret(secret); err != nil {
		return Server{}, err
	}

	addr := os.Getenv("NEXUSGATE_CP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8081"
	}
	if err := checkLoopbackAddr(addr); err != nil {
		return Server{}, err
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
