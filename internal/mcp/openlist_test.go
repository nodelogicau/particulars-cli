package mcp

import (
	"testing"
)

func TestOpenList(t *testing.T) {
	h := newHarness(t, "claude-code", "ben")
	if out := h.ok("open_list", map[string]any{}); out["count"].(float64) != 0 {
		t.Errorf("empty workspace: %v", out)
	}
	hold := func(label string) string {
		pid := id(h.ok("particular_define", map[string]any{"label": label}), "particular")
		a := id(h.ok("claim_assert", map[string]any{"evidential": "held", "particular_id": pid, "content": label + " wants security"}), "claim")
		b := id(h.ok("claim_assert", map[string]any{"evidential": "held", "particular_id": pid, "content": label + " wants to leave"}), "claim")
		return id(h.ok("synthesis_create", map[string]any{"particular_id": pid, "content": "both held", "unresolved": "Whether these are one want or two",
			"method": "positions", "concludes": false,
			"inputs": []map[string]any{{"id": a, "role": "thesis"}, {"id": b, "role": "antithesis"}}}), "synthesis")
	}
	first, second := hold("Project X"), hold("Project Y")

	out := h.ok("open_list", map[string]any{})
	es, _ := out["entries"].([]any)
	if out["count"].(float64) != 2 || len(es) != 2 {
		t.Fatalf("want two entries: %v", out)
	}
	if es[0].(map[string]any)["synthesis"] != first || es[1].(map[string]any)["synthesis"] != second {
		t.Errorf("want %s then %s, oldest first: %v", first, second, es)
	}
	if out := h.ok("open_list", map[string]any{"particular_id": "Project Y"}); out["count"].(float64) != 1 {
		t.Errorf("one particular: %v", out)
	}
	h.fail("open_list", map[string]any{"particular_id": "Nobody"}, "not_found")
	h.fail("open_list", map[string]any{"scope": "galactic"}, "usage")
}

func TestListingsRefuseAnInvalidScope(t *testing.T) {
	h := newHarness(t, "claude-code", "ben")
	h.fail("unresolved_list", map[string]any{"scope": "galactic"}, "usage")
	h.fail("topics_list", map[string]any{"scope": "galactic"}, "usage")
	h.ok("unresolved_list", map[string]any{"scope": "public"})
	h.ok("topics_list", map[string]any{"scope": "public"})
}
