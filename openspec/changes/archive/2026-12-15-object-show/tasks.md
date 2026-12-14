## 1. Query and view

- [x] 1.1 `query.Show(g, id)` in `internal/query/show.go`: the entry from `entryFor`, and a `Retraction` (`timestamp`, `reason`, `source`, `kind`, `superseded_by`) when there is one.
- [x] 1.2 `view.Show(g, id)`: a malformed id or one of another type → usage, naming `particular resolve` for a particular; unknown → not_found. The summary says when the object is retracted.
- [x] 1.3 Unit tests for each scenario in `specs/object-show/spec.md`. One holds the shared fields equal to a `recall --include-retracted` entry, so that a field added to one isn't missed in the other.

## 2. CLI

- [x] 2.1 `particulars show <id>`, with `--json` and the text form, the retraction first.
- [x] 2.2 CLI tests: JSON with and without a retraction, the text order, and exit codes 2 and 3.

## 3. MCP

- [x] 3.1 Register `claim_show` as read-only, and add `show` to the command-to-tool table. Update the preamble's golden file and the tool-list assertions.
- [x] 3.2 Tests: the data equals `show --json`, and the two error codes.

## 4. REST

- [x] 4.1 The `/api/v1/objects/{id}` route and its path in `openapi.json`. The test that the document covers every route must pass.
- [x] 4.2 Rows in `internal/cli/api_test.go`: a retracted claim equals the CLI, an unknown id → 404, and `/lineage` still routes.

## 5. Skills and docs

- [x] 5.1 `skills/particulars/SKILL.md`: when an excerpt looks related, read it with `show <id>`. `skills/particulars-reconcile/SKILL.md`: a table row for why a claim was withdrawn.
- [x] 5.2 Regenerate the installed copies with `skill install --force` from a binary built from HEAD, and verify with `skill install --check`.
- [x] 5.3 README command table, `docs/mcp.md`, `docs/rest.md`, and a changelog entry that says retraction reasons are now given over MCP and REST.
- [x] 5.4 `SPEC-FEEDBACK.md`: no DKF tool returns a retraction's reason.

## 6. Verify

- [x] 6.1 `go test ./...`, `golangci-lint run ./...`, `gofmt -l .` and `openspec validate object-show --strict`.
- [x] 6.2 Run `show` on a retracted claim in a copy of a real workspace, and compare it with the file.
