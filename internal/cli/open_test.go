package cli

import (
	"strings"
	"testing"
)

func TestOpenVerb(t *testing.T) {
	initWS(t)
	if r := run(t, "", "open", "--json"); r.code != 0 || r.js["count"].(float64) != 0 {
		t.Fatalf("empty workspace: %d %v %s", r.code, r.js, r.stderr)
	}
	if r := run(t, "", "open"); !strings.Contains(r.stdout, "no open syntheses") {
		t.Errorf("empty text output: %q", r.stdout)
	}

	p := define(t, "Project X")
	a := assert(t, "Project X", "wants security")
	b := assert(t, "Project X", "wants to leave")
	r := run(t, "", "synthesis", "create", "--subject", p, "--content", "both held", "--unresolved", "Whether these are one want or two",
		"--input", a+":thesis", "--input", b+":antithesis", "--method", "positions", "--concludes", "false", "--json")
	if r.code != 0 {
		t.Fatalf("create: %d %s", r.code, r.stderr)
	}
	hold := r.js["synthesis"].(map[string]any)["id"].(string)

	r = run(t, "", "open", "--json")
	es, _ := r.js["entries"].([]any)
	if r.code != 0 || len(es) != 1 {
		t.Fatalf("want one entry: %d %v", r.code, r.js)
	}
	e := es[0].(map[string]any)
	if e["synthesis"] != hold || e["current"] != true || e["particular"] != p {
		t.Errorf("unexpected entry %v", e)
	}
	if in, _ := e["inputs"].([]any); len(in) != 2 || in[0] != a || in[1] != b {
		t.Errorf("inputs = %v", e["inputs"])
	}

	r = run(t, "", "open")
	if !strings.Contains(r.stdout, "Project X") || !strings.Contains(r.stdout, hold) || !strings.Contains(r.stdout, "[current]") {
		t.Errorf("text output:\n%s", r.stdout)
	}
	if r := run(t, "", "open", "Project X", "--json"); r.js["count"].(float64) != 1 {
		t.Errorf("one particular: %v", r.js)
	}
	if r := run(t, "", "open", "Nobody"); r.code != 3 {
		t.Errorf("unknown particular: exit %d, want 3", r.code)
	}
	if r := run(t, "", "open", "--scope", "galactic"); r.code != 2 {
		t.Errorf("invalid scope: exit %d, want 2", r.code)
	}
	if r := run(t, "", "open", "--scope", "public", "--json"); r.js["count"].(float64) != 0 {
		t.Errorf("a personal tension is not public: %v", r.js)
	}
}
