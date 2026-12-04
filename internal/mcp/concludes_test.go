package mcp

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestSynthesisCreateConcludes(t *testing.T) {
	h := newHarness(t, "claude-code", "ben")
	pid := id(h.ok("particular_define", map[string]any{"label": "P"}), "particular")
	a := id(h.ok("claim_assert", map[string]any{"evidential": "held", "particular_id": pid, "content": "wants security"}), "claim")
	b := id(h.ok("claim_assert", map[string]any{"evidential": "held", "particular_id": pid, "content": "wants to leave"}), "claim")
	args := func(extra map[string]any, inputs ...string) map[string]any {
		m := map[string]any{"particular_id": pid, "content": "both held", "unresolved": "Whether these are one want or two"}
		var ins []map[string]any
		for _, i := range inputs {
			ins = append(ins, map[string]any{"id": i, "role": "thesis"})
		}
		m["inputs"] = ins
		for k, v := range extra {
			m[k] = v
		}
		return m
	}

	dir := filepath.Join(h.ws.Root, "syntheses")
	before := objectFiles(dir)
	h.fail("synthesis_create", args(map[string]any{"method": "positions"}, a, b), "usage")
	h.fail("synthesis_create", args(map[string]any{"method": "reconciliation", "concludes": true}, a, b), "usage")
	h.fail("synthesis_create", args(map[string]any{"concludes": false}, a, b), "usage")
	if objectFiles(dir) != before {
		t.Error("a refused synthesis must write nothing")
	}

	out := h.ok("synthesis_create", args(map[string]any{"method": "positions", "concludes": false}, a, b))
	hold := id(out, "synthesis")
	if s, ok := out["settles"].([]any); !ok || len(s) != 0 {
		t.Errorf("settles must be present and empty: %v", out["settles"])
	}
	if c, ok := out["synthesis"].(map[string]any)["concludes"].(bool); !ok || c {
		t.Errorf("written synthesis must carry concludes: false: %v", out["synthesis"])
	}

	_, _, text := h.call("knowledge_recall", map[string]any{"particular_id": pid})
	if !strings.Contains(text, hold+" (held open)") {
		t.Errorf("recall summary must name the held-open current: %s", text)
	}
	rec := h.ok("knowledge_recall", map[string]any{"particular_id": pid})
	if open, _ := rec["open"].([]any); len(open) != 1 || open[0] != hold {
		t.Errorf("recall open = %v, want [%s]", rec["open"], hold)
	}

	set := h.ok("conflict_detect", map[string]any{"claim_ids": []string{hold, a}})
	if _, has := set["open"]; has {
		t.Errorf("a claim-set result carries no open: %v", set)
	}

	out = h.ok("synthesis_create", args(map[string]any{"method": "positions", "concludes": true, "content": "chose to stay", "unresolved": "Would change if the role changes"}, hold))
	if s, _ := out["settles"].([]any); len(s) != 1 || s[0] != hold {
		t.Errorf("settles = %v, want [%s]", out["settles"], hold)
	}
	_, _, text = h.call("synthesis_create", args(map[string]any{"method": "positions", "concludes": false}, a))
	if strings.Contains(text, "settles") {
		t.Errorf("a held-open write names nothing settled: %s", text)
	}
}
