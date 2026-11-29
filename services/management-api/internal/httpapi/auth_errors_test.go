package httpapi_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/mhannan-dev/NexusGate/services/management-api/internal/auth"
	"github.com/mhannan-dev/NexusGate/services/management-api/internal/httpapi"
)

type stubAuthService struct {
	loginErr, currentErr, verifyErr error
	loginCalls, currentCalls        int
}

func (s *stubAuthService) Login(context.Context, string, string) (auth.LoginResult, error) {
	s.loginCalls++
	return auth.LoginResult{}, s.loginErr
}

func (s *stubAuthService) VerifyToken(string) (uuid.UUID, error) {
	return uuid.New(), s.verifyErr
}

func (s *stubAuthService) CurrentUser(context.Context, uuid.UUID) (auth.User, error) {
	s.currentCalls++
	return auth.User{}, s.currentErr
}

func TestAuthHandlerMapsServiceErrors(t *testing.T) {
	privateError := errors.New("private-storage-detail")
	for _, tc := range []struct {
		name, method, path, code, message string
		loginErr, currentErr, verifyErr   error
		status                            int
	}{
		{name: "login invalid credentials", method: http.MethodPost, path: "/api/v1/auth/login", loginErr: fmt.Errorf("login: %w", auth.ErrInvalidCredentials), status: 401, code: "invalid_credentials", message: "Invalid email or password."},
		{name: "login disabled", method: http.MethodPost, path: "/api/v1/auth/login", loginErr: auth.ErrAccountDisabled, status: 403, code: "account_disabled", message: "This account is disabled. Contact an organization owner."},
		{name: "login busy", method: http.MethodPost, path: "/api/v1/auth/login", loginErr: auth.ErrBusy, status: 503, code: "busy", message: "Too many sign-in attempts are being processed. Try again shortly."},
		{name: "login internal failure", method: http.MethodPost, path: "/api/v1/auth/login", loginErr: privateError, status: 500, code: "internal_error", message: "Something went wrong. Try again."},
		{name: "me deleted user", method: http.MethodGet, path: "/api/v1/auth/me", currentErr: fmt.Errorf("current user: %w", auth.ErrInvalidToken), status: 401, code: "invalid_token", message: "The access token is invalid or expired."},
		{name: "me disabled", method: http.MethodGet, path: "/api/v1/auth/me", currentErr: auth.ErrAccountDisabled, status: 403, code: "account_disabled", message: "This account is disabled. Contact an organization owner."},
		{name: "me internal failure", method: http.MethodGet, path: "/api/v1/auth/me", currentErr: privateError, status: 500, code: "internal_error", message: "Something went wrong. Try again."},
		{name: "rejected token", method: http.MethodGet, path: "/api/v1/auth/me", verifyErr: auth.ErrInvalidToken, status: 401, code: "invalid_token", message: "The access token is invalid or expired."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service := &stubAuthService{loginErr: tc.loginErr, currentErr: tc.currentErr, verifyErr: tc.verifyErr}
			log := slog.New(slog.NewTextHandler(io.Discard, nil))
			router := httpapi.NewRouter(httpapi.NewAuthHandler(service, log), log)
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{"email":"admin@example.test","password":"synthetic-password"}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer synthetic-token")
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)
			res := recorder.Result()
			body := decode(t, res)
			if res.StatusCode != tc.status || errorCode(body) != tc.code {
				t.Fatalf("status = %d, code = %q; want %d, %q", res.StatusCode, errorCode(body), tc.status, tc.code)
			}
			errorBody, ok := body["error"].(map[string]any)
			if !ok || errorBody["message"] != tc.message || len(body) != 1 {
				t.Fatal("service error did not use the existing public error envelope")
			}
			if tc.status == http.StatusServiceUnavailable && res.Header.Get("Retry-After") == "" {
				t.Fatal("busy response has no Retry-After header")
			}
			if tc.verifyErr != nil && (res.Header.Get("WWW-Authenticate") == "" || service.currentCalls != 0) {
				t.Fatal("rejected token must challenge the client before loading the user")
			}
		})
	}
}

func TestInvalidLoginInputDoesNotReachService(t *testing.T) {
	service := &stubAuthService{}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	router := httpapi.NewRouter(httpapi.NewAuthHandler(service, log), log)
	for _, body := range []string{`{}`, `not json`, `{"email":"not-an-email","password":"x"}`, `{"email":"admin@example.test"}`} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)
		res := recorder.Result()
		out := decode(t, res)
		if res.StatusCode != http.StatusBadRequest || errorCode(out) != "invalid_request" {
			t.Fatal("invalid login input was not rejected by the HTTP boundary")
		}
	}
	if service.loginCalls != 0 {
		t.Fatal("invalid HTTP input reached the auth service")
	}
}

func TestMeRejectsMissingOrWronglyTypedAuthContext(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value any
	}{
		{name: "missing"},
		{name: "wrong type", value: "not-a-user-id"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service := &stubAuthService{}
			log := slog.New(slog.NewTextHandler(io.Discard, nil))
			handler := httpapi.NewAuthHandler(service, log)
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)
			if tc.value != nil {
				ctx.Set("auth.userID", tc.value)
			}
			handler.Me(ctx)
			res := recorder.Result()
			body := decode(t, res)
			if res.StatusCode != http.StatusUnauthorized || errorCode(body) != "unauthenticated" || res.Header.Get("WWW-Authenticate") == "" {
				t.Fatal("missing or invalid auth context must return an authentication challenge")
			}
			if service.currentCalls != 0 {
				t.Fatal("invalid auth context reached the service")
			}
		})
	}
}
