package cli

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nodelogicau/particulars-cli/internal/dkf"
	pmcp "github.com/nodelogicau/particulars-cli/internal/mcp"
	"github.com/nodelogicau/particulars-cli/internal/serve"
	"github.com/nodelogicau/particulars-cli/internal/store"
)

func showJSON(t *testing.T, id string) map[string]any {
	t.Helper()
	r := run(t, "", "show", id, "--json")
	if r.code != 0 {
		t.Fatalf("show %s: %d %s", id, r.code, r.stderr)
	}
	return r.js
}

func TestShow(t *testing.T) {
	initWS(t)
	x := define(t, "Project X")
	long := strings.Repeat("Uses Postgres for everything. ", 20) + "The end."
	a := assert(t, "Project X", long, "--topic", "db", "--document", "docs/db.md", "--author", "Ada", "--harness", "claude")
	b := assert(t, "Project X", "uses MySQL")
	s := synth(t, x, []string{a + ":thesis", b + ":antithesis"})
	if r := run(t, "", "publish", a, "--scope", "public", "--json"); r.code != 0 {
		t.Fatalf("publish: %d %s", r.code, r.stderr)
	}

	js := showJSON(t, a)
	src := js["source"].(map[string]any)
	if js["content"] != long || src["author"] != "Ada" || src["harness"] != "claude" || src["document"] == nil ||
		js["timestamp"] == nil || js["topics"].([]any)[0] != "db" || js["retracted"] != false {
		t.Errorf("claim: %v", js)
	}
	if js["scope"] != "public" {
		t.Errorf("a promoted claim shows its effective scope: %v", js["scope"])
	}
	if _, ok := js["retraction"]; ok {
		t.Errorf("a live claim has no retraction: %v", js)
	}

	js = showJSON(t, s)
	if in := js["inputs"].([]any); len(in) != 2 || in[0].(map[string]any)["role"] != "thesis" || js["unresolved"] == nil || js["method"] == nil {
		t.Errorf("synthesis: %v", js)
	}
	for _, k := range []string{"current", "unsynthesised", "open"} {
		if _, ok := js[k]; ok {
			t.Errorf("show must not give %q: %v", k, js)
		}
	}

	if text := run(t, "", "show", a); text.code != 0 || !strings.Contains(text.stdout, long) || strings.Contains(text.stdout, "RETRACTED") {
		t.Errorf("text: %d %s", text.code, text.stdout)
	}
	if help := run(t, "", "show", "--help"); !strings.Contains(help.stdout, "doesn't report whether the object is current") || !strings.Contains(help.stdout, "recall") {
		t.Errorf("help: %s", help.stdout)
	}
}

// retractedClaim asserts a claim and withdraws it in favour of another.
func retractedClaim(t *testing.T) (old, next string) {
	t.Helper()
	define(t, "Database")
	old = assert(t, "Database", "runs Postgres 14")
	next = assert(t, "Database", "runs Postgres 16")
	if r := run(t, "", "retract", old, "--reason", "upgraded in March", "--kind", "supersession", "--superseded-by", next, "--author", "Grace", "--json"); r.code != 0 {
		t.Fatalf("retract: %d %s", r.code, r.stderr)
	}
	return old, next
}

func TestShowRetracted(t *testing.T) {
	initWS(t)
	old, next := retractedClaim(t)
	js := showJSON(t, old)
	r, _ := js["retraction"].(map[string]any)
	if js["retracted"] != true || r["timestamp"] == nil || r["reason"] != "upgraded in March" || r["kind"] != "supersession" ||
		r["superseded_by"] != next || r["source"].(map[string]any)["author"] != "Grace" {
		t.Errorf("retraction: %v", js)
	}

	text := run(t, "", "show", old).stdout
	last := -1
	for _, want := range []string{"RETRACTED", "upgraded in March", next, "Grace", "runs Postgres 14"} {
		i := strings.Index(text, want)
		if i <= last {
			t.Fatalf("%q missing or out of order in:\n%s", want, text)
		}
		last = i
	}
}

func TestShowErrors(t *testing.T) {
	initWS(t)
	p := define(t, "Project X")
	for _, c := range []struct {
		id   string
		code int
		err  string
		msg  string
	}{
		{"nonsense", 2, "usage", "not a valid id"},
		{p, 2, "usage", "particular resolve"},
		{dkf.NewID(dkf.TypeMerge), 2, "usage", "merge"},
		{dkf.NewID(dkf.TypeClaim), 3, "not_found", ""},
	} {
		if r := run(t, "", "show", c.id, "--json"); r.code != c.code || r.errCode(t) != c.err || !strings.Contains(r.stderr, c.msg) {
			t.Errorf("show %s: want %d %s %q, got %d %s", c.id, c.code, c.err, c.msg, r.code, r.stderr)
		}
	}
}

func TestShowOverMCPEqualsCLI(t *testing.T) {
	dir := initWS(t)
	old, next := retractedClaim(t)
	ws, err := store.Discover(dir)
	if err != nil {
		t.Fatal(err)
	}
	srv := pmcp.New(pmcp.Options{Workspace: ws, Version: "test", Remote: true})
	ts := httptest.NewServer(serve.Handler(serve.Options{Version: "test", MCP: srv.StreamableHandler("")}, nil))
	defer ts.Close()
	cs, err := sdk.NewClient(&sdk.Implementation{Name: "app", Version: "1"}, nil).
		Connect(context.Background(), &sdk.StreamableClientTransport{Endpoint: ts.URL + "/mcp"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cs.Close() }()
	for _, id := range []string{old, next} {
		res, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: "claim_show", Arguments: map[string]any{"claim_id": id}})
		if err != nil || res.IsError || len(res.Content) != 2 {
			t.Fatalf("claim_show: %v %+v", err, res)
		}
		var got map[string]any
		if err := json.Unmarshal([]byte(res.Content[1].(*sdk.TextContent).Text), &got); err != nil {
			t.Fatal(err)
		}
		sameJSON(t, "claim_show "+id, got, showJSON(t, id))
	}
}
