## Context

The MCP server (`internal/mcp`) sends `instructions` made of five parts, in order:

1. a workspace header;
2. an MCP preamble that maps each `particulars` command to its tool;
3. every skill body from `skills.Set()`, core first;
4. the workspace register;
5. the conventions document.

The `particulars-discipline` prompt returns the same text. The only resource is the conventions document, listed when present.

The MCP Skills extension (`io.modelcontextprotocol/skills`, SEP-2640, extension status Final, spec text under `ext-skills/specification/beta/`) adds:

- `skills/list` and `skills/get`;
- skill files served through the standard `resources/read`;
- a manifest per skill with a sha256 digest and byte size for every file, computed from the bytes served;
- `resultType: "complete"`, `ttlMs` and `cacheScope` on results;
- `-32602` for an unknown skill or file;
- an optional `resources/directory/read` behind `directoryRead: true`.

Host-side rules (approval bound to the manifest, verifying the digest before use, no eager fetches) are the host's concern.

**Spec read** (task 1.1): `ext-skills` `specification/beta/skills.mdx` at `c040fe2` (2026-11-29). It confirms every field this design uses:

- `Skill.uri`, `frontmatter` and `resources` (an array of `{uri, digest, size}` or `"dynamic"`);
- `ListSkillsResult` is `PaginatedResult` + `CacheableResult` + `resultType: "complete"`;
- `GetSkillResult` is `{skill}` + `CacheableResult`, with no cursor;
- `-32602` for an unknown skill on `skills/get` and for an unserved skill file on `resources/read`;
- an empty extension object means support with no optional features;
- the `resources` capability is required.

It also says:

- `frontmatter` MUST be identical in content to the served file's frontmatter, and hosts compare it field by field;
- skills "may be read directly whether or not the server enumerates them";
- a server MAY point to skill URIs from its `instructions`.

**Spike, go-sdk v1.7.0 and v1.9.1** (throwaway module, `TestInMemory`, `TestStreamableHTTP`, `TestStatelessRaw`, `TestStatefulNewProtocol`):

- `ServerCapabilities.AddExtension` advertises the extension in both `initialize` and `server/discover`.
- `mcp.AddReceivingCustomMethod` serves `skills/list` and `skills/get`. The calls pass through receiving middleware, and registering a standard method name is refused.
- A handler's `*jsonrpc.Error{Code: -32602}` reaches the client unchanged.
- `mcp.Cacheable` (exported) supplies `ttlMs` and `cacheScope`.
- In-memory and stdio negotiate `2026-07-28`. Stateful streamable HTTP falls back to `2025-11-25` and the custom methods still work. On v1.9.1 a stateful handler answers a `2026-07-28` request with `-32022` naming the supported versions.

## Goals / Non-Goals

**Goals:**
- A skill-aware host can discover `particulars` and `particulars-reconcile`, check them against the manifest, and load either on demand.
- What it loads is the MCP-correct text: tool names, not shell commands.
- No change for hosts without the extension: the same instructions, prompt, tools, and resource listing.

**Non-Goals:**
- `resources/directory/read` (`directoryRead` stays false). Each skill is one file.
- Dropping the skill bodies from `instructions` for clients that advertise the extension (see Open Questions).
- Serving the workspace register or conventions as skills. They are per-workspace and change between sessions, and they stay in `instructions`.
- Making `serve --http` stateless.
- Use-case skills or a `curate` skill. The set is whatever `skills.Set()` holds.

## Decisions

### D1. Serve option B: an MCP-flavoured SKILL.md

The served file is, in order:

1. the skill's frontmatter, with `metadata.version` stamped and `compatibility` replaced by `Served by the particulars MCP server; use its tools. No shell is needed.`;
2. the CLI→tool preamble;
3. the skill body unchanged.

There is no install marker, because nothing is installed.

*Why:* the body is written for the CLI. Served raw (option A), a host would load `particulars claim assert --json` with no shell to run it. That is #16 again, and the preamble exists to prevent it.

*Alternative:* a `"dynamic"` manifest with the register and conventions folded in (option C). Rejected: it gives up caching and the stable-digest integrity story, and those parts already travel in `instructions`.

### D2. The preamble gets a variant for skill files

The preamble's register row says "no call needed: the register is included below". That is true in `instructions`, but not in a standalone skill file. `mcpPreamble` takes the register note as a parameter. The instructions keep today's text, so their bytes don't change. The skill files say "no call needed: the server's instructions carry it". The test that holds the preamble's tools equal to the registered tools covers both variants.

### D3. Rendering lives in `internal/mcp`

The preamble is built from `cliTools` in `internal/mcp`, and `skills` cannot import `internal/mcp`. So `internal/mcp` renders the file: the `skills` package exposes `(Skill) Frontmatter(version) []byte` (stamped, no marker), and `internal/mcp` rewrites the `compatibility` line and appends the preamble and `Body()`. Each skill is rendered once at `New` and kept as bytes, so the bytes served and the bytes hashed are the same slice.

### D4. Skill files are read, not listed

`resources/read` on a `skill://` URI is answered by a receiving middleware placed before the SDK's resource dispatch. It returns `text/markdown` contents for a known URI, and `-32602` for any other `skill://` URI. Every other URI falls through unchanged. Nothing is registered with `AddResource`, so `resources/list` keeps listing only the conventions document.

The `resources` capability is set explicitly in `ServerOptions.Capabilities`, because the SDK otherwise adds it only when a resource is registered and the extension requires it.

*Alternative:* `AddResource` per skill. Rejected:
- it changes the `mcp-server` scenarios ("exactly one resource", "listing is empty");
- Claude Desktop offers listed resources for attachment, which would show the skills alongside instructions that already carry them.

*Alternative:* a resource template `skill://{name}/SKILL.md`. Rejected: templates appear in `resources/templates/list`, which has the same problem.

The SDK's default capabilities, which apply when none are supplied, declare `logging`. Supplying capabilities drops that default, and the server does not restore it: it never sends MCP log messages, and `logging` is deprecated as of `2026-07-28` (SEP-2577). This is the one change a client without the extension can observe: `capabilities.logging` is gone, and `resources` is now always present.

### D5. Results and caching

`skills/list` puts every skill on one page and never returns `nextCursor`. Each entry is atomic. A `cursor` param is accepted and ignored, because there is only one page.

`frontmatter` is the frontmatter parsed with the YAML library the workspace code already uses, into `map[string]any` (it nests `metadata`), with fields kept as written. The stamped `version` is part of it.

`ttlMs: 3600000` and `cacheScope: "public"`: the content depends only on the binary, never on the workspace or the client. The digest, not the TTL, is what tells a host the content changed after an upgrade.

URIs are `skill://<name>/SKILL.md`. The last path segment before `SKILL.md` equals `name`, as the extension requires.

### D6. Instructions unchanged for now

No host is yet known to load skills through the extension. Removing the bodies from `instructions` now would weaken every current client in exchange for nothing. A skill-aware host therefore sees the bodies twice for the moment.

## Risks / Trade-offs

- [The full spec text was never read. Only the overview was, and the beta-path file was not fetched] → Task 1 reads `specification/beta/skills.mdx` and reconciles field names, error codes and `_meta` rules before any code is written. Any mismatch updates this design first.
- [A skill-aware host loads a body that `instructions` already carry] → Accepted for now (D6). This is the open question below.
- [The middleware intercept bypasses the SDK's resource machinery: no `resources/updated` notifications, and no listing] → Skill content cannot change within a process, so there is nothing to notify.
- [`serve --http` is stateful, so the extension runs on `2025-11-25` there] → The custom methods work on `2025-11-25` (spike). Stateless HTTP is a separate decision because the session-scoped provenance handshake depends on state.
- [The spec is written against base revision `2026-07-28`, but `serve --http` negotiates `2025-11-25`] → The custom methods work there (spike), and a client that sends `skills/list` on an older session gets a correct answer. Strict hosts may only use the extension on `2026-07-28`, which stdio provides.
- [The extension spec changes under its beta path] → The implementation sits in one file, and the spec delta names every field, so a revision is a contained change.

## Migration Plan

This is additive. No client sees a difference unless it sends `skills/list`, `skills/get`, or a `skill://` read. Rollback is a revert.

## Host support (task 6.3, 2026-12-10)

Claude Code 2.1.341 was run headless with this server as its only MCP server and its traffic logged. It negotiates `2026-07-28` and sends `server/discover`, `subscriptions/listen`, `prompts/list`, `resources/list` and `tools/list`. It never sends `skills/list`, and no MCP-served skill appears among its skills. Claude Desktop could not be checked headlessly. So no host known to us loads skills through the extension yet, which is what D6 assumed: the instructions keep both bodies.

## Open Questions

- When a client advertises `io.modelcontextprotocol/skills` in its capabilities, should `initialize` instructions drop the skill bodies and keep the header, preamble pointer, register and conventions? That needs per-session instructions, through middleware on `initialize` or `server/discover`. Revisit once a real host supports the extension. The spec's "Pointer from Server Instructions" (a server MAY name skill URIs in `instructions`) offers a lighter step: replace the bodies with the two `skill://` URIs for such clients, and the host confirms them with `skills/get`.
- Should `particulars-discipline` also become skill-aware, or stay the whole-text prompt for hosts that surface prompts?
