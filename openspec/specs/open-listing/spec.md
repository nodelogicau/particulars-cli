# Open Listing

## Purpose
Listing every tension the person holds open across the workspace: `positions` syntheses with `concludes: false` in the lineage of a current synthesis and not yet settled, ordered longest held first, filterable by particular and scope, served alike by `particulars open`, the MCP tool `open_list` and `GET /api/v1/open`. A particulars extension.
## Requirements
### Requirement: List held-open syntheses
`particulars open [<particular>] [--scope <s>]` SHALL return one entry for each member of a merge class's `open` set, as *Open syntheses* in `conflict-detection` defines it. It SHALL cover the class of the given particular, or every class when no particular is given. Each entry SHALL carry:

- `particular`: the class's lowest particular id;
- `label` and `uri` of that particular;
- `members`, only when the class has more than one member;
- `synthesis`: the open synthesis's id;
- `timestamp`: the open synthesis's timestamp;
- `current`: `true` when the open synthesis is the class's `current`, otherwise `false`;
- `inputs`: the ids of the open synthesis's direct inputs, in file order;
- `unresolved`: the open synthesis's `unresolved` text, verbatim.

A class with an empty `open` set SHALL contribute no entries. A synthesis SHALL appear at most once, under the class its `subject` belongs to. An unknown particular SHALL exit 3.

#### Scenario: A held tension is listed
- **WHEN** `syn_A` (`method: positions`, `concludes: false`, inputs `clm_1` and `clm_2`) is the current synthesis about Project X
- **THEN** `open` lists one entry with `particular` Project X's id, `synthesis: syn_A`, `current: true` and `inputs: [clm_1, clm_2]`

#### Scenario: A carried-forward tension is listed under its class
- **WHEN** `syn_B` (`method: reconciliation`, no `concludes`) is current about Project X and cites the held-open `syn_A`
- **THEN** `open` lists `syn_A` with `current: false`

#### Scenario: A settled tension is not listed
- **WHEN** `syn_C` (`method: positions`, `concludes: true`) is current about Project X and cites `syn_A` directly
- **THEN** `open` lists no entry for Project X

#### Scenario: No open syntheses
- **WHEN** no class in the workspace has an `open` member
- **THEN** `open --json` returns `{"entries": [], "count": 0}` and exits 0

#### Scenario: One particular
- **WHEN** `open "Project X"` is run in a workspace where Project X and Project Y each hold one tension open
- **THEN** only Project X's entry is returned. `open "Nobody"` exits 3.

### Requirement: Open listing order
Entries SHALL be ordered by the open synthesis's `timestamp` ascending, with ties broken by synthesis id ascending, so the longest-held tension comes first.

#### Scenario: Longest held first
- **WHEN** Project X holds `syn_A` open from 2026-03-01 and Project Y holds `syn_D` open from 2026-01-15
- **THEN** the entry for `syn_D` precedes the entry for `syn_A`

### Requirement: Open listing scope filter
With `--scope <s>`, only entries whose open synthesis has effective scope `s` SHALL be returned, as *Scope filters use effective scope* defines it. An invalid scope SHALL be a usage error, exit 2.

#### Scenario: Public tensions only
- **WHEN** `syn_A` is personal and `syn_D` has been published as public, and `open --scope public` is run
- **THEN** only the entry for `syn_D` is returned

### Requirement: Open listing output
With `--json`, the result SHALL be `{"entries": [...], "count": <n>}`. Text output SHALL print one line per entry naming the particular's label, the synthesis id and its timestamp, and SHALL mark the class's current synthesis as `[current]`. With no entries, text output SHALL print `no open syntheses`.

#### Scenario: Text output
- **WHEN** `open` is run where Project X's current `syn_A` is held open
- **THEN** the output has one line containing `Project X`, `syn_A` and `[current]`

