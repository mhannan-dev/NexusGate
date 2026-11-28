// Package config reads and validates the gateway's startup configuration.
package config

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strconv"
)

// UpstreamEnv names the environment variable that holds the upstream origin.
const UpstreamEnv = "NEXUSGATE_UPSTREAM_URL"

// ListenAddr is the only address the gateway listens on. It stays on loopback until a later
// change adds authentication and an explicit bind policy.
const ListenAddr = "127.0.0.1:8080"

// Gateway is the validated startup configuration.
type Gateway struct {
	// Upstream is the origin that proxied requests are sent to: scheme and host only.
	Upstream *url.URL
}

// Load reads the configuration through getenv (os.Getenv in production) and validates it.
func Load(getenv func(string) string) (Gateway, error) {
	upstream, err := ParseUpstream(getenv(UpstreamEnv))
	if err != nil {
		return Gateway{}, err
	}
	return Gateway{Upstream: upstream}, nil
}

// ParseUpstream validates an upstream origin. It accepts only an http URL with a numeric loopback
// IP address (127.0.0.0/8 or ::1), an explicit port, and no user information, path, query or
// fragment. Hostnames are rejected without DNS lookups, so validation never depends on a resolver.
// The returned URL contains only the scheme and host.
func ParseUpstream(raw string) (*url.URL, error) {
	if raw == "" {
		return nil, fmt.Errorf("%s is required, for example http://127.0.0.1:9000", UpstreamEnv)
	}
	u, err := url.Parse(raw)
	if err != nil {
		// url.Error repeats the input, which may contain a password; keep only the reason.
		if urlErr, ok := errors.AsType[*url.Error](err); ok {
			err = urlErr.Err
		}
		return nil, fmt.Errorf("%s is not a valid URL: %v", UpstreamEnv, err)
	}

	var problems []string
	if u.Scheme != "http" {
		problems = append(problems, fmt.Sprintf("must use the http scheme, got %q", u.Scheme))
	}
	if u.Opaque != "" {
		problems = append(problems, "must be an absolute URL such as http://127.0.0.1:9000")
	}
	if u.User != nil {
		problems = append(problems, "must not contain user information")
	}
	if u.Path != "" && u.Path != "/" {
		problems = append(problems, fmt.Sprintf("must not contain a path, got %q", u.Path))
	}
	if u.RawQuery != "" || u.ForceQuery {
		problems = append(problems, "must not contain a query")
	}
	if u.Fragment != "" || u.RawFragment != "" {
		problems = append(problems, "must not contain a fragment")
	}
	if len(problems) > 0 {
		return nil, fmt.Errorf("%s %s", UpstreamEnv, problems[0])
	}

	if err := checkPort(u.Port()); err != nil {
		return nil, err
	}
	if err := checkLoopbackIP(u.Hostname()); err != nil {
		return nil, err
	}

	return &url.URL{Scheme: "http", Host: u.Host}, nil
}

func checkPort(port string) error {
	if port == "" {
		return fmt.Errorf("%s must include a port, for example http://127.0.0.1:9000", UpstreamEnv)
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return fmt.Errorf("%s has an invalid port %q; use 1-65535", UpstreamEnv, port)
	}
	return nil
}

var errNotLoopback = errors.New("not a loopback address")

func checkLoopbackIP(host string) error {
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return fmt.Errorf("%s must use a numeric loopback IP address such as 127.0.0.1 or [::1], got %q; hostnames such as localhost are not accepted", UpstreamEnv, host)
	}
	if addr.Zone() != "" {
		return fmt.Errorf("%s must not include an IPv6 zone, got %q", UpstreamEnv, host)
	}
	// Reject IPv4-mapped IPv6 (::ffff:127.0.0.1) so that only 127.0.0.0/8 and ::1 are accepted.
	if addr.Is4In6() || !addr.IsLoopback() {
		return fmt.Errorf("%s must be a loopback address (127.0.0.0/8 or ::1), got %q: %w", UpstreamEnv, host, errNotLoopback)
	}
	return nil
}
