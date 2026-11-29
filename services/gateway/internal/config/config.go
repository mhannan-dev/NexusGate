// Package config reads and validates the gateway's startup configuration.
package config

import (
	"errors"
	"fmt"
	"net"
	"strconv"

	"github.com/mhannan-dev/NexusGate/services/gateway/internal/routing"
)

const (
	// ConfigEnv names the environment variable that holds the route file path.
	ConfigEnv = "NEXUSGATE_CONFIG"
	// ListenEnv names the environment variable that holds the traffic listener address.
	ListenEnv = "NEXUSGATE_LISTEN_ADDR"
	// AdminEnv names the separate health and metrics listener address.
	AdminEnv         = "NEXUSGATE_ADMIN_ADDR"
	DefaultAdminAddr = "127.0.0.1:9901"
	// DefaultListenAddr keeps the gateway on loopback unless an operator chooses otherwise,
	// for example 0.0.0.0:8080 inside a container whose port is published only on the host's
	// loopback.
	DefaultListenAddr = "127.0.0.1:8080"
)

// Gateway is the validated startup configuration.
type Gateway struct {
	ConfigPath string
	ListenAddr string
	AdminAddr  string
	Routes     *routing.Table
}

// Load reads the configuration through getenv (os.Getenv in production) and validates it.
func Load(getenv func(string) string) (Gateway, error) {
	listen := getenv(ListenEnv)
	if listen == "" {
		listen = DefaultListenAddr
	}
	if err := checkListenAddr(listen); err != nil {
		return Gateway{}, err
	}
	admin := getenv(AdminEnv)
	if admin == "" {
		admin = DefaultAdminAddr
	}
	if err := checkListenAddr(admin); err != nil {
		return Gateway{}, fmt.Errorf("%s: %w", AdminEnv, err)
	}
	if admin == listen {
		return Gateway{}, fmt.Errorf("%s must differ from %s", AdminEnv, ListenEnv)
	}

	path := getenv(ConfigEnv)
	if path == "" {
		return Gateway{}, fmt.Errorf("%s is required: the path of a JSON route file; see services/gateway/README.md for the format and a one-route file equivalent to v0.1.0", ConfigEnv)
	}
	routes, err := routing.Load(path)
	if err != nil {
		return Gateway{}, err
	}
	return Gateway{ConfigPath: path, ListenAddr: listen, AdminAddr: admin, Routes: routes}, nil
}

var errListen = errors.New("invalid listen address")

// checkListenAddr requires host:port with a numeric port, for example 127.0.0.1:8080 or
// 0.0.0.0:8080.
func checkListenAddr(addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("%s must be host:port, for example %s, got %q: %w", ListenEnv, DefaultListenAddr, addr, errListen)
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return fmt.Errorf("%s must use a numeric port from 1 to 65535, got %q: %w", ListenEnv, addr, errListen)
	}
	if host == "" {
		return fmt.Errorf("%s must name a host such as 127.0.0.1 or 0.0.0.0, got %q: %w", ListenEnv, addr, errListen)
	}
	return nil
}
