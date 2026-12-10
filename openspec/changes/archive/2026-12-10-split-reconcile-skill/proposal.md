## Why

The agent skill is one 343-line body. A harness that loads it to record a single fact also loads every rule for syntheses, held-open tensions, scope inheritance and lineage, which matter only when knowledge is being reconciled. Agent Skills harnesses already disclose progressively: they hold each skill's `name` and `description` in context and load a body only when a task matches it. A single skill cannot benefit from that. Splitting out reconciling, the largest situational part of the discipline, keeps the always-loaded core small and gives reconciling its own trigger. It also gives the source tree a multi-skill layout, which later use-case skills and serving skills over the MCP Skills extension can build on.

## What Changes

- The skill becomes a **set** of two skills, both embedded in the binary:
  - `particulars` (core): the register, the loop, setup, the capture verbs, rules for claims and particulars, retraction, git, and a capture example.
  - `particulars-reconcile` (new): the rules for syntheses (roles, methods, `positions` and `--concludes`, held-open tensions, `settles`, scope inheritance, staleness), reading `conflicts`, `unresolved`, `open` and `lineage`, the zsh `--input` caution, and a worked reconcile example.
- The core skill keeps `conflicts` and `unresolved` in its loop and carries a short pointer to `particulars-reconcile`. Its trigger description is unchanged in intent. The new skill has its own description, which triggers on disputed or unsynthesised claims, on a request to reconcile or review what is believed, and on revisiting held tensions.
- Both skills share the binary's version stamp and ownership marker. The name is hyphenated because Agent Skills requires the directory name to equal `name`.
- `skill install` installs **the whole set** for every preset by default:
  - SKILL.md presets (`claude`, `copilot`, `agents`) write one directory per skill.
  - `cursor` writes one `.mdc` per skill.
  - `agents-md` writes both bodies inside the one marker-bounded section.
- `skill show` and `skill install` gain `--skill <name>` to select one skill. `skill show` still prints the core skill by default. `--dir` installs a single skill (core unless `--skill` names another).
- `--check` covers every skill in the set. An installation made before this change reports `particulars-reconcile` as `missing` (exit 4) until `skill install` is run again.
- **BREAKING** (JSON shape): a default `skill install --json` now produces two targets, so the result no longer flattens a single target's `path`/`created`/… to the top level. Each entry in `targets` gains a `skill` field. The flattened shape remains whenever exactly one target results.
- The Copilot duplicate-location warning covers every skill in the set.
- MCP `instructions` and the `particulars-discipline` prompt carry the core body followed by the reconcile body, so MCP clients receive the same discipline as before. Only the order and the pointer line differ.
- The plugin package ships `skills/particulars-reconcile/SKILL.md`, byte-identical to `skill show --skill particulars-reconcile`.
- The repository's installed copies, `.claude/skills/particulars/SKILL.md` and the new `.claude/skills/particulars-reconcile/SKILL.md`, are regenerated from a binary built from HEAD, and the CI check covers both.

Out of scope, recorded as future work:
- Serving the set over the MCP Skills extension (`io.modelcontextprotocol/skills`: `skills/list`, `skills/get`, `skill://` URIs, digest manifests). This waits on a go-sdk spike, because v1.7.0 and v1.9.0 have the generic `extensions` capability map but no skills methods. It also waits on host support.
- A `particulars-curate` skill (merge, retract, topic hygiene) and use-case skills, to be added only when a separate trigger justifies one.

## Capabilities

### New Capabilities
None. The new skill is distributed by the existing `skill-distribution` capability.

### Modified Capabilities
- `skill-distribution`: the embedded skill becomes a set of two skills. Show, install, check, Cursor and AGENTS.md rendering, and the Copilot warning all operate on the set, and `--skill` selects one. The content requirement about `positions` synthesis moves to `particulars-reconcile`, and the core skill must point to it.
- `mcp-server`: instructions and the prompt carry every skill body in the set, core first, instead of the single skill body.
- `plugin-package`: the package contains `skills/particulars-reconcile/SKILL.md`, which must match the binary, and the build validates its frontmatter.

## Impact

- `skills/`: a new `skills/particulars-reconcile/SKILL.md`. The core SKILL.md loses the sections that move. The embedding package changes from one file to a set.
- `internal/cli/cmd_skill.go`: presets resolve per skill, plus `--skill`, the multi-target results, check, and warnings.
- `internal/mcp/server.go`: `instructions()` concatenates the set.
- `scripts/build-plugin.sh`, `.github/workflows/ci.yml` (plugin diff and installed-copy check), `Makefile` (`skill install --force`).
- `.claude/skills/particulars-reconcile/SKILL.md` (new installed copy).
- Docs: README skill section, `docs/mcp.md` (token cost table), `docs/plugin.md` (package tree), CHANGELOG.
- Dogfood workspaces and users who installed the skill must re-run `particulars skill install` after upgrading. Their CI `--check` fails until they do.
- The Claude Desktop `.mcpb` bundle is unaffected. It carries the binary and receives the set through MCP instructions.
