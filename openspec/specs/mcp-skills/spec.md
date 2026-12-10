# mcp-skills Specification

## Purpose
The MCP server's implementation of the Skills extension (`io.modelcontextprotocol/skills`, SEP-2640): the embedded skill set served as skills a host discovers with `skills/list` and `skills/get` and loads on demand with `resources/read` of `skill://<name>/SKILL.md`. It covers the capability declaration, manifests whose digests cover the exact bytes served, the MCP version of each skill (frontmatter, command-to-tool preamble, body), `-32602` errors, and skill files that are readable but not listed.
## Requirements
### Requirement: The server declares the Skills extension
The MCP server SHALL declare `capabilities.extensions["io.modelcontextprotocol/skills"]` as an empty object (no `directoryRead`) and SHALL declare the `resources` capability, in both the `initialize` result and the `server/discover` result. The declaration SHALL NOT depend on whether the workspace has a conventions document.

#### Scenario: Declared at initialize
- **WHEN** a client initialises against a workspace with no conventions document
- **THEN** the result's capabilities contain `extensions["io.modelcontextprotocol/skills"]` and `resources`

#### Scenario: Declared at discover
- **WHEN** a client sends `server/discover` with protocol `2026-07-28`
- **THEN** the result's capabilities contain `extensions["io.modelcontextprotocol/skills"]`

### Requirement: Skills are listed with manifests
`skills/list` SHALL return, in a result with `resultType: "complete"`, `ttlMs: 3600000` and `cacheScope: "public"`, one entry per skill in the embedded set and in set order. Each entry SHALL have:
- `uri`: `skill://<name>/SKILL.md`, where `<name>` equals the skill's frontmatter `name`;
- `frontmatter`: the served file's YAML frontmatter as an object, nested fields included;
- `resources`: a manifest listing exactly one file, the skill's own URI, with `digest` equal to `sha256:` followed by the lowercase hex SHA-256 of the bytes `resources/read` returns for it, and `size` equal to their length in bytes.

Every skill SHALL fit on one page: the result SHALL NOT carry `nextCursor`. A `cursor` parameter SHALL be accepted and SHALL NOT change the result.

#### Scenario: Both skills listed
- **WHEN** a client sends `skills/list`
- **THEN** the result lists `skill://particulars/SKILL.md` then `skill://particulars-reconcile/SKILL.md`, each with `frontmatter.name` equal to its name, and no `nextCursor`

#### Scenario: Manifest matches the bytes served
- **WHEN** a client reads each listed file with `resources/read`
- **THEN** the SHA-256 and byte length of the returned text equal that entry's `digest` and `size`

### Requirement: A skill is fetched by URI
`skills/get` with `{"uri": <uri>}` SHALL return `{"skill": <entry>}` with the same entry `skills/list` gives for that URI, together with `resultType`, `ttlMs` and `cacheScope` as for `skills/list`. For a URI that names no served skill it SHALL return JSON-RPC error `-32602` with a message naming the URI.

#### Scenario: Known skill
- **WHEN** a client sends `skills/get` for `skill://particulars-reconcile/SKILL.md`
- **THEN** `skill` equals the reconcile entry from `skills/list`

#### Scenario: Unknown skill
- **WHEN** a client sends `skills/get` for `skill://nope/SKILL.md`
- **THEN** the response is a JSON-RPC error with code `-32602`

### Requirement: Skill files are readable but not listed
`resources/read` on a `skill://` URI that a manifest names SHALL return one `text/markdown` content item whose text is the served file. `resources/read` on any other `skill://` URI SHALL return JSON-RPC error `-32602` with a message naming the URI. Skill files SHALL NOT appear in `resources/list` or `resources/templates/list`. Reads of URIs with any other scheme SHALL behave as before.

#### Scenario: Read a skill
- **WHEN** a client reads `skill://particulars/SKILL.md`
- **THEN** the content's MIME type is `text/markdown` and its text begins with `---` and contains `name: particulars`

#### Scenario: Unknown skill file
- **WHEN** a client reads `skill://particulars/references/nothing.md`
- **THEN** the response is a JSON-RPC error with code `-32602`

#### Scenario: Listing unchanged
- **WHEN** the workspace has no conventions document and a client lists resources
- **THEN** the listing is empty, although `skills/list` returns two skills

#### Scenario: Conventions still readable
- **WHEN** the root holds `dkf.md` and a client reads its `file://` resource
- **THEN** the content equals the file's bytes, as before

### Requirement: The served skill is written for MCP
Each served SKILL.md SHALL consist of the skill's frontmatter, then the MCP preamble, then the skill's body. In the frontmatter, `metadata.version` SHALL be stamped with the binary version, and `compatibility` SHALL state that the skill is served by the particulars MCP server and needs no shell. The file SHALL carry no install marker. The preamble SHALL be the one the instructions carry, except that its register row SHALL say the server's instructions carry the register instead of saying it is included below. Every tool the preamble names SHALL be registered.

#### Scenario: No shell claimed
- **WHEN** the served `particulars` skill is read
- **THEN** its frontmatter does not say a shell is required, and it contains no `<!-- installed by particulars` marker

#### Scenario: Tools before commands
- **WHEN** the served `particulars` skill is read
- **THEN** a mapping naming `claim_assert` for `claim assert` appears before the body's first `particulars claim assert`

#### Scenario: Register row points at instructions
- **WHEN** the served `particulars` skill is read
- **THEN** the preamble says the server's instructions carry the register, and does not say it is included below

### Requirement: Clients without the extension see no change
A client that never sends `skills/list`, `skills/get`, or a `skill://` read SHALL receive the same instructions, prompt, tools, and resource listing as a server without this capability. Its capabilities differ only in the extension's declaration, in `resources` being declared even when nothing is listed, and in `logging` no longer being declared, because the server sends no log messages and the feature is deprecated.

#### Scenario: Instructions unchanged
- **WHEN** a client initialises
- **THEN** `instructions` still carries the preamble saying the register is included below, followed by both skill bodies, the register, and any conventions document

