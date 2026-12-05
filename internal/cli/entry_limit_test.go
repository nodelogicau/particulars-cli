package cli

import (
	"strings"
	"testing"
)

func TestRecallEntryLimit(t *testing.T) {
	initWS(t)
	p := define(t, "P")
	a := assert(t, "P", "first")
	syn := run(t, "", "synthesis", "create", "--subject", p, "--content", "belief", "--unresolved", "None identified",
		"--input", a+":thesis", "--json")
	if syn.code != 0 {
		t.Fatalf("synthesis: %d %s", syn.code, syn.stderr)
	}
	sid := syn.js["synthesis"].(map[string]any)["id"].(string)
	later := assert(t, "P", "later")

	r := run(t, "", "recall", "P", "--entry-limit", "1", "--json")
	if r.code != 0 {
		t.Fatalf("recall: %d %s", r.code, r.stderr)
	}
	es := r.js["entries"].([]any)
	if len(es) != 1 || es[0].(map[string]any)["id"] != sid || r.js["omitted"] != float64(2) || r.js["count"] != float64(1) {
		t.Fatalf("want only current %s and 2 omitted, got %v", sid, r.js)
	}

	r = run(t, "", "recall", "P", "--entry-limit", "2", "--json")
	got := []string{}
	for _, e := range r.js["entries"].([]any) {
		got = append(got, e.(map[string]any)["id"].(string))
	}
	if !strings.Contains(strings.Join(got, " "), later) || !strings.Contains(strings.Join(got, " "), sid) {
		t.Fatalf("want current and the unsynthesised claim, got %v", got)
	}

	if r := run(t, "", "recall", "P", "--json"); r.js["omitted"] != nil {
		t.Errorf("omitted must be absent without --entry-limit: %v", r.js["omitted"])
	}

	q := run(t, "", "recall", "--query", "later", "--entry-limit", "1", "--json")
	ps := q.js["particulars"].([]any)
	if len(ps) != 1 || ps[0].(map[string]any)["omitted"] != float64(2) {
		t.Fatalf("want per-particular omitted 2, got %v", q.js)
	}

	if text := run(t, "", "recall", "P", "--entry-limit", "1"); !strings.Contains(text.stdout, "2 entries omitted") {
		t.Errorf("text output should report the omitted count: %q", text.stdout)
	}

	for _, args := range [][]string{
		{"recall", "P", "--entry-limit", "0"},
		{"recall", "--query", "later", "--entry-limit", "-1"},
		{"recall", "--topic", "x", "--entry-limit", "5"},
		{"recall", "P", "--limit", "5", "--entry-limit", "5"},
	} {
		if r := run(t, "", append(args, "--json")...); r.code != 2 || r.errCode(t) != "usage" {
			t.Errorf("%v: want exit 2 usage, got %d %s", args, r.code, r.stderr)
		}
	}
}
