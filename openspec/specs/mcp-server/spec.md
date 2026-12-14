# MCP Server

## Purpose

The Model Context Protocol front-end, over stdio or Streamable HTTP: one server bound to one workspace, the DKF specification's tool surface plus labelled extensions (`topics_list`, `workspace_status`, `unresolved_list`, `open_list`, `claim_find`, `claim_assert_new`), results identical to the CLI's `--json`, error mapping, provenance defaulted from the client handshake, instructions and prompt delivery, and write serialisation.
## Requirements
### Requirement: MCP server bound to one workspace
`particulars serve [--mcp] [--api] [--workspace <dir>] [--author] [--harness] [--model] [--http <addr>] [--http-token-file <path>]` SHALL run a server bound at startup to exactly one workspace, resolved as every verb resolves it: the flag, then `DKF_WORKSPACE`, then `dkf.yaml`/`.dkf` discovery from the working directory. With `--mcp` it SHALL speak the Model Context Protocol. With `--api` it SHALL serve the REST views that `rest-api` defines. Without `--http`, the server SHALL speak MCP over stdio, and SHALL write nothing to stdout except JSON-RPC. With `--http` it SHALL serve whichever of MCP and the REST views were requested on the one listener, as *HTTP transport* requires, and SHALL write nothing to stdout. Without a workspace it SHALL exit with code 5 and a message on stderr, before speaking any transport.

The following SHALL be usage errors:

- `serve` with neither `--mcp` nor `--api`;
- `--api` without `--http`;
- `--http-token-file` without `--http`.

#### Scenario: Started in a project
- **WHEN** `particulars serve --mcp` is started in a directory whose ancestor has a `.dkf` pointing at a valid workspace
- **THEN** the server initialises over stdio and every tool operates on that workspace

#### Scenario: No workspace
- **WHEN** `particulars serve --mcp` is started with no resolvable workspace
- **THEN** the process exits with code 5 and stdout is empty

#### Scenario: No workspace over HTTP
- **WHEN** `particulars serve --mcp --http 127.0.0.1:8080` is started with no resolvable workspace
- **THEN** the process exits with code 5 without listening

#### Scenario: Neither protocol
- **WHEN** `particulars serve --http 127.0.0.1:8080` is started
- **THEN** it exits 2 with a message saying `serve` needs `--mcp` or `--api`

#### Scenario: Both on one listener
- **WHEN** `particulars serve --mcp --api --http 127.0.0.1:8080` is started
- **THEN** `/mcp` serves MCP and `/api/v1/` serves the REST views, over the one workspace

### Requirement: Spec tool surface
The server SHALL expose tools named exactly `particular_define`, `particular_resolve`, `particular_merge`, `claim_assert`, `claim_retract`, `synthesis_create`, `knowledge_recall`, `conflict_detect`, `lineage_trace`, and `knowledge_publish`, with the parameter names given in the DKF specification (`synthesis_create` additionally takes `particular_id`; `knowledge_publish` takes `claim_ids`, `scope`, `source`, and optional `reason`). `claim_assert` SHALL take a required `evidential` of `observed`, `inferred`, or `held`, with no default, refusing `confidence` together with `held`; it SHALL accept `source.document` as either a string or a mapping of `ref`, `author`, `hash`, and `quote`, accepting `uri` as a legacy alias for `ref` and refusing a mapping carrying both. Every tool taking `source` SHALL publish an input schema in which `source.document` is stated as either a string or an object with the properties `ref`, `uri`, `author`, `hash`, and `quote`. Every tool taking `source` SHALL accept `source.quote` and `source.hash` as shorthand for the document's `quote` and `hash`, and `source.document_author` (or `source.document-author`) as shorthand for the document's `author`: the shorthand fills that field of the per-call document, a string document becoming its `ref`, and the written object SHALL be identical to one sent with the field nested, a shorthand author resolving as `document.author` does. A shorthand field without a per-call `source.document`, or set both as shorthand and inside the document with a different value, SHALL be a usage error that names where the field belongs; the same value given both ways SHALL be accepted and written once. `claim_assert` and `synthesis_create` SHALL accept the same top-level shorthand. Top-level `scope` and `topics` are shorthand for `context.scope` and `context.topics`: when both scopes are given `context.scope` SHALL win, and when both topic lists are given the written topics SHALL be their union, `context.topics` first, without duplicates. Top-level `document`, `quote`, `hash`, `document_author` (or `document-author`), `harness`, and `model` are shorthand for the same fields of `source`, folded into `source` before provenance resolves so that every rule above applies to them unchanged; a field given both at the top level and in `source` with a different value SHALL be a usage error, and the same value given both ways SHALL be accepted. A document given both at the top level and in `source` SHALL be merged field by field after each is read as a document — a string being `{ref: string}` — keeping a field set on either side, accepting a field equal on both, and refusing with a usage error a field that differs. The written object SHALL be identical to one sent through `source` and `context`. `source.author` and `document.author` SHALL accept a particular id, URI, or bare name, resolved for writing per `source-attribution`: an unknown id or an ambiguous per-call name is an error result; a server-flag or workspace default that is ambiguous is written unchanged. `claim_retract` SHALL accept an optional `kind`. `synthesis_create` SHALL accept `method` only from the closed vocabulary. `knowledge_recall` SHALL accept an optional `author` — an id, URI, label, or alias — returning the objects asserted by or reported from that particular's merge class, each entry carrying `relations` (`asserted`, `reported`, or both), combinable with `particular_id`, `scope`, `topics`, and `include_retracted`. `knowledge_recall` SHALL accept an optional `query`, free text, that performs recall by query as defined for `recall --query` in `knowledge-query`, combinable with `author`, `scope`, `topics`, `include_retracted`, and `limit`, where `limit` counts particulars; passing both `query` and `particular_id` SHALL be a usage error, and `query` SHALL NOT be treated as a particular reference. Parameters that identify a particular SHALL accept an id, URI, label, or alias; `knowledge_publish` SHALL accept claim and synthesis ids only. Each tool's structured result SHALL equal the corresponding CLI verb's `--json` output. Query tools SHALL be annotated read-only; `particular_define` idempotent; no tool destructive.

#### Scenario: Assert then recall
- **WHEN** a client calls `particular_define{label: "Project X"}`, then `claim_assert{particular_id: "Project X", content: "Uses Postgres", evidential: "observed"}`, then `knowledge_recall{particular_id: "Project X"}`
- **THEN** the recall result contains the asserted claim with its evidential

#### Scenario: Assert without a warrant
- **WHEN** a client calls `claim_assert` without `evidential`
- **THEN** the tool returns a usage error naming the three values and writes nothing

#### Scenario: Publishing over MCP
- **WHEN** a client calls `knowledge_publish{claim_ids: [<clm>, <syn>], scope: "organisation"}`
- **THEN** one promotion record is written and the result matches the `publish` verb's `--json` output

#### Scenario: A verifiable document over MCP
- **WHEN** a client calls `claim_assert` with `source.document` as a mapping carrying `ref` and `quote`
- **THEN** the written claim carries the mapping form

#### Scenario: Quote given beside a string document
- **WHEN** a client calls `claim_assert` with `source: {document: "chat session 1", quote: "I lead a team of 4 engineers."}`
- **THEN** the call succeeds and the written claim's document is the mapping `{ref: "chat session 1", quote: "I lead a team of 4 engineers."}`, identical to the nested form

#### Scenario: Shorthand fills a mapping document
- **WHEN** a client calls `claim_assert` with `source: {document: {ref: "docs/a.md", author: "jane"}, quote: "the sentence"}`
- **THEN** the written document carries `ref`, the resolved `author`, and `quote`

#### Scenario: Quote set twice
- **WHEN** a client calls `claim_assert` with `source: {document: {ref: "docs/a.md", quote: "one"}, quote: "two"}`
- **THEN** the tool returns a usage error saying to pass the quote once, and writes nothing

#### Scenario: Quote without a document
- **WHEN** a client calls `claim_assert` with `source: {quote: "the sentence"}` and no `document`
- **THEN** the tool returns a usage error saying the quote belongs with `source.document`, and writes nothing

#### Scenario: Shorthand on another tool taking source
- **WHEN** a client calls `synthesis_create` with `source: {document: "review notes", quote: "the sentence"}`
- **THEN** the written synthesis's document is the mapping `{ref: "review notes", quote: "the sentence"}`

#### Scenario: The same quote given both ways
- **WHEN** a client calls `claim_assert` with `source: {document: {ref: "docs/a.md", quote: "one"}, quote: "one"}`
- **THEN** the call succeeds and the written document carries `quote: "one"` once

#### Scenario: Document author as a flat field
- **WHEN** a client calls `claim_assert` with `source: {document: "conversation with Jane", document_author: "jane"}` and exactly one particular has alias `jane`
- **THEN** the written document is identical to one sent as `{ref: "conversation with Jane", author: "jane"}`, carrying that particular's `uri` as `author`

#### Scenario: Document author without a document
- **WHEN** a client calls `claim_assert` with `source: {document_author: "jane"}` and no `document`
- **THEN** the tool returns a usage error saying the author belongs with `source.document`, and writes nothing

#### Scenario: Topics at the top level
- **WHEN** a client calls `claim_assert` with `topics: ["billing", "ports"]` and `context: {topics: ["ports", "infra"]}`
- **THEN** the written claim's `context.topics` is `["ports", "infra", "billing"]`

#### Scenario: CLI flags as top-level fields
- **WHEN** a client calls `claim_assert{particular_id: "Billing", content: "443", evidential: "observed", document: "chat session 1", quote: "listens on 443", document_author: "jane"}` with no `source`
- **THEN** the written claim's source document is identical to one sent as `source: {document: {ref: "chat session 1", quote: "listens on 443", author: "jane"}}`

#### Scenario: A string document and the mapping it names
- **WHEN** a client calls `claim_assert` with `document: "session X"` and `source: {document: {ref: "session X", quote: "the sentence"}}`
- **THEN** the call succeeds and the written document is `{ref: "session X", quote: "the sentence"}`

#### Scenario: Harness at the top level
- **WHEN** a client calls `claim_assert` with top-level `harness: "bench"` and no `source`
- **THEN** the written claim's `source.harness` is `bench`

#### Scenario: A flattened synthesis
- **WHEN** a client calls `synthesis_create` with top-level `harness`, `scope: "personal"`, and `topics: ["goals"]`
- **THEN** the written synthesis carries that harness in `source`, and `scope` and `topics` in its context, identical to one sent through `source` and `context`

#### Scenario: Top-level and source document disagree
- **WHEN** a client calls `claim_assert` with `document: "docs/a.md"` and `source: {document: "docs/b.md"}`
- **THEN** the tool returns a usage error saying to pass the document once, and writes nothing

#### Scenario: Top-level quote without a document
- **WHEN** a client calls `claim_assert` with top-level `quote` and no `document` at the top level or in `source`
- **THEN** the tool returns a usage error saying the quote needs `source.document`, and writes nothing

#### Scenario: The document's shape is in the schema
- **WHEN** a client lists tools
- **THEN** the input schema of `claim_assert`, `synthesis_create`, `claim_retract`, `knowledge_publish`, and `particular_merge` states `source.document` as either a string or an object whose properties include `ref` and `quote`, and states `source.quote`

#### Scenario: Reported testimony over MCP
- **WHEN** a client calls `claim_assert` with `source.document: {ref: "conversation with Jane", author: "jane"}` and exactly one particular has alias `jane`
- **THEN** the written document mapping carries that particular's `uri` as `author`

#### Scenario: Legacy uri key still accepted
- **WHEN** a client calls `claim_assert` with `source.document: {uri: "docs/db.md"}`
- **THEN** the written claim's document `ref` is `docs/db.md`

#### Scenario: Recall by author over MCP
- **WHEN** a client calls `knowledge_recall{author: "ben"}`
- **THEN** the result equals `particulars recall --author ben --json`, each entry carrying `relations`

#### Scenario: Recall by query over MCP
- **WHEN** a client calls `knowledge_recall{query: "what is the session timeout?"}`
- **THEN** the result equals `particulars recall --query "what is the session timeout?" --json`, grouped by particular with `resolution` on each

#### Scenario: A name passed as query
- **WHEN** a client calls `knowledge_recall{query: "Project X"}` and a particular is labelled `Project X`
- **THEN** that particular is the first in `particulars` with `resolution: label`, not an error and not a flat `entries` list

#### Scenario: Query and particular together over MCP
- **WHEN** a client calls `knowledge_recall{particular_id: "Project X", query: "timeout"}`
- **THEN** the tool returns a usage error result

### Requirement: Conflict detection over a claim set
`conflict_detect` SHALL accept either `particular_id` or `claim_ids[]` (exactly one). With `claim_ids`, the given set SHALL be the universe: `current` is the most recent non-retracted synthesis in the set, `unsynthesised` the members not in its transitive inputs (following synthesis `inputs` only, never a claim's `basis`), `stale` the non-retracted member claims and syntheses that cite, directly or transitively through `inputs` and `basis`, a retracted object; `priority` is `|unsynthesised| + |stale|`. The claim-set result SHALL NOT carry `open`: `open` is defined for a merge class, and a claim set has none. Staleness SHALL be followed through objects outside the set, since what a member rests on is not limited to what the caller named.

#### Scenario: Particular form
- **WHEN** `conflict_detect{particular_id}` is called
- **THEN** the result equals `particulars conflicts <particular> --json` for that particular (an empty `reports` list when below the reporting threshold)

#### Scenario: Claim-set form
- **WHEN** `conflict_detect{claim_ids: [clm_A, clm_B, syn_C]}` is called where `syn_C` cites only `clm_A`
- **THEN** the result has `current: syn_C` and `unsynthesised: [clm_B]`

#### Scenario: A stale rule in a claim set
- **WHEN** `conflict_detect{claim_ids: [clm_rule, clm_B]}` is called, `clm_rule`'s basis lists `clm_a`, which is not in the set, and `clm_a` is retracted
- **THEN** the result lists `clm_rule` in `stale`

#### Scenario: Both or neither
- **WHEN** `conflict_detect` is called with both parameters, or neither
- **THEN** the result is an error with code `usage`

#### Scenario: No open in a claim set
- **WHEN** `conflict_detect{claim_ids: [syn_hold, clm_B]}` is called and `syn_hold` has `concludes: false`
- **THEN** the result carries no `open` field

### Requirement: Extension tools are labelled
The server SHALL expose `topics_list()` and `workspace_status(detail?)` as read-only tools whose descriptions begin with "(particulars extension, not part of the DKF tool set)".

`workspace_status` SHALL return:
- the workspace root, id and base-uri;
- the object counts;
- the number of `validate` errors and warnings;
- `conflicts`;
- `git`, when the workspace root is inside a git checkout, built from the workspace files that are modified or untracked, obtained read-only.

It SHALL never run a git command that writes.

Without `detail`, or with `detail: false`, `conflicts` SHALL be a summary object, not the full reports:
- `particulars`: the number of reportable conflict reports;
- `unsynthesised`: the total number of unsynthesised entries across them;
- `stale`: the total number of stale syntheses across them;
- `top`: the first 10 reports in conflict-report priority order, each as `{particular, label, current, unsynthesised, stale, open, priority}`. Here `unsynthesised`, `stale` and `open` are the lengths of the report's lists, and `current` is omitted when the report has none;
- `omitted`: the number of reports not in `top`.

In the same case, `git` SHALL carry `checkout` and `uncommitted` as the number of such files.

With `detail: true`, `conflicts` SHALL be the full conflict reports, as `conflicts --json` returns them, and `git.uncommitted` SHALL be the list of the files' paths.

The tool's description SHALL name `detail`.

#### Scenario: Status after an assert
- **WHEN** a claim is asserted in a git-tracked workspace and `workspace_status{detail: true}` is called
- **THEN** the result lists the new claim file and the index under `git.uncommitted` and reports `validate` with 0 errors

#### Scenario: Compact status counts uncommitted files
- **WHEN** a claim is asserted in a git-tracked workspace and `workspace_status` is called without `detail`
- **THEN** `git.uncommitted` is 2 and `validate` reports 0 errors

#### Scenario: Compact conflicts are bounded
- **WHEN** 55 particulars have reportable conflicts and `workspace_status` is called without `detail`
- **THEN** `conflicts.particulars` is 55, `conflicts.top` has 10 entries in priority order with counts and no claim ids, and `conflicts.omitted` is 45

#### Scenario: Detail restores the full reports
- **WHEN** `workspace_status{detail: true}` is called
- **THEN** `conflicts` equals the result of `conflicts --json` over the same workspace state

### Requirement: Unresolved listing tool
The server SHALL expose `unresolved_list(particular_id?, scope?, include_none?)` as a read-only tool whose description begins with "(particulars extension, not part of the DKF tool set)". Its structured result SHALL equal `particulars unresolved [<particular>] [--scope <s>] [--include-none] --json`: `{"entries": [...], "count": <n>}` with the entry shape and ordering defined by `unresolved-listing`. `particular_id` SHALL accept an id, URI, label, or alias; an unknown one SHALL be an error result with code `not_found`.

#### Scenario: Workspace-wide listing
- **WHEN** `unresolved_list{}` is called in a workspace whose current syntheses carry two real `unresolved` values and one `None identified`
- **THEN** the structured result has `count: 2`, ordered by the current syntheses' timestamps ascending

#### Scenario: Include the convention
- **WHEN** `unresolved_list{include_none: true}` is called in that workspace
- **THEN** the structured result has `count: 3`

#### Scenario: Unknown particular
- **WHEN** `unresolved_list{particular_id: "Nobody"}` is called
- **THEN** the result has `isError: true` and `error.code: "not_found"`

### Requirement: Results carry their data as text
A successful tool result SHALL carry exactly two text blocks: its one-line summary, then its data as compact JSON. The result SHALL NOT carry `structuredContent`. The data is sent once, in the form every client passes to the model. Wherever this specification speaks of a tool's structured result, it means the JSON value of that second text block. Error results are unaffected: they keep the shape given in "Errors are tool results with CLI codes".

#### Scenario: Listing in a text-only client
- **WHEN** `unresolved_list` returns one entry
- **THEN** the first text block is `1 unresolved`, and the second parses as JSON naming that entry's synthesis

#### Scenario: No structured copy
- **WHEN** any tool returns successfully
- **THEN** the result has no `structuredContent`, and its second text block parses as a JSON object

#### Scenario: Data equals the CLI
- **WHEN** a client calls `knowledge_recall{particular_id: "Project X", entry_limit: 1}`
- **THEN** the second text block parses to the same value as `particulars recall "Project X" --entry-limit 1 --json`

#### Scenario: Errors keep their structured copy
- **WHEN** `unresolved_list{particular_id: "Nobody"}` is called
- **THEN** the result has `isError: true`, the text block `not_found: …`, and `structuredContent` `{"error": {"code": "not_found", …}}`

### Requirement: Errors are tool results with CLI codes
A domain failure (not found, usage, invalid input, conflict, runtime) SHALL be returned as a tool result with `isError: true`, a text block `<code>: <message>`, and structured `{"error": {"code", "message"}}` using the CLI's error codes. Protocol-level failures only SHALL be JSON-RPC errors.

#### Scenario: Unknown input id
- **WHEN** `synthesis_create` names an input that does not exist
- **THEN** the result has `isError: true` and `error.code: "not_found"`

#### Scenario: Ambiguous particular
- **WHEN** a `particular_id` argument matches two particulars
- **THEN** the result has `isError: true`, `error.code: "usage"`, and the message lists both ids

### Requirement: Provenance defaults from the handshake
For each session the server SHALL default `source.harness` to the client's `clientInfo.name` from `initialize` when no harness is supplied by the call, server flags, environment, or `dkf.yaml`. `author` SHALL default from `--author`, `DKF_AUTHOR`, or `dkf.yaml`. The usual minimum (author or harness; harness for syntheses) SHALL apply after defaults.

#### Scenario: Agent-only client
- **WHEN** a client identifying as `claude-ai` calls `claim_assert` with no `source` in a workspace with no default author
- **THEN** the claim is written with `source.harness: claude-ai` and no author

#### Scenario: Call overrides handshake
- **WHEN** the same client passes `source: {harness: "other", author: "ben"}`
- **THEN** the claim records `harness: other` and `author: ben`

### Requirement: Instructions and prompt carry the skill
The `initialize` response SHALL include `instructions` consisting of a short header naming the bound workspace (root and id) and stating that writes land as files for human review, followed by an MCP preamble, followed by the body of every skill in the embedded skill set in set order (`particulars` first, then `particulars-reconcile`). The preamble SHALL state that the skills' commands are not run over MCP — there is no shell and no `particulars` tool, and `--json` does not apply — and SHALL map each `particulars` command the skills name either to the tool that serves it or to having no MCP equivalent, including how `claim assert`'s document flags map to `source` parameters and that the register needs no call because the instructions carry it. Every tool the server registers SHALL appear in that mapping, and the mapping SHALL name no tool the server does not register. The instructions SHALL then carry the workspace register (per the `workspace-register` capability) under a heading naming it, so that a client which never reads the repository can see which particulars and topics the workspace already uses before it chooses either. When the workspace carries a conventions document (per the `workspace` capability), the instructions SHALL additionally carry its content after the register, under a heading naming the file — last, so that a human's stated convention is read after the facts it comments on and takes precedence over them. When the server limits what it delivers it SHALL deliver at least the first 16 KiB of the document's UTF-8 encoding, SHALL cut only on a character boundary — advancing past a character that straddles the limit, never cutting short of it — and SHALL append a note saying the text was truncated and naming the file. A configured conventions file that cannot be read SHALL be reported on stderr and omitted, never failing startup. The server SHALL also expose a prompt named `particulars-discipline` returning the same text.

#### Scenario: Instructions present
- **WHEN** a client initialises
- **THEN** `instructions` contains the workspace root and the phrase "Recall **before** you assert"

#### Scenario: Every skill body is carried
- **WHEN** a client initialises
- **THEN** `instructions` contains the `particulars` body followed by the `particulars-reconcile` body, both before the register section

#### Scenario: The preamble maps commands to tools
- **WHEN** a client initialises
- **THEN** `instructions` contains, before the skill bodies, a statement that there is no `particulars` tool, a mapping naming `particular_resolve` for `particular resolve` and `knowledge_recall` for `recall`, and a statement that the register is already included

#### Scenario: Every registered tool is mapped
- **WHEN** the server's registered tools are listed
- **THEN** each tool name appears in the preamble's mapping, and every tool the mapping names is registered

#### Scenario: Workspace conventions delivered
- **WHEN** the workspace root holds `dkf.md` and a client initialises
- **THEN** `instructions` contains a heading naming `dkf.md` followed by the file's content, after the skill bodies

#### Scenario: No conventions, no section
- **WHEN** the workspace has no conventions document
- **THEN** `instructions` contains no conventions heading

#### Scenario: Truncation lands on a character boundary and honours the floor
- **WHEN** the document is longer than 16 KiB and a multi-byte character begins before and ends after the 16 KiB mark
- **THEN** the delivered text is valid UTF-8, contains that whole character, is at least 16 KiB long, and is followed by a note naming the file

#### Scenario: Prompt available
- **WHEN** a client lists prompts and gets `particulars-discipline`
- **THEN** the prompt's message text equals the instructions body

#### Scenario: The register travels with the instructions
- **WHEN** a client initializes against a workspace holding 39 particulars and 195 topics
- **THEN** `instructions` carries a register section listing them, between the skill bodies and any conventions document

#### Scenario: A workspace with no conventions document
- **WHEN** the workspace carries no conventions document
- **THEN** `instructions` still carries the register, because it is derived rather than authored

### Requirement: Conventions document is a resource
When the workspace carries a readable conventions document at startup, the server SHALL expose it as an MCP resource with a `file://` URI naming the document's absolute path, `name` equal to its workspace-relative path, `mimeType` `text/markdown`, whose content is read from the file at request time. When no document applies, no resource SHALL be listed.

#### Scenario: Resource listed and readable
- **WHEN** the root holds `dkf.md` and a client lists resources and reads the one named `dkf.md`
- **THEN** the listing contains exactly one resource, and its content equals the file's current bytes

#### Scenario: No document, no resource
- **WHEN** the workspace has no conventions document
- **THEN** the resource listing is empty

### Requirement: Concurrent writes keep the index consistent
Mutating tools SHALL be serialised by a server-wide lock so that concurrent calls never interleave load, write, and index update.

#### Scenario: Parallel asserts
- **WHEN** twenty `claim_assert` calls run concurrently
- **THEN** twenty claim files exist and `particulars index --check` passes

### Requirement: The tool surface teaches the register
The descriptions and parameter schemas of `claim_assert` and `particular_define` SHALL state the register that separates knowledge from catalogue: the subject is the thing in the world the fact is about, never the document or feed it was read in; content states the fact, and what was read goes in `source.document`. `particular_define`'s description SHALL give identity examples for global URIs (a person, a project) and SHALL NOT give reading matter as an example. The requirement pins presence of the register, not exact wording.

#### Scenario: Assert-time register present
- **WHEN** a client lists tools
- **THEN** `claim_assert`'s description or parameter schemas state that the subject is the thing in the world and that what was read belongs in `source.document`

#### Scenario: Define does not invite document particulars
- **WHEN** a client reads `particular_define`'s description
- **THEN** its URI examples name identities, not articles or feeds, and it states that a particular is a thing in the world, not a document being read

### Requirement: HTTP transport
With `--http <addr>`, where `addr` is `host:port` and a missing host means every interface, the server SHALL serve MCP Streamable HTTP at the path `/mcp` when `--mcp` is given, and the REST views under `/api/v1/` when `--api` is given. Every MCP session and every REST request SHALL be served against the one workspace the server is bound to. MCP tools, results, errors, instructions, prompts and resources SHALL be identical to those over stdio. Paths not served SHALL return 404, except `/healthz`. On startup the server SHALL write to stderr the version, the workspace root, the address it listens on, the paths it serves, and whether a token is required.

#### Scenario: The same result over both transports
- **WHEN** one client calls `knowledge_recall{particular_id: "Project X"}` over stdio and another calls it over HTTP, on the same workspace
- **THEN** both results equal `particulars recall "Project X" --json`

#### Scenario: Unknown path
- **WHEN** a request is sent to `/` on a server started with `--http`
- **THEN** the response is 404

#### Scenario: REST only
- **WHEN** a server started with `serve --api --http 127.0.0.1:8080` receives a request to `/mcp`
- **THEN** the response is 404

### Requirement: HTTP requires a token off loopback
The token SHALL be read from `DKF_HTTP_TOKEN`, or from the file named by `--http-token-file`, whose contents with surrounding whitespace trimmed are the token. The file SHALL win when both are set. An empty token SHALL count as none. When a token is configured, every request to `/mcp` and every request under `/api/` SHALL carry `Authorization: Bearer <token>`. The comparison SHALL be in constant time. A request without the token, or with a different one, SHALL get 401 and SHALL not reach the server. When no token is configured, the server SHALL listen only if `addr`'s host is `127.0.0.1`, `::1` or `localhost`. Otherwise it SHALL exit with a usage error before listening.

#### Scenario: Missing token
- **WHEN** a server started with `DKF_HTTP_TOKEN=s3cret --http :8080` receives an `initialize` request with no `Authorization` header
- **THEN** the response is 401 and no session is created

#### Scenario: Correct token
- **WHEN** the same server receives `initialize` with `Authorization: Bearer s3cret`
- **THEN** a session is created and the tools are listed as over stdio

#### Scenario: Tokenless on all interfaces
- **WHEN** `particulars serve --mcp --http :8080` is started with no token configured
- **THEN** it exits with a usage error saying a token is required off loopback, and does not listen

#### Scenario: Tokenless on loopback
- **WHEN** `particulars serve --mcp --http 127.0.0.1:8080` is started with no token configured
- **THEN** it listens, and serves requests without an `Authorization` header

#### Scenario: Token guards the REST views
- **WHEN** a server started with `DKF_HTTP_TOKEN=s3cret serve --api --http :8080` receives `GET /api/v1/status` with `Authorization: Bearer wrong`
- **THEN** the response is 401

### Requirement: Health endpoint
`GET /healthz` SHALL return 200 with a JSON body `{"status": "ok", "version": <version>}` once the workspace is loaded and the listener is up. It SHALL not require the token, and SHALL reveal no workspace content, path or configuration.

#### Scenario: Readiness probe
- **WHEN** a container platform sends `GET /healthz` without a token to a server started with a token
- **THEN** the response is 200 with `status: ok` and the binary's version, and nothing else

### Requirement: HTTP sessions share one workspace and one write lock
Concurrent HTTP sessions SHALL share the server-wide lock that serialises mutating tools, so that writes from different sessions never interleave load, write and index update. Each session SHALL take its provenance defaults from its own `initialize`, as *Provenance defaults from the handshake* requires.

#### Scenario: Parallel asserts from two sessions
- **WHEN** two HTTP sessions each issue ten `claim_assert` calls concurrently
- **THEN** twenty claim files exist and `particulars index --check` passes

#### Scenario: Each session's own harness
- **WHEN** a session whose client is named `executive` and a session whose client is named `backend` each assert a claim with no `source`
- **THEN** the claims carry `source.harness: executive` and `source.harness: backend` respectively

### Requirement: A remote session is never the person
Over HTTP, when no harness is supplied by the call, server flags, environment or `dkf.yaml`, and the session's `initialize` carries no `clientInfo.name`, `source.harness` SHALL default to `http`. Over stdio the existing default SHALL be unchanged.

#### Scenario: Nameless remote client
- **WHEN** an HTTP session whose `initialize` has an empty `clientInfo.name` calls `claim_assert` with no `source`, in a workspace with no default harness
- **THEN** the claim is written with `source.harness: http`

### Requirement: Clean shutdown over HTTP
On SIGTERM or SIGINT, a server speaking HTTP SHALL stop accepting new connections. It SHALL let requests in flight finish for up to 30 seconds, then exit 0. A mutating call that has started SHALL either complete, or leave the workspace as it was before the call.

#### Scenario: Terminated during a write
- **WHEN** SIGTERM arrives while a `claim_assert` call is in flight
- **THEN** the call completes, its claim file and index entry are written, and the process exits 0

### Requirement: Open listing tool
The server SHALL expose `open_list(particular_id?, scope?)` as a read-only tool whose description begins with "(particulars extension, not part of the DKF tool set)". Its structured result SHALL equal `particulars open [<particular>] [--scope <s>] --json`, with the entry shape and order that `open-listing` defines. `particular_id` SHALL accept an id, URI, label or alias. An unknown one SHALL be an error result with code `not_found`, and an invalid scope SHALL be an error result with code `usage`.

#### Scenario: Workspace-wide held tensions
- **WHEN** `open_list{}` is called in a workspace where two particulars each hold one synthesis open
- **THEN** the structured result has `count: 2`, ordered by the open syntheses' timestamps ascending

#### Scenario: Unknown particular
- **WHEN** `open_list{particular_id: "Nobody"}` is called
- **THEN** the result has `isError: true` and `error.code: "not_found"`

### Requirement: Recall tool accepts entry_limit
`knowledge_recall` SHALL accept an optional `entry_limit`, an integer, with the meaning and refusals that `knowledge-query` defines for `--entry-limit`. Its structured result SHALL equal `particulars recall … --entry-limit <n> --json` for the same arguments. A value that is not an integer of at least 1, an `entry_limit` without `particular_id` or `query`, or an `entry_limit` together with `particular_id` and `limit` SHALL be an error result with code `usage`. The tool's description SHALL tell the caller to pass `entry_limit` when it needs the current belief and what disputes it rather than the full history, and SHALL name `omitted` as the count of what the cap left out.

#### Scenario: Capped recall over MCP
- **WHEN** a client calls `knowledge_recall{particular_id: "Project X", entry_limit: 1}` and Project X has a `current` synthesis and later claims
- **THEN** the result contains only the `current` entry, and `omitted` counts the rest

#### Scenario: Zero is an error result
- **WHEN** a client calls `knowledge_recall{particular_id: "Project X", entry_limit: 0}`
- **THEN** the result is an error with code `usage`

#### Scenario: Omitted is absent without the cap
- **WHEN** a client calls `knowledge_recall{particular_id: "Project X"}`
- **THEN** the result carries no `omitted`

### Requirement: Find tool
The server SHALL expose `claim_find(query, particular_id?, limit?, scope?, author?, include_retracted?)` as a read-only tool whose description begins with "(particulars extension, not part of the DKF tool set)". The description SHALL say it is the check to run before asserting. Its structured result SHALL equal `particulars find <query>` with the corresponding flags and `--json`, as `claim-find` defines it. Refusals SHALL be error results carrying the CLI's codes: `usage` for an empty query, a limit below 1 or an invalid scope, and `not_found` for an unknown particular or author.

`knowledge_recall`'s description SHALL point to `claim_find` for checking whether a claim is already recorded.

#### Scenario: Find over MCP equals the CLI
- **WHEN** `claim_find{query: "latency", limit: 5}` is called
- **THEN** its structured result equals `particulars find latency --limit 5 --json` over the same workspace state

#### Scenario: Empty query
- **WHEN** `claim_find{query: ""}` is called
- **THEN** the result is an error result with code `usage`

### Requirement: Assert-unless-found tool
The server SHALL expose `claim_assert_new` as an additive, non-destructive tool. Its description SHALL begin with "(particulars extension, not part of the DKF tool set)".

**Inputs:** every input `claim_assert` takes, with the same names, schema, shorthand and folding, plus a required `unless_found`, a string.

**Result:** its structured result SHALL equal `particulars claim assert --unless-found <unless_found> --json` with the corresponding flags, as `assert-unless-found` defines it, over the same workspace state:
- `"asserted": true` with the claim when nothing is found;
- `"asserted": false` with `found` when something is.

A result with `asserted: false` SHALL NOT be an error result. Its text SHALL say that nothing was written and how many entries were found.

**Errors:** refusals SHALL be error results carrying the CLI's codes. An empty `unless_found` SHALL be a `usage` error.

**Locking:** the check and the write SHALL run under the server's write lock, as one operation.

**Descriptions:**
- `claim_assert_new`'s description SHALL say that it asserts the claim unless an entry on the same particular already contains every word of `unless_found`, and that to write anyway the caller uses `claim_assert`.
- `claim_assert`'s and `claim_find`'s descriptions SHALL name `claim_assert_new` as the one-call form.

`claim_assert` SHALL be unchanged.

#### Scenario: One call writes a new claim
- **WHEN** `claim_assert_new{particular_id: "Project X", content: "The bridge adds 1–3 s of latency per call", evidential: "observed", unless_found: "bridge latency"}` is called, and no entry on Project X contains both words
- **THEN** the claim is written, and the result equals `claim_assert`'s with `asserted: true`

#### Scenario: One call reports the existing claim
- **WHEN** the same call is made and a claim on Project X contains both words
- **THEN** nothing is written, and the result is not an error and carries `asserted: false` and `found`

#### Scenario: Equal to the CLI
- **WHEN** `claim_assert_new` and `particulars claim assert --unless-found` are run with the same inputs over the same workspace state
- **THEN** their structured results are equal, apart from the minted id and the timestamp when a claim is written

#### Scenario: Missing unless_found
- **WHEN** `claim_assert_new` is called without `unless_found`
- **THEN** the result is an error result naming `unless_found`, and nothing is written

#### Scenario: Blank unless_found
- **WHEN** `claim_assert_new` is called with `unless_found: " "`
- **THEN** the result is an error result with code `usage`, and nothing is written

### Requirement: Show tool
The server SHALL expose `claim_show(claim_id)` as a read-only tool whose description begins with "(particulars extension, not part of the DKF tool set)". The description SHALL say that it gives why a retracted claim was withdrawn, and that it doesn't say whether the claim is current. Its data SHALL equal `particulars show <id> --json`, as `object-show` defines it. `claim_id` SHALL accept the id of a claim or synthesis. Refusals SHALL be error results carrying the CLI's codes: `not_found` for an unknown id, and `usage` for a malformed id or one of another type.

#### Scenario: Why a claim was withdrawn
- **WHEN** `claim_show` is called over HTTP with the id of a retracted claim
- **THEN** the result has the retraction's `reason` and `source`, and equals `particulars show <id> --json` over the same workspace state

#### Scenario: Unknown id
- **WHEN** `claim_show` is called with a well-formed id that isn't in the workspace
- **THEN** the result has `isError: true` and `error.code: "not_found"`

