## Why

A `positions` synthesis can either reach an evaluative conclusion or keep its inputs open on purpose, and today only its prose tells the two apart. The DKF spec now separates them with a `concludes` field and a structural set, `open`, of held-open syntheses (nodelogicau/particulars#75, merged as nodelogicau/particulars#76). This change implements that spec in the CLI and the MCP server, as tracked in #37. The executive's *holding opposites* skill depends on it: a harness must be able to list held tensions, and a bench must be able to check that nothing settled them unasked.

## What Changes

- `synthesis create --concludes true|false` and the MCP `synthesis_create` parameter `concludes`. A `positions` synthesis requires it, and every other method refuses it. The field is written immediately after `method`.
- When a write with `concludes: true` settles members of `open`, the response names each one under `settles`.
- `validate` reports:
  - `concludes_not_positions` as an error when the field is on another method. The file is still read.
  - A non-boolean `concludes` as an error. The file is still read.
  - `positions_without_concludes` as an informational corpus fact, aggregated with a count. A `positions` synthesis without the field is read as `concludes: true`.
- `conflicts` and `conflict_detect` compute `open` per particular over the lineage of `current`, and return it with each report. `open` never causes a report and never changes priority. In the claim-set form, `conflict_detect` does not return `open`.
- `recall` and `knowledge_recall` mark members of `open` with `open: true` and return `open` for the recalled particular. A `current` with `concludes: false` is shown as held open, not as the belief.
- Index entries for syntheses carry `concludes` when the synthesis has it, so `open` can be computed from the index alone.
- The skill tells agents when to write `concludes: false`, and warns that a concluding `positions` synthesis citing an open one settles it.

No breaking change. Existing files stay valid and mean what they meant. A workspace with legacy `positions` syntheses gains one aggregated informational line from `validate`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `syntheses`: *Create a synthesis* takes `--concludes`, and a new requirement covers the refusals and the `settles` response.
- `object-format`: the synthesis key order places `concludes` after `method`, and decoding keeps a non-boolean `concludes` readable.
- `validation`: a new requirement for `concludes_not_positions`, an invalid `concludes` value, and `positions_without_concludes`.
- `conflict-detection`: a new requirement defining `open` and its place in reports.
- `knowledge-query`: *Recall by particular* returns `open` and identifies a held-open `current`.
- `index`: synthesis entries carry `concludes`.
- `mcp-server`: `synthesis_create` takes `concludes`; the claim-set form of `conflict_detect` returns no `open`.
- `skill-distribution`: a new requirement for the skill text on `concludes`.

## Impact

- `internal/dkf`: the `Concludes` field, loose decoding, encoder order, and the new findings.
- `internal/store/index.go`: the `concludes` field on `Entry`.
- `internal/query`: the `open` computation in `conflicts.go`, recall marking in `recall.go`, and `positions_without_concludes` in `validate.go`.
- `internal/cli/cmd_synthesis.go`, `cmd_query.go`, and `internal/mcp/tools.go`: the flag and parameter, refusals, `settles`, and the output.
- `skills/particulars/SKILL.md` and the installed copy, README, and CHANGELOG.
- No new dependency. No migration.
