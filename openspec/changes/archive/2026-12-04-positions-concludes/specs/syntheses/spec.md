## MODIFIED Requirements

### Requirement: Create a synthesis
`particulars synthesis create --subject <particular> (--content <text> | --content-file <path|->) --input <id>:<role>[:<weight>]... --unresolved <text> [--method reconciliation|qualification|positions] [--concludes true|false] [--author] [--harness] [--model] [--document <uri>] [--scope] [--topic <t>]... [--confidence <0..1>] [--timestamp <rfc3339>]` SHALL write a new synthesis file with `type: synthesis`, `inputs` as a list of `{id, role, weight}`, `unresolved`, `source: {author?, harness, model?, document?}`, `method` (one of the three values; default `reconciliation`; any other value SHALL be a usage error), `concludes` as *A positions synthesis declares whether it concludes* requires, and context/timestamp/confidence as for claims, and SHALL update `index.yaml`. The file SHALL NOT contain a `produced-by` key and SHALL NOT contain an `evidential` key: a synthesis is backed by argument from its inputs, so the value is implied and cannot vary.

#### Scenario: Minimal synthesis
- **WHEN** `synthesis create` is run with a subject, content, two inputs, and an unresolved statement
- **THEN** a new `syn_` file exists with two inputs whose weights default to `primary`, `source.harness: claude`, `source.model: claude-sonnet-4-6`, `method: reconciliation`, no `produced-by` key, and an index entry listing both input ids

#### Scenario: Method vocabulary enforced
- **WHEN** `--method consensus` is given
- **THEN** the command exits 2 naming the three values

#### Scenario: Writing a held-open synthesis
- **WHEN** `synthesis create` is run with `--method positions --concludes false`
- **THEN** the written file carries `concludes: false` immediately after `method`, and its index entry carries `concludes: false`

## ADDED Requirements

### Requirement: A positions synthesis declares whether it concludes
`synthesis create` SHALL take `--concludes` with the value `true` or `false`, and the MCP `synthesis_create` SHALL take a boolean `concludes`. `concludes: true` means the synthesis reaches an evaluative conclusion. `concludes: false` means it holds its inputs open and concludes nothing. With `method: positions`, omitting `concludes` SHALL be a usage error (exit 2, or an error result with code `usage`) and nothing SHALL be written. With any other `method`, including the default, supplying `concludes` SHALL be a usage error and nothing SHALL be written. Any `--concludes` value other than `true` or `false` SHALL be a usage error. `--concludes false` SHALL be accepted with the value as a separate argument.

When the written synthesis has `concludes: true`, the result SHALL carry `settles`: the members of `open` for the subject's merge class, as defined in `conflict-detection`, before the write that are not in `open` after it and that the new synthesis cites directly as inputs. `settles` SHALL be present in the JSON and MCP results of every synthesis write, as `[]` when nothing is settled. Text output SHALL name each settled id.

#### Scenario: Omitting the field on a positions synthesis
- **WHEN** `synthesis create` is run with `--method positions` and no `--concludes`
- **THEN** the command exits 2 and nothing is written

#### Scenario: The field on another method
- **WHEN** `synthesis create` is run with `--method reconciliation --concludes true`
- **THEN** the command exits 2 and nothing is written

#### Scenario: The field with the default method
- **WHEN** `synthesis create` is run with `--concludes false` and no `--method`
- **THEN** the command exits 2, because the default method is `reconciliation`

#### Scenario: Not a boolean
- **WHEN** `synthesis create` is run with `--method positions --concludes maybe`
- **THEN** the command exits 2 naming `true` and `false`

#### Scenario: Omitted over MCP
- **WHEN** `synthesis_create` is called with `method: positions` and no `concludes`
- **THEN** the result is an error with code `usage` and nothing is written

#### Scenario: Settling an open synthesis on write
- **WHEN** `syn_hold` is in `open` for P, and `synthesis create` writes a `positions` synthesis about P with `--concludes true` citing `syn_hold`
- **THEN** the result carries `settles: [syn_hold]`

#### Scenario: Citing past an open synthesis settles nothing
- **WHEN** `syn_port`, a reconciliation citing `syn_hold`, is current for P, `syn_hold` is open, and a new `positions` synthesis with `--concludes true` cites only `syn_port`
- **THEN** the result carries `settles: []`, and `syn_hold` stays in `open`

#### Scenario: A backdated conclusion settles nothing
- **WHEN** `syn_hold` is current and open for P, and a `positions` synthesis with `--concludes true` citing it is written with a `--timestamp` earlier than `syn_hold`'s
- **THEN** the new synthesis is not `current`, the result carries `settles: []`, and `syn_hold` stays in `open`
