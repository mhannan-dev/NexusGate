package auth

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mhannan-dev/NexusGate/services/control-plane/internal/store"
)

type noUsers struct{}

func (noUsers) GetUserByEmail(context.Context, string) (store.User, error) {
	return store.User{}, pgx.ErrNoRows
}
func (noUsers) GetUserByID(context.Context, uuid.UUID) (store.User, error) {
	return store.User{}, pgx.ErrNoRows
}
func (noUsers) UpdateUserLastLogin(context.Context, uuid.UUID) error { return nil }

func TestLoginReturns503WhenPasswordChecksAreSaturated(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewHandler(noUsers{}, NewTokens([]byte("0123456789abcdef0123456789abcdef"), time.Minute),
		slog.New(slog.NewTextHandler(io.Discard, nil)))
	h.checks = newCheckLimiter(1, 50*time.Millisecond)
	router := gin.New()
	router.POST("/login", h.Login)

	login := func() *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"a@b.test","password":"x"}`))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rec, req)
		return rec
	}

	// Occupy the only slot, as a long-running check would.
	h.checks.slots <- struct{}{}
	rec := login()
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), `"busy"`) {
		t.Fatalf("saturated: status %d body %s, want 503 busy", rec.Code, rec.Body)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("saturated response has no Retry-After header")
	}

	// Once the slot is free, logins are checked again (and fail normally for an unknown user).
	h.checks.release()
	if rec := login(); rec.Code != http.StatusUnauthorized {
		t.Fatalf("after release: status %d, want 401", rec.Code)
	}
	if n := len(h.checks.slots); n != 0 {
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
