package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func writeRoutes(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "routes.json")
	if err := os.WriteFile(path, []byte(`{"routes":[{"id":"orders","path_prefix":"/orders","upstream":"http://orders:9001"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(env(map[string]string{ConfigEnv: writeRoutes(t)}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListenAddr != "127.0.0.1:8080" {
		t.Fatalf("default listen address %q, want 127.0.0.1:8080", cfg.ListenAddr)
	}
	if cfg.AdminAddr != "127.0.0.1:9901" {
		t.Fatalf("default admin address: %q", cfg.AdminAddr)
	}
	if cfg.Routes.Len() != 1 {
		t.Fatalf("loaded %d routes, want 1", cfg.Routes.Len())
	}
}

func TestAdminAddress(t *testing.T) {
	routes := writeRoutes(t)
	for _, addr := range []string{"bad", ":9901", "127.0.0.1:http", "127.0.0.1:0", "127.0.0.1:70000", "127.0.0.1:18080"} {
		_, err := Load(env(map[string]string{ConfigEnv: routes, ListenEnv: "127.0.0.1:18080", AdminEnv: addr}))
		if err == nil || !strings.Contains(err.Error(), AdminEnv) {
			t.Errorf("%q: %v", addr, err)
		}
	}
	cfg, err := Load(env(map[string]string{ConfigEnv: routes, AdminEnv: "127.0.0.1:19901"}))
	if err != nil || cfg.AdminAddr != "127.0.0.1:19901" {
		t.Fatalf("admin override: %+v, %v", cfg, err)
	}
}

func TestLoadListenAddress(t *testing.T) {
	routes := writeRoutes(t)
	for _, addr := range []string{"0.0.0.0:8080", "127.0.0.1:18080", "[::1]:8080"} {
		cfg, err := Load(env(map[string]string{ConfigEnv: routes, ListenEnv: addr}))
		if err != nil || cfg.ListenAddr != addr {
			t.Errorf("%s: got %q, %v", addr, cfg.ListenAddr, err)
		}
	}
	for _, addr := range []string{"8080", "localhost:http-alt", ":8080", "127.0.0.1:0", "127.0.0.1:70000"} {
		_, err := Load(env(map[string]string{ConfigEnv: routes, ListenEnv: addr}))
		if err == nil || !strings.Contains(err.Error(), ListenEnv) {
			t.Errorf("%s: error %v, want one naming %s", addr, err, ListenEnv)
		}
	}
}

func TestLoadRequiresConfigFile(t *testing.T) {
	if _, err := Load(env(nil)); err == nil || !strings.Contains(err.Error(), ConfigEnv) {
		t.Fatalf("missing variable: error %v does not name %s", err, ConfigEnv)
	}
	missing := filepath.Join(t.TempDir(), "absent.json")
	if _, err := Load(env(map[string]string{ConfigEnv: missing})); err == nil || !strings.Contains(err.Error(), missing) {
		t.Fatalf("missing file: error %v does not name the file", err)
	}
}

func TestLoadRejectsInvalidRouteFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "routes.json")
	if err := os.WriteFile(path, []byte(`{"routes":[{"id":"orders","path_prefix":"/orders","upstrem":"http://o:1"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Load(env(map[string]string{ConfigEnv: path}))
	if err == nil || !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), "upstrem") {
		t.Fatalf("error %v should name the file and the unknown field", err)
	}
}
