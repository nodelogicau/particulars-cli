## ADDED Requirements

### Requirement: Concludes findings
`validate` SHALL report:
- `concludes_not_positions` as an **error** when a synthesis carries a boolean `concludes` and its `method` is not `positions`, a synthesis with no `method` being read as `reconciliation`. The file SHALL stay readable and citable, and its `concludes` SHALL still count wherever `open` reads it.
- `invalid_enum` on field `concludes` as an **error** when a synthesis's `concludes` is not a boolean. `non_canonical` SHALL NOT be reported for the same cause.
- `positions_without_concludes` at informational severity for every `positions` synthesis without `concludes`, aggregated as a corpus fact, since files written before the field existed can't be given one. Such a synthesis SHALL be read as `concludes: true`.

#### Scenario: Validating the field on another method
- **WHEN** a synthesis file declares `method: qualification` and `concludes: false`
- **THEN** `validate` reports `concludes_not_positions` and exits 4, and `recall` still returns the synthesis

#### Scenario: A non-boolean value
- **WHEN** a `positions` synthesis file carries `concludes: maybe`
- **THEN** `validate` reports `invalid_enum` on `concludes`, reports no `non_canonical` for that file, and exits 4

#### Scenario: Existing positions syntheses
- **WHEN** a workspace holds twelve `positions` syntheses written before `concludes` existed
- **THEN** text output shows one `positions_without_concludes` line carrying the count of twelve, `--json` carries every finding, the exit code is unaffected, and each is read as `concludes: true`
