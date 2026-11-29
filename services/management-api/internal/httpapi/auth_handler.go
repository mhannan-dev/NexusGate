package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/mhannan-dev/NexusGate/services/management-api/internal/auth"
)

// AuthService is the authentication contract consumed by HTTP endpoints.
type AuthService interface {
	Login(context.Context, string, string) (auth.LoginResult, error)
	VerifyToken(string) (uuid.UUID, error)
	CurrentUser(context.Context, uuid.UUID) (auth.User, error)
}

// AuthHandler translates HTTP requests and service results into the auth API.
type AuthHandler struct {
	auth AuthService
	log  *slog.Logger
}

func NewAuthHandler(service AuthService, log *slog.Logger) *AuthHandler {
	return &AuthHandler{auth: service, log: log}
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email,max=254"`
	Password string `json:"password" binding:"required,max=1024"`
}

// UserResponse is the public HTTP representation of a user.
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

func toResponse(user auth.User) UserResponse {
	return UserResponse{ID: user.ID, Email: user.Email, Name: user.Name, Status: user.Status, LastLoginAt: user.LastLoginAt}
}

func writeError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": gin.H{"code": code, "message": message}})
}

// Login handles POST /api/v1/auth/login.
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "Send a JSON body with a valid email and a password.")
		return
	}
	result, err := h.auth.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		h.writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, loginResponse{
		AccessToken: result.AccessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int(time.Until(result.ExpiresAt).Seconds()),
		ExpiresAt:   result.ExpiresAt.UTC(),
		User:        toResponse(result.User),
	})
}

const userIDKey = "auth.userID"

// RequireAuth rejects requests without a valid bearer token.
func (h *AuthHandler) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, found := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !found || token == "" {
			c.Header("WWW-Authenticate", `Bearer realm="nexusgate"`)
			writeError(c, http.StatusUnauthorized, "unauthenticated", "Send an access token in the Authorization header.")
			return
		}
		id, err := h.auth.VerifyToken(token)
		if err != nil {
			c.Header("WWW-Authenticate", `Bearer realm="nexusgate", error="invalid_token"`)
			writeError(c, http.StatusUnauthorized, "invalid_token", "The access token is invalid or expired.")
			return
		}
		c.Set(userIDKey, id)
		c.Next()
	}
}

// Me handles GET /api/v1/auth/me.
func (h *AuthHandler) Me(c *gin.Context) {
	value, _ := c.Get(userIDKey)
	id, ok := value.(uuid.UUID)
	if !ok {
		c.Header("WWW-Authenticate", `Bearer realm="nexusgate"`)
		writeError(c, http.StatusUnauthorized, "unauthenticated", "Send an access token in the Authorization header.")
		return
	}
	user, err := h.auth.CurrentUser(c.Request.Context(), id)
	if err != nil {
		h.writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": toResponse(user)})
}

func (h *AuthHandler) writeServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, auth.ErrInvalidCredentials):
		writeError(c, http.StatusUnauthorized, "invalid_credentials", "Invalid email or password.")
	case errors.Is(err, auth.ErrAccountDisabled):
		writeError(c, http.StatusForbidden, "account_disabled", "This account is disabled. Contact an organization owner.")
	case errors.Is(err, auth.ErrInvalidToken):
		writeError(c, http.StatusUnauthorized, "invalid_token", "The access token is invalid or expired.")
	case errors.Is(err, auth.ErrBusy):
		c.Header("Retry-After", "1")
		writeError(c, http.StatusServiceUnavailable, "busy", "Too many sign-in attempts are being processed. Try again shortly.")
	default:
		h.log.Error("authentication failed", "error", err)
		writeError(c, http.StatusInternalServerError, "internal_error", "Something went wrong. Try again.")
	}
}
