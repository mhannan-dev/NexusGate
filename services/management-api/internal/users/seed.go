// Package users holds user-account operations that are not HTTP handlers, such as seeding.
package users

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"os"
	"strings"

	"github.com/mhannan-dev/NexusGate/services/management-api/internal/auth"
	"github.com/mhannan-dev/NexusGate/services/management-api/internal/store"
)

// Creator is the generated query the seeder needs.
type Creator interface {
	CreateUserIfMissing(ctx context.Context, arg store.CreateUserIfMissingParams) (int64, error)
}

// SeedResult describes what the seeder did.
type SeedResult struct {
	Email     string
	Created   bool
	Generated string // set only when the seeder generated the password
}

// SeedAdmin creates the initial admin user unless a user with that email already exists.
//
// Settings: NEXUSGATE_SEED_ADMIN_EMAIL (default admin@nexusgate.local), NEXUSGATE_SEED_ADMIN_NAME
// (default "Admin User") and NEXUSGATE_SEED_ADMIN_PASSWORD. Without a password, a random one is
// generated and returned once so it can be shown to the operator. It is never stored in plain text.
func SeedAdmin(ctx context.Context, q Creator) (SeedResult, error) {
	email := strings.TrimSpace(envOr("NEXUSGATE_SEED_ADMIN_EMAIL", "admin@nexusgate.local"))
	name := strings.TrimSpace(envOr("NEXUSGATE_SEED_ADMIN_NAME", "Admin User"))
	password := os.Getenv("NEXUSGATE_SEED_ADMIN_PASSWORD")

	result := SeedResult{Email: email}
	if password == "" {
		generated, err := randomPassword(20)
		if err != nil {
			return result, err
		}
		password = generated
		result.Generated = generated
	} else if len(password) < 12 {
		return result, fmt.Errorf("NEXUSGATE_SEED_ADMIN_PASSWORD must be at least 12 characters")
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return result, err
	}
	rows, err := q.CreateUserIfMissing(ctx, store.CreateUserIfMissingParams{Email: email, Name: name, PasswordHash: &hash})
	if err != nil {
		return result, fmt.Errorf("create admin user: %w", err)
	}
	result.Created = rows == 1
	if !result.Created {
		result.Generated = "" // nothing was stored, so the generated password is meaningless
	}
	return result, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

const passwordAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789"

func randomPassword(n int) (string, error) {
	var b strings.Builder
	max := big.NewInt(int64(len(passwordAlphabet)))
	for range n {
		i, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", fmt.Errorf("generate password: %w", err)
		}
		b.WriteByte(passwordAlphabet[i.Int64()])
	}
	return b.String(), nil
}
