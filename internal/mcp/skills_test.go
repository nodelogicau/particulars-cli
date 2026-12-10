package mcp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"gopkg.in/yaml.v3"

	"github.com/nodelogicau/particulars-cli/internal/store"
)

// skillsClient connects a client that can send the extension's methods.
func skillsClient(t *testing.T, ctx context.Context, tr sdk.Transport) *sdk.ClientSession {
	t.Helper()
	c := sdk.NewClient(&sdk.Implementation{Name: "skills-test", Version: "1"}, nil)
	if err := sdk.AddSendingCustomMethod[*listSkillsParams, *listSkillsResult](c, "skills/list"); err != nil {
		t.Fatal(err)
	}
	if err := sdk.AddSendingCustomMethod[*getSkillParams, *getSkillResult](c, "skills/get"); err != nil {
		t.Fatal(err)
	}
	cs, err := c.Connect(ctx, tr, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

func inMemorySkillsClient(t *testing.T, ws *store.Workspace) *sdk.ClientSession {
	t.Helper()
	srv := New(Options{Workspace: ws, Version: "v1.2.3"})
	st, ct := sdk.NewInMemoryTransports()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = srv.Run(ctx, st) }()
	return skillsClient(t, ctx, ct)
}

func invalidParamsErr(err error) bool {
	var je *jsonrpc.Error
	return errors.As(err, &je) && je.Code == jsonrpc.CodeInvalidParams
}

// exerciseSkills runs the extension's round trip and returns the listing.
func exerciseSkills(t *testing.T, cs *sdk.ClientSession) *listSkillsResult {
	t.Helper()
	ctx := context.Background()
	caps := cs.InitializeResult().Capabilities
	if _, ok := caps.Extensions[skillsExtension]; !ok || caps.Resources == nil {
		t.Errorf("capabilities: extension %v, resources %v", caps.Extensions, caps.Resources)
	}
	lr, err := sdk.CallCustomMethod[*listSkillsParams, *listSkillsResult](ctx, cs, "skills/list", &listSkillsParams{})
	if err != nil {
		t.Fatalf("skills/list: %v", err)
	}
	if lr.ResultType != "complete" || lr.TTLMs != skillsTTLMs || lr.CacheScope != "public" || len(lr.Skills) != 2 {
		t.Fatalf("skills/list: %+v", lr)
	}
	for i, name := range []string{"particulars", "particulars-reconcile"} {
		e := lr.Skills[i]
		uri := "skill://" + name + "/SKILL.md"
		if e.URI != uri || e.Frontmatter["name"] != name || e.Frontmatter["description"] == "" || len(e.Resources) != 1 || e.Resources[0].URI != uri {
			t.Errorf("entry %d: %+v", i, e)
			continue
		}
		// The manifest describes exactly the bytes resources/read returns.
		rr, err := cs.ReadResource(ctx, &sdk.ReadResourceParams{URI: uri})
		if err != nil || len(rr.Contents) != 1 || rr.Contents[0].MIMEType != "text/markdown" {
			t.Fatalf("read %s: %v %+v", uri, err, rr)
		}
		body := []byte(rr.Contents[0].Text)
		sum := sha256.Sum256(body)
		if e.Resources[0].Digest != "sha256:"+hex.EncodeToString(sum[:]) || e.Resources[0].Size != len(body) {
			t.Errorf("%s: manifest does not match the bytes served", name)
		}
		// The frontmatter object is identical in content to the file's.
		end := strings.Index(string(body[4:]), "\n---\n")
		var fm map[string]any
		if end < 0 || yaml.Unmarshal(body[4:4+end+1], &fm) != nil || fm["name"] != name || fm["compatibility"] != e.Frontmatter["compatibility"] {
			t.Errorf("%s: frontmatter differs from the file's", name)
		}
		// skills/get returns the same entry.
		gr, err := sdk.CallCustomMethod[*getSkillParams, *getSkillResult](ctx, cs, "skills/get", &getSkillParams{URI: uri})
		if err != nil || gr.ResultType != "complete" || gr.TTLMs != skillsTTLMs || gr.Skill.Resources[0].Digest != e.Resources[0].Digest {
			t.Errorf("skills/get %s: %v %+v", uri, err, gr)
		}
	}
	if _, err := sdk.CallCustomMethod[*getSkillParams, *getSkillResult](ctx, cs, "skills/get", &getSkillParams{URI: "skill://nope/SKILL.md"}); !invalidParamsErr(err) || !strings.Contains(err.Error(), "skill://nope/SKILL.md") {
		t.Errorf("unknown skill should be -32602 naming the URI: %v", err)
	}
	if _, err := cs.ReadResource(ctx, &sdk.ReadResourceParams{URI: "skill://particulars/references/nothing.md"}); !invalidParamsErr(err) {
		t.Errorf("unknown skill file should be -32602: %v", err)
	}
	return lr
}

func TestSkillsExtension(t *testing.T) {
	ws := httpWorkspace(t, "ben")
	cs := inMemorySkillsClient(t, ws)
	if v := cs.InitializeResult().ProtocolVersion; v != "2026-07-28" {
		t.Logf("negotiated %s", v)
	}
	lr := exerciseSkills(t, cs)
	if lr.Skills[0].Frontmatter["metadata"].(map[string]any)["version"] != "1.2.3" {
		t.Errorf("version not stamped: %v", lr.Skills[0].Frontmatter["metadata"])
	}
	// Declared at server/discover too.
	dr, err := cs.Discover(context.Background(), nil)
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	if _, ok := dr.Capabilities.Extensions[skillsExtension]; !ok {
		t.Errorf("discover capabilities: %+v", dr.Capabilities.Extensions)
	}
	// Skill files are readable but not listed.
	rs, err := cs.ListResources(context.Background(), nil)
	if err != nil || len(rs.Resources) != 0 {
		t.Errorf("resources/list should stay empty: %v %+v", err, rs)
	}
	ts, err := cs.ListResourceTemplates(context.Background(), nil)
	if err != nil || len(ts.ResourceTemplates) != 0 {
		t.Errorf("resources/templates/list should stay empty: %v %+v", err, ts)
	}
}

func TestSkillsLeaveConventionsAlone(t *testing.T) {
	ws, err := store.Init(filepath.Join(t.TempDir(), "kb"), store.NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ws.Root, store.ConventionsFile), []byte("house rules"), 0o644); err != nil {
		t.Fatal(err)
	}
	cs := inMemorySkillsClient(t, ws)
	rs, err := cs.ListResources(context.Background(), nil)
	if err != nil || len(rs.Resources) != 1 || rs.Resources[0].Name != store.ConventionsFile {
		t.Fatalf("only the conventions document is listed: %v %+v", err, rs)
	}
	rr, err := cs.ReadResource(context.Background(), &sdk.ReadResourceParams{URI: rs.Resources[0].URI})
	if err != nil || rr.Contents[0].Text != "house rules" {
		t.Errorf("conventions read: %v %+v", err, rr)
	}
}

func TestServedSkillIsWrittenForMCP(t *testing.T) {
	served, err := newServedSkills("test")
	if err != nil {
		t.Fatal(err)
	}
	core := string(served[0].content)
	if strings.Contains(core, "<!-- installed by particulars") || strings.Contains(core, "Shell access required") || !strings.Contains(core, mcpCompatibility+"\n") {
		t.Error("served skill should carry the MCP compatibility line and no install marker")
	}
	mapping, cmd := strings.Index(core, "| `particulars claim assert` | `claim_assert` |"), strings.Index(core, "particulars claim assert")
	if mapping < 0 || cmd < mapping {
		t.Errorf("the claim_assert mapping should precede the first command: mapping %d, command %d", mapping, cmd)
	}
	if !strings.Contains(core, registerInSkillFile) || strings.Contains(core, registerInInstructions) {
		t.Error("the register row should point at the instructions")
	}
	for _, sk := range served {
		if !strings.HasPrefix(string(sk.content), "---\nname: "+sk.entry.Frontmatter["name"].(string)+"\n") {
			t.Errorf("%s: should start with its frontmatter", sk.entry.URI)
		}
	}
}

// The extension changes nothing for a client that never uses it: the
// instructions still carry the golden preamble (register "included below").
func TestInstructionsUnchangedBySkills(t *testing.T) {
	golden, err := os.ReadFile(filepath.Join("testdata", "preamble.golden"))
	if err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, "plain", "ben")
	if !strings.Contains(h.cs.InitializeResult().Instructions, string(golden)) {
		t.Error("instructions should carry the preamble unchanged")
	}
}

func TestSkillsOverHTTP(t *testing.T) {
	ws := httpWorkspace(t, "ben")
	_, ts := httpServer(t, ws, "")
	cs := skillsClient(t, context.Background(), &sdk.StreamableClientTransport{Endpoint: ts.URL + "/mcp"})
	t.Logf("negotiated %s over stateful HTTP", cs.InitializeResult().ProtocolVersion)
	exerciseSkills(t, cs)
}
