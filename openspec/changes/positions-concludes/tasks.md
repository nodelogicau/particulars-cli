## 1. Object model and codec

- [x] 1.1 Add `Concludes *bool` to `dkf.Synthesis` after `Method`, plus `StrayConcludes` (never serialised), and a `ConcludesOrDefault()` helper (field if set, else `true` for `positions`).
- [x] 1.2 Decode `concludes` in `synthesisFile` as a `yaml.Node`: `!!bool` sets `Concludes`, anything else sets `StrayConcludes`.
- [x] 1.3 Encode `concludes` immediately after `method`. Add codec tests for key order, byte-stable round trip, and a non-boolean file that still loads.

## 2. Validation

- [x] 2.1 Add `concludes_not_positions` as an error (including no `method`), and `invalid_enum` on `concludes` for `StrayConcludes`. Suppress `non_canonical` for the stray-value cause.
- [x] 2.2 Add `positions_without_concludes` as an informational corpus fact, aggregated in text output and listed individually under `--notes`, alongside `inferred_without_basis`.
- [x] 2.3 Tests for the three validation scenarios, including the count of twelve.

## 3. Index

- [x] 3.1 Add `Concludes *bool` (`concludes`, after `inputs`) to `store.Entry`, populated from the parsed field only.
- [x] 3.2 Confirm `index --check` passes on a workspace whose index was rebuilt by the previous release (field preserved as unknown, now owned).
- [x] 3.3 Tests for the held-open and legacy entry scenarios, and an index-only `open` computation that matches the file-based one.

## 4. Conflict detection

- [x] 4.1 Compute `open` in `query.Analyse` from the lineage of `current`: settle or carry forward by the field (not `method`), count retracted citers, require subject in class, exclude retracted members. Factor it out so recall and `synthesis create` share it.
- [x] 4.2 Add `Open []string` to `Report` (always present for particular reports) and leave `Reportable` and `Priority` unchanged. Omit `open` from `AnalyseSet` results.
- [x] 4.3 Show `open` in `conflicts` text output when non-empty.
- [x] 4.4 Tests for every scenario in *Open syntheses* and *No open in a claim set*.

## 5. Recall

- [x] 5.1 Add `open` to `classState`, and `Concludes` and `Open` to `query.Entry`.
- [x] 5.2 Add top-level `open` to recall by particular (CLI and `knowledge_recall`). Mark entries in topic, author and query recall without a top-level `open`.
- [x] 5.3 Text flags `[current, held open]` and `[open]`. MCP summary `current: <id> (held open)`.
- [x] 5.4 Tests for the held-open current and buried open scenarios.

## 6. Writing

- [x] 6.1 `synthesis create --concludes` as a string flag accepting `true|false`, with the refusals (missing on `positions`, present on any other method including the default, any other value), all exit 2 before writing.
- [x] 6.2 `synthesisIn.Concludes *bool` in MCP with the same refusals as `usage` errors. Describe the parameter in the input schema.
- [x] 6.3 Compute `settles` as (open before − open after) ∩ direct inputs when `concludes` is `true`. Return it in JSON and MCP results (`[]` when empty) and name each id in text output.
- [x] 6.4 Tests for every scenario in *A positions synthesis declares whether it concludes*, including the backdated and cite-past cases, over both CLI and MCP.

## 7. Skill and docs

- [x] 7.1 Add the `concludes` guidance to `skills/particulars/SKILL.md` as *The skill teaches when a positions synthesis concludes* requires.
- [x] 7.2 Regenerate `.claude/skills/particulars/SKILL.md` with `skill install --force` from a binary built from HEAD.
- [x] 7.3 Update README (synthesis flags, findings, `open` in conflicts and recall) and CHANGELOG.
- [x] 7.4 Add the withdrawn-citer question to `SPEC-FEEDBACK.md`.

## 8. Close out

- [x] 8.1 `go test ./...`, `golangci-lint run`, and `openspec validate positions-concludes --strict` pass.
- [x] 8.2 Run `validate` and `conflicts` against the dogfood workspaces and check that the new output is as expected.
- [ ] 8.3 Comment on #37 linking the PR, and close it on merge.
