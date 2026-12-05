## Why

`claim_find` (v0.23.0) made the check before asserting about 90% smaller for a single distinctive word. Feedback from use in claude.ai, which I reproduced on `particulars-personal`, found three things still wrong with it:

- **Common words win.** `find "MCP tool latency payload size"` matches 92 entries. "mcp" occurs in 45 of them and "tool" in 68. Today entries are ranked by how many query words they contain, so entries with "mcp" and "tool" lead, and neither latency claim makes the top 10. Each of those claims contains only 1 or 2 of the 5 words, so a rule like "require half the words" would drop them altogether.
- **The excerpt misses the match.** The excerpt is the first 200 characters of the content. In the `latency` search, neither excerpt contained the word, so the caller couldn't tell a duplicate from a passing mention without a second call.
- **10 is too many for a duplicate check.** 3–5 results are enough, and the default sets the worst-case size of the response.

## What Changes

- **Rank by how rare each word is among the matches.** Whole-query matches still come first. After them, each entry scores the sum of `ln(N / df)` over the query words its content contains:
  - `N` is the number of matching entries after filters;
  - `df` is the number of those entries that contain the word.

  Ties fall to the most recent `timestamp`, then the higher id. The score is computed from the workspace alone, with no stopword list, locale or model, so every run over the same files gives the same order.

  Simulated on `particulars-personal` with the full recall content, both latency claims rank in the top 4 for the query above, where today neither is in the top 10.
- **Centre the excerpt on the match.** The excerpt is anchored on the first occurrence of the whole query, if the entry contains it, or otherwise of the rarest query word the entry contains. When that occurrence ends within the first 200 code points, the excerpt is unchanged from today. Otherwise it's a 200-code-point window that starts 60 code points before the occurrence, with `…` marking each side that was cut.
- **Default `limit` 5**, down from 10.
- **The match set is unchanged.** It's still exactly the entries `recall --query` marks `matched`, and the output shape is the same. Callers see a different order, a different excerpt, and fewer entries by default.

## Non-goals

- **Changing which entries match** (a minimum number of words, word boundaries, stemming). The match set stays tied to recall by query, so the two tools agree and a DKF change to the baseline reaches both.
- **A combined find-and-assert call**, such as a similar-claims field on the `claim_assert` result. That could come later, once there's data on how often the check finds a duplicate.
- **Ranking in `knowledge_recall`.** Rarity ranking for recall by query is point 2 of nodelogicau/particulars#38, and that's the spec's decision.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
- `claim-find`: the order (rarity score after whole-query matches), the excerpt (anchored on the match), and the default limit (5).

## Impact

- **Code:** `internal/query/find.go` (scoring and the excerpt window), `internal/query/find_test.go`, CLI `--limit` help, `claim_find`'s description and its `limit` schema text, and the REST `limit` description in `openapi.json`.
- **Skill:** `skills/particulars/SKILL.md` (the table row says 5, and the guidance on choosing words), plus the regenerated installed copy.
- **Docs:** README, `docs/mcp.md`, CHANGELOG.
- **Not breaking:** no field is added or removed, and the same entries match.
