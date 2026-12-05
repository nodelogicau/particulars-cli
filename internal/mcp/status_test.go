package mcp

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"reflect"
	"testing"

	"github.com/nodelogicau/particulars-cli/internal/query"
)

func TestWorkspaceStatusCompact(t *testing.T) {
	h := newHarness(t, "claude-code", "ben")
	for i := 0; i < 12; i++ {
		pid := id(h.ok("particular_define", map[string]any{"label": fmt.Sprintf("P%02d", i)}), "particular")
		for j := 0; j <= i%3+1; j++ {
			h.ok("claim_assert", map[string]any{"evidential": "observed", "particular_id": pid, "content": fmt.Sprintf("fact %d", j)})
		}
	}

	st := h.ok("workspace_status", map[string]any{})
	c := st["conflicts"].(map[string]any)
	top := c["top"].([]any)
	if c["particulars"] != float64(12) || len(top) != 10 || c["omitted"] != float64(2) || c["stale"] != float64(0) {
		t.Fatalf("compact conflicts: %v", c)
	}
	total := 0.0
	g, err := h.ws.Load()
	if err != nil {
		t.Fatal(err)
	}
	reports := query.Conflicts(g, "")
	for i, r := range reports {
		total += float64(len(r.Unsynthesised))
		if i < 10 {
			e := top[i].(map[string]any)
			if e["particular"] != r.Particular || e["unsynthesised"] != float64(len(r.Unsynthesised)) || e["priority"] != float64(r.Priority) {
				t.Errorf("top[%d] = %v; want %s in priority order with counts", i, e, r.Particular)
			}
			if _, ok := e["current"]; ok {
				t.Errorf("top[%d] has no current synthesis but carries one: %v", i, e)
			}
		}
	}
	if c["unsynthesised"] != total {
		t.Errorf("unsynthesised total %v; want %v", c["unsynthesised"], total)
	}

	full := h.ok("workspace_status", map[string]any{"detail": true})
	want, _ := json.Marshal(reports)
	var wantJS any
	_ = json.Unmarshal(want, &wantJS)
	if !reflect.DeepEqual(full["conflicts"], wantJS) {
		t.Errorf("detail conflicts differ from the full reports:\n%v\n%v", full["conflicts"], wantJS)
	}
}

func TestWorkspaceStatusGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	h := newHarness(t, "claude-code", "ben")
	git := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", h.ws.Root}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q")
	git("add", "-A")
	git("-c", "user.name=t", "-c", "user.email=t@example.invalid", "commit", "-qm", "init")
	h.ok("particular_define", map[string]any{"label": "P"})
	h.ok("claim_assert", map[string]any{"evidential": "observed", "particular_id": "P", "content": "fact"})

	st := h.ok("workspace_status", map[string]any{})
	full := h.ok("workspace_status", map[string]any{"detail": true})
	paths := full["git"].(map[string]any)["uncommitted"].([]any)
	if len(paths) < 2 || st["git"].(map[string]any)["uncommitted"] != float64(len(paths)) {
		t.Fatalf("compact uncommitted %v; detail paths %v", st["git"], paths)
	}
	if st["validate"].(map[string]any)["errors"] != float64(0) {
		t.Errorf("validate: %v", st["validate"])
	}
}
