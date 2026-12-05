## 1. Core

- [x] 1.1 In `internal/query`, add `FindOptions.AllTerms`, which keeps only the hits containing every term, after `df` and the scores are computed, so the order and excerpts match `find`. Add `FindRecorded(g, subject, words) Found`, which runs `Find` on the subject's class with `AllTerms` and the default limit of 5.
- [x] 1.2 Unit tests:
  - the all-terms test, including folding (`ß`/`ss`) and duplicate words;
  - restriction to the subject's merge class;
  - retracted entries excluded;
  - any author and scope included;
  - order and the cut at 5 with `omitted`.

## 2. CLI

- [x] 2.1 Add `--unless-found <words>` to `claim assert`:
  - refuse empty or whitespace words with `usage`;
  - run the check after every existing input check and before `ws.Create`;
  - when something is found, emit `{asserted: false, found}` and exit 0;
  - otherwise add `asserted: true` to the normal result.
- [x] 2.2 Text output for "not asserted": a line naming the subject and the count, then each found entry as `find` prints it.
- [x] 2.3 Update the long help and the flag text.
- [x] 2.4 CLI tests for every scenario in `specs/assert-unless-found/spec.md`, including that no file is written when something is found, and that invalid input is refused before the check.

## 3. MCP

- [x] 3.1 Factor `claimAssert` into a shared function that takes an optional check. Register `claim_assert_new` (additive, with the extension label) with an input struct that embeds `assertIn` and adds a required `unless_found`. Run the load, check and write under `s.mu`.
- [x] 3.2 Descriptions:
  - `claim_assert_new`: what "found" means, and to use `claim_assert` to write anyway;
  - `claim_assert`'s "Check first" sentence and `claim_find`'s description: name the one-call form.
- [x] 3.3 In `server.go`, map `claim assert --unless-found` to `claim_assert_new` in the preamble, and add it to the extension list.
- [x] 3.4 MCP tests:
  - the new tool's scenarios;
  - CLI equality, apart from id and timestamp;
  - tool counts 15 → 16 in `http_test.go` and `server_test.go`;
  - a `claim_assert_new` call in `datatext_test.go`;
  - the preamble check.

## 4. Skill and docs

- [x] 4.1 In `skills/particulars/SKILL.md`:
  - make the loop's assert step `claim assert … --unless-found "<distinctive words>"`, with a note on what to do when `asserted` is false;
  - keep `find` for when you need to look first;
  - update the table rows.

  Regenerate `.claude/skills/particulars/SKILL.md` from a HEAD build, then run `skill install --check`.
- [x] 4.2 Update `README.md` (CLI and MCP rows), `docs/mcp.md` (the `claim_assert_new` row, and that it's an extension), and the `CHANGELOG.md` Unreleased entry.

## 5. Verify

- [x] 5.1 On a scratch copy of `particulars-knowledge`, assert a claim that is already recorded and one that isn't, with `--unless-found`. Confirm the first writes nothing and lists the existing entry, and the second writes. Record the response sizes.
- [x] 5.2 Run `go test ./...`, `golangci-lint run ./...` and `gofmt -l .`. Run `openspec validate assert-unless-found`.
