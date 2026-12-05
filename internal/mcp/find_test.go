package mcp

import (
	"testing"
)

func TestClaimFind(t *testing.T) {
	h := newHarness(t, "claude-code", "ben")
	pid := id(h.ok("particular_define", map[string]any{"label": "Project X"}), "particular")
	h.ok("claim_assert", map[string]any{"evidential": "observed", "particular_id": pid, "content": "costs are high"})
	l := id(h.ok("claim_assert", map[string]any{"evidential": "observed", "particular_id": pid, "content": "p95 latency is 2s"}), "claim")
	h.ok("claim_assert", map[string]any{"evidential": "observed", "particular_id": pid, "content": "latency budget is 1s"})

	out := h.ok("claim_find", map[string]any{"query": "p95 latency", "limit": 1})
	es := out["entries"].([]any)
	if len(es) != 1 || out["omitted"].(float64) != 1 {
		t.Fatalf("want one entry and one omitted: %v", out)
	}
	e := es[0].(map[string]any)
	if e["id"] != l || e["label"] != "Project X" || e["excerpt"] != "p95 latency is 2s" {
		t.Errorf("entry: %v", e)
	}
	if _, ok := e["content"]; ok {
		t.Errorf("entry carries content: %v", e)
	}
	if out := h.ok("claim_find", map[string]any{"query": "Project X"}); len(out["particulars"].([]any)) != 1 {
		t.Errorf("named particular: %v", out)
	}
	h.fail("claim_find", map[string]any{"query": ""}, "usage")
	h.fail("claim_find", map[string]any{"query": "latency", "limit": 0}, "usage")
	h.fail("claim_find", map[string]any{"query": "latency", "particular_id": "Nobody"}, "not_found")
}
