package config

import (
	"strings"
	"testing"
)

func TestLoadServerAcceptsRandomSecrets(t *testing.T) {
	for name, secret := range map[string]string{
		"base64": "Kq3v9ZtW1mXc0pLr7YbH2sNd8fGj4uEa6iOk5yTwQeRz+/AB",
		"hex":    "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("NEXUSGATE_JWT_SECRET", secret)
			cfg, err := LoadServer()
			if err != nil {
				t.Fatalf("LoadServer() rejected a random secret: %v", err)
			}
			if string(cfg.JWTSecret) != secret {
				t.Fatal("secret was not loaded unchanged")
			}
		})
	}
}

func TestLoadServerRejectsWeakSecrets(t *testing.T) {
	tests := map[string]struct {
		secret    string
		wantInErr string
	}{
		"missing":             {"", "at least 32 bytes"},
		"too short":           {"short-but-random-ish-9f8e7d", "at least 32 bytes"},
		"all zero bytes":      {strings.Repeat("A", 64), "too predictable"},
		"repeated phrase":     {strings.Repeat("changeme-", 5), "too predictable"},
		"repeated characters": {strings.Repeat("ab", 20), "too predictable"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Setenv("NEXUSGATE_JWT_SECRET", tt.secret)
			_, err := LoadServer()
			if err == nil || !strings.Contains(err.Error(), tt.wantInErr) {
				t.Fatalf("LoadServer() error = %v, want it to contain %q", err, tt.wantInErr)
			}
			if tt.secret != "" && strings.Contains(err.Error(), tt.secret) {
				t.Fatal("error message leaks the secret")
			}
		})
	}
}

func TestLoadServerRequiresLoopbackAddress(t *testing.T) {
	t.Setenv("NEXUSGATE_JWT_SECRET", "Kq3v9ZtW1mXc0pLr7YbH2sNd8fGj4uEa6iOk5yTwQeRz+/AB")
	for _, addr := range []string{"127.0.0.1:8081", "127.0.0.2:9000", "[::1]:8081"} {
		t.Setenv("NEXUSGATE_CP_ADDR", addr)
		if _, err := LoadServer(); err != nil {
			t.Errorf("%s rejected: %v", addr, err)
		}
	}
	for _, addr := range []string{"0.0.0.0:8081", ":8081", "192.168.1.10:8081", "localhost:8081", "[::]:8081", "[::ffff:127.0.0.1]:8081", "127.0.0.1"} {
		t.Setenv("NEXUSGATE_CP_ADDR", addr)
		if _, err := LoadServer(); err == nil {
			t.Errorf("%s was accepted, want a loopback-only error", addr)
		}
	}
}

func TestLoadServerDefaultsAndTokenTTL(t *testing.T) {
	t.Setenv("NEXUSGATE_JWT_SECRET", "Kq3v9ZtW1mXc0pLr7YbH2sNd8fGj4uEa6iOk5yTwQeRz+/AB")
	t.Setenv("NEXUSGATE_CP_ADDR", "")
	t.Setenv("NEXUSGATE_TOKEN_TTL", "")
	cfg, err := LoadServer()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != "127.0.0.1:8081" || cfg.TokenTTL.Minutes() != 15 {
		t.Fatalf("defaults = %s, %v; want 127.0.0.1:8081 and 15m", cfg.Addr, cfg.TokenTTL)
	}

	for _, bad := range []string{"30s", "48h", "soon"} {
		t.Setenv("NEXUSGATE_TOKEN_TTL", bad)
		if _, err := LoadServer(); err == nil {
			t.Errorf("NEXUSGATE_TOKEN_TTL=%q was accepted", bad)
		}
	}
}
