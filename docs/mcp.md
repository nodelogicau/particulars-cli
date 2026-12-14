# Using particulars from Claude Desktop and other MCP clients

`particulars serve --mcp` speaks the Model Context Protocol over stdio, or over
Streamable HTTP with `--http` ([Over HTTP](#over-http)). One server
is bound to one workspace; a second workspace is a second server entry in your
client. Tools use the DKF specification's names, and every result is exactly what
the corresponding CLI verb prints with `--json`.

## Which should I use — the MCP server or the skill and CLI?

Both reach the same core and write the same files, so this is not a lock-in
decision. It comes down to whether your harness already has a shell.

| | Always in context | When knowledge work happens |
|---|---|---|
| MCP server | ~4,900 tokens (11 tool schemas ≈ 2,600, instructions ≈ 2,300) | the same |
| Skill + CLI | ~180 tokens (the two skills' frontmatter descriptions) | the core body loads when triggered; the reconcile body (about a fifth of the text) loads only when reconciling |

**Use the skill and the CLI in harnesses that have a shell** — Claude Code,
Cursor's agent, Codex:

- The tool definitions and instructions are loaded in *every* session, whether or
  not it touches knowledge; each skill stays collapsed to its description until
  something triggers it.
- The shell composes: `particulars recall X --json | jq …`, a heredoc into
  `--content-file -`, a loop over ids, `conflicts --json` piped into a check.
  MCP tools are atomic calls — no piping, no chaining.
- The CLI resolves the workspace on **every invocation**, so it follows you
  across worktrees, branch switches, and repositories within one session. The
  server binds its workspace root and `dkf.yaml` config once at startup (object
  files are still read fresh per call).
- Review is shell work anyway: branch, assert, commit, open the pull request.

**Microsoft 365 Copilot cannot use either of these.** It runs in Microsoft's cloud
with no access to your filesystem, so a local stdio server is unreachable; its own
MCP route (federated connectors) needs a remote HTTPS server and is read-only
regardless. Publish to it instead with `particulars export --format graph` — see
[graph.md](graph.md).

**Use the MCP server where there is no shell**, or where you would rather not
grant one: Claude Desktop chat, mobile, and similar clients. There, typed
arguments earn their cost — the model cannot mistype a flag, and a required
field like `unresolved` is enforced by the schema rather than by the model
remembering. It is also the right choice if you want knowledge writes confined
to an explicit allowlist of operations, since the CLI is reachable through any
shell command.

**Avoid running both in the same harness.** Two surfaces for the same operations
duplicate the context cost and make it a coin flip which one the model reaches
for. Mixing across harnesses is expected, though: Claude Desktop through the
bundle and Claude Code through the CLI, against one git repository — every claim
records the harness that made it.

## Connecting

### Claude Desktop — extension bundle

Download `particulars-<version>.mcpb` from the
[releases page](https://github.com/nodelogicau/particulars-cli/releases) and open
it; Claude Desktop asks for:

| Setting | What it is |
|---|---|
| Knowledge workspace | the folder containing `dkf.yaml` (create one with `particulars init <folder>`) |
| Your name | recorded as `source.author`; optional — the harness name is recorded regardless |

The bundle contains the server binary (macOS universal, Windows x64); nothing else
needs installing. The server starts when a conversation uses its tools.

**Enable the extension after installing it.** Claude Desktop installs extensions
switched off; until you toggle `particulars` on in Settings → Extensions, no
particulars tools appear and no server is launched — so there is nothing in
`~/Library/Logs/Claude/` to explain the absence either. If tools are still
missing once it is enabled, `~/Library/Logs/Claude/mcp-server-particulars.log`
will exist and say why.

### Claude Desktop — manual configuration

If you already have `particulars` installed:

```json
{
  "mcpServers": {
    "particulars": {
      "command": "/opt/homebrew/bin/particulars",
      "args": ["serve", "--mcp", "--workspace", "/Users/you/knowledge", "--author", "you"]
    }
  }
}
```

### Claude Code

`.mcp.json` in the repository. The server is spawned in the project, so it finds
the workspace the same way the CLI does — `dkf.yaml` in an ancestor, or a `.dkf`
pointer at the repo root — and no `--workspace` is needed:

```json
{
  "mcpServers": {
    "particulars": { "command": "particulars", "args": ["serve", "--mcp"] }
  }
}
```

### Crush

In a `crushrc` (Crush's Bash-based config). Crush spawns the server in the
project directory with its own environment inherited, so — as with Claude Code —
discovery finds the workspace and nothing more is needed:

```bash
mcp add particulars --type stdio --command particulars --args serve --args --mcp
```

Do not add `--env DKF_WORKSPACE "$PWD"`: `$PWD` is the project, and through
v0.10.0 an explicit path had to be the workspace root itself, so a project that
reaches its workspace through a `.dkf` pointer made the server exit before the
handshake — Crush reported it as `calling "initialize": … EOF`
([#6](https://github.com/nodelogicau/particulars-cli/issues/6)). Explicit paths
now follow a pointer, but the line remains redundant.

### Cursor and others

Any client that launches stdio servers: command `particulars`, args
`serve --mcp [--workspace <dir>]`.

`--workspace` and `$DKF_WORKSPACE` accept either the workspace root or a
directory holding a `.dkf` pointer to it, so a host may pass its project
directory. A server that exits before answering `initialize` (clients report
`EOF` or "connection closed") almost always could not resolve a workspace; run
the same command by hand from the same directory to see the message.

### Over HTTP

A client that cannot start a local process — a Cloudflare Agent, or any hosted
runtime — reaches the server over MCP Streamable HTTP:

```sh
DKF_HTTP_TOKEN=… particulars serve --mcp --workspace /data/kb --http :8080
```

- **Endpoint.** `/mcp`. Tools, results, errors, instructions, prompts and
  resources are the same as over stdio. Every session shares the one workspace
  and its write lock, so concurrent writers keep the index consistent.
- **Token.** Requests to `/mcp` need `Authorization: Bearer <token>`, or get
  401. The token is the trimmed contents of `--http-token-file`, else
  `$DKF_HTTP_TOKEN`; it is never a flag value, which would show in process
  listings. A named token file wins over the environment, even when it is
  empty.
- **No token, loopback only.** Without a token the server listens only on
  `127.0.0.1`, `::1` or `localhost`. A bare `:port` listens on every
  interface, so it is refused without a token (exit 2).
- **TLS** is not the server's job: put it behind the platform's or a proxy's
  TLS.
- **`GET /healthz`** answers `{"status":"ok","version":"…"}` without the token,
  for readiness probes. It reveals nothing about the workspace. Every other
  path is 404.
- **REST alongside.** Add `--api` to serve read-only REST views under
  `/api/v1/` on the same listener, behind the same token, for an app that
  needs no model. See [rest.md](rest.md).
- **Shutdown.** On SIGTERM or SIGINT the server stops accepting connections,
  lets calls in flight finish for up to 30 s, and exits 0. Clients
  re-initialise after a restart.
- **Logs.** The startup line on stderr names the version, the workspace, the
  address and whether a token is required. Stdout stays empty.

In a container, with the token mounted as a secret:

```dockerfile
FROM alpine:3.20
COPY particulars /usr/local/bin/particulars
EXPOSE 8080
HEALTHCHECK CMD wget -qO- http://127.0.0.1:8080/healthz || exit 1
CMD ["particulars", "serve", "--mcp", "--workspace", "/data/kb", \
     "--http", ":8080", "--http-token-file", "/run/secrets/dkf_http_token"]
```

The server writes YAML files into the workspace and nothing else. Keeping them
— committing and pushing to a git remote — belongs to the deployment around
it.

## What the model is told

The `initialize` instructions carry four things, in this order: a short
preamble that maps the skills' `particulars` commands to this server's tools;
the skill bodies — `particulars`, then `particulars-reconcile` — which state
the general discipline (instructions have no progressive disclosure, so both
travel); this workspace's
register, which states what it already uses; and the workspace conventions,
which are a person's commentary on those facts and so are read last.

The skill is written for the command line, and the preamble is what keeps a
model from following it literally over MCP. Without it, a model calls tools
named `particulars` or `particulars_register` and gets unknown-tool errors. The
preamble says there is no shell and no `particulars` tool, that `--json` does
not apply, how the `claim assert` flags become `source` parameters, and which
tool serves each command, or that it has none. It also says the register needs
no call, because it is already in the instructions.

### The workspace register

A model choosing a subject or a topic cannot reuse a name it cannot see, and
over MCP asking costs a round trip per question. So the server generates a
register from the object files and delivers it unasked: every particular with
its aliases, claim count and whether any belief covers it, then every topic
with how often it is carried and which are used only once. `particulars
register` prints the same thing in a shell.

It matters most for topics. A particular minted by mistake can be merged
later; a topic can never be renamed, because claim files are append-only. A
workspace that ran without this grew 195 topics for 137 claims, more than half
of them used exactly once, with `adolescent-psychology` beside `psychology`
and `being-in-the-world` beside `being`.

Being derived, the register cannot go stale. It is bounded at 12 KiB, and
where a workspace exceeds that the least-used entries are dropped first, so
what survives is what is most worth reusing.

### Workspace conventions

The generic discipline is the skill's; a workspace's own conventions — its
topic vocabulary, local naming, what goes in which scope — are the
workspace's. Put them in `dkf.md` at the workspace root — the prose sibling of
`dkf.yaml`, as the [DKF specification](https://github.com/nodelogicau/particulars#dkfmd)
names it — or name another file with `workspace.conventions: TOPICS.md` in
`dkf.yaml`, and the server appends them to the `initialize` instructions after
the register, under a heading naming the file. At least the first 16 KiB is always delivered, cut
only on a character boundary, with a note naming the file when longer. This
is how conventions reach clients that never read the repository — Claude
Desktop above all. For clients that never surface `instructions` either, the
same document is listed as an MCP resource (`file://…/dkf.md`, `text/markdown`),
read from disk on each request, so an edit after startup is visible there while
the instructions stay a startup snapshot.

`particulars workspace` shows which file applies. A configured file that is
missing is a stderr warning, never a failure; so is a `workspace.conventions`
that is absolute or escapes the workspace — the key is then treated as unset
and reported as `conventions_invalid`, because a workspace must open under
every tool. The name is DKF-specific on purpose: a generic file such as
`CONVENTIONS.md` or `AGENTS.md` can already exist at a repository root for
another tool and would be delivered without anyone having asked. `AGENTS.md`
is nevertheless a good *value* for the key when the workspace directory is its
own agent scope (`knowledge/AGENTS.md`): harnesses that read the repository
then pick it up with no DKF support at all. A `CONVENTIONS.md` left from
v0.12.0 is not read; rename it or name it in the key. Keep it short: it rides
in every session's context.

A workspace that ingests feeds or documents should state its ingestion
register here — *extract the facts; the feed itself is never a subject* —
because that is exactly the discipline that varies most between models, and
this file is the one place it reaches every client.


At `initialize` the server sends `instructions`: which workspace it is bound to,
that writes land as files for a human to review, and the full particulars
discipline (the same text as the agent skill — recall before you assert, evidence
on every claim, honest `unresolved` on every synthesis). The same text is
available as the prompt `particulars-discipline` for clients that surface prompts.

### Skills extension

The server also implements the MCP
[Skills extension](https://modelcontextprotocol.io/extensions/skills/overview)
(`io.modelcontextprotocol/skills`). A host that supports it can discover the
two skills, check them against a manifest, and load each one only when a task
calls for it, the way Claude Code loads the installed skills:

| Method | Returns |
|---|---|
| `skills/list` | `skill://particulars/SKILL.md` and `skill://particulars-reconcile/SKILL.md`, each with its frontmatter and a manifest (sha256 `digest` and `size`) |
| `skills/get` | one entry by URI; `-32602` for a URI the server does not serve |
| `resources/read` on a `skill://` URI | the file the manifest describes, as `text/markdown` |

- **The served file is written for MCP.** Each file is the skill's frontmatter
  (stamped with the binary's version, with a `compatibility` line saying no
  shell is needed), then the same command-to-tool preamble the instructions
  carry, then the body. A host that loads a skill never sees `particulars …`
  commands without the tools they map to.
- **Skill files can be read but are not listed.** `resources/list` still shows
  only the conventions document, so a client that offers listed resources for
  attachment doesn't show the skills a second time.
- **The instructions are unchanged for now.** No host is yet known to load
  skills through the extension, so the instructions keep carrying both bodies.
  A host that does support it receives the discipline twice until that changes.
- **Over HTTP** the server is stateful and negotiates protocol `2025-11-25`. The
  extension's methods work there too. Over stdio it negotiates `2026-07-28`, the
  revision the extension is specified against.

## Tools

DKF specification tools (names and parameters as in the spec; `particular_id`
parameters accept an id, URI, label, or alias):

| Tool | Parameters | Returns (= CLI `--json`) |
|---|---|---|
| `particular_define` | `label`, `uri?`, `aliases[]?` | `{particular, created}` |
| `particular_resolve` | `query` | `{particular}` — `null` when nothing matches |
| `particular_merge` | `uri_a`, `uri_b`, `reason?`, `source?` | `{merge, sides, path}` |
| `claim_assert` | `particular_id`, `content`, `evidential`, `source?`, `context?`, `confidence?`, `scope?`, `topics[]?`, `timestamp?`, `document?`, `quote?`, `hash?`, `document_author?` | `{claim, path}` |
| `claim_retract` | `claim_id`, `reason`, `source?`, `superseded_by?` | `{id, type, retracted}` |
| `synthesis_create` | `particular_id`, `content`, `inputs[{id, role, weight?}]`, `unresolved`, `source?`, `method?`, `context?`, `confidence?`, `timestamp?`, and the top-level shorthand below | `{synthesis, path, warnings}` |
| `knowledge_recall` | `particular_id?` (or `query?`), `author?`, `topics[]?`, `scope?`, `include_retracted?`, `limit?`, `entry_limit?` | `{entries, count, subject?, class?, author?, omitted?}`; author-filtered entries carry `relations` (`asserted`/`reported`); `entry_limit` keeps current, then unsynthesised, then matched entries per particular and reports `omitted` |
| `conflict_detect` | `particular_id` **or** `claim_ids[]` | `{reports, count}` / a report for the set |
| `lineage_trace` | `claim_id`, `depth?` | provenance tree |

particulars extensions (not part of the DKF tool set):

| Tool | Returns |
|---|---|
| `topics_list` | `{topics: [{topic, assertions, particulars}], count}` |
| `unresolved_list` | `{entries: [{particular, label, uri, members?, synthesis, timestamp, unresolved, unsynthesised}], count}` — each current synthesis's `unresolved`, oldest first; `particular_id?`, `scope?`, `include_none?` |
| `open_list` | `{entries: [{particular, label, uri, members?, synthesis, timestamp, current, inputs, unresolved}], count}` — the tensions held open, longest held first; `particular_id?`, `scope?` |
| `claim_find` | `{query, particulars: [{particular, label, resolution}], entries: [{id, type, subject, label, current?, unsynthesised?, open?, topics?, timestamp, excerpt, relations?}], count, omitted}` — the check before asserting: only entries whose content matches `query`, compact, the excerpt centred on the match; whole-query matches first, then by the rarity of the words matched (Σ ln(N/df) over the matches), then newest; `particular_id?`, `limit?` (default 5), `scope?`, `author?`, `include_retracted?` |
| `claim_show` | `claim_id`: one claim or synthesis whole, as a `knowledge_recall` entry has it, plus `retraction: {timestamp, reason, source, kind?, superseded_by?}` when it was retracted — why a claim was withdrawn. `current`, `unsynthesised` and `open` are not given; `knowledge_recall` gives them. An unknown id is `not_found`; a malformed id, or one of a particular, merge or promotion, is `usage` |
| `claim_assert_new` | `claim_assert` with its check in one call: takes every `claim_assert` input plus `unless_found` (the claim's distinctive words). When an unretracted entry on the particular or its merge class already contains every word, nothing is written and the result is `{asserted: false, found: {query, entries, count, omitted}}`, the entries as `claim_find` returns them, at most 5 — not an error. Otherwise `claim_assert`'s result with `asserted: true` |
| `workspace_status` | `detail?`: root, id, base-uri, counts, `validate` summary, conflicts, and — inside a git checkout — `git.uncommitted` (read-only). Compact by default: conflicts as totals plus the 10 highest-priority particulars with counts (`omitted` counts the rest), `uncommitted` as a count; `detail: true` gives the full reports and paths |

`source` is `{author?, harness?, model?, document?, quote?, hash?, document_author?}`; `context` is `{scope?, topics[]?}`.
`author` is a particular reference — id, URI, or name; a defined particular is
written as its `uri`. `document` is a string, or a mapping of `ref` (`uri` is
the legacy alias), `author` (who produced what was read — for testimony, who
told you), `hash`, and `quote`. The nested form is canonical, but `quote`,
`hash`, and `document_author` (or `document-author`) may also be given
directly on `source`, as shorthand: `{document: "chat session 1", quote:
"…"}` writes the same file as `{document: {ref: "chat session 1", quote:
"…"}}`. The shorthand needs a `document`; a field set both ways is accepted
when the values are equal and refused when they differ.

`claim_assert` and `synthesis_create` also take the CLI's flags spelled as
top-level arguments. `scope` and `topics` are shorthand for `context.scope`
and `context.topics`: `context.scope` wins over `scope`, and the two topic
lists are joined, `context.topics` first, without duplicates. `document`,
`quote`, `hash`, `document_author`, `harness`, and `model` fold into `source`
with the rules above: equal values given both ways are accepted, differing
ones are refused. A document given both ways merges field by field, a string
counting as `{ref: string}` — so `document: "session 1"` beside
`source.document: {ref: "session 1", quote: "…"}` writes the mapping.

A successful result is two text blocks: a one-line summary, then its output as
compact JSON, equal to the matching CLI verb's `--json` output. It carries no
`structuredContent`. Clients differ in which copy they pass to the model:
Claude Desktop, claude.ai and opencode pass only the text, while Claude Code
passes `structuredContent` when there is one and the text blocks otherwise. So
the data is sent once, as text, where every client reads it. No tool declares
an output schema.

Errors are tool results with `isError: true`, a text line `<code>: <message>`, and
`structuredContent` `{"error": {"code", "message"}}` using the CLI's codes (`not_found`, `usage`,
`invalid`, `conflict`, `runtime`).

## Provenance

`source.harness` defaults to the connected client's name from the MCP handshake
(`claude-ai`, `claude-code`, `cursor`, …) when neither the call, the server flags,
`DKF_HARNESS`, nor `dkf.yaml` supplies one. Over HTTP, a session whose
handshake names no client gets `http`, so a remote write is never recorded as
the person's own unattributed act; over stdio it stays unset. `source.author` comes from `--author`,
`DKF_AUTHOR`, or `dkf.yaml`. The usual minimum applies: a source needs author or
harness; a synthesis needs harness — so an agent-only client is always valid.

**Leaving "Your name" blank in the Desktop extension is safe.** Claude Desktop
substitutes `${user_config.author}` only when the field has a value; left empty,
the literal text reaches the server. Since v0.5.2 an unsubstituted `${…}` in any
provenance value — flag, `DKF_*`, or config — is treated as absent, so it falls
through to `dkf.yaml` defaults rather than being recorded as the author. Older
servers write the placeholder into `source.author` verbatim; fill the field in,
or upgrade the extension. The same applies to the workspace path, where an
unsubstituted value is reported as such instead of "no dkf.yaml in ${…}".

## Reviewing what a Desktop conversation wrote

The server never runs git. Files accumulate in the workspace folder; if that
folder is a git checkout, `workspace_status` counts what is uncommitted (and
lists it with `detail: true`) so the
assistant can tell you "seven claims await review". Committing, branching, and
opening the pull request remain yours — see
[review-workflow.md](review-workflow.md). A hosted, database-backed server that
reviews without a terminal would be a separate implementation sharing this tool
contract; it is not part of this CLI.
