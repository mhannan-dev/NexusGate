package httpapi_test

import (
	"context"
	"encoding/json"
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

	"github.com/mhannan-dev/NexusGate/services/management-api/internal/auth"
	"github.com/mhannan-dev/NexusGate/services/management-api/internal/httpapi"
	"github.com/mhannan-dev/NexusGate/services/management-api/internal/store"
)

type fakeStore struct {
	users      map[string]store.User // keyed by lower-case email
	lastLogins []uuid.UUID
}

func (f *fakeStore) GetUserByEmail(_ context.Context, email string) (store.User, error) {
	if u, ok := f.users[strings.ToLower(email)]; ok {
		return u, nil
	}
	return store.User{}, pgx.ErrNoRows
}

func (f *fakeStore) GetUserByID(_ context.Context, id uuid.UUID) (store.User, error) {
	for _, u := range f.users {
		if u.ID == id {
			return u, nil
		}
	}
	return store.User{}, pgx.ErrNoRows
}

func (f *fakeStore) UpdateUserLastLogin(_ context.Context, id uuid.UUID) error {
	f.lastLogins = append(f.lastLogins, id)
	return nil
}

const password = "S3cure-password-for-tests"

func newServer(t *testing.T) (*httptest.Server, *fakeStore) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	disabledHash := hash
	fs := &fakeStore{users: map[string]store.User{
		"admin@nexusgate.local":    {ID: uuid.New(), Email: "admin@nexusgate.local", Name: "Admin User", PasswordHash: &hash, Status: "active"},
		"disabled@nexusgate.local": {ID: uuid.New(), Email: "disabled@nexusgate.local", Name: "Disabled", PasswordHash: &disabledHash, Status: "disabled"},
		"sso@nexusgate.local":      {ID: uuid.New(), Email: "sso@nexusgate.local", Name: "SSO Only", PasswordHash: nil, Status: "active"},
	}}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	service := auth.NewService(fs, auth.NewTokens([]byte("0123456789abcdef0123456789abcdef"), 15*time.Minute), log)
	h := httpapi.NewAuthHandler(service, log)
	srv := httptest.NewServer(httpapi.NewRouter(h, log))
	t.Cleanup(srv.Close)
	return srv, fs
}

func post(t *testing.T, url, body string) (*http.Response, map[string]any) {
	t.Helper()
	res, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	return res, decode(t, res)
}

func decode(t *testing.T, res *http.Response) map[string]any {
	t.Helper()
	defer func() { _ = res.Body.Close() }()
	var out map[string]any
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return out
}

func errorCode(body map[string]any) string {
	e, _ := body["error"].(map[string]any)
	code, _ := e["code"].(string)
	return code
}

func TestLoginSucceedsAndMeReturnsUser(t *testing.T) {
	srv, fs := newServer(t)

	// Email matching is case-insensitive.
	res, body := post(t, srv.URL+"/api/v1/auth/login", `{"email":"Admin@NexusGate.local","password":"`+password+`"}`)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d, body %v", res.StatusCode, body)
	}
	token, _ := body["access_token"].(string)
	if token == "" || body["token_type"] != "Bearer" {
		t.Fatalf("missing token in %v", body)
	}
	user, _ := body["user"].(map[string]any)
	if user["email"] != "admin@nexusgate.local" {
		t.Fatalf("unexpected user %v", user)
	}
	if _, leaked := user["password_hash"]; leaked {
		t.Fatal("response leaks the password hash")
	}
	if len(fs.lastLogins) != 1 {
		t.Fatalf("last login recorded %d times, want 1", len(fs.lastLogins))
	}

	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	meRes, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	me := decode(t, meRes)
	if meRes.StatusCode != http.StatusOK {
		t.Fatalf("me status %d, body %v", meRes.StatusCode, me)
	}
	if u, _ := me["user"].(map[string]any); u["name"] != "Admin User" {
		t.Fatalf("unexpected me body %v", me)
	}
}

func TestLoginFailuresDoNotRevealWhichPartWasWrong(t *testing.T) {
	srv, fs := newServer(t)
	cases := map[string]string{
		"wrong password":  `{"email":"admin@nexusgate.local","password":"nope"}`,
		"unknown email":   `{"email":"nobody@nexusgate.local","password":"nope"}`,
		"no password set": `{"email":"sso@nexusgate.local","password":"anything"}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			res, out := post(t, srv.URL+"/api/v1/auth/login", body)
			if res.StatusCode != http.StatusUnauthorized || errorCode(out) != "invalid_credentials" {
				t.Fatalf("status %d code %q, want 401 invalid_credentials", res.StatusCode, errorCode(out))
			}
		})
	}
	if len(fs.lastLogins) != 0 {
		t.Fatal("failed logins recorded a last-login time")
	}
}

func TestLoginRejectsDisabledAccount(t *testing.T) {
	srv, _ := newServer(t)
	res, out := post(t, srv.URL+"/api/v1/auth/login", `{"email":"disabled@nexusgate.local","password":"`+password+`"}`)
	if res.StatusCode != http.StatusForbidden || errorCode(out) != "account_disabled" {
		t.Fatalf("status %d code %q, want 403 account_disabled", res.StatusCode, errorCode(out))
	}
}

func TestLoginValidatesInput(t *testing.T) {
	srv, _ := newServer(t)
	for _, body := range []string{`{}`, `{"email":"not-an-email","password":"x"}`, `{"email":"a@b.co"}`, `not json`} {
		res, out := post(t, srv.URL+"/api/v1/auth/login", body)
		if res.StatusCode != http.StatusBadRequest || errorCode(out) != "invalid_request" {
			t.Errorf("body %s: status %d code %q, want 400 invalid_request", body, res.StatusCode, errorCode(out))
		}
	}
}

func TestMeRequiresValidToken(t *testing.T) {
	srv, _ := newServer(t)
	for name, header := range map[string]string{"missing": "", "malformed": "Bearer not-a-jwt", "wrong scheme": "Basic abc"} {
		t.Run(name, func(t *testing.T) {
			req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/auth/me", nil)
			if header != "" {
				req.Header.Set("Authorization", header)
			}
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			out := decode(t, res)
			if res.StatusCode != http.StatusUnauthorized {
				t.Fatalf("status %d body %v, want 401", res.StatusCode, out)
			}
			if res.Header.Get("WWW-Authenticate") == "" {
				t.Fatal("missing WWW-Authenticate header")
			}
		})
	}
}
