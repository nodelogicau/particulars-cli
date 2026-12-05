package cli

import (
	"strings"
	"testing"
)

func TestAssertUnlessFound(t *testing.T) {
	initWS(t)
	x := define(t, "Project X")
	define(t, "Project Y")
	claims := func() float64 {
		t.Helper()
		return run(t, "", "find", "bridge latency", "--limit", "100", "--json").js["count"].(float64) +
			run(t, "", "find", "bridge latency", "--limit", "100", "--json").js["omitted"].(float64)
	}
	unless := func(subject, content string, extra ...string) result {
		t.Helper()
		return run(t, "", append([]string{"claim", "assert", "--evidential", "observed", "--subject", subject,
			"--content", content, "--unless-found", "bridge latency", "--json"}, extra...)...)
	}

	// Another particular's entry does not block, and a partial match is not found.
	assert(t, "Project Y", "the bridge adds latency")
	assert(t, "Project X", "latency is high")
	r := unless("Project X", "each call through the bridge adds 1-3 s of latency")
	if r.code != 0 || r.js["asserted"] != true || r.js["claim"] == nil || r.js["path"] == nil {
		t.Fatalf("nothing recorded, so the claim is written: %d %v %s", r.code, r.js, r.stderr)
	}
	written := r.js["claim"].(map[string]any)["id"].(string)

	// Now it is recorded: nothing is written, exit 0.
	before := claims()
	r = unless("Project X", "the bridge makes calls slower; latency rises")
	if r.code != 0 || r.js["asserted"] != false || r.js["claim"] != nil {
		t.Fatalf("recorded, so nothing is written: %d %v %s", r.code, r.js, r.stderr)
	}
	found := r.js["found"].(map[string]any)
	es := found["entries"].([]any)
	if len(es) != 1 || es[0].(map[string]any)["id"] != written || found["count"] != float64(1) || found["omitted"] != float64(0) || found["query"] != "bridge latency" {
		t.Fatalf("found: %v", found)
	}
	if _, ok := found["particulars"]; ok {
		t.Errorf("found carries no particulars: %v", found)
	}
	if claims() != before {
		t.Fatal("a file was written")
	}

	// Invalid input is refused before the check.
	if r := run(t, "", "claim", "assert", "--subject", x, "--content", "bridge latency", "--unless-found", "bridge latency", "--json"); r.code != 2 || r.errCode(t) != "usage" {
		t.Errorf("missing --evidential: %d %s", r.code, r.stderr)
	}
	if r := unless("Project X", "x", "--unless-found", "  "); r.code != 2 || r.errCode(t) != "usage" {
		t.Errorf("empty words: %d %s", r.code, r.stderr)
	}
	if r := unless("Nobody", "x"); r.code != 3 {
		t.Errorf("unknown subject: %d %s", r.code, r.stderr)
	}

	// Without the flag, assert is unchanged and carries no asserted.
	if r := run(t, "", "claim", "assert", "--evidential", "observed", "--subject", x, "--content", "bridge latency again", "--json"); r.code != 0 || r.js["asserted"] != nil {
		t.Errorf("plain assert: %d %v", r.code, r.js)
	}

	// Many found: 5 kept, the rest omitted.
	for range 4 {
		assert(t, "Project X", "bridge latency, once more")
	}
	r = unless("Project X", "x")
	if f := r.js["found"].(map[string]any); f["count"] != float64(5) || f["omitted"] != float64(1) {
		t.Errorf("many found: %v", f)
	}

	text := run(t, "", "claim", "assert", "--evidential", "observed", "--subject", x, "--content", "x", "--unless-found", "bridge latency")
	if text.code != 0 || !strings.Contains(text.stdout, "Not asserted: 6 entries about Project X") || !strings.Contains(text.stdout, "bridge latency, once more") || !strings.Contains(text.stdout, "(+1 more)") {
		t.Errorf("text output: %q", text.stdout)
	}
}
