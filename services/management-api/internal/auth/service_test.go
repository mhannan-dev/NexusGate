package auth_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mhannan-dev/NexusGate/services/management-api/internal/auth"
	"github.com/mhannan-dev/NexusGate/services/management-api/internal/store"
)

type serviceStore struct {
	user                       store.User
	emailErr, idErr, updateErr error
	lookupEmail                string
	lookupID                   uuid.UUID
	contexts                   []context.Context
	updates                    []uuid.UUID
}

func (s *serviceStore) GetUserByEmail(ctx context.Context, email string) (store.User, error) {
	s.contexts = append(s.contexts, ctx)
	s.lookupEmail = email
	return s.user, s.emailErr
}

func (s *serviceStore) GetUserByID(ctx context.Context, id uuid.UUID) (store.User, error) {
	s.contexts = append(s.contexts, ctx)
	s.lookupID = id
	return s.user, s.idErr
}

func (s *serviceStore) UpdateUserLastLogin(ctx context.Context, id uuid.UUID) error {
	s.contexts = append(s.contexts, ctx)
	s.updates = append(s.updates, id)
	return s.updateErr
}

type serviceTokens struct {
	issueErr, verifyErr error
	expires             time.Time
	issued              []uuid.UUID
	verified            string
	id                  uuid.UUID
}

func (s *serviceTokens) Issue(id uuid.UUID) (string, time.Time, error) {
	s.issued = append(s.issued, id)
	if s.issueErr != nil {
		return "", time.Time{}, s.issueErr
	}
	return "synthetic-service-token", s.expires, nil
}

func (s *serviceTokens) Verify(token string) (uuid.UUID, error) {
	s.verified = token
	return s.id, s.verifyErr
}

func serviceLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestServiceLoginPoliciesAndFailures(t *testing.T) {
	const password = "synthetic-service-password"
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	brokenHash := "malformed"
	storageError := errors.New("storage unavailable")
	tokenError := errors.New("signing unavailable")
	lastLogin := time.Now().Add(-time.Hour).UTC()
	user := store.User{
		ID: uuid.New(), Email: "admin@example.test", Name: "Service Admin",
		Status: "active", PasswordHash: &hash, LastLoginAt: &lastLogin,
	}
	for _, tc := range []struct {
		name                    string
		password                string
		status                  string
		hash                    *string
		lookupErr, updateErr    error
		issueErr, wantErr       error
		wantInternal            bool
		wantUpdates, wantIssues int
	}{
		{name: "active user", password: password, hash: &hash, wantUpdates: 1, wantIssues: 1},
		{name: "wrong password", password: "wrong", hash: &hash, wantErr: auth.ErrInvalidCredentials},
		{name: "unknown email", password: password, lookupErr: fmt.Errorf("lookup: %w", pgx.ErrNoRows), wantErr: auth.ErrInvalidCredentials},
		{name: "no password", password: password, wantErr: auth.ErrInvalidCredentials},
		{name: "disabled user", password: password, hash: &hash, status: "disabled", wantErr: auth.ErrAccountDisabled},
		{name: "disabled with wrong password", password: "wrong", hash: &hash, status: "disabled", wantErr: auth.ErrInvalidCredentials},
		{name: "malformed stored hash", password: password, hash: &brokenHash, wantInternal: true},
		{name: "lookup failure", password: password, hash: &hash, lookupErr: storageError, wantErr: storageError},
		{name: "timestamp failure is nonfatal", password: password, hash: &hash, updateErr: storageError, wantUpdates: 1, wantIssues: 1},
		{name: "token issue failure", password: password, hash: &hash, issueErr: tokenError, wantErr: tokenError, wantUpdates: 1, wantIssues: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			users := &serviceStore{user: user, emailErr: tc.lookupErr, updateErr: tc.updateErr}
			users.user.PasswordHash = tc.hash
			if tc.status != "" {
				users.user.Status = tc.status
			}
			tokens := &serviceTokens{expires: time.Now().Add(15 * time.Minute), issueErr: tc.issueErr}
			service := auth.NewService(users, tokens, serviceLogger())
			ctx := t.Context()
			result, err := service.Login(ctx, "  Admin@EXAMPLE.test  ", tc.password)
			if tc.wantInternal {
				if err == nil || errors.Is(err, auth.ErrInvalidCredentials) || errors.Is(err, auth.ErrAccountDisabled) {
					t.Fatal("malformed stored hash must be an internal failure")
				}
			} else if !errors.Is(err, tc.wantErr) {
				t.Fatalf("login error = %v, want %v", err, tc.wantErr)
			}
			if users.lookupEmail != "Admin@EXAMPLE.test" {
				t.Fatal("service must trim email and leave case-insensitive matching to storage")
			}
			for _, seen := range users.contexts {
				if seen != ctx {
					t.Fatal("storage call did not receive the caller's context")
				}
			}
			if len(users.updates) != tc.wantUpdates || len(tokens.issued) != tc.wantIssues {
				t.Fatalf("timestamp updates = %d, tokens issued = %d; want %d, %d", len(users.updates), len(tokens.issued), tc.wantUpdates, tc.wantIssues)
			}
			if err != nil {
				if result != (auth.LoginResult{}) {
					t.Fatal("failed login returned authentication data")
				}
				return
			}
			if result.AccessToken == "" || !result.ExpiresAt.Equal(tokens.expires) {
				t.Fatal("successful login did not return the issued token and expiry")
			}
			if result.User.ID != user.ID || result.User.Email != user.Email || result.User.Name != user.Name || result.User.Status != "active" || result.User.LastLoginAt == nil || !result.User.LastLoginAt.Equal(lastLogin) {
				t.Fatal("login did not preserve the public profile loaded before the timestamp update")
			}
			if users.updates[0] != user.ID || tokens.issued[0] != user.ID {
				t.Fatal("login updated or issued a token for the wrong user")
			}
		})
	}
}

func TestServiceCurrentUser(t *testing.T) {
	storageError := errors.New("storage unavailable")
	id := uuid.New()
	for _, tc := range []struct {
		name, status string
		lookupErr    error
		wantErr      error
	}{
		{name: "active", status: "active"},
		{name: "disabled", status: "disabled", wantErr: auth.ErrAccountDisabled},
		{name: "deleted", lookupErr: fmt.Errorf("lookup: %w", pgx.ErrNoRows), wantErr: auth.ErrInvalidToken},
		{name: "lookup failure", lookupErr: storageError, wantErr: storageError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			users := &serviceStore{user: store.User{ID: id, Email: "admin@example.test", Name: "Admin", Status: tc.status}, idErr: tc.lookupErr}
			service := auth.NewService(users, &serviceTokens{}, serviceLogger())
			user, err := service.CurrentUser(t.Context(), id)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("current user error = %v, want %v", err, tc.wantErr)
			}
			if users.lookupID != id || len(users.contexts) != 1 || users.contexts[0] != t.Context() {
				t.Fatal("current user lookup lost the caller's ID or context")
			}
			if err == nil && (user.ID != id || user.Email != users.user.Email || user.Name != users.user.Name || user.Status != "active") {
				t.Fatal("current user returned the wrong public profile")
			}
			if err != nil && user != (auth.User{}) {
				t.Fatal("failed current-user lookup returned profile data")
			}
		})
	}
}

func TestServiceVerifyToken(t *testing.T) {
	id := uuid.New()
	tokens := &serviceTokens{id: id}
	service := auth.NewService(&serviceStore{}, tokens, serviceLogger())
	got, err := service.VerifyToken("synthetic-service-token")
	if err != nil || got != id || tokens.verified != "synthetic-service-token" {
		t.Fatal("service did not resolve the token through its configured verifier")
	}
	tokens.verifyErr = errors.New("signature failure")
	got, err = service.VerifyToken("rejected-token")
	if !errors.Is(err, auth.ErrInvalidToken) || got != uuid.Nil {
		t.Fatal("rejected token must return invalid-token error and no user ID")
	}
}
