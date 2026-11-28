// Package routing loads the gateway's route table and matches requests to routes.
package routing

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Route is one validated, immutable routing rule.
type Route struct {
	ID          string
	Host        string // lower-case, without a port; empty matches any host
	Prefix      string // escaped path prefix: "/" or "/a/b" without a trailing slash
	Priority    int
	StripPrefix bool
	Upstream    *url.URL // scheme and host only
	methods     []string // upper-case; empty allows every method
}

// AllowsMethod reports whether the route accepts the method.
func (r *Route) AllowsMethod(method string) bool {
	return len(r.methods) == 0 || slices.Contains(r.methods, method)
}

// Methods returns the methods the route accepts; nil means every method.
func (r *Route) Methods() []string { return slices.Clone(r.methods) }

// UpstreamPath returns the path, in escaped form, to send upstream for an escaped request path
// that this route matched.
func (r *Route) UpstreamPath(escapedPath string) string {
	if !r.StripPrefix || r.Prefix == "/" {
		return escapedPath
	}
	rest := escapedPath[len(r.Prefix):]
	if rest == "" {
		return "/"
	}
	return rest
}

// Table is an immutable set of routes, ordered for matching.
type Table struct {
	byHost  map[string][]*Route // routes with a host, per host
	anyHost []*Route            // routes without a host
	count   int
}

// Len returns the number of routes in the table.
func (t *Table) Len() int { return t.count }

// Match returns the route for a request, or nil when none matches. host may include a port;
// escapedPath is the request's escaped path. Routes for the request's host are tried before routes
// without a host; within each group the longest prefix wins, then the higher priority.
func (t *Table) Match(host, escapedPath, method string) *Route {
	if routes, ok := t.byHost[normalizeRequestHost(host)]; ok {
		if r := firstMatch(routes, escapedPath, method); r != nil {
			return r
		}
	}
	return firstMatch(t.anyHost, escapedPath, method)
}

func firstMatch(routes []*Route, escapedPath, method string) *Route {
	for _, r := range routes {
		if prefixMatches(r.Prefix, escapedPath) && r.AllowsMethod(method) {
			return r
		}
	}
	return nil
}

// prefixMatches reports whether prefix matches path on a segment boundary.
func prefixMatches(prefix, path string) bool {
	if prefix == "/" {
		return true
	}
	return path == prefix || (len(path) > len(prefix) && path[len(prefix)] == '/' && path[:len(prefix)] == prefix)
}

// normalizeRequestHost removes a port and lower-cases a request's Host header without allocating
// for the usual lower-case input.
func normalizeRequestHost(host string) string {
	if strings.HasPrefix(host, "[") { // [IPv6]:port
		if end := strings.IndexByte(host, ']'); end > 0 {
			host = host[1:end]
		}
	} else if i := strings.LastIndexByte(host, ':'); i >= 0 && strings.IndexByte(host, ':') == i {
		host = host[:i]
	}
	for i := 0; i < len(host); i++ {
		if c := host[i]; c >= 'A' && c <= 'Z' {
			return strings.ToLower(host)
		}
	}
	return host
}

// fileRoute is one route as written in the JSON file.
type fileRoute struct {
	ID          string   `json:"id"`
	Host        string   `json:"host"`
	PathPrefix  string   `json:"path_prefix"`
	Methods     []string `json:"methods"`
	Priority    int      `json:"priority"`
	StripPrefix bool     `json:"strip_prefix"`
	Upstream    string   `json:"upstream"`
}

type file struct {
	Routes []fileRoute `json:"routes"`
}

// Load reads and validates the route file at path.
func Load(path string) (*Table, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read route file %s: %w", path, err)
	}
	table, err := Parse(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("route file %s: %w", path, err)
	}
	return table, nil
}

// Parse decodes and validates a route file. Unknown fields and trailing data are rejected.
func Parse(r io.Reader) (*Table, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	var f file
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	if dec.More() {
		return nil, errors.New("invalid JSON: unexpected data after the route object")
	}
	if len(f.Routes) == 0 {
		return nil, errors.New("at least one route is required")
	}

	routes := make([]*Route, 0, len(f.Routes))
	ids := make(map[string]bool, len(f.Routes))
	for i, fr := range f.Routes {
		route, err := validate(fr)
		if err != nil {
			return nil, fmt.Errorf("route %d (%q): %w", i+1, fr.ID, err)
		}
		if ids[route.ID] {
			return nil, fmt.Errorf("route %d: duplicate id %q", i+1, route.ID)
		}
		ids[route.ID] = true
		routes = append(routes, route)
	}
	if err := checkAmbiguity(routes); err != nil {
		return nil, err
	}
	return build(routes), nil
}

var (
	idPattern     = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)
	hostPattern   = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*$`)
	methodPattern = regexp.MustCompile(`^[A-Z]{1,20}$`)
)

func validate(fr fileRoute) (*Route, error) {
	// Route ids become metric labels, so they are short and limited to safe characters.
	if !idPattern.MatchString(fr.ID) {
		return nil, errors.New("id is required: up to 64 letters, digits, '.', '_' or '-'")
	}
	host := strings.ToLower(fr.Host)
	if host != "" && !hostPattern.MatchString(host) {
		return nil, fmt.Errorf("host %q must be a host name without a scheme, port or path", fr.Host)
	}
	if err := validatePrefix(fr.PathPrefix); err != nil {
		return nil, err
	}
	methods, err := validateMethods(fr.Methods)
	if err != nil {
		return nil, err
	}
	upstream, err := validateUpstream(fr.Upstream)
	if err != nil {
		return nil, err
	}
	return &Route{
		ID: fr.ID, Host: host, Prefix: fr.PathPrefix, Priority: fr.Priority,
		StripPrefix: fr.StripPrefix, Upstream: upstream, methods: methods,
	}, nil
}

func validatePrefix(prefix string) error {
	if !strings.HasPrefix(prefix, "/") {
		return fmt.Errorf("path_prefix %q must start with /", prefix)
	}
	if prefix != "/" && strings.HasSuffix(prefix, "/") {
		return fmt.Errorf("path_prefix %q must not end with / (write %q)", prefix, strings.TrimRight(prefix, "/"))
	}
	// Matching compares against escaped request paths, so the prefix must not need escaping.
	if (&url.URL{Path: prefix}).EscapedPath() != prefix || strings.ContainsAny(prefix, "%?#") {
		return fmt.Errorf("path_prefix %q may contain only characters that need no escaping", prefix)
	}
	for _, segment := range strings.Split(prefix[1:], "/") {
		if segment == "" && prefix != "/" {
			return fmt.Errorf("path_prefix %q must not contain empty segments", prefix)
		}
		if segment == "." || segment == ".." {
			return fmt.Errorf("path_prefix %q must not contain . or .. segments", prefix)
		}
	}
	return nil
}

func validateMethods(methods []string) ([]string, error) {
	var out []string
	for _, m := range methods {
		if !methodPattern.MatchString(m) {
			return nil, fmt.Errorf("method %q must be an upper-case HTTP method name", m)
		}
		if !slices.Contains(out, m) {
			out = append(out, m)
		}
	}
	return out, nil
}

// validateUpstream accepts an http origin with a host and port. Host names and private addresses
// are allowed because only the operator writes the route file; request data never chooses it.
func validateUpstream(raw string) (*url.URL, error) {
	if raw == "" {
		return nil, errors.New("upstream is required, for example http://orders:9001")
	}
	u, err := url.Parse(raw)
	if err != nil {
		// url.Error repeats the input, which may contain a password; keep only the reason.
		if urlErr, ok := errors.AsType[*url.Error](err); ok {
			err = urlErr.Err
		}
		return nil, fmt.Errorf("upstream is not a valid URL: %v", err)
	}
	switch {
	case u.Scheme != "http":
		return nil, fmt.Errorf("upstream must use the http scheme, got %q", u.Scheme)
	case u.Opaque != "" || u.Host == "":
		return nil, errors.New("upstream must be an absolute URL such as http://orders:9001")
	case u.User != nil:
		return nil, errors.New("upstream must not contain user information")
	case u.Path != "" && u.Path != "/":
		return nil, fmt.Errorf("upstream must not contain a path, got %q", u.Path)
	case u.RawQuery != "" || u.ForceQuery:
		return nil, errors.New("upstream must not contain a query")
	case u.Fragment != "" || u.RawFragment != "":
		return nil, errors.New("upstream must not contain a fragment")
	}
	port := u.Port()
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return nil, fmt.Errorf("upstream must include a port from 1 to 65535, got %q", port)
	}
	if u.Hostname() == "" {
		return nil, errors.New("upstream must include a host")
	}
	return &url.URL{Scheme: "http", Host: u.Host}, nil
}

// checkAmbiguity rejects two routes with the same host, prefix and priority whose methods overlap,
// because no rule could choose between them.
func checkAmbiguity(routes []*Route) error {
	for i, a := range routes {
		for _, b := range routes[i+1:] {
			if a.Host == b.Host && a.Prefix == b.Prefix && a.Priority == b.Priority && methodsOverlap(a, b) {
				return fmt.Errorf("routes %q and %q are ambiguous: same host, path_prefix and priority with overlapping methods", a.ID, b.ID)
			}
		}
	}
	return nil
}

func methodsOverlap(a, b *Route) bool {
	if len(a.methods) == 0 || len(b.methods) == 0 {
		return true
	}
	for _, m := range a.methods {
		if slices.Contains(b.methods, m) {
			return true
		}
	}
	return false
}

func build(routes []*Route) *Table {
	t := &Table{byHost: make(map[string][]*Route), count: len(routes)}
	for _, r := range routes {
		if r.Host == "" {
			t.anyHost = append(t.anyHost, r)
		} else {
			t.byHost[r.Host] = append(t.byHost[r.Host], r)
		}
	}
	order := func(a, b *Route) int {
		if c := cmp.Compare(len(b.Prefix), len(a.Prefix)); c != 0 {
			return c // longer prefix first
		}
		return cmp.Compare(b.Priority, a.Priority) // then higher priority (no overflow on extremes)
	}
	slices.SortStableFunc(t.anyHost, order)
	for host := range t.byHost {
		slices.SortStableFunc(t.byHost[host], order)
	}
	return t
}
