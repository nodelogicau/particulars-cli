## ADDED Requirements

### Requirement: Open syntheses
For each merge class, `conflicts` and `conflict_detect` SHALL compute `open`. Let the lineage of `current` be `current` together with its transitive `inputs`, following synthesis `inputs` only. A synthesis SHALL be in `open` when all of these hold:
- it is in the lineage of `current`;
- it is not retracted;
- its `subject` is in the class;
- it carries `concludes: false`;
- no other synthesis in the lineage of `current` that carries `concludes`, of either value, cites it directly as an input.

Whether a synthesis carries `concludes` SHALL be decided by the field and not by `method`. A synthesis in the lineage SHALL count as a citer even when it is retracted. When `current` is absent, `open` SHALL be empty. Each report SHALL carry `open`, sorted by id, as `[]` when empty. `open` SHALL NOT cause a particular to be reported and SHALL NOT change its priority. `open` SHALL be computable from the index alone.

#### Scenario: Held open as the current synthesis
- **WHEN** `syn_hold` has `concludes: false` and is `current` for P
- **THEN** `open` for P is `[syn_hold]`

#### Scenario: Buried by an unrelated synthesis
- **WHEN** `syn_hold` has `concludes: false`, and a later `reconciliation` `syn_port` about P cites `syn_hold` and a claim about a port
- **THEN** `syn_port` is `current` and `open` for P is `[syn_hold]`

#### Scenario: Settled by a conclusion
- **WHEN** `syn_hold` has `concludes: false`, and a later `positions` synthesis `syn_choice` about P with `concludes: true` cites it
- **THEN** `open` for P is empty

#### Scenario: Carried forward
- **WHEN** `syn_hold` has `concludes: false`, and a later `positions` synthesis `syn_hold2` about P with `concludes: false` cites it and a new claim
- **THEN** `open` for P is `[syn_hold2]`

#### Scenario: Not yet absorbed
- **WHEN** `syn_hold` has `concludes: false` and is not in the lineage of `current` for P
- **THEN** it is not in `open`, and it is in `unsynthesised`

#### Scenario: A later claim
- **WHEN** `syn_hold` has `concludes: false` and is `current` for P, and `clm_new` is later asserted about P
- **THEN** P is reported with `open: [syn_hold]`, `unsynthesised: [clm_new]`, and priority 1

#### Scenario: A tension held open is not work
- **WHEN** P's `current` has `concludes: false`, and `unsynthesised` and `stale` are empty
- **THEN** `conflicts` does not report P

#### Scenario: Legacy synthesis without the field
- **WHEN** a `positions` synthesis without `concludes` is `current` for P
- **THEN** it is read as `concludes: true` and `open` for P is empty

#### Scenario: Another particular's held tension
- **WHEN** `syn_q` about Q has `concludes: false`, and P's `current` cites `syn_q` as an input
- **THEN** `syn_q` is not in `open` for P

#### Scenario: Open across a merge
- **WHEN** A and B are merged, and `syn_hold` about B has `concludes: false` and is `current` for the class
- **THEN** `conflicts A` computes `open` as `[syn_hold]`

#### Scenario: The same answer from the index
- **WHEN** `open` is computed from `index.yaml` alone for a workspace whose synthesis entries carry `concludes`
- **THEN** it equals `open` computed from the object files
