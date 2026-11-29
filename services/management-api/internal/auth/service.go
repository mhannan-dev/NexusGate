// Package auth implements authentication policy, password hashing and access tokens.
package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mhannan-dev/NexusGate/services/management-api/internal/store"
)

// UserStore is the persistence contract required by authentication.
type UserStore interface {
	GetUserByEmail(context.Context, string) (store.User, error)
	GetUserByID(context.Context, uuid.UUID) (store.User, error)
	UpdateUserLastLogin(context.Context, uuid.UUID) error
}

// TokenManager issues and verifies access tokens without a transport dependency.
type TokenManager interface {
	Issue(uuid.UUID) (string, time.Time, error)
	Verify(string) (uuid.UUID, error)
}

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrAccountDisabled    = errors.New("account disabled")
	ErrInvalidToken       = errors.New("invalid token")
	// ErrBusy means every password-check slot stayed taken; the client should retry shortly.
	ErrBusy = errors.New("password checks busy")
)

// User is the public profile returned by authentication; it contains no credentials.
type User struct {
	ID          uuid.UUID
	Email       string
	Name        string
	Status      string
	LastLoginAt *time.Time
}

// LoginResult contains the authenticated profile and its access token.
type LoginResult struct {
	AccessToken string
	ExpiresAt   time.Time
	User        User
}

// Service owns authentication policy independently of HTTP routing and responses.
type Service struct {
	users  UserStore
	tokens TokenManager
	log    *slog.Logger
	checks *checkLimiter
}

func NewService(users UserStore, tokens TokenManager, log *slog.Logger) *Service {
	return &Service{users: users, tokens: tokens, log: log, checks: defaultCheckLimiter()}
}

// Login verifies credentials, checks account status and issues an access token.
func (s *Service) Login(ctx context.Context, email, password string) (LoginResult, error) {
	user, err := s.users.GetUserByEmail(ctx, strings.TrimSpace(email))
	unknownUser := errors.Is(err, pgx.ErrNoRows)
	if err != nil && !unknownUser {
		return LoginResult{}, fmt.Errorf("look up user for login: %w", err)
	}
	// An unknown email or a user without a password is checked against a dummy hash, so every
	// failure takes the same time and timing does not reveal which emails exist.
	hash := dummyHash
	if !unknownUser && user.PasswordHash != nil {
		hash = *user.PasswordHash
	}
	// Each argon2id check allocates about 19 MiB; the limiter bounds how many run at once.
	if !s.checks.acquire(ctx) {
		return LoginResult{}, ErrBusy
	}
	ok, err := VerifyPassword(password, hash)
	s.checks.release()
	if unknownUser {
		return LoginResult{}, ErrInvalidCredentials
	}
	if err != nil {
		return LoginResult{}, fmt.Errorf("verify password: %w", err)
	}
	if !ok || user.PasswordHash == nil {
		return LoginResult{}, ErrInvalidCredentials
	}
	if user.Status != "active" {
		return LoginResult{}, ErrAccountDisabled
	}
	if err := s.users.UpdateUserLastLogin(ctx, user.ID); err != nil {
		// Recording a timestamp must not reject otherwise valid credentials.
		s.log.Warn("record last login", "user_id", user.ID, "error", err)
	}
	token, expires, err := s.tokens.Issue(user.ID)
	if err != nil {
		return LoginResult{}, fmt.Errorf("issue token: %w", err)
	}
	s.log.Info("login succeeded", "user_id", user.ID)
	return LoginResult{AccessToken: token, ExpiresAt: expires, User: publicUser(user)}, nil
}

// VerifyToken resolves an access token to its authenticated user ID.
func (s *Service) VerifyToken(token string) (uuid.UUID, error) {
	id, err := s.tokens.Verify(token)
	if err != nil {
		return uuid.Nil, ErrInvalidToken
	}
	return id, nil
}

// CurrentUser loads the current public profile and rejects missing or disabled accounts.
func (s *Service) CurrentUser(ctx context.Context, id uuid.UUID) (User, error) {
	user, err := s.users.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, ErrInvalidToken
		}
		return User{}, fmt.Errorf("load current user: %w", err)
	}
	if user.Status != "active" {
		return User{}, ErrAccountDisabled
	}
	return publicUser(user), nil
}

func publicUser(user store.User) User {
	return User{ID: user.ID, Email: user.Email, Name: user.Name, Status: user.Status, LastLoginAt: user.LastLoginAt}
}
