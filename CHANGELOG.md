# Changelog

## Unreleased

- **Skills: keep advice the person may ask for again, with its specifics.** A
  new rule asks for the names, numbers, amounts and durations in an answer an
  assistant gave, in one claim filed on what it is about, after the person's own
  facts. MCP clients get it with the server's instructions; elsewhere, run
  `particulars skill install` again.
- **GitHub Copilot's personal skills: corrected guidance and a duplicate
  warning.**
  - **The docs were wrong for `--user`.** The help, the README and the skill
    said the default `claude` preset is also read by Copilot. That holds only in
    a project. In your home directory Copilot reads `~/.copilot/skills` and
    `~/.agents/skills`, not `~/.claude/skills`, so `skill install --user` alone
    never reached Copilot. Use `skill install --user --harness copilot`, or
    `--harness claude --harness copilot` for both.
  - **`skill install --user` now warns** when it installs to one of Copilot's two
    personal folders and the other already holds the same skill, as project
    installs already did. It still installs. A `claude --user` install never
    warns, and a project copy is not compared with a personal one.
  - **Skills:** the core skill's setup line names the personal Copilot install,
    so run `particulars skill install` again.

## v0.26.0 — show one object whole, MCP results sent once

- **Read one claim or synthesis whole: `particulars show <id>`, MCP
  `claim_show` and REST `/api/v1/objects/{id}`.**
  - **Result:** the fields a `recall` entry has, with `content` in full. A
    retracted object is shown without being asked for, and carries
    `retraction`: `timestamp`, `reason`, `source`, and `kind` and
    `superseded_by` when the file has them. The text form prints the
    retraction above the content.
  - **Retraction reasons are now given over MCP and REST.** Before, a remote
    client could learn that a claim was withdrawn and never why; the reason
    was only in the file. Anyone with access to the server can now read it.
  - **Not given:** `current`, `unsynthesised` and `open`, which depend on the
    particular's other claims. `recall` gives them.
  - **Errors:** an unknown id exits 3. A malformed id, or one of a particular,
    merge or promotion, exits 2.
  - **Skills:** both now point to `show`, so run `particulars skill install`
    again.
  - A particulars extension. `recall`, `lineage` and `find` are unchanged.
- **MCP tool results send their data once, as text** (#54).
  - **Before:** a successful result carried its data twice, as
    `structuredContent` and as a JSON text block.
  - **Now:** it is two text blocks, the one-line summary and then the JSON
    data, which still equals the CLI's `--json` output. On the wire it is
    about half the size: a recall with `entry_limit: 5` went from 15,288 to
    7,929 bytes.
  - **Error results are unchanged**, and keep their `structuredContent`.
  - **BREAKING (MCP):** a program that reads `structuredContent` from a
    successful result must parse the second text block instead. Claude
    Desktop, claude.ai, opencode and Claude Code all read the text.

## v0.25.0 — two skills, served over MCP

- **The MCP server serves its skills over the MCP Skills extension**
  (`io.modelcontextprotocol/skills`).
  - **What a host can do:** `skills/list` and `skills/get` describe
    `particulars` and `particulars-reconcile`, each with a sha256 manifest.
    `resources/read` on `skill://<name>/SKILL.md` returns exactly those bytes,
    so a host that supports the extension can load each skill on demand.
  - **What is served:** each file is an MCP version of the skill: the
    frontmatter, then the command-to-tool preamble, then the body.
  - **What doesn't change:** skill files are not listed in `resources/list`,
    and the instructions are unchanged.
  - **Capabilities:** the server now always declares `resources`, and no
    longer declares `logging`. It never sent log messages, and logging is
    deprecated as of `2026-07-28`.
- **MCP Go SDK v1.7.0 → v1.9.1.** No code changes.
  - **`serve --http`:** a client that asks for protocol `2026-07-28`, which this stateful server doesn't serve, now gets a JSON-RPC `-32022` error listing the versions it does support, so it can retry with one. Previously it got a plain-text 400 it couldn't act on.
  - **Hardening:** caps on JSON nesting, stdio frames and HTTP bodies; fixes for session leaks and deadlocks; idle-stream keep-alive for proxies.
  - Handler errors that carry no code now use `-32603`.
- **The agent skill is now two: `particulars` and `particulars-reconcile`.**
  - **What moved:** the rules for syntheses, `open`, `lineage`, the zsh
    `--input` caution and the reconcile example now live in
    `particulars-reconcile`. The core keeps the loop, including `conflicts`,
    `unresolved` and `synthesis create`, and points to the new skill. No rule
    changed.
  - **Why:** Agent Skills harnesses load a skill's body only when its
    description matches. Recording a fact no longer loads every synthesis
    rule, and reconciling has its own trigger.
  - **Install:** `skill install` writes both for every preset, with one
    directory or `.mdc` rule per skill. `agents-md` keeps one section holding
    both. MCP instructions and the `particulars-discipline` prompt carry both
    bodies, core first. The plugin package ships both.
  - **`--skill <name>`** narrows `skill show` and `skill install` to one skill.
    `skill show` still prints `particulars` by default.
  - **Upgrade:** run `particulars skill install` again. Until you do,
    `skill install --check` exits 4 with `particulars-reconcile` `missing`.
  - **BREAKING (JSON):** a default `skill install --json` now yields two
    targets, so a target's `path`, `created` and so on appear only under
    `targets`. The top-level copy remains when exactly one target results.
    Every target carries `skill`.
- **Check and assert in one call: `claim assert --unless-found` and MCP
  `claim_assert_new`.** Pass the claim's distinctive words.
  - **When nothing is recorded:** the claim is written as usual, and the
    result carries `asserted: true`.
  - **When an unretracted entry on the same particular (or one merged with
    it) already contains every word:** nothing is written, and the result is
    `asserted: false` with the matching entries, compact and in `find` order.
    The CLI exits 0, and over MCP it is not an error.
  - **Why:** the skill's check-then-assert loop took two rounds per claim,
    and each round through Claude Desktop's bridge costs seconds. The usual
    case, nothing recorded, is now one.
  - `claim_assert_new` is a particulars extension. `claim_assert` is
    unchanged, and still writes despite a match.

## v0.24.0 — find: rarer words first, excerpt at the match

- **`find` ranks the query's rarer words first, shows the match, and returns
  5 by default.** The same entries match as before, and the output shape is
  unchanged.
  - **Order:** whole-query matches first, then each entry scores the sum of
    `ln(N/df)` over the query words its content contains. `N` is the number of
    matching entries and `df` is how many of them contain the word, so a word
    that every match contains counts for nothing. Then newest, then id.
  - **Excerpt:** anchored on the whole query, or on the rarest word the entry
    contains. A match in the first 200 characters keeps the opening as before.
    A later one gets a 200-character window that starts 60 characters before
    it, with `…` on each side that was cut.
  - **Default `limit`:** 5, down from 10.
  - **Why:** on `particulars-personal`, `find "MCP tool latency payload size"`
    matches 92 entries, nearly all of them through "mcp" and "tool". Before
    this change neither latency claim was in the top 10; now they rank 1 and
    3. For `find latency`, neither excerpt contained the word before; now
    both do.

## v0.23.0 — find: a compact check before asserting

- **`particulars find`, MCP `claim_find` and REST `/api/v1/find`: the check
  before asserting.** `find` returns only the claims and syntheses whose
  content matches the query, matched exactly as `recall --query` marks
  entries `matched`.
  - **Compact entries:** each is an id, its particular and label, the
    `current`/`unsynthesised`/`open` flags, topics, timestamp, and a
    200-character `excerpt`, with no `source`, `basis`, `inputs` or
    `unresolved`.
  - **Order and limit:** whole-query matches first, then by the number of
    query words matched, then newest. `--limit` keeps the first N (default 10)
    and `omitted` counts the rest.
  - **Named particulars:** `particulars` lists the particulars the query names
    exactly, so the agent can choose a subject in the same call.
  - **Why:** `recall --query` answers "what is believed about the things this
    names", so its cap keeps each particular's belief ahead of the matching
    entries. On the dogfood workspace, `recall --query timeout --entry-limit 5`
    returned 5 entries (7.4k characters) and none of them was the one claim
    that mentions a timeout. `find timeout` returns that claim in 539
    characters. For `"entry limit"`, it's 4.5k against 21.5k.
  - The skill's loop now runs `find` before `claim assert`, and the
    `claim_assert` and `knowledge_recall` descriptions point to `claim_find`.
    `knowledge_recall` itself is unchanged. `find` is a particulars extension,
    not part of the DKF tool set.

## v0.22.0 — held tensions, served over HTTP, and a bounded recall

- **BREAKING: `workspace_status` is compact by default.** It used to list
  every unsynthesised claim id across all conflicts and every uncommitted
  path, which reached 31 KB in a busy workspace. That output stayed in the
  agent's context on every later step.
  - **`conflicts`** is now a summary:
    - the number of particulars in conflict;
    - the total unsynthesised and stale counts;
    - the 10 highest-priority particulars as
      `{particular, label, current, unsynthesised, stale, open, priority}`,
      with counts in place of id lists;
    - `omitted`, the number of particulars beyond those 10.
  - **`git.uncommitted`** is a count.
  - **To migrate:** pass `detail: true` (MCP) or `?detail=true` (REST
    `/api/v1/status`) to get the old shape back.

- **`recall --entry-limit N`**, MCP `entry_limit` and REST `entry_limit` cap
  the entries each particular returns. This implements DKF
  `recall-entry-limit` (nodelogicau/particulars#38).
  - **Order:** the cap keeps the current synthesis, then unsynthesised
    entries, then (with `--query`) matching ones, most recent first. Kept
    entries are returned in lineage order.
  - **`omitted`:** each particular reports how many entries the cap removed.
  - **No default cap:** the spec forbids one, so the skill and the
    `knowledge_recall` description ask agents to pass `entry_limit 5`. In
    one particular measured, that took recall from 73 entries (82 KB) to
    the belief and what disputes it.
  - **Refused** with a usage error: a cap below 1, a cap on recall that is
    neither by particular nor by query, and a cap together with `--limit`
    on a particular.

- **Read-only REST views: `serve --api --http`.** An app that needs no model
  can read a workspace over plain `GET` under `/api/v1/`. The views are recall
  (by particular, query, topic or author), conflicts, resolve, lineage,
  unresolved, open, topics and status.
  - **Same JSON:** each body has the same value as the matching command's
    `--json`.
  - **Shared with `/mcp`:** the same listener, token and shutdown. `--api`
    runs with or without `--mcp`. With both, the app and the agent share one
    workspace and one write lock.
  - **Conventions** meant to be shared by the memory stores: JSON errors with
    the CLI's codes, mapped to statuses; strict query parameters; `GET` and
    `HEAD` only; an `ETag` per body that revalidates with `If-None-Match`;
    `/api/v1/openapi.json`.
  - **No token:** a tokenless server answers `/api/` only for requests
    addressed to loopback, to stop DNS rebinding.
  - It is a particulars extension, not part of the DKF specification. See
    `docs/rest.md`.

- **`particulars open` and the MCP tool `open_list` list the tensions held
  open** across the workspace or one particular, longest held first. Each
  entry gives its inputs, its `unresolved` text, and whether it is the
  particular's current synthesis. This answers the workspace-wide listing the
  DKF spec deferred in nodelogicau/particulars#75.

- **`unresolved_list` and `topics_list` refuse an invalid `scope`** with a
  `usage` error. They used to return an empty list.

- **`serve` without `--mcp` or `--api`** now says it needs one of them. The
  old message said it requires `--mcp`.

- **A `positions` synthesis says whether it concludes, and held-open tensions
  form a set, `open` (#37, nodelogicau/particulars#75).**
  - **`synthesis create --concludes true|false`** and the MCP `concludes`
    parameter. A `positions` synthesis requires it, and every other method
    refuses it. It is written immediately after `method`.
  - **`open`** lists the `concludes: false` syntheses in the lineage of
    `current` that no synthesis carrying `concludes` cites directly.
    `conflicts`/`conflict_detect` return it with each report, but it never
    causes a report or adds to priority. The claim-set form of
    `conflict_detect` has no `open`.
  - **Writes name what they settle.** A synthesis with `concludes: true` that
    cites an open one settles it. The result lists those under `settles`.
  - **Recall** marks open entries `open: true`, returns `open` for the
    particular, and labels a held-open current `[current, held open]`.
  - **`validate`** reports `concludes_not_positions` and a non-boolean
    `concludes` as errors, though the file is still read. It reports legacy
    `positions` syntheses as one informational `positions_without_concludes`
    line. They are read as concluding.
  - **Index** synthesis entries carry `concludes`, so `open` can be computed
    from the index alone.

- **`validate` keeps aggregate lines that share a code in a stable order.**
  The per-author `author_unresolved` lines were sorted unstably, so a new
  finding elsewhere could reshuffle them between runs on the same files. They
  now keep the order in which their first object is found. Expect a one-time
  reorder.

- **`install.sh` works with BusyBox `wget`**, as on Alpine. With `wget` alone,
  finding the latest release used `--max-redirect`, which BusyBox lacks, so the
  script failed unless `PARTICULARS_VERSION` was set. The Installer workflow
  now also runs on linux/arm64, and with `wget` alone on Alpine and Debian.

- **`serve --mcp --http <addr>` serves the workspace over MCP Streamable HTTP**,
  so hosted clients that cannot start a local process (a Cloudflare Agent, for
  one) can reach it. Without `--http`, `serve --mcp` speaks stdio as before.
  - **`/mcp`** has the same tools, results and instructions as stdio. Every
    session shares the one workspace and its write lock.
  - **A bearer token** comes from `--http-token-file` or `DKF_HTTP_TOKEN`, never
    a flag value. A wrong or missing token gets 401. Without a token the server
    listens only on loopback, and refuses `:port` or any other address with a
    usage error.
  - **`GET /healthz`** answers without the token, for readiness probes, and
    reveals only the version.
  - **A nameless remote session** gets `source.harness: http`. Explicit,
    `DKF_HARNESS` and `dkf.yaml` harnesses still win, and stdio is unchanged.
  - **SIGTERM or SIGINT** lets calls in flight finish for up to 30 s, then
    exits 0.

## v0.21.0 — a minted URI belongs to the label it was minted for

- **Labels that slug alike no longer relabel a particular (#32,
  nodelogicau/particulars#62, #63). Breaking.** `particular define` without
  `--uri`, and `particular_define` without `uri`, mint the URI from the label,
  so `C`, `C#` and `C++` all minted `…:c`, and the second define silently
  renamed the first particular. Now:
  - **A minted URI resolves only on a label match.** The label must equal the
    existing particular's label or one of its aliases, ignoring case, across
    its merge class. Supplied `--alias` values don't count. Otherwise define
    is refused with `conflict` (exit 1), naming the existing particular's id,
    URI and label, and nothing is written. `Cafe` after `Café` is refused too.
  - **Without `--uri`, define never renames.** It keeps the label and only
    adds new aliases. A repeat define writes nothing. To rename, pass the
    particular's `--uri`. With an explicit `--uri`, define behaves as before.
  - **Minting resolves through merges.** A minted URN that was merged into
    another particular now reaches that particular instead of creating a
    second file at the URN.
  - **Labels with no slug** (`#`, `東京`, `Ωμέγα`) are still refused, now with
    a message saying an explicit `--uri` is required.

  Particulars that an earlier collision already relabelled are left as they
  are.

- **Document hashes follow the OCI digest grammar (#31,
  nodelogicau/particulars#56).** Readers are now as lenient as the spec says,
  and writers as strict:
  - **`validate` no longer fails on a malformed hash.** A truncated
    `sha256`, a base64 digest, or a hash with no `algorithm:` used to be
    `invalid_document`, and the claim couldn't even be retracted. It is now
    `hash_malformed`, a warning against the claim, and the document is checked
    by its quote alone. A typo in a hash is no longer reported as
    `context_drift`.
  - **Hashes from other writers compare by value.** Uppercase hex,
    `SHA256:`, and `sha-256:` are accepted and reported once in aggregate as
    `hash_noncanonical`. `sha512` is verified too.
  - **Writers refuse what isn't canonical**, naming the form to write: a
    `--document-hash` or MCP `hash` in uppercase or `sha-256:` is refused with
    the lowercase `sha256:` hash in the message, never lowercased silently.
    `--hash-document` is unchanged.

- **Recall by query trims whitespace at the edges (#12,
  nodelogicau/particulars#37).** `recall --query` and `knowledge_recall(query)`
  now trim leading and trailing whitespace, as well as punctuation, from the
  query and from each term. `Project X ?`, ` Project X`, and a query ending in
  a newline match `Project X` exactly, and a trailing space no longer changes
  the ranking. Interior whitespace is kept, so `Project  X` (two spaces) is
  not exact. Among exact matches, the longest label or alias now ranks first,
  so `C#` comes before `C` for the query `C#`.
- **`migrate` says to restart a running MCP server.** `particulars serve
  --mcp` reads `dkf.yaml` once at startup, so a server left running across a
  migration still sees the flat layout and reports an empty workspace. The
  migration's output and the README now say to restart it — for Claude
  Desktop, quit it fully.

## v0.20.1 — a dkf/0.1 index stays dkf/0.1

- **Fix: a `dkf/0.1` workspace keeps a `dkf/0.1` index.** v0.20.0 stamped
  the flat `index.yaml` with `format: dkf/0.2` — the format `init` now writes —
  so in any workspace still on `dkf/0.1`, every write rewrote its index
  claiming a layout it does not have, and `index --check` and `validate`
  reported an index written by an earlier binary as stale ("formatting
  differs"). The flat index is always `dkf/0.1` again. A `dkf/0.1` workspace
  already written by v0.20.0 is repaired by `particulars index`.

## v0.20.0 — dkf/0.2: sharded by month, and a plugin for ChatGPT and Codex

- **`particulars migrate` moves a workspace to `dkf/0.2` (#11).** It rewrites
  the `format` line in `dkf.yaml` (keeping comments and other keys), renames
  every object file byte-identical to its month directory, and regenerates the
  index — nothing an object asserts changes, so git sees renames. `--dry-run`
  reports the moves and the months that will seal. It refuses, writing
  nothing, while any file fails to load; a migration cut short is reported as
  misplaced files, and running `migrate` again finishes it.
- **BREAKING: `init` writes `dkf/0.2`.** A workspace created by this release
  is unreadable to binaries before it, which refuse its format by name.
  `init --format dkf/0.1` keeps the flat layout for a workspace whose CI or
  collaborators pin an older binary; `dkf/0.1` stays fully supported.
- **Works in `dkf/0.2` workspaces (#11, stages 1 and 2).** DKF v0.2 shards
  every type directory by the month each id was minted
  (`claims/2026-11/clm_….yaml`, `legacy/` for ids that are not UUIDv7), and
  cuts the index into a root holding the two open months plus one sealed
  segment per earlier month (`index/2026-08.yaml`, listed in the root with a
  `count`). When `dkf.yaml` declares `dkf/0.2`, every verb and MCP tool now
  reads and writes that layout: a write touches only the root (or
  `index/legacy.yaml`), and the first mint of a month seals the month before
  last into its segment. A sealed segment is never rewritten — not even by
  `particulars index`, which reports one that differs and exits 4.
  `index --check` compares sealed months by count and parses a segment only
  when its count differs; `validate` adds `misplaced_file`, `late_merge` (a
  file merged into a sealed month: re-mint it on its branch), and
  `sealed_retraction` (a retraction dated into a sealed month). Minting or
  retracting into a sealed month is refused with `sealed_month`, which only a
  clock more than a month slow can reach.
- **`validate` checks time it cannot have seen.** In either layout, an id or
  timestamp later than the validator's clock warns (`future_time`), and an id
  two or more months ahead fails (`far_future_id`). A date-only timestamp for
  "today" written as midnight UTC can warn for a few hours east of UTC; that is
  the warning working, not a defect.
- **An unsupported `format` is reported as `unsupported_format`**, naming the
  value and the formats this release reads, instead of under `parse_error`.
  `version` now reports `reads` beside the `format` it writes.
- **A plugin package for ChatGPT desktop and Codex.** Releases now attach
  `particulars-<version>-plugin.zip`, an Agent Plugins package that is skills
  only: the embedded skill, rendered by the release binary, plus a `setup`
  skill that checks for the binary and a workspace on first run. It is marked
  Desktop only (`requires_local_executor`) and ships no server or binary. Built
  with `make plugin`; see [docs/plugin.md](docs/plugin.md).

## v0.19.0 — one set of flat arguments, and documents that merge

- **`synthesis_create` takes the same top-level shorthand as `claim_assert`,
  and a document given both ways merges (#18).** On v0.18.0, 8 of 22
  `synthesis_create` calls in particulars-bench were refused for a top-level
  `harness`, `topics`, or `scope`; both tools now share one set of flat
  arguments — `scope`, `topics`, `document`, `quote`, `hash`,
  `document_author`, and now `harness` and `model` — folded into `context`
  and `source` by the same code. Half of the 16 remaining `claim_assert`
  refusals were `document: "session X"` beside `source.document: {ref:
  "session X", quote: …}`, refused because a string never equalled a
  mapping. The two now merge field by field, a string counting as its
  `ref`; only a field set to different values is refused.

## v0.18.0 — claim assert, as a model would spell it

- **`claim_assert` accepts the CLI's source flags as top-level arguments
  (#18).** On v0.17.0, 80 of the 85 remaining `claim_assert` refusals in
  particulars-bench came from nine sessions that sent `document`, `quote`,
  and `document_author` beside `particular_id`, with no `source` at all —
  `claim assert`'s flags, one-for-one. These are now shorthand for the same
  `source` fields, folded in before any check, so they meet the nested
  form's rules and write the same file. The MCP preamble goes back to
  stating only the nested form: naming the shorthand there coincided with
  the flattening, and the schema still describes it.

## v0.17.0 — MCP takes the flags models reach for

- **MCP accepts the rest of the CLI-shaped arguments (#18).** A re-run of
  particulars-bench on v0.16.0 still refused 157 of 1,075 `claim_assert`
  calls, nearly all for arguments shaped like CLI flags. `claim_assert` now
  takes top-level `topics` as shorthand for `context.topics`, joining the two
  lists without duplicates. Every tool that takes `source` accepts
  `source.document_author` (or `source.document-author`) as shorthand for
  the document's author, resolved as the nested form is. And a quote, hash,
  or document author given both nested and as shorthand is refused only when
  the two values differ: the same value twice loses nothing, so it is written
  once. The MCP preamble names the new shorthand.

## v0.16.0 — MCP that meets smaller models halfway

- **MCP accepts `quote` and `hash` beside `source.document`.** Every tool that
  takes `source` now accepts `source.quote` and `source.hash` as shorthand
  for the document's fields, so `{document: "…", quote: "…"}` writes the
  same file as the nested form. A small model sends the flat shape first,
  because the CLI spells them as flags beside `--document`; every
  `claim_assert` refusal particulars-bench traced was this shape. The
  shorthand needs a `document`, and a field set both ways is refused.
  `source.document`'s two forms are now stated in each tool's input schema
  (#16).
- **The MCP instructions translate the skill's commands into tools.** A
  preamble before the skill says there is no shell and no `particulars` tool,
  maps each command the skill names to its tool (or to none), and says the
  register needs no call. Models had been calling `particulars` and
  `particulars_register` as tools (#16).
- **The Homebrew cask uses `postflight_steps`.** Homebrew deprecates a Ruby
  `postflight` block in third-party casks; the quarantine removal now uses
  the step DSL instead. Installs behave as before.

## v0.15.0 — recall by query, and inferences that name their basis

- **An inferred claim names its basis: `claim assert --basis <id>`.** An
  `inferred` claim can now list the claims and syntheses it was inferred from,
  with `--basis` (repeatable) or `basis` on MCP `claim_assert`. The basis is
  written after `evidential`. It is refused on any claim that isn't inferred,
  and for an id that is duplicated, missing, or not a claim or synthesis. An
  inferred claim without a basis is still written, with an
  `inferred_without_basis` warning, and so is a basis citing a retracted
  claim, which warns `stale_claim`. A rule of thumb is an inferred claim whose
  basis is its instances. This implements DKF `inferred-claim-basis`
  (nodelogicau/particulars#43, #14).
- **Stale reaches claims.** `conflicts` and `conflict_detect` now list a claim
  in `stale` when anything it rests on, through `basis` or `inputs`,
  is retracted, and a synthesis citing such a claim is stale too. A basis
  never synthesises what it names, so `unsynthesised` is unchanged.
- **`validate` checks a basis.** New errors are `basis_not_inferred`, a basis
  on a claim that isn't inferred or on a synthesis (the file is still read),
  `empty_basis`, `self_basis`, a dangling or wrongly typed basis id, and a
  cycle through inputs and basis together. New warnings are `stale_claim` and
  `duplicate_basis`. `inferred_without_basis` is reported in aggregate, like
  `undeclared`. `scope_wider_than_inputs` also covers an inferred claim wider
  than its basis, at assertion, on `publish`, and in `validate`, and a
  promotion never cascades to a basis.
- **Lineage, recall, index and export follow the basis.** `lineage` and
  `lineage_trace` list basis children under `basis`, beside `inputs`, and the
  text tree labels them `(basis)`. Recall and index entries carry `basis`, and
  recall lists basis members before the claim resting on them.
  `export --format dot|mermaid` draws basis edges, dotted and labelled `basis`.
- **BREAKING (output): `lineage` expands each object once.** An object reached
  by two paths used to be expanded under both. It is now expanded at its first
  occurrence, and later occurrences carry `repeated: true` (text: `shown
  above`) with no children. Every id still appears in the tree.
- **Recall by query: `particulars recall --query "<words>"`.** Recall now
  works when you don't know a thing's name. It resolves every particular
  whose label, alias, or claim or synthesis content contains the query or any
  of its words, then returns each one's recall under the same filters. Edge
  punctuation is trimmed, so `timeout?` finds "timeout" and `PROJ-1234.` finds
  the ticket, and matching uses full Unicode case folding. Results are grouped
  per particular with `resolution` (`label`, `alias`, `lexical`). An exact name
  asked about in a sentence (`Project X?`) comes first, then more words
  matched, and matching entries carry `matched: true`. `--limit` counts
  particulars and defaults to 10, with `omitted` reporting the rest. This
  implements DKF `recall-query`'s lexical baseline (#12).
- **BREAKING (MCP): `knowledge_recall`'s `query` is recall by query.** It was
  an alias of `particular_id` and returned a flat `entries` list or a
  not-found error. It now returns the grouped `recall --query --json` result,
  and passing both `query` and `particular_id` is a usage error. A name passed
  as `query` still comes first, as `resolution: label`. Clients that relied
  on the old shape should pass `particular_id`.
- **Scale benchmarks.** `make bench-scale` times load, `index`, `recall`,
  `recall --topic`, `conflicts`, `validate`, and the built binary's `recall`
  over generated, seeded workspaces of 100 to 20,000 claims. CI publishes the
  results on every push to `main` without gating on them. The first run finds
  every curve linear, with no knee at the 800-claim dkf/0.2 trigger. What a
  user waits for is each verb parsing every file (2.2 s for `recall` at
  20,000 claims), which sharding would not change. See `docs/benchmarks.md`.
- **MCP results reach the model in clients that read only text.** Every
  successful tool result now repeats its structured content as a JSON text
  block after the summary. Claude Desktop passes the model only text, so it
  saw a count such as "3 topics" and none of the topics.
- **`make bundle` no longer ships a stale macOS binary.** The local universal
  binary is built in the bundle's staging directory instead of `dist/`, where
  later runs picked up whatever was left there.

## v0.14.0 — what the workspace already uses, and quotes that survive a re-wrap

- **`particulars register`: what the workspace already uses.** A new verb, and
  a new section in the MCP `initialize` instructions between the skill body
  and the conventions document, listing every particular with its aliases,
  claim count and whether any belief covers it, then every topic with its
  count and which are used once. A model cannot reuse a name it cannot see,
  and the existing loop opens at `resolve "X"`, by which point the subject is
  already chosen. Two dogfood workspaces of comparable size make the case: the
  one carrying a hand-written registry in `dkf.md` holds 174 claims under 9
  particulars and 46 topics, while the one without holds 137 claims under 39
  particulars and **195 topics, 110 of them used exactly once**, with
  `adolescent-psychology` beside `psychology`. It matters most for topics: a
  particular can be merged later, a topic can never be renamed. The register
  is derived from the object files, so it cannot go stale the way a
  hand-typed one does; it is bounded at 12 KiB, dropping the least-used
  entries first.
- **Quote matching aligned with DKF change `quote-appears`**
  (particulars-cli#10, after nodelogicau/particulars#24 was accepted). The
  whitespace that folds is named as the Unicode `White_Space` property — what
  `strings.Fields` already did, so NBSP folds and nothing in the matcher
  changed. An empty or whitespace-only quote is now refused by the MCP
  `claim_assert` tool as `claim assert` already refused it, and one already in
  a claim file is read as *no quote*: `validate` reports it once as
  `empty_quote` (a warning, aggregated like the legacy markers) rather than
  failing the object with `invalid_document`, verifies the document by hash
  alone, and raises no `quoted_source` note for it. Two cells of the drift
  table the spec now names are reached by rule: a quote-only document whose
  quote is found reports the hash as `unverified_document` (informational,
  aggregated — existing workspaces gain a count, not a line), and a hash-only
  document that changed reports `context_drift` without speaking of quoted
  text it never had. `docs/provenance.md` states the format-blind limit: a
  wrap inside a blockquote or a comment does not fold across the marker.
- **A verbatim quote survives a hard line wrap** (particulars-cli#9). Quote
  matching now folds every run of whitespace — spaces, tabs, newlines, blank
  lines — to a single space on both sides before comparing, so a sentence
  quoted from prose wrapped at 80 columns matches, and keeps matching after
  the document is re-wrapped, checked out with CRLF, or re-indented. Words,
  case, and punctuation must still match exactly; the stored `quote` is
  written as given. Some `quote_drift` warnings in existing workspaces will
  stop being reported, and a whitespace-only edit inside a quoted region now
  reports `context_drift` rather than `quote_drift`.
- **`claim assert` and `claim_assert` warn when the quote is not in the
  document**, when the document resolves to a file in the workspace. The claim
  is still written; the warning says `validate` will report `quote_drift`
  until the quote or the document is corrected. A quote absent from a
  document whose hash still matches now says what it means: the quote has
  never been an exact match, so it was miscopied or taken from another
  revision; a quote absent from a document with no hash no longer says the
  text "no longer appears", since without a hash nothing says whether the
  document changed or the quote never matched.
- **The `CONVENTIONS.md` migration notice is gone**, as v0.13.1 promised.
  `workspace` no longer reports `conventions_legacy` and `serve --mcp` no
  longer prints the notice; a `CONVENTIONS.md` at the root is simply a file
  the tool does not read. The default remains `dkf.md`; rename, or name the
  file in `workspace.conventions`.

## v0.13.1 — conventions as the spec blesses them

- **Workspace conventions as the spec now blesses them** (particulars-cli#8,
  after nodelogicau/particulars#23 was accepted). The default document is
  **`dkf.md`**, the prose sibling of `dkf.yaml`, not `CONVENTIONS.md`: a
  generic name can already exist for another tool and would be delivered
  without anyone having asked. There is no fallback — a `CONVENTIONS.md` left
  from v0.12.0 is not read; `workspace` and `serve --mcp` print a notice
  saying so (`workspace --json`: `conventions_legacy`) until it is renamed or
  named in `workspace.conventions`. The notice is removed in the release after
  this one. An invalid `workspace.conventions` (absolute, or escaping the
  workspace — still a lexical check) no longer refuses to open the workspace:
  it is treated as unset and reported (`conventions_invalid`). Truncation
  honours the spec's floor and boundary: at least 16 KiB, cut only on a
  character boundary, advancing past a character that straddles the mark
  rather than splitting it. The document is also listed as an MCP **resource**
  (`file://…`, `text/markdown`), read on each request, for clients that never
  surface `instructions`. Docs: `.dkf` is blessed by the spec, not an
  extension; `AGENTS.md` is a good value for the key when the workspace
  directory is its own agent scope.

## v0.13.0 — the open questions are listable

- **`particulars unresolved` lists the open questions.** Every synthesis must
  say what it could not settle, and until now nothing read that field back.
  The new verb prints, for each particular (or merge class) with a current
  synthesis, that synthesis's `unresolved` text — oldest current synthesis
  first, so the longest-neglected question surfaces at the top — with the
  number of unsynthesised assertions in the class, so a reader can see where a
  question may already have new evidence. Superseded syntheses are history and
  are not listed; entries saying exactly `None identified` are hidden unless
  `--include-none`; `--scope` filters on the current synthesis's effective
  scope. An empty list is success. `unresolved_list` is the MCP counterpart,
  labelled a particulars extension like `topics_list`; the skill names the
  verb beside `conflicts` as the second half of "what needs work".

## v0.12.0 — the workspace teaches its conventions

- **Workspaces teach their conventions to MCP clients.** `CONVENTIONS.md` at
  the workspace root — or the file named by `workspace.conventions` in
  `dkf.yaml` (a relative path that stays inside the workspace, on every
  platform) — is appended to the `initialize` instructions under a heading
  naming the file, capped at 16 KiB with a truncation note; the
  `particulars-discipline` prompt inherits it. This is how a workspace's own
  register — its topic vocabulary, its ingestion rules — reaches clients that
  never read the repository, Claude Desktop above all. A configured file that
  is missing is a stderr warning, never a startup failure; `particulars
  workspace` reports which file applies.
- **The subject is the world, not the medium.** Models differ in register when
  ingesting sources: some extract the knowledge, others catalogue the reading —
  a particular for the feed, claims whose content is a title and URL: valid by
  every stated rule and write-only by the one that matters, since recall finds
  nothing. The register is now taught on every surface a model reads at assert
  time: `claim_assert` and `particular_define` descriptions and schemas state
  it at the moment of choice (and `define`'s URI examples name identities, no
  longer reading matter); the skill carries the deletion test — strip
  `source.document`, and a claim that then teaches nothing was a citation —
  nobody-recalls-a-feed, the legitimate document-subject case, and a worked
  ✗/✓ contrast. `validate` whispers one aggregated `url_in_content` note
  (info, claims only, never an error — endpoint claims are legitimate; the
  dogfood workspace produces zero).
- **The skill teaches topic discipline**: tags are a small stable facet
  vocabulary, not descriptions; compose (`us` + `politics`) rather than
  compound, because `--topic` is an AND; the subject particular is not a
  topic; retire tags rather than rewrite append-only files, recording the
  winners in the workspace conventions file.

## v0.11.0 — authors are particulars

- **`source.author` is a particular reference** — id, URI, or bare name —
  resolved when a file is read: an id exactly, a URI through merge classes, a
  name by label or alias. Defining a particular with alias `ben` attributes
  every existing `author: ben` object retroactively, no file changing; a value
  that resolves to nothing is unresolved, never invalid. Implements DKF
  [`source-as-particular`](https://github.com/nodelogicau/particulars/tree/main/openspec/changes/archive/2026-08-31-source-as-particular)
  (a8118ab) as corrected by
  [`attribution-review-round`](https://github.com/nodelogicau/particulars/tree/main/openspec/changes/archive/2026-08-31-attribution-review-round)
  (6fb4c74) and
  [`index-drift-retraction`](https://github.com/nodelogicau/particulars/tree/main/openspec/changes/archive/2026-09-01-index-drift-retraction)
  (c1cf25e) — the round this implementation's review on
  [#7](https://github.com/nodelogicau/particulars-cli/issues/7) produced
  (upstream #17–#22, SPEC-FEEDBACK items 16–22).
- **Writers prefer the URI.** A unique match is written as the particular's
  `uri`, freezing a resolution that was unambiguous at write time; an unknown
  `par_` id exits 3; an explicitly passed name matching several particulars
  exits 2 with the candidates; an ambiguous or unknown default is written
  unchanged with a `warnings` entry in the result; an unknown URI is written
  unchanged — it is the right identity of someone defined elsewhere. Applies to
  every verb that writes a `source` and to the MCP tools, where a per-call
  author is explicit and `serve --author` is a default. Nothing mints a
  person's particular: define them once, with the URI they choose.
- **`--document-author`** (`source.document.author`) records who produced what
  was read — the reportative case, without a fourth evidential: "Jane said X" is
  a claim you asserted, `observed`, whose document is her utterance. Written
  after `ref`; the mapping is `ref`, `author`, `hash`, `quote`. The MCP document
  mapping is now keyed by `ref` with `uri` as the legacy alias, fixing a defect
  where only `uri` was read.
- **`recall --author <who>`** returns what a particular's merge class asserted
  or is reported for, each entry carrying `relations` — `asserted`,
  `reported`, or both, never collapsed; usable alone or with a subject. Over
  MCP as `knowledge_recall.author`.
- **`validate`** reports `author_unresolved` (info) and `author_ambiguous`
  (warning, with candidates) as corpus facts, one aggregate line per value;
  `orphan_particular` no longer fires on a particular that anything is asserted
  by or reported from.
- **`index.yaml`** carries `author` and `document-author` as written; rebuilds
  and incremental updates preserve entry *fields* they do not recognise, in
  place, as they already preserved entry types; and the drift check tolerates a
  presence difference in a field mirroring an immutable property (`scope`,
  `topics`, `timestamp`, `author`, `document-author`) so a committed index that
  predates the new fields passes unrebuilt — while `retracted` is never masked,
  so a retraction after the index was committed still fails it.
- **URI resolution reaches through merge records** everywhere a particular is
  referenced, and matches that are all one merge class collapse to one instead
  of reading as ambiguous.
- `--workspace` and `$DKF_WORKSPACE` **follow a `.dkf` pointer** one hop, as
  discovery does, so an MCP host that hands the server its project directory
  (Crush's `$PWD`) works either way; a directory with neither file now says so.
  Fixes [#6](https://github.com/nodelogicau/particulars-cli/issues/6);
  `docs/mcp.md` gains a Crush section.
- Skill: who told you goes in `--document-author`, not the content; pass
  `--author` only when it differs from the default.

## v0.10.0 — DKF v0.1

- **DKF v0.1 is declared** —
  [nodelogicau/particulars@v0.1](https://github.com/nodelogicau/particulars/tree/v0.1),
  2026-08-26. This implementation is conformant in full; README and
  SPEC-FEEDBACK now say "v0.1" rather than "draft", and SPEC-FEEDBACK stands as
  the record of the nineteen items that got it there.
- `validate` errors `forbidden_alias` on object files using YAML anchors or
  aliases — the commitment from
  [#5](https://github.com/nodelogicau/particulars-cli/issues/5). Only a node
  walk can see them: a struct decode silently expands aliases, and the file
  stays readable, so validate is the one place the prohibition can live.
- Truncated labels carry their full text as a hover tooltip in both drawing
  formats: Mermaid via the `click … callback "…"` statement — the one tooltip
  syntax Mermaid has ever had — and DOT via the `tooltip` attribute, which SVG
  output renders as the node's hover text. Renderers that strip interactivity
  (GitHub) parse and ignore the Mermaid line; nothing is emitted for labels
  that fit whole.

## v0.9.1 — report by condition

- Corpus-fact aggregation classifies **by condition, never by severity**.
  Severity was a proxy, and it aggregated `defect_unverifiable` — a rare,
  per-object finding a reviewer wants the path for — along with the wallpaper.
  Now `defect_unverifiable`, drift under a retracted object, and
  `quoted_source` list per object at info severity, while `undeclared`,
  `confidence_on_undeclared`, and `unverified_document` aggregate. Surfaced by
  the spec's `condition-reporting` capability, which classifies an unverifiable
  defect as a finding about an object; the mismatch is the answer to the second
  question on [#4](https://github.com/nodelogicau/particulars-cli/issues/4).

## v0.9.0 — the evidential axis

- **BREAKING (writers): every new claim declares what backs it.** `claim assert`
  and the MCP `claim_assert` require `--evidential observed|inferred|held`, with
  no default — if absence meant `observed`, the laziest path would produce the
  most authoritative-looking output. Readers stay lenient: every existing
  workspace remains valid, its claims reported as `undeclared` in one aggregate
  line — not a fourth value, and not a synonym for observed; the warrant cannot
  now be established, and the distinction ages out rather than being migrated.
  Implements DKF `claim-evidential` (fdab9f9), the last breaking change before
  v0.1, shaped by this implementation's review on #3 and #4.
- **`confidence` finally means something**: the inverse probability that the
  claim is mistaken, defined for `observed` and `inferred` and refused with
  `held` at write time — a position is not on that scale, and a fluent unsourced
  judgement carrying `confidence: 0.9` is the most plausible bad claim an
  agent-written format will ever hold. A file carrying both is the validate
  error `confidence_on_held`, with the claim still readable everywhere.
  Confidence on an undeclared claim is a note, never an error. The skill's old
  calibration rule — `0.9+` seen directly, `0.6–0.8` inferred — was this
  distinction smuggled into a probability, and is rewritten.
- **`method` closes to three values**: `reconciliation`, `qualification`,
  `positions`. A synthesis declares no evidential — it is backed by argument
  from its inputs. Two conflicting `held` claims still want a synthesis, a
  `positions` one. Unknown methods in existing files read leniently and warn.
- **The brief carries the register**: `[position]` on held claims,
  `[undeclared]` on pre-evidential ones, so Copilot can tell a position from an
  observed fact. Recall entries carry `evidential` when declared.
- `index.yaml` **preserves entry types it does not recognise** through rebuilds
  and incremental updates, and the drift check no longer fails on evidence of a
  newer conforming writer — implements DKF `db748da`, from this implementation's
  [particulars#16](https://github.com/nodelogicau/particulars/issues/16), where
  a stale binary one directory away nearly stripped every `publishes/` row and
  would then have reported the workspace clean.
- `validate` text output reports **corpus facts in aggregate**: the legacy
  compatibility markers (`legacy_produced_by`, `legacy_id`,
  `legacy_document_uri`) and every informational note now render as one line
  per condition carrying a count, with `--notes` expanding to per-object lines
  and `--json` unchanged. A corpus fact is permanent — the files carrying it
  can never be rewritten — so its discovery value is spent on first sight while
  a per-object listing recurs on every run forever: six identical legacy lines
  were wallpaper, and the 88-object `undeclared` report that `claim-evidential`
  will bring would have been the entire output. Findings about an object —
  drift, scope, dangling references — still list per object, because the
  object is the unit of action. From the discussion on
  [particulars-cli#4](https://github.com/nodelogicau/particulars-cli/issues/4).

## v0.8.1 — align with the drift corrections

- Align with the drift corrections applied to DKF in
  [`9388161`](https://github.com/nodelogicau/particulars/commit/9388161), after
  [particulars-cli#3](https://github.com/nodelogicau/particulars-cli/issues/3).
  **`document.uri` is now `document.ref`**, which holds a URI, a workspace path,
  *or* an identifier for something unfetchable — the case that decided the
  rename, since an unfetchable source can still carry a quote and `chat session
  2026-08-22` in a field called `uri` is a lie. Readers accept `uri` and warn
  `legacy_document_uri`: such a file can never be rewritten, so the warning is
  the only way anyone learns it is there.
- **Retracted objects' documents are now verified**, because the new
  `defect_unverifiable` finding is about the retraction rather than a live
  claim: a `defect` declared against a document that has since drifted cannot be
  checked, since the text the claim is said to have misread is no longer the text
  a reviewer can read. Drift under a retracted object is reported as an
  observation rather than a warning.
- **A supersession is never cross-checked against drift.** The spec's earlier
  SHOULD is gone and this implementation never shipped it.
- Hashes accept any `<algorithm>:<digest>`; an algorithm this implementation does
  not compute is reported *unverified* rather than invalid, so two conforming
  implementations are never unable to check each other. A digest whose algorithm
  we do implement is still checked for shape, so a truncated `sha256:abc` is
  caught as the typo it is.

## v0.8.0 — verifiable provenance

- **Verifiable provenance.** `source.document` may now be a mapping of `uri`,
  `hash`, and `quote` as well as a bare reference — which stays valid and is not
  inferior provenance. `claim assert` gains `--document-hash`, `--hash-document`
  (compute it from the local file), `--quote`, and `--quote-file`. The quote is
  the point: a reviewer can check a claim against its source **while reading the
  pull request**, with no tooling and no network.
- **Drift is two signals.** `validate` reports `context_drift` when the document
  changed around a quote that is still present, and `quote_drift` when the cited
  text is gone. Hashing the quote alone would miss a document whose "In staging"
  became "In production" without touching the quoted words. Neither is ever an
  error: a claim whose source drifted stays valid, readable, and citable.
- **A hash is taken over LF-normalised bytes and nothing else.** Line endings
  differ between checkouts of one commit, so raw bytes would report drift on
  every claim from a Windows checkout; trailing whitespace is deliberately left
  alone, because normalising it would blind the check to a class of real edit.
  The spec leaves this open — the reasoning is on
  [particulars-cli#3](https://github.com/nodelogicau/particulars-cli/issues/3).
- **Verification never reaches the network.** A document is checked only when it
  resolves to a file in the workspace; everything else is `unverified_document`
  at the new `info` severity, which records that provenance was not
  machine-checked rather than that anything is wrong. `validate` now prints
  notes separately from warnings.
- **`retract --kind defect|supersession|provenance-failure`** records which of
  the three joints in `claim → source → world` broke. Declared, never inferred
  from `--superseded-by`. The spec's suggested cross-check of kind against drift
  is **not** implemented, and `validate` carries a comment saying why.
- A quote discloses its source completely, where a synthesis summarises — so
  promoting a quoted claim now says so, and `validate` notes quoted claims shared
  beyond `personal`.
- Skill: stop teaching `--document src/billing/cron.go:14`. A line offset rots on
  the next edit above it; the skill now teaches `--quote`, what to quote, and
  that a quote travels with the claim when it is promoted.

- Examples: pin `PARTICULARS_VERSION` to v0.7.0 in both workflows (`dkf-check.yml`
  was still on v0.2.0) and say why the pin is load-bearing. An older binary does
  not read record types it predates: `dkf-check` rebuilds `index.yaml` without
  their entries and fails on `index_stale`, and `graph-sync` cannot see promotion
  records, so it would publish only what the asserted scopes allow — less than was
  authorised, quietly. Raised upstream as
  [particulars#16](https://github.com/nodelogicau/particulars/issues/16).

## v0.7.0 — promotion records and effective scope

- **Promotion records and effective scope.** `particulars publish <id>… --scope <s>`
  writes `publishes/pub_….yaml` naming claims and syntheses to share more widely.
  Claims are immutable, so scope is never rewritten: an object's *effective* scope
  is its asserted scope widened by the non-retracted promotions covering it. A
  workspace written entirely at `personal` becomes exportable by promotion, keeping
  every id and the whole lineage — which is what
  [particulars#14](https://github.com/nodelogicau/particulars/issues/14) asked for,
  after this implementation's own Graph export produced zero items from 38 claims.
- **Promotion may only widen**, measured against asserted scope so that a record's
  validity never depends on the order records were written. Reduce exposure by
  retracting the promotion, not by promoting downwards. **Promotion does not
  cascade** to a synthesis's inputs, and there is deliberately no flag that
  promotes a chain in one step — that is the silent lineage-widening the rule
  exists to prevent.
- `recall --scope`, `topics --scope`, `export --format graph`, and
  `export --format dot|mermaid --scope` all filter on effective scope. Index
  entries for promotions carry `claims` and `scope`, so effective scope is
  computable from `index.yaml` without opening an object file.
- `scope_wider_than_inputs` now compares **effective** scope on both sides, and is
  evaluated at the three points the spec names: on `synthesis create` (reported,
  never blocking — a wider synthesis is permitted), on promotion, and during
  `validate`. Comparing asserted scope went wrong in both directions once
  promotions existed: it warned about inputs promoted to match, and stayed silent
  when a synthesis was promoted past inputs that were not — the case it exists to
  catch, and one in which **neither file changes**. The message now names the
  promotion responsible for a scope.
- `knowledge_publish` joins the MCP tool list, completing the spec's tool surface
  at twelve. `retract` accepts `pub_` ids and refuses `--superseded-by` for them,
  as it does for merges.
- New warnings `promotion_of_retracted` and `duplicate_promotion`. A workspace with
  no `publishes/` directory behaves exactly as before.
- Skill: tell agents to show the shape, not just the diff. When writing a branch
  up for a human, draw each particular touched with `export --format mermaid
  --subject <thing> --depth 2` and paste it into a fenced block — the reviewer
  then sees which claim was cited as the antithesis and whether the synthesis
  became the current belief, which a list of filenames cannot convey. Carries the
  two cautions with it: a diagram discloses whatever it contains, and CI may
  already be posting one.

## v0.6.0 — draw the workspace

- `particulars export --format dot|mermaid` draws the workspace. With
  `--subject`, one particular's dialectic: claims and syntheses as nodes, inputs
  as edges labelled with their role, the current belief emphasised, and
  `unsynthesised`, `stale`, retracted, and cross-particular inputs each marked
  distinctly. Without one, a map of every particular, weighted by what is known
  about it and joined by merge records. `--depth` bounds the lineage;
  `--include-retracted` draws what was withdrawn, with `superseded-by` as its own
  edge.
- Mermaid renders with no tooling — in a pull request comment, an issue, or a
  markdown file — so `docs/examples/dkf-check.yml` gains a commented-out step
  that draws the particulars a pull request touches. DOT is for Graphviz when a
  workspace outgrows what a comment can show. Neither requires Graphviz to be
  installed to *emit*.
- Unlike `--format graph`, the drawings include `personal` knowledge by default:
  writing a local file is not a transfer to a third party, and a diagram missing
  half the graph misrepresents the reasoning. `--scope` narrows it, and
  `docs/visualise.md` states plainly that publishing a diagram is the same
  judgement as publishing the objects it draws.

## v0.5.2 — unsubstituted template variables

- Treat an unsubstituted template variable as absent everywhere provenance is
  resolved. Claude Desktop expands `${user_config.author}` only when the user
  fills the field in; left blank, the literal string reached the server and was
  recorded as `source.author` on every claim written from that conversation. A
  `${…}` value in a flag, a `DKF_*` variable, or `dkf.yaml` now falls through to
  the next layer, so a blank field yields the workspace default (or no author at
  all, which the format allows alongside a harness). An unsubstituted
  `--workspace` is reported as such rather than as a missing `dkf.yaml`.

## v0.5.1 — scope warning, `workspace pointer`, skill corrections

Everything here came out of using the tool on real knowledge rather than reading
the code: publishing a synthesis to Copilot, and being misled twice by the skill.

- `validate` warns `scope_wider_than_inputs` when a synthesis is shareable more
  widely than an assertion it reasons from. Scope is declared per assertion and
  is **not** inherited, so an `organisation` synthesis of `personal` claims is
  published while its evidence is withheld — its content can carry their
  substance across the boundary anyway. The warning names the narrower inputs;
  it stays a warning because cross-scope reasoning is legitimate and the call
  belongs to the human reviewing the PR. Raised upstream as
  [particulars#15](https://github.com/nodelogicau/particulars/issues/15).

- `particulars workspace pointer [dir]` writes a `.dkf` pointer for a workspace
  that already exists — previously only `init --pointer` could, so a workspace
  predating the repository layout around it had to have the file hand-written.
  Relative target inside the tree, absolute outside with a warning not to commit
  it; refuses to shadow a `dkf.yaml` or to silently replace a pointer naming a
  different workspace.

- Skill: state workspace precedence in the right order. The setup note listed
  `dkf.yaml`, `$DKF_WORKSPACE`, `--workspace` — which is precedence *backwards*,
  leading with the one that loses. An agent reading it would expect a `dkf.yaml`
  underfoot to override an already-set `$DKF_WORKSPACE`; it does not.

- Skill: correct the zsh guidance for synthesis inputs. The previous note said
  to quote ids, but quoting does not help — zsh applies the `:t` history
  modifier inside double quotes, so `"$id:thesis"` silently becomes
  `…hesis` and the call fails. The skill now tells agents to brace: `"${id}:thesis"`.

No format or on-disk change: v0.5.0 workspaces are read and written identically.

## v0.5.0 — publish knowledge to Microsoft 365 Copilot

- `particulars export --format graph` emits Microsoft Graph `externalItem`
  payloads as NDJSON — one item per particular, carrying the current belief, what
  it could not reconcile, and the claims that support it. `--schema` emits the
  connection and schema registration payloads; `--manifest` writes the exported
  ids so a sync job can delete what no longer qualifies.
- **`personal` knowledge is never exported**, and `--scope personal` is refused;
  retracted claims, syntheses, and merges never appear, and a retracted synthesis
  is never treated as the belief.
- The command emits only: it makes no network request, and no Graph SDK or
  authentication library enters this codebase. `docs/examples/graph-sync.yml`
  shows the push, authenticating with GitHub OIDC federated to Entra so no client
  secret is stored.
- `docs/graph.md` covers what is indexed, the one-time connection setup, deletion,
  and the data-movement trade-off against a federated connector.

## v0.4.1 — fix the Desktop bundle on Intel Macs

- `particulars-0.4.0.mcpb` shipped an arm64-only macOS binary and could not start
  on Intel Macs. The bundle script globbed the wrong directory for GoReleaser's
  universal binary and, on the Linux release runner (no `lipo`), silently fell
  back to a single architecture. It now matches any `*_darwin_all` directory,
  refuses to write a single-architecture bundle, and is built on a macOS CI job
  that asserts the binary is universal. No change to the CLI or the server.

## v0.4.0 — MCP server and Claude Desktop bundle

- `particulars serve --mcp`: a stdio Model Context Protocol server bound to one
  workspace (flag, `DKF_WORKSPACE`, or `dkf.yaml`/`.dkf` discovery from the cwd).
  Tools use the DKF specification's names — `particular_define`, `particular_resolve`,
  `particular_merge`, `claim_assert`, `claim_retract`, `synthesis_create`
  (with `particular_id`), `knowledge_recall`, `conflict_detect` (particular or
  claim-set form), `lineage_trace` — plus two labelled extensions, `topics_list`
  and `workspace_status`. Results equal the CLI's `--json`; errors are tool results
  carrying the CLI's codes; `particular_resolve` returns `null` on a miss.
- The agent discipline is delivered as MCP `instructions` and as the prompt
  `particulars-discipline`; `source.harness` defaults to the client's name from
  the handshake.
- `particulars-<version>.mcpb`, a Claude Desktop extension bundle (macOS universal
  binary + Windows x64) with a workspace-folder picker, attached to each release.
- Shared `internal/apperr` and `internal/prov` packages so CLI and MCP map errors
  and provenance identically; `query.AnalyseSet` for claim-set conflict analysis.

## v0.3.1 — install the skill for any harness

- `skill install --harness <preset>` (repeatable): `claude` (default),
  `copilot` (`.github/skills/`), `agents` (`.agents/skills/`, vendor-neutral),
  `cursor` (`.cursor/rules/particulars.mdc` with Cursor frontmatter), and
  `agents-md` (a marker-bounded section in `AGENTS.md`; `--file` to retarget).
  `--user` for the presets that have a personal location.
- `skill show --harness <preset>` prints exactly what `install` would write.
- `--check` is per target and, for `agents-md`, checks only the owned section.
- Warns when a second GitHub Copilot-readable skills directory already holds the
  skill (Copilot loads `.claude/skills`, `.github/skills`, and `.agents/skills`).

## v0.3.0 — one-command install, workspace pointer

- `install.sh` (Linux/macOS, POSIX sh): resolves the latest release or
  `PARTICULARS_VERSION`, verifies the published SHA-256, installs to
  `PARTICULARS_INSTALL_DIR` / `/usr/local/bin` / `~/.local/bin` without prompting.
  Exercised in CI weekly and on change.
- Homebrew (macOS): `brew install nodelogicau/tap/particulars` — a cask published
  by the release pipeline to `nodelogicau/homebrew-tap`.
- `.dkf` workspace pointer: a file whose first line is the workspace path lets
  verbs run from a repository root (or anywhere above the workspace) find it.
  `init <dir> --pointer` writes it. `dkf.yaml` always wins over a pointer in the
  same directory; pointers do not chain.
- New `workspace` verb: prints the resolved root and how it was found
  (`flag`, `env`, `dkf.yaml`, `pointer`); exit 5 when nothing resolves.
- The documented Claude Code `SessionStart` hook is now live: installer + skill.

## v0.2.1 — the skill ships in the binary

- New `skill` verb: `skill show` prints the embedded agent skill; `skill install`
  writes it to `./.claude/skills/particulars/SKILL.md` (default), `~/.claude/…`
  (`--user`), or `--dir <path>`. The text is stamped with the binary version and
  an ownership marker; files the tool did not write are refused without `--force`;
  `--check` verifies without writing (exit 4 on drift), ignoring the stamped version.
- The repository's own `.claude/skills/particulars/SKILL.md` is now generated
  (`make skill`) and verified in CI.
- Docs: one-command agent setup in the README; a sample Claude Code
  `SessionStart` hook in `docs/examples/claude-settings.json`.

## v0.2.0 — align with the resolved DKF v0.1 draft

Implements the decisions recorded in
[nodelogicau/particulars@27743db](https://github.com/nodelogicau/particulars/commit/27743db)
(2026-08-21), which resolved all ten feedback issues from this implementation.

**Breaking (JSON and on-disk shape of syntheses)**

- Syntheses carry `source` (author?, harness, model?, document?) in place of
  `produced-by`. `synthesis create` writes `source`; `--json` output uses `source`.
  Files written by v0.1.x are still read (their `produced-by` becomes `source`) and
  `validate` reports them as `legacy_produced_by` warnings. No rewrite.

**Relaxed**

- A `source` needs at least one of `author` or `harness` — on claims, syntheses,
  retractions, and merges. Agent-only provenance is valid. (v0.1.x required `author`.)

**New**

- Merge records: `particular merge <a> <b>` writes `merges/mrg_<uuidv7>.yaml`.
  Non-retracted merges define equivalence classes that `recall`, `conflicts`, and
  `lineage` operate over; `recall --json` lists `class`, `conflicts` lists `members`.
- Top-level `retract <id>` for claims, syntheses, and merges. `claim retract` remains
  as an alias.
- `synthesis create --author`, `--document`.
- `recall` entries carry `source` and `unsynthesised`; `lineage` shows
  `superseded_by` on retracted nodes.
- `validate` findings: `conflicting_provenance`, `invalid_merge`, `invalid_base_uri`
  (errors); `legacy_produced_by`, `legacy_id`, `unknown_merge_uri`, `duplicate_merge`
  (warnings). `stale_synthesis` is now transitive.

**Changed**

- `current` synthesis is chosen by `timestamp` then id (was id only).
- `stale` includes syntheses citing a retracted input transitively (was direct only).
- `workspace.base-uri` must end in `/`: `init` appends it and says so; an existing
  `dkf.yaml` without it fails to open. `MintURI` no longer special-cases `#`/`:`.
- `init` creates `merges/`. Identifier grammar accepts `mrg_`.

## v0.1.1

- `topics` verb; agent-facing `skills/particulars/SKILL.md`; issue links in
  `SPEC-FEEDBACK.md`.

## v0.1.0

- Initial release: `init`, `particular define|resolve`, `claim assert|retract`,
  `synthesis create`, `recall`, `lineage`, `conflicts`, `index`, `validate`.
