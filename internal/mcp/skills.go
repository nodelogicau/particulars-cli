package mcp

// The MCP Skills extension (io.modelcontextprotocol/skills, SEP-2640): the
// embedded skill set served as skills a host discovers with skills/list and
// skills/get and loads on demand through resources/read. Each skill is one
// file, rendered once at startup for MCP — the CLI→tool preamble before the
// body — so the bytes served are the bytes the manifest's digest covers.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"gopkg.in/yaml.v3"

	skill "github.com/nodelogicau/particulars-cli/skills"
)

const (
	skillsExtension = "io.modelcontextprotocol/skills"
	skillScheme     = "skill://"
	// The content depends only on the binary, never on the workspace or the
	// client; the digest, not the TTL, tells a host it changed.
	skillsTTLMs      = 3600000
	skillsCacheScope = "public"
	mcpCompatibility = "compatibility: Served by the particulars MCP server; use its tools. No shell is needed."
)

var compatLine = regexp.MustCompile(`(?m)^compatibility: .*$`)

type skillResource struct {
	URI    string `json:"uri"`
	Digest string `json:"digest"`
	Size   int    `json:"size"`
}

type skillEntry struct {
	URI         string          `json:"uri"`
	Frontmatter map[string]any  `json:"frontmatter"`
	Resources   []skillResource `json:"resources"`
}

type listSkillsParams struct {
	sdk.ParamsBase
	Cursor string `json:"cursor,omitempty"`
}

type listSkillsResult struct {
	sdk.ResultBase
	sdk.Cacheable
	ResultType string       `json:"resultType"`
	Skills     []skillEntry `json:"skills"`
}

type getSkillParams struct {
	sdk.ParamsBase
	URI string `json:"uri"`
}

type getSkillResult struct {
	sdk.ResultBase
	sdk.Cacheable
	ResultType string     `json:"resultType"`
	Skill      skillEntry `json:"skill"`
}

// servedSkill is one skill as served: its entry and the exact bytes behind it.
type servedSkill struct {
	entry   skillEntry
	content []byte
}

// renderSkill returns the SKILL.md served over MCP: the frontmatter with the
// version stamped and compatibility saying no shell is needed, then the
// preamble (its register row pointing at the instructions), then the body.
func renderSkill(sk *skill.Skill, version string) []byte {
	var b bytes.Buffer
	b.Write(compatLine.ReplaceAll(sk.Frontmatter(version), []byte(mcpCompatibility)))
	b.WriteString("\n")
	b.WriteString(mcpPreamble(registerInSkillFile))
	b.Write(bytes.TrimLeft(sk.Body(), "\n"))
	return b.Bytes()
}

// newServedSkills renders every skill of the set and builds its entry. The
// frontmatter object is parsed from the rendered bytes, so it is identical
// in content to what resources/read returns, as the extension requires.
func newServedSkills(version string) ([]*servedSkill, error) {
	var out []*servedSkill
	for _, sk := range skill.Set() {
		content := renderSkill(sk, version)
		fm := map[string]any{}
		head := bytes.TrimSuffix(bytes.TrimPrefix(sk.Frontmatter(version), []byte("---\n")), []byte("---\n"))
		if err := yaml.Unmarshal(compatLine.ReplaceAll(head, []byte(mcpCompatibility)), &fm); err != nil {
			return nil, fmt.Errorf("skill %s: frontmatter: %w", sk.Name, err)
		}
		if fm["name"] != sk.Name {
			return nil, fmt.Errorf("skill %s: frontmatter name %v differs from the skill's name", sk.Name, fm["name"])
		}
		sum := sha256.Sum256(content)
		uri := skillScheme + sk.Name + "/SKILL.md"
		out = append(out, &servedSkill{
			entry: skillEntry{
				URI:         uri,
				Frontmatter: fm,
				Resources:   []skillResource{{URI: uri, Digest: "sha256:" + hex.EncodeToString(sum[:]), Size: len(content)}},
			},
			content: content,
		})
	}
	return out, nil
}

func (s *Server) skillAt(uri string) *servedSkill {
	for _, sk := range s.skills {
		if sk.entry.URI == uri {
			return sk
		}
	}
	return nil
}

func skillsCacheable() sdk.Cacheable {
	return sdk.Cacheable{TTLMs: skillsTTLMs, CacheScope: skillsCacheScope}
}

func invalidParams(format string, args ...any) error {
	return &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: fmt.Sprintf(format, args...)}
}

// skillsCapabilities is what the server declares: the extension with no
// optional features, and the resources capability it requires, in the shape
// the SDK would give a listed resource. Supplying capabilities replaces the
// SDK's default, which declared logging; the server never sends log
// messages, and logging is deprecated as of 2026-07-28 (SEP-2577), so it is
// no longer declared.
func skillsCapabilities() *sdk.ServerCapabilities {
	caps := &sdk.ServerCapabilities{
		Resources: &sdk.ResourceCapabilities{ListChanged: true},
	}
	caps.AddExtension(skillsExtension, map[string]any{})
	return caps
}

// registerSkills serves skills/list, skills/get, and resources/read of
// skill:// URIs. Skill files are answered by middleware rather than
// registered as resources, so they stay out of resources/list.
func (s *Server) registerSkills() error {
	if err := sdk.AddReceivingCustomMethod(s.srv, "skills/list", func(ctx context.Context, ss *sdk.ServerSession, p *listSkillsParams) (*listSkillsResult, error) {
		res := &listSkillsResult{Cacheable: skillsCacheable(), ResultType: "complete", Skills: []skillEntry{}}
		for _, sk := range s.skills {
			res.Skills = append(res.Skills, sk.entry)
		}
		return res, nil
	}); err != nil {
		return err
	}
	if err := sdk.AddReceivingCustomMethod(s.srv, "skills/get", func(ctx context.Context, ss *sdk.ServerSession, p *getSkillParams) (*getSkillResult, error) {
		sk := s.skillAt(p.URI)
		if sk == nil {
			return nil, invalidParams("No skill is served at %s", p.URI)
		}
		return &getSkillResult{Cacheable: skillsCacheable(), ResultType: "complete", Skill: sk.entry}, nil
	}); err != nil {
		return err
	}
	s.srv.AddReceivingMiddleware(s.readSkillFiles)
	return nil
}

func (s *Server) readSkillFiles(next sdk.MethodHandler) sdk.MethodHandler {
	return func(ctx context.Context, method string, req sdk.Request) (sdk.Result, error) {
		r, ok := req.(*sdk.ReadResourceRequest)
		if method != "resources/read" || !ok || r.Params == nil || !strings.HasPrefix(r.Params.URI, skillScheme) {
			return next(ctx, method, req)
		}
		sk := s.skillAt(r.Params.URI)
		if sk == nil {
			return nil, invalidParams("No skill file is served at %s", r.Params.URI)
		}
		return &sdk.ReadResourceResult{
			Cacheable: skillsCacheable(),
			Contents:  []*sdk.ResourceContents{{URI: sk.entry.URI, MIMEType: "text/markdown", Text: string(sk.content)}},
		}, nil
	}
}
