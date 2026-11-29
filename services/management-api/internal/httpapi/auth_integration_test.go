//go:build integration

package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/mhannan-dev/NexusGate/services/management-api/internal/auth"
	"github.com/mhannan-dev/NexusGate/services/management-api/internal/database"
	"github.com/mhannan-dev/NexusGate/services/management-api/internal/httpapi"
	"github.com/mhannan-dev/NexusGate/services/management-api/internal/store"
	"github.com/mhannan-dev/NexusGate/services/management-api/internal/users"
)

func TestPostgresPasswordLogin(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	container, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("auth_integration"),
		postgres.WithUsername("integration"),
		postgres.WithPassword("synthetic-database-password"),
		postgres.BasicWaitStrategies(),
	)
	// Register cleanup even if startup only partially succeeds.
	t.Cleanup(func() {
		if err := testcontainers.TerminateContainer(container); err != nil {
			t.Errorf("terminate PostgreSQL container: %v", err)
		}
	})
	if err != nil {
		t.Fatalf("start PostgreSQL: %v", err)
	}
	databaseURL, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("get PostgreSQL connection string: %v", err)
	}
	pool, err := database.Connect(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect to PostgreSQL: %v", err)
	}
	t.Cleanup(pool.Close)
	for attempt := 1; attempt <= 2; attempt++ {
		if err := database.Migrate(ctx, pool); err != nil {
			t.Fatalf("migration run %d: %v", attempt, err)
		}
	}

	const email = "admin@example.test"
	const name = "Integration Admin"
	const password = "synthetic-admin-password"
	t.Setenv("NEXUSGATE_SEED_ADMIN_EMAIL", email)
	t.Setenv("NEXUSGATE_SEED_ADMIN_NAME", name)
	t.Setenv("NEXUSGATE_SEED_ADMIN_PASSWORD", password)
	queries := store.New(pool)
	seeded, err := users.SeedAdmin(ctx, queries)
	if err != nil {
		t.Fatalf("seed admin: %v", err)
	}
	if !seeded.Created || seeded.Email != email || seeded.Generated != "" {
		t.Fatal("first seed did not create the configured admin without generating a password")
	}
	original, err := queries.GetUserByEmail(ctx, email)
	if err != nil {
		t.Fatalf("load seeded user: %v", err)
	}
	if original.ID == uuid.Nil || original.PasswordHash == nil || original.LastLoginAt != nil {
		t.Fatal("seeded user must have an ID, a password hash and no last login")
	}
	if !strings.HasPrefix(*original.PasswordHash, "$argon2id$") {
		t.Fatal("seeded password was not stored as an argon2id hash")
	}

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	tokens := auth.NewTokens([]byte("0123456789abcdef0123456789abcdef"), 15*time.Minute)
	server := httptest.NewServer(httpapi.NewRouter(httpapi.NewAuthHandler(auth.NewService(queries, tokens, log), log), log))
	t.Cleanup(server.Close)
	client := server.Client()
	client.Timeout = 10 * time.Second

	type responseBody struct {
		AccessToken string               `json:"access_token"`
		TokenType   string               `json:"token_type"`
		ExpiresIn   int                  `json:"expires_in"`
		ExpiresAt   time.Time            `json:"expires_at"`
		User        httpapi.UserResponse `json:"user"`
		Error       struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	request := func(t *testing.T, method, path, loginEmail, loginPassword, token string) (int, responseBody) {
		t.Helper()
		var body bytes.Buffer
		if method == http.MethodPost {
			if err := json.NewEncoder(&body).Encode(map[string]string{"email": loginEmail, "password": loginPassword}); err != nil {
				t.Fatalf("encode login request: %v", err)
			}
		}
		req, err := http.NewRequestWithContext(ctx, method, server.URL+path, &body)
		if err != nil {
			t.Fatalf("create request: %v", err)
		}
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		res, err := client.Do(req)
		if err != nil {
			t.Fatalf("send request: %v", err)
		}
		defer func() { _ = res.Body.Close() }()
		raw, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatalf("read response: %v", err)
		}
		if bytes.Contains(raw, []byte("password")) {
			// Error messages may mention passwords; public user profiles must not.
			var envelope struct {
				User map[string]json.RawMessage `json:"user"`
			}
			if err := json.Unmarshal(raw, &envelope); err != nil {
				t.Fatalf("decode user envelope: %v", err)
			}
			for key := range envelope.User {
				if strings.Contains(strings.ToLower(key), "password") {
					t.Fatal("response leaks a password field")
				}
			}
		}
		var decoded responseBody
		if err := json.Unmarshal(raw, &decoded); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		return res.StatusCode, decoded
	}
	assertUser := func(t *testing.T, user httpapi.UserResponse) {
		t.Helper()
		if user.ID != original.ID || user.Email != email || user.Name != name || user.Status != "active" {
			t.Fatal("response does not contain the seeded user's public profile")
		}
	}

	for _, loginEmail := range []string{email, "Admin@EXAMPLE.test"} {
		t.Run("login/"+loginEmail, func(t *testing.T) {
			status, body := request(t, http.MethodPost, "/api/v1/auth/login", loginEmail, password, "")
			if status != http.StatusOK {
				t.Fatalf("login status = %d, want 200", status)
			}
			if body.AccessToken == "" || body.TokenType != "Bearer" || body.ExpiresIn <= 0 || !body.ExpiresAt.After(time.Now()) {
				t.Fatal("login did not return a bearer token and valid expiry")
			}
			assertUser(t, body.User)
			saved, err := queries.GetUserByID(ctx, original.ID)
			if err != nil {
				t.Fatalf("load user after login: %v", err)
			}
			if saved.LastLoginAt == nil || saved.LastLoginAt.IsZero() {
				t.Fatal("login did not persist last_login_at")
			}
			status, me := request(t, http.MethodGet, "/api/v1/auth/me", "", "", body.AccessToken)
			if status != http.StatusOK {
				t.Fatalf("me status = %d, want 200", status)
			}
			assertUser(t, me.User)
			if me.User.LastLoginAt == nil || !me.User.LastLoginAt.Equal(*saved.LastLoginAt) {
				t.Fatal("me did not return the persisted last_login_at")
			}
		})
	}
	beforeFailures, err := queries.GetUserByID(ctx, original.ID)
	if err != nil {
		t.Fatalf("load user before failed logins: %v", err)
	}
	for _, tc := range []struct{ name, email, password string }{
		{"wrong password", email, "wrong-synthetic-password"},
		{"unknown email", "nobody@example.test", password},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status, body := request(t, http.MethodPost, "/api/v1/auth/login", tc.email, tc.password, "")
			if status != http.StatusUnauthorized || body.Error.Code != "invalid_credentials" || body.Error.Message != "Invalid email or password." || body.AccessToken != "" {
				t.Fatalf("status = %d, code = %q; want 401 invalid_credentials without a token", status, body.Error.Code)
			}
		})
	}
	afterFailures, err := queries.GetUserByID(ctx, original.ID)
	if err != nil {
		t.Fatalf("load user after failed logins: %v", err)
	}
	if afterFailures.LastLoginAt == nil || beforeFailures.LastLoginAt == nil || !afterFailures.LastLoginAt.Equal(*beforeFailures.LastLoginAt) {
		t.Fatal("failed login changed last_login_at")
	}

	// Different casing exercises the migration's unique lower(email) index.
	t.Setenv("NEXUSGATE_SEED_ADMIN_EMAIL", strings.ToUpper(email))
	t.Setenv("NEXUSGATE_SEED_ADMIN_NAME", "Replacement Admin")
	t.Setenv("NEXUSGATE_SEED_ADMIN_PASSWORD", "replacement-synthetic-password")
	repeated, err := users.SeedAdmin(ctx, queries)
	if err != nil {
		t.Fatalf("repeat seed: %v", err)
	}
	if repeated.Created || repeated.Generated != "" {
		t.Fatal("repeat seed created a user or returned a generated password")
	}
	unchanged, err := queries.GetUserByEmail(ctx, email)
	if err != nil {
		t.Fatalf("load user after repeat seed: %v", err)
	}
	if unchanged.PasswordHash == nil || *unchanged.PasswordHash != *original.PasswordHash {
		t.Fatal("repeat seed changed the password hash")
	}
	if unchanged.ID != original.ID || unchanged.Email != email || unchanged.Name != name {
		t.Fatal("repeat seed changed the existing user")
	}
	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&count); err != nil {
		t.Fatalf("count seeded users: %v", err)
	}
	if count != 1 {
		t.Fatalf("seeded users = %d, want 1", count)
	}
}
