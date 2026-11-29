package httpapi_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/mhannan-dev/NexusGate/services/management-api/internal/auth"
	"github.com/mhannan-dev/NexusGate/services/management-api/internal/httpapi"
)

func TestLivenessNeedsNoToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	// The liveness probe never touches the user store, so none is needed.
	service := auth.NewService(nil, auth.NewTokens([]byte("0123456789abcdef0123456789abcdef"), time.Minute), log)
	srv := httptest.NewServer(httpapi.NewRouter(httpapi.NewAuthHandler(service, log), log))
	defer srv.Close()

	res, err := http.Get(srv.URL + "/health/live")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()

	var body map[string]string
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if res.StatusCode != http.StatusOK || body["status"] != "ok" {
		t.Fatalf("GET /health/live = %d %v, want 200 {\"status\":\"ok\"}", res.StatusCode, body)
	}
}
