## 1. Confirm the spec text

- [x] 1.1 Read the full extension spec (`modelcontextprotocol/ext-skills`, `specification/beta/skills.mdx`, at the commit current when implementing). Check against this change:
  - every field name (`uri`, `frontmatter`, `resources`, `digest`, `size`, `resultType`, `ttlMs`, `cacheScope`, `nextCursor`);
  - the `skills/get` result shape;
  - the error codes;
  - the `_meta` requirements;
  - whether an empty extension object is the right declaration.

  Fix any mismatch in `design.md` and `specs/mcp-skills/spec.md` before writing code.

## 2. Rendering

- [x] 2.1 `skills`: add `(Skill) Frontmatter(version) []byte`, which returns the stamped frontmatter block with no marker. Unit-test it on both skills.
- [x] 2.2 `internal/mcp`: make `mcpPreamble(registerNote string)`.
  - The instructions keep today's note, so their bytes are unchanged. Assert this against a golden copy taken before the change.
  - Skill files get "no call needed: the server's instructions carry it".
- [x] 2.3 `internal/mcp`: `renderSkill(sk)` produces the frontmatter with `compatibility` rewritten, then the preamble, then `Body()`. Render each skill once in `New` and keep the bytes, the parsed frontmatter (`yaml.v3` into `map[string]any`) and the digest.

## 3. Extension endpoints

- [x] 3.1 Declare `extensions["io.modelcontextprotocol/skills"]: {}` and `resources` in `ServerOptions.Capabilities`.
- [x] 3.2 Register `skills/list` and `skills/get` with `sdk.AddReceivingCustomMethod`. Results embed `sdk.Cacheable` (`ttlMs: 3600000`, `cacheScope: "public"`) and carry `resultType: "complete"`. An unknown URI returns `*jsonrpc.Error{Code: -32602}`.
- [x] 3.3 Add receiving middleware so that `resources/read` with a `skill://` URI returns the stored bytes as `text/markdown`, or `-32602` when the URI names no served skill. Any other URI falls through.

## 4. Tests

- [x] 4.1 In-memory client (negotiates `2026-07-28`):
  - capability declared at `initialize` and at `server/discover`;
  - `skills/list` order, entries and no `nextCursor`;
  - `skills/get` for a known URI and an unknown one (`-32602`);
  - reading each skill matches its digest and size;
  - reading an unknown `skill://` URI gives `-32602`.
- [x] 4.2 The `resources/list` listing is unchanged, both with and without `dkf.md`. The existing `TestConventionsResource` passes untouched.
- [x] 4.3 Content of the served skills:
  - frontmatter has `name` and the stamped version, and the shell-free `compatibility`;
  - no install marker;
  - the `claim_assert` mapping comes before the first `particulars claim assert`;
  - the register row points at the instructions;
  - the preamble/tool equality test runs over both preamble variants.
- [x] 4.4 Streamable HTTP (stateful, `2025-11-25`): `skills/list`, `skills/get` and a `skill://` read succeed. `instructions` are byte-identical to before (golden copy from 2.2).

## 5. Docs

- [x] 5.1 Add a "Skills extension" section to `docs/mcp.md`:
  - what is served;
  - why skill files are not listed;
  - that instructions still carry the bodies for now;
  - HTTP runs on `2025-11-25`.
- [x] 5.2 Add a CHANGELOG entry under Unreleased.

## 6. Verify

- [x] 6.1 Run `go test ./...`, `golangci-lint run ./...`, `gofmt -l .` and `openspec validate serve-skills-over-mcp`.
- [x] 6.2 Run `particulars serve --mcp` over stdio with a raw JSON-RPC client script: initialize at `2026-07-28` with the full `_meta`, then `skills/list`, `skills/get`, and `resources/read`. Record the responses.
- [x] 6.3 Check whether any available host (Claude Desktop, Claude Code) loads skills through the extension yet. Record the result, because it decides the open question on dropping bodies from `instructions`.
