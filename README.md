# particulars

A command-line tool for dialectical knowledge management.

`particulars` reads and writes [Dialectical Knowledge Format (DKF)](https://github.com/nodelogicau/particulars)
workspaces: directories of plain YAML files that record **particulars** (the things
knowledge is about), **claims** (assertions with provenance), and **syntheses**
(resolutions of thesis and antithesis that carry the reasoning that produced them).

It is built to be driven by an LLM agent and reviewed by humans through git:

- every verb is non-interactive and supports `--json`
- exit codes are documented and stable
- files are written deterministically and only ever *created* — the one permitted
  mutation is an append-only retraction block — so pull-request diffs stay honest
- the binary is static, dependency-free, and does no reasoning of its own. The
  agent reasons; `particulars` stores, indexes, and reports structure.

This is the reference implementation of **DKF v0.1**, declared on 2026-08-26 at
[nodelogicau/particulars@v0.1](https://github.com/nodelogicau/particulars/tree/v0.1).
[SPEC-FEEDBACK.md](SPEC-FEEDBACK.md) records what this implementation proposed
and how each point was decided. v0.2.0 aligns the CLI with those decisions; see
[CHANGELOG.md](CHANGELOG.md).

## Install

```sh
# macOS — Homebrew cask
brew install nodelogicau/tap/particulars

# Linux or macOS, including CI and agent sandboxes — verifies the release checksum
curl -sSL https://raw.githubusercontent.com/nodelogicau/particulars-cli/main/install.sh | sh
```

The script never prompts. It installs to `/usr/local/bin` when it can (directly, or
via passwordless `sudo`), otherwise to `~/.local/bin`, and says where. Knobs:
`PARTICULARS_VERSION=v0.2.1` pins a release, `PARTICULARS_INSTALL_DIR=…` picks the
directory. Windows: download the `.zip` from the
[releases page](https://github.com/nodelogicau/particulars-cli/releases).

From source (Go 1.26+): `git clone … && make build` → `dist/particulars`.

## Quick start

```sh
# 1. Create a workspace (anywhere; commit it to git)
particulars init ./knowledge --author ben --harness claude \
    --base-uri https://example.com/particulars/
cd knowledge

# 2. Define the thing you are learning about
particulars particular define --label "Project X" --alias ProjectX
#   → par_0191…  uri: https://example.com/particulars/project-x

# 3. Record what you believe, with evidence
particulars claim assert --subject "Project X" \
    --content "Project X uses a microservices architecture." \
    --document docs/architecture.md --topic architecture --confidence 0.9

particulars claim assert --subject "Project X" \
    --content "Project X was consolidated into a monolith in November 2024." \
    --document adr/0042-monolith.md --topic architecture --confidence 0.8

# 4. See what has not been reconciled
particulars conflicts
#   par_0191…  Project X  priority=2
#     current:       (none)
#     unsynthesised: clm_0191…a, clm_0191…b

# 5. Reason (that's your job), then record the synthesis
particulars synthesis create --subject "Project X" \
    --input clm_0191…a:thesis --input clm_0191…b:antithesis \
    --unresolved "Compliance basis for the separate auth service is unsourced." \
    --content "Microservices 2022–2024, consolidated to a monolith in Nov 2024; \
auth remains separately deployable for compliance."

# 6. Recall current knowledge
particulars recall "Project X"
particulars recall --topic architecture --json
```

Everything lands as files:

```
knowledge/
  dkf.yaml                     workspace marker + defaults
  particulars/2026-11/par_….yaml
  claims/2026-11/clm_….yaml    one directory per month an id was minted in
  syntheses/2026-11/syn_….yaml
  merges/2026-11/mrg_….yaml    merge records (two URIs declared the same particular)
  index.yaml                   derived manifest: the open months (regenerate with `particulars index`)
  index/2026-08.yaml           a sealed month's entries, never rewritten
```

## How review works

The agent works on a branch and opens a pull request. The diff *is* the proposal:
new files under `claims/` and `syntheses/` are new knowledge; a modified claim file
can only ever be a retraction. Merging is acceptance. If something merged turns out
to be wrong, retract it — never delete it:

```sh
particulars retract clm_0191…a --reason "Port is 8443, not 443" \
    --superseded-by clm_0191…c
```

Retraction appends a `retracted:` block to the claim file, recording who, when, and
why. `recall` hides retracted claims by default; `conflicts` flags syntheses that
cite them as **stale** so they can be re-synthesised.

See [docs/review-workflow.md](docs/review-workflow.md) for the full flow and a
GitHub Action that runs `validate` and `index --check` on every PR.

## Teaching an agent the verbs

The binary carries two agent-facing skills, stamped with its own version so
skills and verbs cannot drift: `particulars` — the recall-before-assert loop, a
verb cheat-sheet, and rules for good claims and retractions — and
`particulars-reconcile` — syntheses, conflicts, and tensions held open, which a
harness loads only when there is reconciling to do. This is the recommended setup for
any harness with a shell; for one without, see
[Use from Claude Desktop](#use-from-claude-desktop-or-any-mcp-client). Install both
for your harness (`<s>` is each skill's name):

| `--harness` | Writes | With `--user` | Read by |
|---|---|---|---|
| `claude` (default) | `.claude/skills/<s>/SKILL.md` | `~/.claude/skills/<s>/SKILL.md` | Claude Code; GitHub Copilot in a project only |
| `copilot` | `.github/skills/<s>/SKILL.md` | `~/.copilot/skills/<s>/SKILL.md` | GitHub Copilot |
| `agents` | `.agents/skills/<s>/SKILL.md` | `~/.agents/skills/<s>/SKILL.md` | GitHub Copilot; the vendor-neutral Agent Skills location |
| `cursor` | `.cursor/rules/<s>.mdc` | — | Cursor |
| `agents-md` | one marker-bounded section in `AGENTS.md` holding both (`--file` to retarget, e.g. `GEMINI.md`) | — | Codex, Jules, Gemini CLI, Windsurf, Zed, Cursor, Copilot, … |

```sh
particulars skill install                      # this project: Claude Code (and Copilot)
particulars skill install --harness cursor     # Cursor rule
particulars skill install --harness agents-md  # section in AGENTS.md; the rest of the file is untouched
particulars skill install --user               # every project, Claude Code only
particulars skill install --user --harness claude --harness copilot  # every project, Claude Code and Copilot
particulars skill show --harness agents-md     # print any variant to pipe elsewhere
particulars skill show --skill particulars-reconcile
```

`--skill <name>` narrows `install` or `show` to one skill. After upgrading from a
release with a single skill, run `skill install` again: `--check` reports
`particulars-reconcile` as `missing` until you do.

**GitHub Copilot reads all three project skills directories** (`.claude/skills`,
`.github/skills`, `.agents/skills`) — install to exactly one, or it loads the
skills twice; `install` warns if it sees a second. **In your home directory it
reads only `~/.copilot/skills` and `~/.agents/skills`**, not `~/.claude/skills`,
so `skill install --user` with the default preset does not reach Copilot: use
`--harness copilot`, alongside `--harness claude` for both. Keep the skills in
only one of those two; `install --user` warns likewise. For a repository
serving several harnesses, `agents` is the neutral choice. `--dir <path>` writes one
skill's plain `SKILL.md` anywhere (the core unless `--skill` names another) (not useful for Cursor, which ignores `.md` in its rules
directory).

`install` never overwrites a skill file it did not write (pass `--force` once if
you copied it by hand before v0.2.1), and in `AGENTS.md` it owns only the region
between its markers. `skill install --check` verifies without writing (exit 4 on
drift) — handy in CI. The canonical texts live at
[`skills/particulars/SKILL.md`](skills/particulars/SKILL.md) and
[`skills/particulars-reconcile/SKILL.md`](skills/particulars-reconcile/SKILL.md).

For a zero-setup remote session, commit a `.dkf` pointer and add the Claude Code
`SessionStart` hook from
[`docs/examples/claude-settings.json`](docs/examples/claude-settings.json): it
installs the binary if missing and installs the skill, on every session start.

## Use from Claude Desktop or any MCP client

`particulars serve --mcp` serves one workspace over stdio (or, with `--http`,
over Streamable HTTP for hosted clients) with the DKF
specification's tool names (`claim_assert`, `knowledge_recall`, …) and results
identical to `--json`. The agent discipline travels in the server's `instructions`.
Claude Desktop users install the `.mcpb` bundle from the releases page and pick a
workspace folder — that is what the server is for: harnesses with no shell.

**In a harness that already has a shell — Claude Code, Cursor's agent — prefer the
skill and the CLI above.** The server's tools and instructions cost about 4,900
tokens of context in every session, while the skill stays collapsed to ~86 tokens
until something triggers it; the shell also composes (`recall --json | jq …`) and
resolves the workspace on every invocation rather than binding it at startup.
Reasoning, numbers, and the cases that do favour the server:
[`docs/mcp.md`](docs/mcp.md#which-should-i-use--the-mcp-server-or-the-skill-and-cli).

Details, tool table, and client configs: [`docs/mcp.md`](docs/mcp.md).

**An app that needs no model** reads the same views over plain REST:
`serve --api --http` adds `GET /api/v1/…` (recall, conflicts, unresolved, held
tensions, single objects, lineage, topics, status) to the listener, each with the same JSON as
`--json`, with ETags and an OpenAPI document. Run it with `--mcp` and the app and
the agent share one workspace and one write lock. See [`docs/rest.md`](docs/rest.md).

**ChatGPT desktop and Codex** install `particulars-<version>-plugin.zip` from the
releases page: an Agent Plugins package carrying this skill and a setup skill,
with no server inside. It needs the binary installed separately and runs only in
threads that execute locally. See [`docs/plugin.md`](docs/plugin.md).

**Microsoft 365 Copilot** is a different case again: it runs in Microsoft's cloud
and cannot reach a local server at all. There, merged knowledge is *exported* into
Microsoft Graph, where it is indexed and cited — `particulars export --format graph`,
pushed by a workflow when a knowledge pull request is merged. See
[`docs/graph.md`](docs/graph.md).

## Verbs

| Verb | Purpose |
|---|---|
| `init [dir] [--pointer]` | Create a workspace; `--pointer` also writes `./.dkf` pointing at it |
| `workspace` | Show the resolved workspace root and how it was found (`flag`/`env`/`dkf.yaml`/`pointer`) |
| `workspace pointer [dir] [--at D] [--force]` | Write a `.dkf` pointer to an existing workspace |
| `particular define --label L [--uri U] [--alias A]…` | Create or update a particular; idempotent on URI |
| `particular resolve <id\|uri\|label\|alias>` | Find particulars (label/alias case-insensitive) |
| `claim assert --subject P (--content T \| --content-file F\|-) --evidential observed\|inferred\|held [--basis ID]… [--author A] [--document D] [--document-author W] [--hash-document] [--quote Q] […]` | Record a claim with its warrant, optionally with checkable evidence; `--document-author` names who produced what was read (see [docs/provenance.md](docs/provenance.md)); `--basis` names the claims and syntheses an inferred claim was inferred from; `--unless-found "<words>"` writes nothing, and lists what is recorded, when an entry on the particular already contains every word (exit 0, `asserted: false`) |
| `retract <id> --reason R [--superseded-by id]` | Append a retraction block to a claim, synthesis, or merge (`claim retract` is an alias) |
| `particular merge <a> <b> [--reason R]` | Declare two URIs the same particular; writes `merges/mrg_….yaml` |
| `synthesis create --subject P --input id:role[:weight]… --unresolved U [--method M] [--concludes true\|false] […]` | Record a synthesis the agent has reasoned; a `positions` synthesis says whether it concludes, and the result names any held-open synthesis it `settles` |
| `recall [P] [--author W] [--topic T]… [--scope S] [--include-retracted] [--limit N \| --entry-limit N]` | Claims and syntheses in lineage order; current synthesis marked. `--author` returns what a particular asserted or is reported for, labelled `relations`. `--entry-limit` caps each particular's entries, keeping the current synthesis, then unsynthesised entries, then (with `--query`) matching ones, and reports `omitted` |
| `find <query> [--particular P] [--limit N] [--scope S] [--author W] [--include-retracted]` | The check before asserting: only the claims and syntheses whose content matches, each compact (id, particular, flags, topics, a 200-character excerpt around the match), whole-query matches first, then by the rarity of the words matched, 5 unless `--limit`, with `omitted`; also lists particulars the query names exactly |
| `topics [P] [--scope S] [--include-retracted]` | Topics in use, with assertion and particular counts |
| `show <id>` | One claim or synthesis whole, with the fields a `recall` entry has. A retracted one also carries `retraction`: when, why and by whom it was withdrawn, its `kind`, and `superseded_by`. It doesn't say whether the object is current; `recall` does |
| `lineage <id> [--depth N]` | Provenance tree of a claim or synthesis: synthesis `inputs` by role and inferred claims' `basis`, each object expanded once (`repeated: true` thereafter) |
| `conflicts [P] [--fail-on-conflicts]` | Unsynthesised claims and stale syntheses per particular, with the tensions held `open` |
| `unresolved [P] [--include-none] [--scope S]` | What each current synthesis admits it could not settle, oldest first |
| `open [P] [--scope S]` | The tensions held open across the workspace (or one particular), longest held first |
| `index [--check]` | Rebuild `index.yaml`, or verify it (exit 4 on drift) |
| `validate` | Structural and referential checks; exit 4 on errors |
| `serve [--mcp] [--api] [--workspace D] [--http ADDR [--http-token-file F]]` | Serve the workspace to an MCP client over stdio, or over Streamable HTTP with a bearer token (see [docs/mcp.md](docs/mcp.md#over-http)); `--api` adds read-only REST views on the same listener (see [docs/rest.md](docs/rest.md)) |
| `publish <id>… --scope S [--reason R]` | Share claims and syntheses more widely; writes a promotion record (widen-only, never cascades) |
| `export --format graph [--schema]` | Emit Microsoft Graph items so merged knowledge is searchable in M365 Copilot (see [docs/graph.md](docs/graph.md)) |
| `export --format dot\|mermaid [--subject P]` | Draw the workspace: one particular's dialectic, or a map of them all (see [docs/visualise.md](docs/visualise.md)) |
| `skill show` / `skill install [--harness P]… [--user\|--dir D] [--file F] [--force] [--check]` | Print or install the embedded agent skill for Claude Code, Copilot, Cursor, or AGENTS.md |
| `version` | Binary version, the formats it reads (`dkf/0.1`, `dkf/0.2`), and the one it writes (`dkf/0.1`) |

Run `particulars <verb> --help` for every flag.

### Subjects and URIs

Wherever a verb takes a particular, pass an id, URI, label, or alias. Ambiguity is
an error (exit 2) listing the candidates.

Without `--uri`, `particular define` mints one from the label:
`<base-uri><slug>` when `dkf.yaml` sets `workspace.base-uri`, otherwise
`urn:dkf:<workspace-id>:<slug>`. The same label therefore always resolves to the
same particular across sessions. For things that already have a global identifier —
Wikidata, ORCID, a GitHub URL — pass it with `--uri`.

### Provenance

Every `source` (on claims, syntheses, retractions, and merges) needs at least one of
`author` or `harness`; an agent acting alone is a valid source. Syntheses additionally
require `source.harness`. Files written by v0.1.x carried `produced-by` on syntheses;
they are still read (as `source`) and `validate` marks them `legacy_produced_by`.

### Merges

`particular merge` declares that two URIs denote the same thing and writes a small
record — nothing is moved or rewritten. Non-retracted merges are symmetric and
transitive, so merged particulars form an equivalence class that `recall`,
`conflicts`, and `lineage` operate over; each claim keeps its own `subject`. Either
side may be a URI with no local particular, which is how a workspace bridges to a
public identifier. Undo a merge with `retract <mrg_id>`.

### Conflicts are structural

`conflicts` does not judge whether two statements contradict. For each particular (or
merge class) it computes:

- **current** — the most recent non-retracted synthesis, by `timestamp` then id
- **unsynthesised** — non-retracted claims and syntheses not reconciled into it
- **stale** — syntheses that cite a retracted input, directly or transitively
- **open** — tensions held on purpose: `positions` syntheses with `concludes: false`
  in the lineage of `current`, until a synthesis carrying `concludes` cites one
  directly. One with `concludes: true` settles it; one with `concludes: false`
  carries it forward and is listed in its place. A `reconciliation` or
  `qualification` that cites it, because it was `current`, leaves it open.

and reports the particular when there is something to reconcile. `open` is returned
with each report but never causes one: a tension held on purpose is not outstanding
work. Deciding whether an unsynthesised claim extends or contradicts the current belief
is the agent's call. `recall` marks the same facts on each entry (`current`,
`unsynthesised`, `open`), and a `current` that is also `open` is held open, not the
belief. `particulars open` lists every held tension across the workspace, longest
held first.

`synthesis create --method positions` requires `--concludes`: `true` when the synthesis
reaches a judgement, `false` when the person keeps the tension and has chosen nothing.
Every other method refuses it. A `positions` synthesis written before the field existed
is read as concluding, and `validate` counts them in one informational
`positions_without_concludes` line.

A synthesis that settles everything still needs `--unresolved`; the conventional value
is the exact string `None identified`.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | success |
| 1 | runtime error (IO, already exists, already retracted) |
| 2 | usage error (bad flags, invalid values, ambiguous subject) |
| 3 | not found (unknown id, unresolvable subject, no `resolve` match) |
| 4 | check failed (`validate`, `index --check`, `conflicts --fail-on-conflicts`) |
| 5 | no workspace found |

With `--json`, success writes one JSON object to stdout; failure writes
`{"error": {"code": "...", "message": "..."}}` to stderr and nothing to stdout.
Check-style verbs (`validate`, `index --check`, `conflicts --fail-on-conflicts`)
write their report to stdout *and* the error envelope to stderr on exit 4.

## Configuration

**Workspace selection:** `--workspace <dir>`, else `$DKF_WORKSPACE`, else the nearest
ancestor directory containing `dkf.yaml` — or a `.dkf` pointer file whose first line
is the path to the workspace. An explicit directory may likewise be either the
workspace root or one holding a `.dkf` pointer to it. `particulars workspace` shows
what was resolved and how.

A workspace kept in a subdirectory of a repository (the `knowledge/` convention) is
invisible to upward discovery from the repo root; a pointer fixes that:

```sh
particulars init ./knowledge --pointer     # at creation: writes ./.dkf containing "knowledge"
particulars workspace pointer ./knowledge  # afterwards: same file, workspace already exists
particulars workspace                      # → …/knowledge  via: pointer
```

The path is written relative when the workspace is inside the pointer's directory,
so the file survives being cloned elsewhere, and absolute when it is not — in which
case it is machine-specific and should stay out of git.

A workspace can teach agents its own conventions — topic vocabulary, local
naming — via `dkf.md` at the root (or `workspace.conventions: <file>` in
`dkf.yaml`): `serve --mcp` delivers it with the `initialize` instructions and
lists it as a resource, so it reaches MCP-only clients that never read the
repository, and `particulars workspace` shows which file applies.

The DKF specification blesses both `.dkf` and `dkf.md`; a reader that ignores
them still finds the workspace by walking up from inside it. `workspace.base-uri`, if set, must end in
`/` (`init` adds it if missing).

**Authors are particular references.** `source.author` (and a document's `author`)
may be a particular id, URI, or bare name; readers resolve names by label or
alias at read time, so defining a particular with alias `ben` retroactively
attributes every claim already carrying `author: ben`, no file changing. Writers
prefer the URI: a value resolving to exactly one particular is written as that
particular's `uri` — the identifier that survives leaving the workspace, frozen
at the moment it was unambiguous. An unknown `par_` id is refused; an explicitly
given ambiguous name is refused with the candidates; an ambiguous or unknown
default is written unchanged (and `validate` aggregates it). People are defined
deliberately — `init` never mints the author's particular; run
`particular define --label "Ben Fortuna" --uri <chosen-uri> --alias ben` once,
with the URI its owner is willing to be cited under.

**Provenance defaults** for `source.author`, `harness`, `model`: explicit flag, then
`$DKF_AUTHOR` / `$DKF_HARNESS` / `$DKF_MODEL`, then `dkf.yaml`:

```yaml
# dkf.yaml
format: dkf/0.1
workspace:
  id: 0191…                                  # UUIDv7 minted at init
  base-uri: https://example.com/particulars/ # optional
defaults:
  scope: personal                            # personal | organisation | public
  source:
    author: ben
    harness: claude
```

## Identifiers and files

Object ids are `<prefix>_<uuidv7>` — `par_`, `clm_`, `syn_`, `mrg_` — lowercase and
time-ordered, so `ls claims/` is a chronological log and new files cluster at the
end of a PR diff. Ids written by other implementations are accepted on read.

Files are written with keys in spec order, 2-space indentation, literal block
scalars for multi-line text, and RFC 3339 UTC timestamps. The same object always
serialises to the same bytes.

`index.yaml` is a derived cache. Every mutating verb keeps it current; if a merge
conflicts on it, run `particulars index` rather than resolving by hand.

**Layouts.** `dkf.yaml`'s `format` names the layout, and the CLI never infers it
from the directories. `dkf/0.2`, declared by DKF v0.2 and what `init` writes,
shards every type directory by the month the id was minted —
`claims/2026-11/clm_….yaml`, with `legacy/` for ids that are not UUIDv7 — and
`validate` reports a file outside the month its id derives as
`misplaced_file`. `dkf/0.1` is the flat layout (`claims/clm_….yaml`, one
`index.yaml`); the CLI reads and writes it unchanged, and
`init --format dkf/0.1` creates one for collaborators or CI pinned to a binary
before v0.20.0, which refuse `dkf/0.2` by name. Any other `format` is refused.

In a `dkf/0.2` workspace the index is a root `index.yaml` — the current and
previous month's entries and retractions, and a `segments` list — plus one
`index/<YYYY-MM>.yaml` per **sealed** month (any month two or more before the
newest id's) and `index/legacy.yaml`. Every write touches only the root, or
the legacy document; the first mint of a new month seals the month before last
into its segment, and a sealed segment is never rewritten. A branch that stays
open across two month boundaries and is then merged lands a file in a sealed
month: `validate` fails with `late_merge`, and the remedy is to re-mint the
branch's objects before merging.

**Migrating a workspace.** `particulars migrate --dry-run` lists the moves, the
months that will seal, and any legacy ids; `particulars migrate` then rewrites
`format` in `dkf.yaml` (that one line — comments and other keys are kept),
renames every object file byte-identical to its month directory, and
regenerates the index. Nothing an object asserts changes, so git records
renames and signatures still verify. It refuses, writing nothing, while any
file fails to load or a type directory holds other subdirectories with YAML in
them. The format is rewritten first so that a migration cut short is loud —
every unmoved file is reported as misplaced — and running `migrate` again
finishes it. Merge or close open branches first: one opened before the
migration adds flat files, and needs `particulars migrate` run on it after
rebasing onto the migrated main. Commit the renames, `dkf.yaml`, and the index
together, and pin CI to v0.20.0 or later. Restart any running
`particulars serve --mcp` — quit Claude Desktop fully, for one — since a server
reads `dkf.yaml` once at startup: until it restarts it still sees the old
layout, so the migrated workspace looks empty.

`validate` also checks time in either layout: an id or timestamp later than
the validator's clock warns (`future_time`), and an id two or more months ahead
fails (`far_future_id`), since under `dkf/0.2` it would seal the month every
correct writer is minting into.

## Scope of this release

Implemented: the eight non-federation tools from the DKF spec plus `particular_merge`
— as CLI verbs and as MCP tools (`serve --mcp`) — and `init`, `index`, `validate`,
`topics`, `skill`, `workspace`, `publish`, `open`, `find`, `show`, `serve --mcp --http` for hosted
clients, and read-only REST views (`serve --api`). Not yet: `feed_index`, signing, OAuth or scoped tokens over HTTP, and
keeping a hosted workspace durable (committing and pushing it is the
deployment's job).

## Development

```sh
make test     # go test ./...
make lint     # go vet + golangci-lint
make cross    # darwin/linux/windows × amd64/arm64 → dist/
```

Packages: `internal/dkf` (format: types, ids, codec, field validation — no IO),
`internal/store` (workspace, files, retraction append, index), `internal/query`
(resolve, recall, lineage, conflicts, validate), `internal/cli` (cobra front-end).

## License

MIT — see [LICENSE](LICENSE). The DKF specification itself is CC0.
