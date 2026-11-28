package routing

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func mustParse(t testing.TB, js string) *Table {
	t.Helper()
	table, err := Parse(strings.NewReader(js))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return table
}

func parseErr(t *testing.T, js string) string {
	t.Helper()
	_, err := Parse(strings.NewReader(js))
	if err == nil {
		t.Fatalf("Parse accepted %s", js)
	}
	return err.Error()
}

// --- Load the route table from a JSON file ------------------------------------------------------

func TestLoadValidFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "routes.json")
	if err := os.WriteFile(path, []byte(`{"routes":[{"id":"orders","path_prefix":"/orders","upstream":"http://orders:9001"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	table, err := Load(path)
	if err != nil || table.Len() != 1 {
		t.Fatalf("Load = %v, %v; want one route", table, err)
	}
}

func TestLoadMissingFileNamesIt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nope.json")
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), path) {
		t.Fatalf("Load error %v does not name the missing file", err)
	}
}

func TestParseRejectsUnknownFieldAndNamesIt(t *testing.T) {
	msg := parseErr(t, `{"routes":[{"id":"orders","path_prefix":"/orders","upstrem":"http://orders:9001"}]}`)
	if !strings.Contains(msg, "upstrem") {
		t.Fatalf("error %q does not name the unknown field", msg)
	}
}

func TestParseRejectsEmptyTableAndBadJSON(t *testing.T) {
	if msg := parseErr(t, `{"routes":[]}`); !strings.Contains(msg, "at least one route") {
		t.Fatalf("empty table: %q", msg)
	}
	for _, js := range []string{``, `{`, `{"routes":[{"id":"a"}]} {"routes":[]}`, `[]`} {
		parseErr(t, js)
	}
}

// --- Validate route definitions -----------------------------------------------------------------

func TestValidateAcceptsContainerNameAndIPUpstreams(t *testing.T) {
	for _, upstream := range []string{"http://orders:9001", "http://10.0.0.5:9001", "http://[::1]:9001", "http://orders:9001/"} {
		mustParse(t, fmt.Sprintf(`{"routes":[{"id":"r","path_prefix":"/","upstream":%q}]}`, upstream))
	}
}

func TestValidateRejectsUpstreams(t *testing.T) {
	cases := map[string]string{
		"https":          "https://orders:9001",
		"no port":        "http://orders",
		"bad port":       "http://orders:70000",
		"path":           "http://orders:9001/api",
		"query":          "http://orders:9001?x=1",
		"fragment":       "http://orders:9001#x",
		"user info":      "http://u:secret@orders:9001",
		"missing":        "",
		"relative":       "orders:9001",
		"unparseable pw": "http://u:secret@orders:9001/%zz",
	}
	for name, upstream := range cases {
		t.Run(name, func(t *testing.T) {
			msg := parseErr(t, fmt.Sprintf(`{"routes":[{"id":"orders","path_prefix":"/","upstream":%q}]}`, upstream))
			if !strings.Contains(msg, `"orders"`) {
				t.Errorf("error %q does not name the route", msg)
			}
			if strings.Contains(msg, "secret") {
				t.Errorf("error %q leaks the URL password", msg)
			}
		})
	}
}

func TestValidateRejectsBadIDsPrefixesHostsAndMethods(t *testing.T) {
	route := func(field string) string {
		return `{"routes":[{` + field + `}]}`
	}
	base := `"upstream":"http://o:1"`
	cases := map[string]string{
		"missing id":          route(`"path_prefix":"/",` + base),
		"id with space":       route(`"id":"a b","path_prefix":"/",` + base),
		"prefix without /":    route(`"id":"a","path_prefix":"orders",` + base),
		"prefix trailing /":   route(`"id":"a","path_prefix":"/orders/",` + base),
		"prefix dot segment":  route(`"id":"a","path_prefix":"/a/../b",` + base),
		"prefix empty seg":    route(`"id":"a","path_prefix":"/a//b",` + base),
		"prefix needs escape": route(`"id":"a","path_prefix":"/a b",` + base),
		"prefix percent":      route(`"id":"a","path_prefix":"/a%20b",` + base),
		"host with port":      route(`"id":"a","host":"api.test:80","path_prefix":"/",` + base),
		"host with scheme":    route(`"id":"a","host":"http://api.test","path_prefix":"/",` + base),
		"lower-case method":   route(`"id":"a","path_prefix":"/","methods":["get"],` + base),
	}
	for name, js := range cases {
		t.Run(name, func(t *testing.T) { parseErr(t, js) })
	}
}

func TestValidateRejectsDuplicateIDs(t *testing.T) {
	msg := parseErr(t, `{"routes":[
		{"id":"orders","path_prefix":"/a","upstream":"http://o:1"},
		{"id":"orders","path_prefix":"/b","upstream":"http://o:1"}]}`)
	if !strings.Contains(msg, `duplicate id "orders"`) {
		t.Fatalf("error %q does not name the duplicate id", msg)
	}
}

// --- Reject ambiguous routes --------------------------------------------------------------------

func TestAmbiguousRoutes(t *testing.T) {
	msg := parseErr(t, `{"routes":[
		{"id":"one","host":"api.shop.test","path_prefix":"/orders","methods":["GET","POST"],"upstream":"http://a:1"},
		{"id":"two","host":"API.shop.test","path_prefix":"/orders","methods":["GET"],"upstream":"http://b:1"}]}`)
	if !strings.Contains(msg, `"one"`) || !strings.Contains(msg, `"two"`) {
		t.Fatalf("error %q does not name both routes", msg)
	}
	// No methods means every method, so it overlaps any list.
	parseErr(t, `{"routes":[
		{"id":"one","path_prefix":"/x","upstream":"http://a:1"},
		{"id":"two","path_prefix":"/x","methods":["DELETE"],"upstream":"http://b:1"}]}`)

	// Different priorities, or disjoint methods, are not ambiguous.
	mustParse(t, `{"routes":[
		{"id":"one","host":"api.shop.test","path_prefix":"/orders","methods":["GET"],"upstream":"http://a:1"},
		{"id":"two","host":"api.shop.test","path_prefix":"/orders","methods":["GET"],"priority":5,"upstream":"http://b:1"},
		{"id":"three","host":"api.shop.test","path_prefix":"/orders","methods":["POST"],"upstream":"http://c:1"}]}`)
}

// --- Match requests to routes -------------------------------------------------------------------

func matchID(t *testing.T, table *Table, host, path, method string) string {
	t.Helper()
	if r := table.Match(host, path, method); r != nil {
		return r.ID
	}
	return ""
}

func TestMatchOnSegmentBoundary(t *testing.T) {
	table := mustParse(t, `{"routes":[{"id":"orders","path_prefix":"/orders","upstream":"http://o:1"}]}`)
	for path, want := range map[string]string{"/orders": "orders", "/orders/42": "orders", "/ordersheet": "", "/order": "", "/": ""} {
		if got := matchID(t, table, "x.test", path, "GET"); got != want {
			t.Errorf("%s matched %q, want %q", path, got, want)
		}
	}
}

func TestLongestPrefixThenPriority(t *testing.T) {
	table := mustParse(t, `{"routes":[
		{"id":"catalog","path_prefix":"/catalog","upstream":"http://c:1"},
		{"id":"admin","path_prefix":"/catalog/admin","upstream":"http://a:1"},
		{"id":"low","path_prefix":"/shared","methods":["GET"],"priority":1,"upstream":"http://l:1"},
		{"id":"high","path_prefix":"/shared","methods":["GET"],"priority":9223372036854775807,"upstream":"http://h:1"},
		{"id":"negative","path_prefix":"/shared","methods":["GET"],"priority":-9223372036854775808,"upstream":"http://n:1"},
		{"id":"root","path_prefix":"/","upstream":"http://r:1"}]}`)
	cases := map[string]string{"/catalog/admin/x": "admin", "/catalog/shoes": "catalog", "/shared/x": "high", "/elsewhere": "root"}
	for path, want := range cases {
		if got := matchID(t, table, "x.test", path, "GET"); got != want {
			t.Errorf("%s matched %q, want %q", path, got, want)
		}
	}
}

func TestHostSpecificRoutePreferred(t *testing.T) {
	table := mustParse(t, `{"routes":[
		{"id":"api","host":"api.shop.test","path_prefix":"/","upstream":"http://a:1"},
		{"id":"default","path_prefix":"/","upstream":"http://d:1"}]}`)
	for host, want := range map[string]string{"api.shop.test": "api", "API.Shop.Test:8080": "api", "other.test": "default", "[::1]:8080": "default"} {
		if got := matchID(t, table, host, "/x", "GET"); got != want {
			t.Errorf("host %s matched %q, want %q", host, got, want)
		}
	}
}

func TestMethodFilter(t *testing.T) {
	table := mustParse(t, `{"routes":[{"id":"read","path_prefix":"/orders","methods":["GET","HEAD"],"upstream":"http://o:1"}]}`)
	if got := matchID(t, table, "x", "/orders", "DELETE"); got != "" {
		t.Fatalf("DELETE matched %q, want no route", got)
	}
	if got := matchID(t, table, "x", "/orders", "HEAD"); got != "read" {
		t.Fatalf("HEAD matched %q, want read", got)
	}
}

// --- Forward matched requests: path rewriting ---------------------------------------------------

func TestUpstreamPath(t *testing.T) {
	strip := &Route{Prefix: "/orders", StripPrefix: true}
	keep := &Route{Prefix: "/orders"}
	root := &Route{Prefix: "/", StripPrefix: true}
	cases := []struct {
		route      *Route
		path, want string
	}{
		{strip, "/orders/42", "/42"},
		{strip, "/orders", "/"},
		{strip, "/orders/a%2Fb", "/a%2Fb"},
		{keep, "/orders/42", "/orders/42"},
		{root, "/x/y", "/x/y"},
	}
	for _, c := range cases {
		if got := c.route.UpstreamPath(c.path); got != c.want {
			t.Errorf("UpstreamPath(%q) strip=%v = %q, want %q", c.path, c.route.StripPrefix, got, c.want)
		}
	}
}

// --- Benchmark: lookups must not allocate -------------------------------------------------------

func BenchmarkRouteLookup(b *testing.B) {
	var sb strings.Builder
	sb.WriteString(`{"routes":[`)
	for i := range 50 {
		if i > 0 {
			sb.WriteString(",")
		}
		host := ""
		if i%2 == 0 {
			host = fmt.Sprintf("svc%d.shop.test", i%5)
		}
		fmt.Fprintf(&sb, `{"id":"r%d","host":%q,"path_prefix":"/svc%d/v1","methods":["GET","POST"],"upstream":"http://s%d:9000"}`, i, host, i, i)
	}
	sb.WriteString(`]}`)
	table := mustParse(b, sb.String())

	b.ReportAllocs()
	for b.Loop() {
		if table.Match("svc3.shop.test:8080", "/svc49/v1/orders/42", "POST") == nil {
			b.Fatal("no match")
		}
	}
}

func TestRouteLookupDoesNotAllocate(t *testing.T) {
	res := testing.Benchmark(BenchmarkRouteLookup)
	if allocs := res.AllocsPerOp(); allocs != 0 {
		t.Fatalf("Match allocates %d times per lookup, want 0", allocs)
	}
}
