package auth

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mhannan-dev/NexusGate/services/management-api/internal/store"
)

type noUsers struct{}

func (noUsers) GetUserByEmail(context.Context, string) (store.User, error) {
	return store.User{}, pgx.ErrNoRows
}
func (noUsers) GetUserByID(context.Context, uuid.UUID) (store.User, error) {
	return store.User{}, pgx.ErrNoRows
}
func (noUsers) UpdateUserLastLogin(context.Context, uuid.UUID) error { return nil }

func TestLoginReturnsBusyWhenPasswordChecksAreSaturated(t *testing.T) {
	s := NewService(noUsers{}, NewTokens([]byte("0123456789abcdef0123456789abcdef"), time.Minute),
		slog.New(slog.NewTextHandler(io.Discard, nil)))
	s.checks = newCheckLimiter(1, 50*time.Millisecond)

	// Occupy the only slot, as a long-running check would.
	s.checks.slots <- struct{}{}
	if _, err := s.Login(context.Background(), "a@b.test", "x"); !errors.Is(err, ErrBusy) {
		t.Fatalf("saturated: error %v, want ErrBusy", err)
	}

	// Once the slot is free, logins are checked again (and fail normally for an unknown user).
	s.checks.release()
	if _, err := s.Login(context.Background(), "a@b.test", "x"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("after release: error %v, want ErrInvalidCredentials", err)
	}
	if n := len(s.checks.slots); n != 0 {
		t.Fatalf("%d slots still held after the login finished", n)
	}
}

func TestCheckLimiterStopsWaitingWhenContextEnds(t *testing.T) {
	l := newCheckLimiter(1, time.Minute)
	l.slots <- struct{}{}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	start := time.Now()
	if l.acquire(ctx) {
		t.Fatal("acquired a slot that was already taken")
	}
	if time.Since(start) > 5*time.Second {
		t.Fatal("acquire ignored the cancelled context")
	}
}
