## MODIFIED Requirements

### Requirement: Recall by particular
`particulars recall <particular> [--include-retracted] [--limit <n>] [--scope <s>] [--topic <t>]...` SHALL return all claims and syntheses whose `subject` is any member of the resolved particular's merge equivalence class, in lineage order: a topological order in which every object precedes any synthesis that cites it, with ties broken by ascending id. Retracted objects SHALL be excluded unless `--include-retracted` is given. The `current` synthesis of the class (most recent by `timestamp`, then id, among non-retracted syntheses) SHALL be marked `current: true`; every non-retracted entry that is neither `current` nor in its transitive inputs SHALL be marked `unsynthesised: true`; every member of the class's `open`, as defined in `conflict-detection`, SHALL be marked `open: true`. A `current` that is also marked `open: true` is held open, not the belief: text output SHALL label it `[current, held open]` rather than `[current]`, and other members of `open` `[open]`. Each entry SHALL include `id`, `type`, `subject`, `content`, `timestamp`, `confidence` (if set), `scope`, `topics`, `retracted` (boolean), `source`, and for syntheses `inputs`, `unresolved`, `method`, and `concludes` when the synthesis carries it. When the class has more than one member the JSON result SHALL include `class` listing the member particular ids. The JSON result SHALL include `open`, the ids of the returned entries marked `open: true`, sorted, as `[]` when empty; built from the returned entries, it SHALL never name a synthesis the recall's filters excluded, and without filters it equals the class's `open`. Recall by topic, author, or query SHALL mark `open: true` on entries in the same way, per each entry's own class, and SHALL NOT carry a top-level `open`.

#### Scenario: Lineage order
- **WHEN** claims `clm_A`, `clm_B` and synthesis `syn_C` (inputs A, B) exist about Project X and `recall "Project X"` is run
- **THEN** the result lists `clm_A`, `clm_B`, then `syn_C`; `syn_C` has `current: true` and neither claim has `unsynthesised: true`

#### Scenario: Later claim marked unsynthesised
- **WHEN** `clm_D` is asserted about Project X after `syn_C`
- **THEN** `recall "Project X"` marks `clm_D` with `unsynthesised: true` and `syn_C` remains `current`

#### Scenario: Recall across a merge
- **WHEN** particulars A and B are joined by a non-retracted merge and `recall A` is run
- **THEN** claims whose `subject` is B are included, each still carrying `subject: B`, and the JSON result has `class: [A, B]`

#### Scenario: Current by timestamp
- **WHEN** `syn_1` (timestamp 2026-03-01) and `syn_2` (timestamp 2026-01-01, minted later) both exist non-retracted about Project X
- **THEN** `syn_1` is `current`

#### Scenario: Retracted excluded by default
- **WHEN** `clm_A` is retracted and `recall "Project X"` is run
- **THEN** `clm_A` is absent; with `--include-retracted` it is present with `retracted: true`

#### Scenario: Empty recall
- **WHEN** `recall "Project X"` is run and no claims exist about it
- **THEN** the command exits 0 with an empty list

#### Scenario: Recall of a held-open current
- **WHEN** `recall P` is run and P's `current` has `concludes: false`
- **THEN** the `current` entry carries `current: true`, `open: true`, and `concludes: false`, text output labels it `[current, held open]`, and the result's `open` contains it

#### Scenario: Recall of a buried open synthesis
- **WHEN** `recall P` is run and P's `current` is a `reconciliation` citing `syn_hold`, which has `concludes: false`
- **THEN** the `current` entry carries no `open`, `syn_hold` carries `open: true`, and the result's `open` is `[syn_hold]`

#### Scenario: A scope filter does not leak open
- **WHEN** `recall P --scope public` is run and P's only open synthesis has scope `personal`
- **THEN** the result's `open` is `[]`
