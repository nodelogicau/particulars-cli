## Context

The spec change nodelogicau/particulars#76 (archived upstream as `2026-12-04-positions-concludes`) adds two things. The first is `concludes`, a boolean valid only on `method: positions`. The second is `open`, the held-open syntheses in the lineage of `current` that no synthesis carrying `concludes` cites directly. The upstream design records why it is a field and not a fourth method, and why only a concluding `positions` synthesis settles an open one. This document covers only how the CLI implements it, and the points the upstream spec leaves to implementations. The review on #37 raised those points.

Current state:

- `dkf.Synthesis` has `Method` serialised after `source`, and decoding goes through `synthesisFile`. That type already keeps a stray `basis` readable, as `StrayBasis`, so it can be reported.
- `query.Analyse` computes `current`, `reconciled` (the closure of `current.inputs`), `unsynthesised` and `stale` per merge class. `query.Recall` caches the same per class in `classState`.
- `store.Entry` mirrors index fields and preserves unknown ones.
- The MCP tools take typed input structs. `synthesisIn.Method` is a plain string.

## Goals / Non-Goals

**Goals:**

- Every upstream scenario in `synthesis-rules`, `conflict-semantics` and `index-manifest` passes as a CLI or MCP test.
- A malformed `concludes` never makes a synthesis unreadable.
- `open` is computed from the same graph that `current` is computed from, in one pass with `reconciled`, and gives the same answer from the index alone.

**Non-Goals:**

- A workspace-wide "list everything open" filter. The upstream spec defers it.
- Changing how `current`, `unsynthesised` or `stale` are computed.
- Rewriting legacy `positions` syntheses. Files are immutable.

## Decisions

**`Concludes *bool` on `Synthesis`, after `Method`.** A pointer keeps absent, `true` and `false` distinct, and `omitempty` on a pointer still writes `false`. The canonical synthesis order becomes `… source, method, concludes, timestamp …`. A helper, `Synthesis.ConcludesOrDefault()`, gives the read value: the field if present, otherwise `true` for `positions`. All consumers use the helper, so the legacy rule lives in one place.

**Loose decoding.** `synthesisFile` reads `concludes` as a `yaml.Node`. A `!!bool` scalar sets `Concludes`. Anything else is kept as `StrayConcludes` (the raw text), leaves `Concludes` nil, and is never serialised, following the `StrayBasis` pattern. Decoding straight into `*bool` was rejected: yaml.v3 would fail the whole object, `loadFile` would record a `parse_error`, and the synthesis would drop out of the graph. The spec only asks for validation to fail. Because the encoder drops the stray value, re-serialising differs from the file. `validate` reports the invalid value and suppresses `non_canonical` for that cause, as it does for `legacy_produced_by`.

**Findings.**

| Code | Severity | When |
|---|---|---|
| `concludes_not_positions` | error | the field is present (boolean) and `method` is not `positions`. This includes a synthesis with no `method`, which is read as `reconciliation`. |
| `invalid_enum` on field `concludes` | error | `StrayConcludes` is set. The message says the value must be `true` or `false`. |
| `positions_without_concludes` | info, aggregated as a corpus fact | `method: positions`, no field, and no stray value |

`invalid_enum` reuses the existing code for a value outside a closed set, rather than adding a new code for a two-value set. Both errors leave the file readable and citable, as `basis_not_inferred` does. `positions_without_concludes` is listed individually only with `--notes`, like `undeclared` and `inferred_without_basis`.

**The field governs `open`, even where it is invalid.** The upstream test for "settles or carries forward" is "carries `concludes`", not "has `method: positions`", so that it can be computed from the index, which has no `method`. The CLI follows it exactly. A `reconciliation` that carries `concludes: true` against the rules is reported as `concludes_not_positions`, and it still settles what it cites. Reading the method as well would give a different answer from the index than from the files.

**Computing `open`.** In `Analyse`, after `closure` builds the lineage *L* = {`current`} ∪ `reconciled`:

1. Collect the syntheses in *L* that have `Concludes != nil` (by the field, as above). Mark every input they cite directly.
2. A synthesis is in `open` when all of the following hold:
   - it is in *L*;
   - it is not retracted;
   - its `subject` is in the class;
   - it has `Concludes` equal to `false`;
   - it is not marked in step 1.

`open` is sorted and returned on `Report` as `open` (always present, `[]` when empty). The subject-in-class condition is upstream's. Without it, a lineage that runs through another particular's held tension would list that tension under this particular. `Reportable` and `Priority` do not read `open`.

**Withdrawn citers.** The upstream spec excludes withdrawn members of `open`, but does not say whether a withdrawn synthesis inside *L* can still settle one. The CLI lets it settle, because the spec text has no exception and *L* is defined by `inputs` regardless of retraction. A withdrawn concluding synthesis inside the lineage makes `current` stale anyway, so the particular is reported and the harness revisits it. This goes to `SPEC-FEEDBACK.md` to be confirmed upstream.

**Set mode returns no `open`.** Upstream defines `open` per particular or merge class. A claim set has no class, so the subject condition has nothing to test. `AnalyseSet` leaves `open` out of its report rather than inventing a meaning for it. A harness that wants `open` calls `conflict_detect{particular_id}`.

**What a write settles.** `synthesis create` computes `open` for the subject's class before writing and again after, and reports `settles` = (open before − open after) ∩ the new synthesis's direct inputs, only when `concludes` is `true`. Taking the difference handles two edge cases:

- A synthesis backdated with `--timestamp` that does not become `current` settles nothing, because `open` is unchanged.
- An open synthesis that leaves *L* because the new `current` doesn't cite it is not "settled". It becomes `unsynthesised` and is reported by `conflicts`.

`settles` is always present in the JSON and MCP results for a synthesis write (`[]` when nothing is settled), and the text output names each id. Computing the sets needs the graph the write already loads, so it adds no extra read.

**Flags and parameters.**

- **CLI:** `--concludes` is a string flag accepting `true` or `false`. A cobra bool flag would reject `--concludes false`, because the space-separated `false` becomes a positional argument against `cobra.NoArgs`. It also could not tell omitted from `false` without `Flags().Changed`.
- **Errors (exit 2):** any other value; omitting the flag with `--method positions`; giving it with any other method, including the default.
- **MCP:** `synthesisIn.Concludes *bool`, with the same refusals as `usage` errors.

**Recall.**

- `Entry` gains `concludes` (when the synthesis carries it) and `open: true` for members of their class's `open`. `classState` gains the `open` set, computed by the same function as `Analyse`.
- Recall by particular adds `open: [ids]` at the top level of the result.
- Text output marks a held-open current as `[current, held open]` and any other open member as `[open]`.
- The MCP summary reads `current: syn_x (held open)`.
- A held-open `current` keeps `current: true`, because `current` is structural. "Held open, not the belief" is what `current: true` together with `open: true` means. The skill says so.

**Index.** `store.Entry` gains `Concludes *bool` with key `concludes`, serialised after `inputs`. It is written from the parsed field only, so an invalid value in the file gives no `concludes` in the entry. Index-only consumers then read it as absent, the same as consumers reading the files. Rebuilds of older indexes keep working: an older CLI preserves `concludes` as an unknown field, and this one now owns it.

## Risks / Trade-offs

- [An unrelated evaluative `positions` synthesis that cites an open one because it was `current` settles it] → This is upstream's accepted weakness. `settles` names it in the write response, and the skill warns about it.
- [Letting a withdrawn citer settle may disagree with a later upstream ruling] → It is recorded in `SPEC-FEEDBACK.md`. Changing it later touches only the step-1 filter.
- [`positions_without_concludes` adds a permanent line to workspaces with legacy `positions` syntheses] → It is one informational line with a count, and it doesn't affect the exit code.
- [A test written against `Report` JSON breaks because `open` is a new always-present field] → Only additive. Clients ignore unknown fields.

## Migration Plan

Nothing to migrate. Release as a minor version. After release, rebuild the dogfood workspaces' indexes (`particulars index`) so their entries carry `concludes` wherever new syntheses add it.

## Open Questions

- Whether a withdrawn synthesis inside the lineage settles. The CLI says yes, pending upstream (see *Withdrawn citers*).
