## Why

Today an MCP client gets the particulars discipline only as one long `instructions` string: both skill bodies, the CLI→tool preamble, the register, and the conventions. Every session loads all of it, whether or not it touches knowledge. The MCP Skills extension (`io.modelcontextprotocol/skills`, SEP-2640) lets a server offer skills that a host discovers by name and description and loads only on demand. That is the same progressive disclosure the `split-reconcile-skill` change gave shell harnesses.

A spike confirmed that the pinned go-sdk (v1.9.1, and v1.7.0 before it) can serve the extension with its custom-method API, on stdio (protocol `2026-07-28`) and on our stateful HTTP transport (`2025-11-25`). The work is ours to do, and it is small.

## What Changes

- **Declare the extension.** The server declares `extensions["io.modelcontextprotocol/skills"]` with empty settings (no `directoryRead`), alongside the `resources` capability the extension requires.
- **`skills/list`** returns one entry per embedded skill (`particulars`, `particulars-reconcile`). Each entry has its `skill://<name>/SKILL.md` URI, its frontmatter, and a manifest listing the file with its `sha256:` digest and byte size. The result carries `resultType: "complete"`, `ttlMs` and `cacheScope`. Every skill fits on one page.
- **`skills/get`** returns the same entry for a known skill URI, and JSON-RPC `-32602` for an unknown one.
- **`resources/read`** on a `skill://` URI returns exactly the bytes the manifest describes. Skill files are readable but **not listed**: `resources/list` stays as it is (the conventions document, or nothing), so hosts that offer listed resources for attachment don't show the skills twice.
- **The served SKILL.md is MCP-flavoured.** It carries the skill's frontmatter, adjusted so it doesn't claim a shell is required, then the CLI→tool preamble, then the body. A host that loads a skill therefore never sees bare `particulars …` commands without the mapping to tools (the #16 failure).
- **Instructions are unchanged.** They still carry the preamble, both bodies, the register and the conventions, because no host is yet known to load skills through the extension. Dropping the bodies for clients that advertise the extension is deferred (see design, Open Questions).
- `serve --http` stays stateful. Over HTTP the extension works on `2025-11-25`.

## Capabilities

### New Capabilities
- `mcp-skills`: the MCP server's implementation of the Skills extension. Covers capability declaration, `skills/list`, `skills/get`, `skill://` resource reads, manifests and digests, the MCP-flavoured rendering of each skill, errors, and non-listing.

### Modified Capabilities
None. `mcp-server`'s instructions, prompt, tool surface and conventions resource requirements are unchanged. Skill files are deliberately kept out of `resources/list`, so its "Conventions document is a resource" scenarios still hold.

## Impact

- `internal/mcp`: a new `skills.go` with the extension types, the handlers, and a receiving-middleware branch for `skill://` reads. `New` declares the capability and registers the methods.
- `skills/`: a `RenderMCP(version)` per skill (MCP frontmatter, preamble, body). The preamble now has to be available to the skills package, or be passed in from `internal/mcp`.
- Docs: a section in `docs/mcp.md` on the Skills extension; a CHANGELOG entry.
- No new dependencies. go-sdk v1.9.1 is already pinned.
- Hosts without the extension see no difference.
