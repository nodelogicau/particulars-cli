## 1. Entry cap in the view layer

- [x] 1.1 Add `capEntries(entries []query.Entry, n int, byQuery bool) (kept []query.Entry, omitted int)` in `internal/view`. Rank entries by tier (current, unsynthesised, matched only when byQuery, rest), sort by timestamp descending then id descending, take n, and return them in their original lineage order
- [x] 1.2 Unit-test `capEntries` against every DKF `recall-entry-limit` scenario: belief survives, disagreement before history, recency within a tier, id tie-break, lineage order kept, cap larger than lineage, withdrawn entries last, merge class
- [x] 1.3 Add `EntryLimit *int` to `view.RecallParams`. In `Check()`, refuse a value below 1, refuse it without `Particular` or `Query`, and refuse it with `Particular` plus `Limit`, each with a usage error
- [x] 1.4 Recall by particular: apply the cap after `query.Recall` and its marks. Build the top-level `open` from the kept entries and add `omitted` only when `EntryLimit` is set. Keep the summary line accurate (it reports the kept count and the current entry)
- [x] 1.5 Recall by query: apply the cap to each particular's entries after ranking and `limit`, and add per-particular `omitted` (struct field with `omitempty`-safe handling, so 0 is still emitted when a cap is set). Leave the top-level `omitted` unchanged
- [x] 1.6 Test that filter-removed entries are not counted (`scope public` scenario), and that adding `entry_limit` doesn't change which particulars a query returns or their order

## 2. Front-ends for entry_limit

- [x] 2.1 CLI: add `--entry-limit` to `recall` in `internal/cli/cmd_query.go`, and pass it only when `cmd.Flags().Changed("entry-limit")`. Add CLI tests for exit 2 on 0, on a negative value, on topic-only recall, and on `--limit` together with `--entry-limit`
- [x] 2.2 MCP: add `EntryLimit *int` to `recallIn` with a jsonschema description. Update the `knowledge_recall` description: pass `entry_limit` (5 is a good default) for the belief and what disputes it; `omitted` counts the rest; leave it out for full history
- [x] 2.3 MCP test: `knowledge_recall{entry_limit: 1}` equals the CLI's `--json`; 0 is a `usage` error result; no `omitted` without the cap
- [x] 2.4 REST: accept `entry_limit` on `/api/v1/particulars/{ref}` and `/api/v1/recall` (integer parse, usage error on a bad value), and add it to `internal/api/openapi.json`. Test capped recall equals the CLI, and test the 400 on 0

## 3. Compact workspace_status

- [x] 3.1 Add a `detail bool` parameter to `view.Status`. With `detail`, keep today's output unchanged. Without it, build the `conflicts` summary (`particulars`, `unsynthesised`, `stale`, `top` holding the first 10 reports as `{particular, label, current?, unsynthesised, stale, open, priority}`, and `omitted`) and set `git.uncommitted` to a count
- [x] 3.2 MCP: add `Detail bool` to `statusIn`, pass it through, and name `detail` in the tool description
- [x] 3.3 REST: accept the boolean `detail` on `/api/v1/status`, and update `openapi.json` with both response shapes
- [x] 3.4 Update the existing status tests to use `detail: true` where they read paths or reports. Add tests for compact counts after an assert, the 10-entry cap with `omitted`, and `detail` equal to `conflicts --json`
- [x] 3.5 Check consumers of `/api/v1/status` and `workspace_status` outside this repo: the reflective planning app, the MCP bundle and the plugin. Make a list of any that need `detail`

## 4. Skill and documentation

- [x] 4.1 `skills/particulars/SKILL.md`: change the recall rows to use `--entry-limit 5`. Explain `omitted`, and that `recall "<thing>"` without the cap (or `lineage`) gives the full history. Prefer `--entry-limit` over by-particular `--limit`, because `--limit` can cut the current belief. Say to raise or drop the cap before synthesising when `omitted` may hide unsynthesised entries
- [x] 4.2 Build the binary from HEAD and regenerate `.claude/skills/particulars/SKILL.md` with `skill install --force` (never `cp`). Check that the CI body check passes
- [x] 4.3 README: document `--entry-limit` under recall and the compact/detail shapes of `workspace_status`
- [x] 4.4 CHANGELOG: add `entry_limit` (catching up with DKF `recall-entry-limit`), and mark the `workspace_status` default as **BREAKING** with the `detail` migration

## 5. Verify

- [x] 5.1 `go test ./...` and `golangci-lint run` pass
- [x] 5.2 Re-run the stdio probe: `knowledge_recall{particular_id: particulars-cli, entry_limit: 5}` on particulars-knowledge, and `workspace_status` on particulars-personal. Record the before and after sizes in the PR (82 KB and 31 KB before) — measured: recall 85 KB → 9.6 KB (entry_limit 5, 68 omitted); personal status 31.8 KB → 2.3 KB; feeds status 8 KB → 1.9 KB
- [x] 5.3 Note the possible "open" tier for the cap on nodelogicau/particulars#38 (design open question) — posted: https://github.com/nodelogicau/particulars/issues/38#issuecomment-7430430920
