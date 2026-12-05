## 1. Ranking

- [x] 1.1 In `query.Find`, compute `N` and `df` per distinct folded term over the hits after filters. Score each hit as the sum of `math.Log(N/df)` over its contained terms, in query-term order.
- [x] 1.2 Sort on whole-query match, then score (descending), then `at` (descending), then id (descending). Leave the match set unchanged.
- [x] 1.3 Set `DefaultFindLimit = 5`.

## 2. Excerpt

- [x] 2.1 Add a rune-by-rune fold that returns the folded string and a map from folded byte offset to original rune index. If it doesn't equal the whole-string fold, fall back to the leading excerpt.
- [x] 2.2 Choose the anchor: the whole query if it occurs, otherwise the first occurrence of the contained term with the lowest `df` (ties by query order). Map the anchor's folded range to original code points.
- [x] 2.3 Build the window:
  - leading excerpt when the anchor ends by code point 200;
  - otherwise start at anchor − 60, clamped so the window holds 200 code points;
  - `…` on each cut side.

## 3. Tests

- [x] 3.1 In `internal/query/find_test.go`, cover every scenario in `specs/claim-find/spec.md`: rare word first, a word in every match weighs nothing, recency ties, the default limit of 5, and the excerpt cases (early, late, near the end, rarest term anchors, `ß` folding, short).
- [x] 3.2 Update the existing CLI, MCP and REST tests that assume the default of 10 or the old order.

## 4. Descriptions, skill and docs

- [x] 4.1 Update the CLI `find` long help and the `--limit` flag text; `claim_find`'s description and `limit` schema text; the `limit` description in `openapi.json`.
- [x] 4.2 Update the skill's table row ("5 unless `--limit`", rarest words first, the excerpt shows the match) and its guidance paragraph. Regenerate the installed copy with `skill install --force` from a HEAD build, then run `skill install --check`.
- [x] 4.3 Update the README `find` row, the `docs/mcp.md` `claim_find` row, and the CHANGELOG Unreleased entry.

## 5. Verify

- [x] 5.1 Re-run `find "MCP tool latency payload size"` on `particulars-personal` and `find latency` on both workspaces. Record the ranks of the latency claims and whether each excerpt contains the matched word.
- [x] 5.2 Run `go test ./...`, `golangci-lint run ./...` and `gofmt -l .`.
