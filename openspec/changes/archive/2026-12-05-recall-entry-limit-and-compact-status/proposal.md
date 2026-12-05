## Why

Memory tools add about 10–30 s to each agent turn, and the server isn't what's slow. Measured over stdio on v0.21.0, `workspace_status` takes about 115 ms and `knowledge_recall` under 30 ms. The time goes on bridge round trips and on the model re-reading large results on every later step.

The results are large:
- `knowledge_recall{particular_id: "particulars-cli"}` in `particulars-knowledge` returns 73 entries and 82 KB. Only 2 of those entries matter for "what is believed now": the current synthesis and one unsynthesised claim.
- `workspace_status` in `particulars-personal` returns 31 KB. Most of it is the ID list of every unsynthesised claim across 55 conflicts, plus 58 uncommitted paths.

The DKF specification already defines the bound for recall: `entry_limit` (nodelogicau/particulars `recall-entry-limit`, documented 2026-11-14, closing the first point of #38). The CLI doesn't implement it yet. `workspace_status` is a particulars extension, so its shape is ours to change.

## What Changes

- **`entry_limit` on recall, implemented exactly as the DKF spec defines it.**
  - Where it's accepted: `knowledge_recall` (MCP), `particulars recall --entry-limit <n>` (CLI), and `entry_limit` on `/api/v1/particulars/{ref}` and `/api/v1/recall` (REST).
  - With `particular_id` or `query` it caps the entries each particular returns.
  - Entries are kept in this order: `current`, then unsynthesised, then matched (by query only), then the rest. Within each tier the most recent come first. Kept entries are returned in lineage order.
  - Each particular reports `omitted`, which ignores entries removed by filters.
  - There's no default cap. A non-positive or non-integer value is refused with a usage error.
- **The skill and the `knowledge_recall` description tell agents to pass `entry_limit` routinely.** The spec forbids a server-side default, so a smaller result has to come from the caller. The skill recommends `entry_limit` instead of the by-particular `--limit`, which keeps the most recent N in lineage order and can cut the current belief.
- **BREAKING: `workspace_status` is compact by default.**
  - `conflicts` becomes a summary: total particulars in conflict, total unsynthesised, total stale, then the 10 highest-priority particulars as `{particular, label, current, unsynthesised: <n>, stale: <n>, open: <n>, priority}`, with the remainder counted in `omitted`.
  - `git.uncommitted` becomes a count.
  - `detail: true` (MCP) and `?detail=true` (REST `/api/v1/status`) return today's full shape, with complete conflict reports and paths.
  - Measured on `particulars-personal`, this takes the result from 31 KB to about 2 KB.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
- `knowledge-query`: adds `--entry-limit` to recall by particular and by query, as the DKF `recall-entry-limit` requirements define it.
- `mcp-server`: `knowledge_recall` accepts `entry_limit`. `workspace_status` returns the compact summary by default and the full reports with `detail`.
- `rest-api`: `entry_limit` on the two recall views; `detail` on `/api/v1/status`.

## Impact

- **Code:**
  - `internal/view` (`RecallParams`, `Recall`, `Status`)
  - `internal/query` (the tiered cap over recall entries; `RecallQuery` per particular)
  - `internal/cli/cmd_query.go` (flag)
  - `internal/mcp` (`recallIn`, `statusIn`, tool descriptions)
  - `internal/api` (parameters, `openapi.json`)
- **Skill:** `skills/particulars/SKILL.md`. The installed copy is regenerated with `skill install --force` from a binary built from HEAD; CI checks its body.
- **Consumers of `workspace_status` / `/api/v1/status`:** anything that reads `conflicts[].unsynthesised` as a list, or `git.uncommitted` as paths, must pass `detail`. Known consumers to check before release: the reflective planning app (REST) and the MCP bundle tests (`mcp-bundle` spec only checks the reported workspace).
- **No format version.** No file is read or written differently, and a call without the new parameters returns what it did before, except `workspace_status`.
