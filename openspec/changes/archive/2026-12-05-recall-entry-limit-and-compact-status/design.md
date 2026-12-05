## Context

The CLI, MCP and REST all go through `internal/view`, so each change below is made once in the view and exposed by three thin front-ends.

How the result size was measured (v0.21.0, `serve --mcp` over stdio, no bridge):

| Call | Workspace | Server time | Structured result |
|---|---|---|---|
| `knowledge_recall{particular_id: particulars-cli}` | particulars-knowledge | 28 ms | 85 KB (73 entries; content 39 KB, source 11 KB, inputs 8 KB) |
| `workspace_status` | particulars-personal | ~115 ms | 31 KB (55 conflicts, 58 uncommitted) |
| `workspace_status` | particulars-feeds | ~115 ms | 8 KB (22 conflicts) |

The recall cap is fully specified upstream (`~/IdeaProjects/particulars/openspec/specs/recall-entry-limit/spec.md`, README "Bounding a recall"). This change implements that specification, and it also forbids an implementation default. `workspace_status` is a particulars extension and isn't in the DKF tool set.

## Goals / Non-Goals

**Goals:**
- `entry_limit` conforms to the DKF spec's scenarios exactly, on CLI, MCP and REST.
- Agents get small recall results in practice, through what the skill and the tool description tell them to pass.
- `workspace_status` stays small however many conflicts or uncommitted files a workspace has.

**Non-Goals:**
- A server-side default for `entry_limit`, which the spec forbids.
- Field projection on recall entries, such as dropping `source` or `content`. Not specified upstream; to be revisited only if capped results are still too large.
- Stopping MCP results being sent twice (`withDataText` text plus `structuredContent`). That's a separate change and depends on what each client passes to the model.
- A combined assert-and-recall tool, or returning context from `claim_assert`. A possible follow-up.
- Changing the existing by-particular `--limit`.

## Decisions

**1. Cap after filtering and marking, as one shared function.** *As built:* the function is `query.CapEntries`, not a view helper. `particulars recall` calls `query` directly rather than `view.Recall`, so the cap had to live where both reach it. `view.CheckEntryLimit` and `view.CapRecall` hold the validation and the by-particular wrapping that both use. The cap needs an entry's real timestamp, not its formatted string, so `query.Entry` carries an unexported `at`.
`query.Recall` already returns entries in lineage order, filtered, and marked `current`, `unsynthesised`, `matched` and `open`. The cap is one function, `capEntries(entries, n, byQuery) (kept, omitted)`, which works like this:
- Rank each entry by tier: current = 0, unsynthesised = 1, matched (by query only) = 2, everything else = 3.
- Sort by tier, then by timestamp descending, then by id descending.
- Take the first `n` and return them in their original lineage order.

Recall by particular applies it to the single response. Recall by query applies it to each particular's response, after the particulars are ranked and `limit` is applied. Upstream requires that the cap never changes which particulars are returned.
*Alternative considered:* pushing the cap into `query.Recall` (`RecallOptions`). Rejected: the marks need the full lineage to compute, and `omitted` has to count after filters and before the cap. Capping last gets both right by construction.

**2. Marks come from the uncapped response.** `unsynthesised` and `current` are computed before the cap, so a kept entry is marked exactly as it would be without the cap. The top-level `open` is "the ids of the returned entries marked open", so it shrinks with the cap. That follows the wording of the `knowledge-query` requirement and isn't a new rule.

**3. Where `entry_limit` applies.**
- **Without `particular_id` or `query`** (topic-only or author-only recall), `entry_limit` is a usage error. The upstream spec defines it only "called with `particular_id` or with `query`", and those results aren't grouped by particular, so there's nothing for `omitted` to belong to.
- **With `particular_id`, together with `limit`,** it's also a usage error. The existing `limit` keeps the most recent N in lineage order, and the two caps would compose ambiguously. The skill steers agents to `entry_limit`. With `query`, `limit` counts particulars and composes with `entry_limit` as the spec says.

**4. Validation.** CLI: `--entry-limit` is an int flag. `0` and negatives are refused, and "not given" is told apart by `cmd.Flags().Changed`, not by the zero value. MCP: `entry_limit` is `*int`, so absent and 0 are distinct, and 0 or less is a usage result. REST: a non-integer, 0 or a negative is a usage error with HTTP 400.

**5. Shape of the compact `workspace_status`.**
```json
"conflicts": {
  "particulars": 55, "unsynthesised": 412, "stale": 3,
  "top": [{"particular": "par_…", "label": "…", "current": "syn_…",
           "unsynthesised": 14, "stale": 0, "open": 1, "priority": 15}],
  "omitted": 45
},
"git": {"checkout": "…", "uncommitted": 58}
```
- `top` holds the first 10 reports in the existing priority order.
- The per-particular counts keep the field names of the full report. A consumer reads a number in compact mode and a list in `detail` mode; the mode is chosen by the caller, so the caller always knows which.
- Measured on particulars-personal: about 2 KB, against 10 KB for an uncapped list of counts and 31 KB today.

*Alternatives considered:*
- Counts for every particular, uncapped: still 10 KB at 55 conflicts, and it grows with the workspace.
- Distinct field names, such as `unsynthesised_count`: more explicit, but two vocabularies for one concept.
- Keeping the full shape by default and adding `compact: true`: agents don't set optional flags, so the default has to be the small one.

**6. `detail` restores today's shape exactly.** `workspace_status{detail: true}` and `/api/v1/status?detail=true` return the current structure (full `query.Report` list and `uncommitted` paths), so existing consumers migrate by adding one parameter.

**7. The text summary is unchanged.** The `Result.Summary` line already gives counts and stays as it is.

**8. Guidance for agents.**
- The `knowledge_recall` description says to pass `entry_limit` (5 is a good default) unless the full history is wanted.
- The SKILL.md recall rows use `--entry-limit 5`, and the skill explains `omitted` and how to get the rest.
- The `workspace_status` description names `detail`.
- The installed skill copy is regenerated from a binary built from HEAD.

## Risks / Trade-offs

- **Held-open syntheses can be cut.** An `open: true` entry that is neither current nor unsynthesised falls into tier 4. → `open_list` and the compact status's per-particular `open` count still show it. Note the gap upstream (a possible "open" tier) instead of changing the order locally: the order is spec'd so that every implementation returns the same entries.
- **Breaking default for `workspace_status` consumers.** → Mark it BREAKING in the CHANGELOG. Check the reflective planning app and in-repo tests before release. `detail` is a one-parameter fix.
- **More unsynthesised entries than the cap.** The oldest disputes are cut. → `omitted` shows it, and the skill tells agents to raise the cap or recall without one before synthesising.
- **The cap shrinks the response but not individual entries.** One huge synthesis is still huge. → Out of scope (field projection, see Non-Goals).

## Migration Plan

Release as a minor version. The CHANGELOG entry calls out the `workspace_status` default change and the `detail` parameter. Regenerate the OpenAPI document and the installed skill. Rollback is a version pin; no data is touched.

## Open Questions

- Should upstream add a tier for `open` entries? Raise it on nodelogicau/particulars#38 alongside its remaining point.
- Is 10 the right size for `top`, and should it be a parameter (`conflicts_limit`)? It starts fixed; a parameter can be added if anyone asks.
