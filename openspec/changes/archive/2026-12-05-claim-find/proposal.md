## Why

Before an agent saves a claim, it checks whether the workspace already holds it. The only tool for that today is `knowledge_recall` by query, which answers a different question: "what is believed about the things this query names". Measured after v0.22.0, `knowledge_recall{query: "latency", entry_limit: 5}` returned 10 entries and about 12k characters (about 1.2k per entry). Only 1 of the 10 entries mentioned latency. The rest were the matched particular's current synthesis and newest claims, about cost and pricing.

The cap does what the DKF spec says. *Bounding a recall* keeps `current` and unsynthesised entries ahead of matched ones, because a recall that shows a match without the belief misleads. The spec also passed over returning only matched entries when it chose `entry_limit` (nodelogicau/particulars#38, fix (a)). So `knowledge_recall` is the wrong place to make the check smaller.

A particulars-only tool can answer the check's own question, "have I already written something like this?", the way `workspace_status` and `open_list` extend the DKF tool set without changing it.

## What Changes

- **New: `claim_find`** (MCP), **`particulars find`** (CLI) and **`GET /api/v1/find`** (REST).
  - **Input:** a query, plus optional `particular`, `limit` (default 10), `scope`, `author` and `include_retracted`.
  - **Matching:** the same lexical baseline as recall by query (label, alias and content, any term, case-folded).
  - **Output:** only the claims and syntheses whose `content` matched, ranked by how well each entry matches. Each entry carries `{id, type, subject, label, current, unsynthesised, open, topics, timestamp, excerpt}`. `excerpt` is the first 200 characters of `content`. `source`, `basis`, `inputs`, `unresolved` and the full `content` are left out; the id leads to them through `knowledge_recall` or `lineage_trace`.
  - The output also lists, compactly, the particulars whose label or alias the query names exactly, so the agent can choose a subject without a separate `particular_resolve`.
  - It reports how many matched entries `limit` left out.
- **Skill loop:** before asserting, the agent runs `find` first. `recall` stays the tool for "what is believed, and what disputes it". The `knowledge_recall` description points at `claim_find` for the duplicate check.
- **Not changed:** `knowledge_recall` and every other DKF tool.

Estimated output for the "latency" check: 1 entry and roughly 400 characters, down from about 12k. The round trip is unchanged.

## Non-goals

- **Merging the check with `claim_assert`** (assert-or-link). It would change a DKF tool's behaviour, or leave retracted duplicates in history. Once `claim_find` is small, it can run in the same round as the other reads the turn needs.
- **The `withDataText` double copy** (JSON sent as text as well as `structuredContent`). Whether the claude.ai bridge forwards both to the model needs checking first.
- **Field projection on `knowledge_recall`.** That's a question for the DKF spec (#38), not this change.
- **Semantic matching.** `find` uses the lexical baseline only, like recall by query.

## Capabilities

### New Capabilities
- `claim-find`: finding the claims and syntheses whose content matches a query, as compact entries, by `particulars find`, the MCP tool `claim_find` and `GET /api/v1/find`. A particulars extension.

### Modified Capabilities
- `mcp-server`: registers `claim_find` as a read-only tool, and points `knowledge_recall`'s description at it for the check before saving.
- `rest-api`: serves `GET /api/v1/find`.

## Impact

- **Code:**
  - `internal/query`: a `Find` over the query baseline, reusing `parseQuery`, `matches` and `resolveQuery`.
  - `internal/view`: `FindParams` with its check, and the result and summary.
  - `internal/cli`: the `find` command.
  - `internal/mcp`: the `claim_find` tool and the description change.
  - `internal/api`: the route and `openapi.json`.
- **Skill:** `skills/particulars/SKILL.md` (the loop, the table, and the guidance). The installed copy is regenerated with `skill install --force` from a binary built from HEAD.
- **Docs:** README command table, `docs/mcp.md`, `docs/rest.md`, CHANGELOG.
- **No format change, nothing breaking.** No file is read or written differently, and no existing tool's output changes.
