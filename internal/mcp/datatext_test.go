package mcp

import (
	"context"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// TestEveryToolSendsItsDataOnceAsText calls every registered tool
// successfully and checks that the result is exactly a summary and a JSON
// data block, with no structuredContent. A client that hands the model only
// text loses nothing (#15), and the data crosses the wire once (#54).
func TestEveryToolSendsItsDataOnceAsText(t *testing.T) {
	h := newHarness(t, "claude-ai", "ben")
	called := map[string]bool{}
	call := func(name string, args map[string]any) map[string]any {
		t.Helper()
		res, err := h.cs.CallTool(context.Background(), &sdk.CallToolParams{Name: name, Arguments: args})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if res.IsError {
			t.Fatalf("%s failed: %v", name, res.Content)
		}
		called[name] = true
		if len(res.Content) != 2 {
			t.Fatalf("%s: want a summary and a data block, got %d block(s)", name, len(res.Content))
		}
		if summary, ok := res.Content[0].(*sdk.TextContent); !ok || summary.Text == "" || strings.Contains(summary.Text, "\n") {
			t.Errorf("%s: first block is not a one-line summary: %#v", name, res.Content[0])
		}
		return resultData(t, name, res)
	}

	pid := id(call("particular_define", map[string]any{"label": "Project X"}), "particular")
	call("particular_define", map[string]any{"label": "Project Y"})
	call("particular_resolve", map[string]any{"query": "Project X"})
	a := id(call("claim_assert", map[string]any{"evidential": "observed", "particular_id": pid, "content": "Uses Postgres", "context": map[string]any{"topics": []string{"db"}}}), "claim")
	b := id(call("claim_assert", map[string]any{"evidential": "observed", "particular_id": pid, "content": "Uses MySQL"}), "claim")
	s := id(call("synthesis_create", map[string]any{"particular_id": pid, "content": "Postgres, MySQL retired", "unresolved": "None identified",
		"inputs": []map[string]any{{"id": a, "role": "thesis"}, {"id": b, "role": "antithesis"}}}), "synthesis")
	call("knowledge_recall", map[string]any{"particular_id": pid})
	call("knowledge_recall", map[string]any{"query": "Postgres"})
	call("conflict_detect", map[string]any{"particular_id": pid})
	call("lineage_trace", map[string]any{"claim_id": s})
	call("topics_list", map[string]any{})
	call("unresolved_list", map[string]any{"include_none": true})
	call("open_list", map[string]any{})
	call("claim_find", map[string]any{"query": "Postgres"})
	call("claim_show", map[string]any{"claim_id": s})
	call("claim_assert_new", map[string]any{"evidential": "observed", "particular_id": pid, "content": "Uses Postgres 16", "unless_found": "Postgres"})
	call("claim_assert_new", map[string]any{"evidential": "observed", "particular_id": pid, "content": "Runs on Kubernetes", "unless_found": "Kubernetes"})
	call("workspace_status", map[string]any{})
	call("knowledge_publish", map[string]any{"claim_ids": []string{a}, "scope": "organisation"})
	call("particular_merge", map[string]any{"uri_a": "Project X", "uri_b": "Project Y"})
	call("claim_retract", map[string]any{"claim_id": b, "reason": "MySQL was never used"})

	tools, err := h.cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range tools.Tools {
		if !called[tool.Name] {
			t.Errorf("tool %s is not exercised; add it so its text content is checked", tool.Name)
		}
	}
}

// TestErrorsKeepTheirStructuredCopy checks that an error result is unchanged
// by #54: the text line `<code>: <message>` and structuredContent
// {"error": {"code", "message"}}, with no data block.
func TestErrorsKeepTheirStructuredCopy(t *testing.T) {
	h := newHarness(t, "claude-ai", "ben")
	res, err := h.cs.CallTool(context.Background(), &sdk.CallToolParams{Name: "unresolved_list", Arguments: map[string]any{"particular_id": "Nobody"}})
	if err != nil {
		t.Fatal(err)
	}
	if !res.IsError || len(res.Content) != 1 {
		t.Fatalf("want one error text block, got isError=%v, %d block(s)", res.IsError, len(res.Content))
	}
	if text := res.Content[0].(*sdk.TextContent).Text; !strings.HasPrefix(text, "not_found: ") {
		t.Errorf("error text %q, want not_found: …", text)
	}
	if got := resultData(t, "unresolved_list", res)["error"].(map[string]any)["code"]; got != "not_found" {
		t.Errorf("structured error code %v, want not_found", got)
	}
}
