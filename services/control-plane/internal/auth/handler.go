// Package auth implements password login and bearer-token authentication for the management API.
package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mhannan-dev/NexusGate/services/control-plane/internal/store"
)

// UserStore is the subset of generated queries the auth handlers use.
type UserStore interface {
	GetUserByEmail(ctx context.Context, email string) (store.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (store.User, error)
	UpdateUserLastLogin(ctx context.Context, id uuid.UUID) error
}

// Handler serves the authentication endpoints.
type Handler struct {
	users  UserStore
	tokens *Tokens
	log    *slog.Logger
	checks *checkLimiter
}

// NewHandler wires the handler's dependencies.
func NewHandler(users UserStore, tokens *Tokens, log *slog.Logger) *Handler {
	return &Handler{users: users, tokens: tokens, log: log, checks: defaultCheckLimiter()}
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email,max=254"`
	Password string `json:"password" binding:"required,max=1024"`
}

// UserResponse is the public view of a user; it never includes the password hash.
type UserResponse struct {
	ID          uuid.UUID  `json:"id"`
	Email       string     `json:"email"`
	Name        string     `json:"name"`
	Status      string     `json:"status"`
	LastLoginAt *time.Time `json:"last_login_at"`
}

type loginResponse struct {
	AccessToken string       `json:"access_token"`
	TokenType   string       `json:"token_type"`
	ExpiresIn   int          `json:"expires_in"`
	ExpiresAt   time.Time    `json:"expires_at"`
	User        UserResponse `json:"user"`
}

func toResponse(u store.User) UserResponse {
	return UserResponse{ID: u.ID, Email: u.Email, Name: u.Name, Status: u.Status, LastLoginAt: u.LastLoginAt}
}

// WriteError sends the API's standard error body.
func WriteError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": gin.H{"code": code, "message": message}})
}

const userIDKey = "auth.userID"

// Login handles POST /api/v1/auth/login.
func (h *Handler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		WriteError(c, http.StatusBadRequest, "invalid_request", "Send a JSON body with a valid email and a password.")
		return
	}
	email := strings.TrimSpace(req.Email)

	user, err := h.users.GetUserByEmail(c.Request.Context(), email)
	unknownUser := errors.Is(err, pgx.ErrNoRows)
	if err != nil && !unknownUser {
		h.log.Error("look up user for login", "error", err)
		WriteError(c, http.StatusInternalServerError, "internal_error", "Something went wrong. Try again.")
		return
	}

	// An unknown email or a user without a password is checked against a dummy hash, so every
	// failure takes the same time and timing does not reveal which emails exist.
	hash := dummyHash
	if !unknownUser && user.PasswordHash != nil {
		hash = *user.PasswordHash
	}
	if !h.checks.acquire(c.Request.Context()) {
		c.Header("Retry-After", "1")
		WriteError(c, http.StatusServiceUnavailable, "busy", "Too many sign-in attempts are being processed. Try again shortly.")
		return
	}
	ok, err := VerifyPassword(req.Password, hash)
	h.checks.release()
	if unknownUser {
		WriteError(c, http.StatusUnauthorized, "invalid_credentials", "Invalid email or password.")
		return
	}
	if err != nil {
		h.log.Error("verify password", "user_id", user.ID, "error", err)
		WriteError(c, http.StatusInternalServerError, "internal_error", "Something went wrong. Try again.")
		return
	}
	if !ok || user.PasswordHash == nil {
		WriteError(c, http.StatusUnauthorized, "invalid_credentials", "Invalid email or password.")
		return
	}
	if user.Status != "active" {
		WriteError(c, http.StatusForbidden, "account_disabled", "This account is disabled. Contact an organization owner.")
		return
	}

	if err := h.users.UpdateUserLastLogin(c.Request.Context(), user.ID); err != nil {
		// Not fatal: the credentials are valid, so the login still succeeds.
		h.log.Warn("record last login", "user_id", user.ID, "error", err)
	}

	token, expires, err := h.tokens.Issue(user.ID)
	if err != nil {
		h.log.Error("issue token", "user_id", user.ID, "error", err)
		WriteError(c, http.StatusInternalServerError, "internal_error", "Something went wrong. Try again.")
		return
	}

	h.log.Info("login succeeded", "user_id", user.ID)
	c.JSON(http.StatusOK, loginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   int(time.Until(expires).Seconds()),
		ExpiresAt:   expires.UTC(),
		User:        toResponse(user),
	})
}

// RequireAuth rejects requests without a valid bearer token.
func (h *Handler) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		token, found := strings.CutPrefix(header, "Bearer ")
		if !found || token == "" {
			c.Header("WWW-Authenticate", `Bearer realm="nexusgate"`)
			WriteError(c, http.StatusUnauthorized, "unauthenticated", "Send an access token in the Authorization header.")
			return
		}
		id, err := h.tokens.Verify(token)
		if err != nil {
			c.Header("WWW-Authenticate", `Bearer realm="nexusgate", error="invalid_token"`)
			WriteError(c, http.StatusUnauthorized, "invalid_token", "The access token is invalid or expired.")
			return
		}
		c.Set(userIDKey, id)
		c.Next()
	}
}

// Me handles GET /api/v1/auth/me and returns the signed-in user.
func (h *Handler) Me(c *gin.Context) {
	id, _ := c.Get(userIDKey)
	user, err := h.users.GetUserByID(c.Request.Context(), id.(uuid.UUID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			WriteError(c, http.StatusUnauthorized, "invalid_token", "The access token is invalid or expired.")
			return
		}
		h.log.Error("load current user", "error", err)
		WriteError(c, http.StatusInternalServerError, "internal_error", "Something went wrong. Try again.")
		return
	}
	if user.Status != "active" {
		WriteError(c, http.StatusForbidden, "account_disabled", "This account is disabled. Contact an organization owner.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": toResponse(user)})
}
