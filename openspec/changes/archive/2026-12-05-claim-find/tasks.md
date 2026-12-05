## 1. Query

- [x] 1.1 Add `query.Find(g, text, FindOptions)` in `internal/query/find.go`:
  - get candidate classes from `resolveQuery`, or only the class of `Particular` when it's given;
  - run `Recall` per class with `Author`, `Scope` and `IncludeRetracted`;
  - keep the entries whose folded content `matches`.
- [x] 1.2 Rank entries: whole-query match, then distinct terms contained (descending), then `at` descending, then id descending. Apply `Limit` (default 10) and count `Omitted`.
- [x] 1.3 Build the compact `FoundEntry`: `excerpt` cut at 200 code points with `…`; flags and `topics` omitted when empty; `relations` only with an author filter; `label` from the entry's subject.
- [x] 1.4 Collect `particulars`: the classes resolved by `label` or `alias`, in recall-by-query order, empty when `Particular` is set.
- [x] 1.5 Unit tests in `internal/query/find_test.go` for every scenario in `specs/claim-find/spec.md`, including the agreement check against `RecallQuery`'s `matched` set.

## 2. View

- [x] 2.1 Add `view.FindParams` with `Check()`: an empty or whitespace query → usage; a limit below 1 → usage; an invalid scope → usage.
- [x] 2.2 Add `view.Find(g, FindParams)` (over the loaded graph, like `view.Open`). It resolves `particular` and `author` (unknown → not_found) and returns `{query, particulars, entries, count, omitted}` with a summary line.

## 3. CLI

- [x] 3.1 Add `particulars find <query>` in `internal/cli` with `--particular`, `--limit`, `--scope`, `--author`, `--include-retracted` and `--json`. The text output prints one line per entry, then the omitted line when non-zero.
- [x] 3.2 CLI tests (`internal/cli/find_test.go`) for the JSON shape, the order, the limit and omitted, the filters, and exit codes 2 and 3.

## 4. MCP

- [x] 4.1 Register `claim_find` as read-only, with the extension prefix and "the check to run before asserting" in its description. Map its inputs to `view.FindParams`.
- [x] 4.2 Point the `knowledge_recall` description at `claim_find` for the duplicate check.
- [x] 4.3 MCP tests: the result equals `find --json`; empty query and unknown particular give error results with the right codes. Update any tool-list assertions, such as the extension-tool set and the tool count.

## 5. REST

- [x] 5.1 Add the `/api/v1/find` route with `query` (required), `particular`, `limit`, `scope`, `author` and `include_retracted`.
- [x] 5.2 Add the path to `internal/api/openapi.json` (`limit` minimum 1). The openapi-covers-every-route test must pass.
- [x] 5.3 Add rows to `internal/cli/api_test.go`: find equals the CLI, a missing query → 400 usage.

## 6. Skill and docs

- [x] 6.1 `skills/particulars/SKILL.md`:
  - put `particulars find "<distinctive words>" --json` in the loop before assert;
  - add a table row;
  - add guidance: find answers "have I written this?", recall answers "what is believed?"; pass the claim's distinctive words, not a question; read the full entry when an excerpt looks related.
- [x] 6.2 Regenerate `.claude/skills/particulars/SKILL.md` with `skill install --force` from a binary built from HEAD, then verify with `skill install --check`.
- [x] 6.3 Update the README command table, `docs/mcp.md` (the extension tools) and `docs/rest.md` (the route), and add a CHANGELOG Unreleased entry.

## 7. Verify

- [x] 7.1 Measure on `particulars-knowledge`: `find latency --json` (or another single-term query) against `recall --query latency --entry-limit 5 --json`, in characters. Record the numbers in the CHANGELOG entry.
- [x] 7.2 Run `go test ./...`, `golangci-lint run ./...` and `gofmt -l .`.
