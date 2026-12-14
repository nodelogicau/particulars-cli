package cli

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nodelogicau/particulars-cli/internal/api"
	"github.com/nodelogicau/particulars-cli/internal/dkf"
	pmcp "github.com/nodelogicau/particulars-cli/internal/mcp"
	"github.com/nodelogicau/particulars-cli/internal/serve"
	"github.com/nodelogicau/particulars-cli/internal/store"
)

type apiResp struct {
	status int
	header http.Header
	body   []byte
	js     map[string]any
}

func apiServer(t *testing.T, dir, token string) *httptest.Server {
	t.Helper()
	ws, err := store.Discover(dir)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(serve.Handler(serve.Options{Version: "test", Token: token, API: api.Handler(ws, "test")}, nil))
	t.Cleanup(ts.Close)
	return ts
}

func apiDo(t *testing.T, ts *httptest.Server, method, path string, hdr map[string]string) apiResp {
	t.Helper()
	req, err := http.NewRequest(method, ts.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range hdr {
		if k == "Host" {
			req.Host = v // the client ignores a Host header
			continue
		}
		req.Header.Set(k, v)
	}
	res, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	b, _ := io.ReadAll(res.Body)
	r := apiResp{status: res.StatusCode, header: res.Header, body: b}
	if len(b) > 0 && strings.HasPrefix(res.Header.Get("Content-Type"), "application/json") {
		if err := json.Unmarshal(b, &r.js); err != nil {
			t.Fatalf("%s %s: body is not JSON: %v\n%s", method, path, err, b)
		}
	}
	return r
}

func apiGet(t *testing.T, ts *httptest.Server, path string) apiResp {
	t.Helper()
	return apiDo(t, ts, http.MethodGet, path, nil)
}

func apiErrCode(r apiResp) string {
	e, _ := r.js["error"].(map[string]any)
	c, _ := e["code"].(string)
	return c
}

// sameJSON compares a REST body with CLI --json output by value.
func sameJSON(t *testing.T, what string, got map[string]any, want map[string]any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		g, _ := json.Marshal(got)
		w, _ := json.Marshal(want)
		t.Errorf("%s: REST and CLI differ\nrest: %s\ncli:  %s", what, g, w)
	}
}

// apiWorkspace builds a workspace with a held tension, a reconciled
// particular with an unsynthesised claim, and a URI-named particular.
func apiWorkspace(t *testing.T) (dir string, ids map[string]string) {
	t.Helper()
	dir = initWS(t)
	ids = map[string]string{}
	ids["x"] = define(t, "Project X")
	ids["a"] = assert(t, "Project X", "wants security", "--topic", "db")
	ids["b"] = assert(t, "Project X", "wants to leave")
	r := run(t, "", "synthesis", "create", "--subject", ids["x"], "--content", "both held", "--unresolved", "Whether these are one want or two",
		"--input", ids["a"]+":thesis", "--input", ids["b"]+":antithesis", "--method", "positions", "--concludes", "false", "--json")
	if r.code != 0 {
		t.Fatalf("create: %d %s", r.code, r.stderr)
	}
	ids["hold"] = r.js["synthesis"].(map[string]any)["id"].(string)
	ids["y"] = define(t, "Project Y", "--uri", "https://example.org/y")
	ids["c"] = assert(t, "Project Y", "uses Postgres")
	ids["d"] = assert(t, "Project Y", "uses MySQL")
	ids["syn"] = synth(t, ids["y"], []string{ids["c"] + ":thesis", ids["d"] + ":antithesis"})
	ids["e"] = assert(t, "Project Y", "uses SQLite")
	ids["gone"] = assert(t, "Project Y", "uses Oracle")
	if r := run(t, "", "retract", ids["gone"], "--reason", "misread the diagram", "--kind", "defect", "--json"); r.code != 0 {
		t.Fatalf("retract: %d %s", r.code, r.stderr)
	}
	return dir, ids
}

func TestAPIViewsEqualCLI(t *testing.T) {
	dir, ids := apiWorkspace(t)
	ts := apiServer(t, dir, "")
	for _, c := range []struct {
		path string
		cli  []string
	}{
		{"/api/v1/particulars/Project%20X", []string{"recall", "Project X"}},
		{"/api/v1/particulars/" + ids["x"] + "?topic=db&include_retracted=true", []string{"recall", ids["x"], "--topic", "db", "--include-retracted"}},
		{"/api/v1/particulars/" + url.PathEscape("https://example.org/y"), []string{"recall", "https://example.org/y"}},
		{"/api/v1/particulars/Project%20Y/conflicts", []string{"conflicts", "Project Y"}},
		{"/api/v1/conflicts", []string{"conflicts"}},
		{"/api/v1/recall?query=Postgres", []string{"recall", "--query", "Postgres"}},
		{"/api/v1/recall?topic=db", []string{"recall", "--topic", "db"}},
		{"/api/v1/objects/" + ids["syn"] + "/lineage?depth=1", []string{"lineage", ids["syn"], "--depth", "1"}},
		{"/api/v1/objects/" + ids["syn"], []string{"show", ids["syn"]}},
		{"/api/v1/objects/" + ids["gone"], []string{"show", ids["gone"]}},
		{"/api/v1/unresolved?include_none=true", []string{"unresolved", "--include-none"}},
		{"/api/v1/open", []string{"open"}},
		{"/api/v1/open?particular=Project%20X&scope=personal", []string{"open", "Project X", "--scope", "personal"}},
		{"/api/v1/topics?particular=Project%20X", []string{"topics", "Project X"}},
		{"/api/v1/particulars/Project%20Y?entry_limit=2", []string{"recall", "Project Y", "--entry-limit", "2"}},
		{"/api/v1/recall?query=Postgres&entry_limit=1", []string{"recall", "--query", "Postgres", "--entry-limit", "1"}},
		{"/api/v1/find?query=Postgres", []string{"find", "Postgres"}},
		{"/api/v1/find?query=Postgres%20MySQL&limit=1&particular=Project%20X", []string{"find", "Postgres MySQL", "--limit", "1", "--particular", "Project X"}},
	} {
		r := apiGet(t, ts, c.path)
		if r.status != http.StatusOK {
			t.Errorf("%s: %d %s", c.path, r.status, r.body)
			continue
		}
		cli := run(t, "", append(c.cli, "--json")...)
		if cli.code != 0 {
			t.Fatalf("%v: %d %s", c.cli, cli.code, cli.stderr)
		}
		sameJSON(t, c.path, r.js, cli.js)
	}
	if r := apiGet(t, ts, "/api/v1/open"); r.js["count"].(float64) != 1 {
		t.Errorf("one held tension: %s", r.body)
	}

	if r := apiGet(t, ts, "/api/v1/objects/"+ids["gone"]); r.js["retraction"].(map[string]any)["reason"] != "misread the diagram" {
		t.Errorf("the retraction's reason over REST: %s", r.body)
	}

	r := apiGet(t, ts, "/api/v1/resolve?ref=https%3A%2F%2Fexample.org%2Fy")
	if p, _ := r.js["particular"].(map[string]any); r.status != 200 || p["id"] != ids["y"] {
		t.Errorf("resolve: %d %s", r.status, r.body)
	}
	if r := apiGet(t, ts, "/api/v1/resolve?ref=Nobody"); r.status != 200 || r.js["particular"] != nil {
		t.Errorf("resolve with no match: %d %s", r.status, r.body)
	}
	if r := apiGet(t, ts, "/api/v1/status"); r.status != 200 || r.js["root"] == nil || r.js["conflicts"].(map[string]any)["particulars"] != float64(1) {
		t.Errorf("compact status: %d %s", r.status, r.body)
	}
	conflicts := run(t, "", "conflicts", "--json")
	if r := apiGet(t, ts, "/api/v1/status?detail=true"); r.status != 200 {
		t.Errorf("detail status: %d %s", r.status, r.body)
	} else {
		sameJSON(t, "status detail conflicts", map[string]any{"c": r.js["conflicts"]}, map[string]any{"c": conflicts.js["reports"]})
	}
}

func TestAPIErrors(t *testing.T) {
	dir, ids := apiWorkspace(t)
	ts := apiServer(t, dir, "")
	for _, c := range []struct {
		method, path string
		status       int
		code         string
	}{
		{"GET", "/api/v1/particulars/Nobody", 404, "not_found"},
		{"GET", "/api/v1/particulars/Project", 404, "not_found"},
		{"GET", "/api/v1/recall", 400, "usage"},
		{"GET", "/api/v1/unresolved?includeNone=true", 400, "usage"},
		{"GET", "/api/v1/open?scope=public&scope=personal", 400, "usage"},
		{"GET", "/api/v1/open?scope=galactic", 400, "usage"},
		{"GET", "/api/v1/unresolved?include_none=yes", 400, "usage"},
		{"GET", "/api/v1/particulars/Project%20X?limit=-1", 400, "usage"},
		{"GET", "/api/v1/particulars/Project%20X?entry_limit=0", 400, "usage"},
		{"GET", "/api/v1/status?detail=yes", 400, "usage"},
		{"GET", "/api/v1/recall?query=Postgres&entry_limit=-1", 400, "usage"},
		{"GET", "/api/v1/find", 400, "usage"},
		{"GET", "/api/v1/find?query=Postgres&limit=0", 400, "usage"},
		{"GET", "/api/v1/find?query=Postgres&particular=Nobody", 404, "not_found"},
		{"GET", "/api/v1/recall?topic=db&entry_limit=5", 400, "usage"},
		{"GET", "/api/v1/particulars/Project%20X?limit=2&entry_limit=2", 400, "usage"},
		{"GET", "/api/v1/resolve", 400, "usage"},
		{"GET", "/api/v1/objects/nonsense/lineage", 400, "usage"},
		{"GET", "/api/v1/objects/nonsense", 400, "usage"},
		{"GET", "/api/v1/objects/" + ids["x"], 400, "usage"},
		{"GET", "/api/v1/objects/" + dkf.NewID(dkf.TypeClaim), 404, "not_found"},
		{"GET", "/api/v1/objects/" + ids["a"] + "?depth=1", 400, "usage"},
		{"GET", "/api/v1/nothing", 404, "not_found"},
		{"GET", "/api/v2/open", 404, "not_found"},
		{"POST", "/api/v1/particulars/Project%20X", 405, "method_not_allowed"},
		{"DELETE", "/api/v1/open", 405, "method_not_allowed"},
	} {
		r := apiDo(t, ts, c.method, c.path, nil)
		if r.status != c.status || apiErrCode(r) != c.code {
			t.Errorf("%s %s: %d %s; want %d %s", c.method, c.path, r.status, r.body, c.status, c.code)
		}
	}
	if r := apiDo(t, ts, "POST", "/api/v1/open", nil); r.header.Get("Allow") != "GET, HEAD" {
		t.Errorf("405 must name the allowed methods: %v", r.header)
	}
	if r := apiGet(t, ts, "/api/v1/unresolved?includeNone=true"); !strings.Contains(r.js["error"].(map[string]any)["message"].(string), "includeNone") {
		t.Errorf("an unknown parameter must be named: %s", r.body)
	}
}

func TestAPIAmbiguousParticular(t *testing.T) {
	dir := initWS(t)
	a := define(t, "Mercury", "--uri", "https://example.org/planet")
	b := define(t, "Mercury", "--uri", "https://example.org/element")
	ts := apiServer(t, dir, "")
	r := apiGet(t, ts, "/api/v1/particulars/Mercury")
	msg, _ := r.js["error"].(map[string]any)["message"].(string)
	if r.status != 400 || apiErrCode(r) != "usage" || !strings.Contains(msg, a) || !strings.Contains(msg, b) {
		t.Errorf("ambiguous: %d %s", r.status, r.body)
	}
}

func TestAPICaching(t *testing.T) {
	dir, _ := apiWorkspace(t)
	ts := apiServer(t, dir, "")
	first := apiGet(t, ts, "/api/v1/open")
	etag := first.header.Get("ETag")
	if etag == "" || first.header.Get("Cache-Control") != "no-cache" {
		t.Fatalf("headers: %v", first.header)
	}
	if again := apiGet(t, ts, "/api/v1/open"); again.header.Get("ETag") != etag || string(again.body) != string(first.body) {
		t.Error("the same view of an unchanged workspace must be identical")
	}
	r := apiDo(t, ts, "GET", "/api/v1/open", map[string]string{"If-None-Match": etag})
	if r.status != http.StatusNotModified || len(r.body) != 0 {
		t.Errorf("revalidation: %d %q", r.status, r.body)
	}
	head := apiDo(t, ts, "HEAD", "/api/v1/open", nil)
	if head.status != 200 || len(head.body) != 0 || head.header.Get("ETag") != etag {
		t.Errorf("HEAD: %d %q %v", head.status, head.body, head.header)
	}

	before := apiGet(t, ts, "/api/v1/particulars/Project%20X").header.Get("ETag")
	assert(t, "Project X", "wants a garden")
	r = apiDo(t, ts, "GET", "/api/v1/particulars/Project%20X", map[string]string{"If-None-Match": before})
	if r.status != 200 || r.header.Get("ETag") == before {
		t.Errorf("after a write: %d, etag %s (was %s)", r.status, r.header.Get("ETag"), before)
	}
}

func TestAPIAuthAndEnablement(t *testing.T) {
	dir, _ := apiWorkspace(t)
	ts := apiServer(t, dir, "s3cret")
	if r := apiGet(t, ts, "/api/v1/status"); r.status != 401 || apiErrCode(r) != "unauthorized" || r.header.Get("WWW-Authenticate") == "" {
		t.Errorf("missing token: %d %s %v", r.status, r.body, r.header)
	}
	if r := apiDo(t, ts, "GET", "/api/v1/status", map[string]string{"Authorization": "Bearer wrong"}); r.status != 401 {
		t.Errorf("wrong token: %d", r.status)
	}
	if r := apiDo(t, ts, "GET", "/api/v1/status", map[string]string{"Authorization": "Bearer s3cret"}); r.status != 200 {
		t.Errorf("right token: %d %s", r.status, r.body)
	}
	if r := apiGet(t, ts, "/healthz"); r.status != 200 {
		t.Errorf("healthz needs no token: %d", r.status)
	}
	if r := apiGet(t, ts, "/mcp"); r.status != 404 {
		t.Errorf("/mcp without --mcp: %d", r.status)
	}

	// Tokenless: only requests addressed to loopback are answered.
	open := apiServer(t, dir, "")
	if r := apiDo(t, open, "GET", "/api/v1/status", map[string]string{"Host": "evil.example:80"}); r.status != 403 || apiErrCode(r) != "forbidden" {
		t.Errorf("rebinding Host: %d %s", r.status, r.body)
	}

	// Without --api, /api/ is an unknown path.
	mcpOnly := httptest.NewServer(serve.Handler(serve.Options{Version: "test"}, nil))
	defer mcpOnly.Close()
	if r := apiGet(t, mcpOnly, "/api/v1/status"); r.status != 404 {
		t.Errorf("not enabled: %d", r.status)
	}
}

func TestAPIDocumentMatchesRoutes(t *testing.T) {
	dir, _ := apiWorkspace(t)
	ts := apiServer(t, dir, "")
	r := apiGet(t, ts, "/api/v1/openapi.json")
	if r.status != 200 || r.js["openapi"] != "3.1.0" {
		t.Fatalf("document: %d %s", r.status, r.body)
	}
	if info := r.js["info"].(map[string]any); info["version"] != "test" {
		t.Errorf("info.version = %v", info["version"])
	}
	var got []string
	for p, item := range r.js["paths"].(map[string]any) {
		if _, ok := item.(map[string]any)["get"]; !ok {
			t.Errorf("%s has no get", p)
		}
		got = append(got, p)
	}
	want := api.Routes()
	if !sameSet(got, want) {
		t.Errorf("document paths %v, routes %v", got, want)
	}
}

func sameSet(a, b []string) bool {
	m := map[string]int{}
	for _, s := range a {
		m[s]++
	}
	for _, s := range b {
		m[s]--
	}
	for _, n := range m {
		if n != 0 {
			return false
		}
	}
	return len(a) == len(b)
}

func TestAPIAndMCPOnOneListener(t *testing.T) {
	dir, _ := apiWorkspace(t)
	ws, err := store.Discover(dir)
	if err != nil {
		t.Fatal(err)
	}
	srv := pmcp.New(pmcp.Options{Workspace: ws, Version: "test", Remote: true})
	ts := httptest.NewServer(serve.Handler(serve.Options{Version: "test", MCP: srv.StreamableHandler(""), API: api.Handler(ws, "test")}, nil))
	defer ts.Close()
	if r := apiGet(t, ts, "/api/v1/open"); r.status != 200 || r.js["count"].(float64) != 1 {
		t.Errorf("api: %d %s", r.status, r.body)
	}
	cs, err := sdk.NewClient(&sdk.Implementation{Name: "app", Version: "1"}, nil).
		Connect(context.Background(), &sdk.StreamableClientTransport{Endpoint: ts.URL + "/mcp"}, nil)
	if err != nil {
		t.Fatalf("mcp: %v", err)
	}
	defer func() { _ = cs.Close() }()
	res, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: "open_list", Arguments: map[string]any{}})
	if err != nil || res.IsError {
		t.Fatalf("open_list: %v %v", err, res)
	}
	if res.StructuredContent != nil || len(res.Content) != 2 {
		t.Fatalf("open_list: want a summary and a data block and no structuredContent, got %+v", res)
	}
	var viaMCP map[string]any
	if err := json.Unmarshal([]byte(res.Content[1].(*sdk.TextContent).Text), &viaMCP); err != nil {
		t.Fatalf("open_list data block: %v", err)
	}
	sameJSON(t, "open over MCP and REST", apiGet(t, ts, "/api/v1/open").js, viaMCP)
}

func TestAPIUnreadableWorkspaceIsAServerFault(t *testing.T) {
	dir, ids := apiWorkspace(t)
	writeObj(t, dir, ids["e"], []byte("this: [is not: a claim\n"))
	ts := apiServer(t, dir, "")
	if r := apiGet(t, ts, "/api/v1/open"); r.status != 500 || apiErrCode(r) != "runtime" {
		t.Errorf("unreadable file: %d %s", r.status, r.body)
	}
}
