package mcp

import (
	"strings"
	"testing"

	"github.com/nodelogicau/particulars-cli/internal/dkf"
)

func TestClaimShow(t *testing.T) {
	h := newHarness(t, "claude-code", "ben")
	pid := id(h.ok("particular_define", map[string]any{"label": "Project X"}), "particular")
	c := id(h.ok("claim_assert", map[string]any{"evidential": "observed", "particular_id": pid, "content": "uses MySQL"}), "claim")
	if out := h.ok("claim_show", map[string]any{"claim_id": c}); out["content"] != "uses MySQL" || out["retracted"] != false || out["retraction"] != nil {
		t.Errorf("live claim: %v", out)
	}
	h.ok("claim_retract", map[string]any{"claim_id": c, "reason": "MySQL was never used"})
	r, _ := h.ok("claim_show", map[string]any{"claim_id": c})["retraction"].(map[string]any)
	if r["reason"] != "MySQL was never used" || r["source"].(map[string]any)["author"] != "ben" {
		t.Errorf("retraction: %v", r)
	}

	h.fail("claim_show", map[string]any{"claim_id": dkf.NewID(dkf.TypeClaim)}, "not_found")
	h.fail("claim_show", map[string]any{"claim_id": "nonsense"}, "usage")
	if msg := h.fail("claim_show", map[string]any{"claim_id": pid}, "usage"); !strings.Contains(msg, "particular resolve") {
		t.Errorf("a particular's id: %s", msg)
	}
}
