package cli

import (
	"strings"
	"testing"
)

func TestFind(t *testing.T) {
	initWS(t)
	x := define(t, "Project X")
	define(t, "Project Y")
	a := assert(t, "Project X", "costs are high")
	if r := run(t, "", "synthesis", "create", "--subject", x, "--content", "pricing is the concern", "--unresolved", "None identified",
		"--input", a+":thesis", "--json"); r.code != 0 {
		t.Fatalf("synthesis: %d %s", r.code, r.stderr)
	}
	l := assert(t, "Project X", "p95 latency is 2s")
	y := assert(t, "Project Y", "latency is fine", "--scope", "public")

	r := run(t, "", "find", "latency", "--json")
	if r.code != 0 {
		t.Fatalf("find: %d %s", r.code, r.stderr)
	}
	for _, k := range []string{"query", "particulars", "entries", "count", "omitted"} {
		if _, ok := r.js[k]; !ok {
			t.Errorf("missing %q in %v", k, r.js)
		}
	}
	es := r.js["entries"].([]any)
	if len(es) != 2 || r.js["omitted"] != float64(0) {
		t.Fatalf("want both latency claims, got %v", r.js)
	}
	for _, e := range es {
		m := e.(map[string]any)
		for _, k := range []string{"content", "source", "basis", "inputs", "unresolved"} {
			if _, ok := m[k]; ok {
				t.Errorf("entry carries %q: %v", k, m)
			}
		}
	}

	if r := run(t, "", "find", "latency", "--limit", "1", "--json"); r.js["count"] != float64(1) || r.js["omitted"] != float64(1) {
		t.Errorf("limit 1: %v", r.js)
	}
	if r := run(t, "", "find", "latency", "--particular", "Project X", "--json"); r.js["entries"].([]any)[0].(map[string]any)["id"] != l || r.js["count"] != float64(1) {
		t.Errorf("--particular: %v", r.js)
	}
	if r := run(t, "", "find", "latency", "--scope", "public", "--json"); r.js["count"] != float64(1) || r.js["entries"].([]any)[0].(map[string]any)["id"] != y {
		t.Errorf("--scope: %v", r.js)
	}
	if r := run(t, "", "find", "project x", "--json"); len(r.js["particulars"].([]any)) != 1 {
		t.Errorf("named particular: %v", r.js)
	}
	if r := run(t, "", "find", "zyzzyva", "--json"); r.code != 0 || r.js["count"] != float64(0) || len(r.js["entries"].([]any)) != 0 {
		t.Errorf("no match: %d %v", r.code, r.js)
	}

	text := run(t, "", "find", "latency", "--limit", "1")
	if !strings.Contains(text.stdout, "+1 more matching") || !strings.Contains(text.stdout, "latency") {
		t.Errorf("text output: %q", text.stdout)
	}

	for _, c := range []struct {
		args []string
		code int
		err  string
	}{
		{[]string{"find", "  "}, 2, "usage"},
		{[]string{"find", "latency", "--limit", "0"}, 2, "usage"},
		{[]string{"find", "latency", "--scope", "secret"}, 2, "usage"},
		{[]string{"find", "latency", "--particular", "Nobody"}, 3, "not_found"},
		{[]string{"find", "latency", "--author", "Nobody"}, 3, "not_found"},
	} {
		if r := run(t, "", append(c.args, "--json")...); r.code != c.code || r.errCode(t) != c.err {
			t.Errorf("%v: want %d %s, got %d %s", c.args, c.code, c.err, r.code, r.stderr)
		}
	}
}
