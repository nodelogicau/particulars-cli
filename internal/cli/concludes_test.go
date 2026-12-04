package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func settlesOf(r result) string {
	ss, _ := r.js["settles"].([]any)
	var out []string
	for _, s := range ss {
		out = append(out, s.(string))
	}
	return strings.Join(out, ",")
}

func TestSynthesisConcludes(t *testing.T) {
	dir := initWS(t)
	p := define(t, "P")
	a := assert(t, "P", "wants security")
	b := assert(t, "P", "wants to leave")

	create := func(extra ...string) result {
		return run(t, "", append([]string{"synthesis", "create", "--subject", p, "--content", "both held", "--unresolved", "Whether these are one want or two",
			"--input", a + ":thesis", "--input", b + ":antithesis", "--json"}, extra...)...)
	}

	for _, tc := range []struct {
		name string
		args []string
	}{
		{"positions without concludes", []string{"--method", "positions"}},
		{"concludes on reconciliation", []string{"--method", "reconciliation", "--concludes", "true"}},
		{"concludes with the default method", []string{"--concludes", "false"}},
		{"not a boolean", []string{"--method", "positions", "--concludes", "maybe"}},
	} {
		before := objectFiles(filepath.Join(dir, "syntheses"))
		r := create(tc.args...)
		if r.code != 2 {
			t.Errorf("%s: exit %d, want 2 (%s)", tc.name, r.code, r.stderr)
		}
		if after := objectFiles(filepath.Join(dir, "syntheses")); after != before {
			t.Errorf("%s: a refused synthesis must write nothing", tc.name)
		}
	}
	if r := create("--method", "positions", "--concludes", "maybe"); !strings.Contains(r.stderr, "true") || !strings.Contains(r.stderr, "false") {
		t.Errorf("a bad value must name true and false: %s", r.stderr)
	}

	// Held open, with the value as a separate argument.
	r := create("--method", "positions", "--concludes", "false")
	if r.code != 0 {
		t.Fatalf("held-open synthesis: %d %s", r.code, r.stderr)
	}
	hold := r.js["synthesis"].(map[string]any)["id"].(string)
	if settlesOf(r) != "" {
		t.Errorf("a held-open write settles nothing: %v", r.js["settles"])
	}
	if _, ok := r.js["settles"].([]any); !ok {
		t.Errorf("settles must always be present: %v", r.js)
	}
	data, _ := os.ReadFile(filepath.Join(dir, r.js["path"].(string)))
	if !strings.Contains(string(data), "method: positions\nconcludes: false\ntimestamp:") {
		t.Errorf("concludes must follow method:\n%s", data)
	}
	if r := run(t, "", "index", "--check", "--json"); r.code != 0 {
		t.Errorf("index must be current after the write: %d %s", r.code, r.stderr)
	}

	// Recall names it held open; conflicts does not report it.
	r = run(t, "", "recall", p, "--json")
	if open, _ := r.js["open"].([]any); len(open) != 1 || open[0] != hold {
		t.Errorf("recall open = %v, want [%s]", r.js["open"], hold)
	}
	if r := run(t, "", "recall", p); !strings.Contains(r.stdout, "[current, held open]") {
		t.Errorf("recall text must label the held-open current:\n%s", r.stdout)
	}
	if r := run(t, "", "conflicts", p, "--json"); r.js["count"].(float64) != 0 {
		t.Errorf("a tension held open is not work: %v", r.js)
	}

	// A backdated conclusion does not become current and settles nothing.
	r = run(t, "", "synthesis", "create", "--subject", p, "--content", "chose", "--unresolved", "None identified", "--method", "positions",
		"--concludes", "true", "--input", hold+":thesis", "--timestamp", "2000-01-01T00:00:00Z", "--json")
	if r.code != 0 || settlesOf(r) != "" {
		t.Errorf("backdated conclusion: %d settles=%v %s", r.code, r.js["settles"], r.stderr)
	}

	// An unrelated reconciliation buries it but leaves it open.
	port := assert(t, "P", "port 5432")
	recon := synth(t, p, []string{hold + ":thesis", port + ":antithesis"})
	r = run(t, "", "recall", p, "--json")
	if open, _ := r.js["open"].([]any); len(open) != 1 || open[0] != hold {
		t.Errorf("after a reconciliation, open = %v, want [%s]", r.js["open"], hold)
	}
	if r := run(t, "", "recall", p); !strings.Contains(r.stdout, "[open]") {
		t.Errorf("recall text must label the buried open synthesis:\n%s", r.stdout)
	}

	// Citing past it settles nothing.
	r = run(t, "", "synthesis", "create", "--subject", p, "--content", "chose", "--unresolved", "None identified", "--method", "positions",
		"--concludes", "true", "--input", recon+":thesis", "--json")
	if r.code != 0 || settlesOf(r) != "" {
		t.Errorf("citing past an open synthesis: %d settles=%v %s", r.code, r.js["settles"], r.stderr)
	}
	past := r.js["synthesis"].(map[string]any)["id"].(string)

	// Citing it directly settles it, and the result says so.
	r = run(t, "", "synthesis", "create", "--subject", p, "--content", "chose to stay", "--unresolved", "Would change if the role changes",
		"--method", "positions", "--concludes", "true", "--input", hold+":thesis", "--input", past+":antithesis", "--json")
	if r.code != 0 || settlesOf(r) != hold {
		t.Errorf("settling write: %d settles=%v, want [%s] %s", r.code, r.js["settles"], hold, r.stderr)
	}
	if r := run(t, "", "recall", p, "--json"); len(r.js["open"].([]any)) != 0 {
		t.Errorf("after settling, open = %v", r.js["open"])
	}
}
