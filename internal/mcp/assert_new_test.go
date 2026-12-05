package mcp

import (
	"strings"
	"testing"
)

func TestClaimAssertNew(t *testing.T) {
	h := newHarness(t, "claude-code", "ben")
	pid := id(h.ok("particular_define", map[string]any{"label": "Project X"}), "particular")
	args := func(content string) map[string]any {
		return map[string]any{"evidential": "observed", "particular_id": pid, "content": content, "unless_found": "bridge latency", "topics": []any{"perf"}}
	}

	// Nothing recorded: written exactly as claim_assert writes it, plus asserted.
	out := h.ok("claim_assert_new", args("each call through the bridge adds 1-3 s of latency"))
	if out["asserted"] != true || out["path"] == nil {
		t.Fatalf("written: %v", out)
	}
	written := id(out, "claim")
	c := out["claim"].(map[string]any)
	if c["source"].(map[string]any)["harness"] != "claude-code" || c["context"].(map[string]any)["topics"].([]any)[0] != "perf" {
		t.Errorf("written as claim_assert writes it: %v", c)
	}

	// Recorded: nothing written, not an error.
	res, isErr, text := h.call("claim_assert_new", args("the bridge slows every call; latency rises"))
	if isErr || res["asserted"] != false || res["claim"] != nil {
		t.Fatalf("recorded: err=%v %v", isErr, res)
	}
	if !strings.HasPrefix(text, "Not asserted: 1 entry about Project X already contains") {
		t.Errorf("text: %q", text)
	}
	found := res["found"].(map[string]any)
	if es := found["entries"].([]any); len(es) != 1 || es[0].(map[string]any)["id"] != written || found["count"] != float64(1) {
		t.Errorf("found: %v", found)
	}
	if f := h.ok("claim_find", map[string]any{"query": "bridge latency", "limit": 10}); f["count"] != float64(1) {
		t.Fatalf("a claim was written: %v", f)
	}

	// Refusals carry the CLI's codes, input checks first.
	// unless_found is required in the schema, so the SDK refuses its absence.
	if _, isErr, text := h.call("claim_assert_new", map[string]any{"evidential": "observed", "particular_id": pid, "content": "x"}); !isErr || !strings.Contains(text, "unless_found") {
		t.Errorf("missing unless_found: %v %s", isErr, text)
	}
	h.fail("claim_assert_new", map[string]any{"evidential": "observed", "particular_id": pid, "content": "x", "unless_found": " "}, "usage")
	h.fail("claim_assert_new", map[string]any{"evidential": "maybe", "particular_id": pid, "content": "bridge latency", "unless_found": "bridge latency"}, "usage")
	h.fail("claim_assert_new", map[string]any{"evidential": "observed", "particular_id": "Nobody", "content": "x", "unless_found": "bridge latency"}, "not_found")

	// claim_assert is unchanged: it writes despite a match and carries no asserted.
	if out := h.ok("claim_assert", map[string]any{"evidential": "observed", "particular_id": pid, "content": "bridge latency again"}); out["asserted"] != nil {
		t.Errorf("claim_assert: %v", out)
	}
}
