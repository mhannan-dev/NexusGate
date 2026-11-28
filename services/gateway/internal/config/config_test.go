package config

import (
	"strings"
	"testing"
)

func TestParseUpstreamAccepts(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{"IPv4 loopback", "http://127.0.0.1:9000", "http://127.0.0.1:9000"},
		{"other address in 127.0.0.0/8", "http://127.0.0.2:9000", "http://127.0.0.2:9000"},
		{"IPv6 loopback", "http://[::1]:9000", "http://[::1]:9000"},
		{"trailing slash is dropped", "http://127.0.0.1:9000/", "http://127.0.0.1:9000"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseUpstream(tt.raw)
			if err != nil {
				t.Fatalf("ParseUpstream(%q) returned error: %v", tt.raw, err)
			}
			if got.String() != tt.want {
				t.Fatalf("ParseUpstream(%q) = %q, want %q", tt.raw, got.String(), tt.want)
			}
		})
	}
}

func TestParseUpstreamRejects(t *testing.T) {
	tests := []struct {
		name      string
		raw       string
		wantInErr string
	}{
		{"missing value", "", "NEXUSGATE_UPSTREAM_URL is required"},
		{"hostname", "http://localhost:9000", "numeric loopback IP"},
		{"non-loopback IP", "http://10.0.0.5:9000", "must be a loopback address"},
		{"public IPv6", "http://[2001:db8::1]:9000", "must be a loopback address"},
		{"IPv4-mapped IPv6", "http://[::ffff:127.0.0.1]:9000", "must be a loopback address"},
		{"https scheme", "https://127.0.0.1:9000", "must use the http scheme"},
		{"missing port", "http://127.0.0.1", "must include a port"},
		{"empty port", "http://127.0.0.1:", "must include a port"},
		{"port out of range", "http://127.0.0.1:70000", "invalid port"},
		{"path", "http://127.0.0.1:9000/api", "must not contain a path"},
		{"query", "http://127.0.0.1:9000?debug=1", "must not contain a query"},
		{"empty query", "http://127.0.0.1:9000?", "must not contain a query"},
		{"fragment", "http://127.0.0.1:9000#section", "must not contain a fragment"},
		{"user information", "http://admin:secret@127.0.0.1:9000", "must not contain user information"},
		{"relative URL", "127.0.0.1:9000", "NEXUSGATE_UPSTREAM_URL"},
		{"unparseable URL with a password", "http://admin:secret@127.0.0.1:9000/%zz", "not a valid URL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseUpstream(tt.raw)
			if err == nil {
				t.Fatalf("ParseUpstream(%q) = %v, want an error", tt.raw, got)
			}
			if !strings.Contains(err.Error(), tt.wantInErr) {
				t.Fatalf("ParseUpstream(%q) error = %q, want it to contain %q", tt.raw, err, tt.wantInErr)
			}
			if strings.Contains(err.Error(), "secret") {
				t.Fatalf("error leaks the URL password: %q", err)
			}
		})
	}
}

func TestLoadReadsEnvironment(t *testing.T) {
	cfg, err := Load(func(key string) string {
		if key == UpstreamEnv {
			return "http://127.0.0.1:9000"
		}
		return ""
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Upstream.String() != "http://127.0.0.1:9000" {
		t.Fatalf("upstream = %q", cfg.Upstream)
	}

	if _, err := Load(func(string) string { return "" }); err == nil || !strings.Contains(err.Error(), UpstreamEnv) {
		t.Fatalf("missing variable: error %v does not name %s", err, UpstreamEnv)
	}
}
