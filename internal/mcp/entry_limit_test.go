package mcp

import "testing"

func TestRecallEntryLimit(t *testing.T) {
	h := newHarness(t, "claude-code", "ben")
	pid := id(h.ok("particular_define", map[string]any{"label": "Project X"}), "particular")
	a := id(h.ok("claim_assert", map[string]any{"evidential": "observed", "particular_id": pid, "content": "Uses Postgres"}), "claim")
	sid := id(h.ok("synthesis_create", map[string]any{"particular_id": pid, "content": "Postgres", "unresolved": "None identified",
		"inputs": []map[string]any{{"id": a, "role": "thesis"}}}), "synthesis")
	h.ok("claim_assert", map[string]any{"evidential": "observed", "particular_id": pid, "content": "Moving to MySQL"})

	rc := h.ok("knowledge_recall", map[string]any{"particular_id": "Project X", "entry_limit": 1})
	es := rc["entries"].([]any)
	if len(es) != 1 || es[0].(map[string]any)["id"] != sid || rc["omitted"] != float64(2) {
		t.Fatalf("want only current and 2 omitted: %v", rc)
	}
	if rc := h.ok("knowledge_recall", map[string]any{"particular_id": "Project X"}); rc["omitted"] != nil {
		t.Errorf("omitted without a cap: %v", rc["omitted"])
	}
	q := h.ok("knowledge_recall", map[string]any{"query": "MySQL", "entry_limit": 1})
	if ps := q["particulars"].([]any); len(ps) != 1 || ps[0].(map[string]any)["omitted"] != float64(2) {
		t.Errorf("per-particular omitted by query: %v", q)
	}
	h.fail("knowledge_recall", map[string]any{"particular_id": "Project X", "entry_limit": 0}, "usage")
	h.fail("knowledge_recall", map[string]any{"topics": []string{"db"}, "entry_limit": 5}, "usage")
	h.fail("knowledge_recall", map[string]any{"particular_id": "Project X", "limit": 3, "entry_limit": 5}, "usage")
}
