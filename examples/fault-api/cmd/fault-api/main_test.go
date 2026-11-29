package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthcheck(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/healthz" {
			t.Errorf("request = %s %s, want GET /healthz", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	addr := strings.TrimPrefix(server.URL, "http://")
	if err := healthcheck(context.Background(), addr); err != nil {
		t.Fatalf("healthcheck returned error: %v", err)
	}
}

func TestHealthcheckRejectsUnhealthyStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	addr := strings.TrimPrefix(server.URL, "http://")
	if err := healthcheck(context.Background(), addr); err == nil {
		t.Fatal("healthcheck succeeded for an unhealthy response")
	}
}

func TestHealthcheckUsesLoopbackForWildcardListenAddress(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	addr := strings.Replace(server.Listener.Addr().String(), "127.0.0.1:", "0.0.0.0:", 1)
	if err := healthcheck(context.Background(), addr); err != nil {
		t.Fatalf("healthcheck returned error: %v", err)
	}
}
