## ADDED Requirements

### Requirement: Recall tool accepts entry_limit
`knowledge_recall` SHALL accept an optional `entry_limit`, an integer, with the meaning and refusals that `knowledge-query` defines for `--entry-limit`. Its structured result SHALL equal `particulars recall … --entry-limit <n> --json` for the same arguments. A value that is not an integer of at least 1, an `entry_limit` without `particular_id` or `query`, or an `entry_limit` together with `particular_id` and `limit` SHALL be an error result with code `usage`. The tool's description SHALL tell the caller to pass `entry_limit` when it needs the current belief and what disputes it rather than the full history, and SHALL name `omitted` as the count of what the cap left out.

#### Scenario: Capped recall over MCP
- **WHEN** a client calls `knowledge_recall{particular_id: "Project X", entry_limit: 1}` and Project X has a `current` synthesis and later claims
- **THEN** the result contains only the `current` entry, and `omitted` counts the rest

#### Scenario: Zero is an error result
- **WHEN** a client calls `knowledge_recall{particular_id: "Project X", entry_limit: 0}`
- **THEN** the result is an error with code `usage`

#### Scenario: Omitted is absent without the cap
- **WHEN** a client calls `knowledge_recall{particular_id: "Project X"}`
- **THEN** the result carries no `omitted`

## MODIFIED Requirements

### Requirement: Extension tools are labelled
The server SHALL expose `topics_list()` and `workspace_status(detail?)` as read-only tools whose descriptions begin with "(particulars extension, not part of the DKF tool set)".

`workspace_status` SHALL return:
- the workspace root, id and base-uri;
- the object counts;
- the number of `validate` errors and warnings;
- `conflicts`;
- `git`, when the workspace root is inside a git checkout, built from the workspace files that are modified or untracked, obtained read-only.

It SHALL never run a git command that writes.

Without `detail`, or with `detail: false`, `conflicts` SHALL be a summary object, not the full reports:
- `particulars`: the number of reportable conflict reports;
- `unsynthesised`: the total number of unsynthesised entries across them;
- `stale`: the total number of stale syntheses across them;
- `top`: the first 10 reports in conflict-report priority order, each as `{particular, label, current, unsynthesised, stale, open, priority}`. Here `unsynthesised`, `stale` and `open` are the lengths of the report's lists, and `current` is omitted when the report has none;
- `omitted`: the number of reports not in `top`.

In the same case, `git` SHALL carry `checkout` and `uncommitted` as the number of such files.

With `detail: true`, `conflicts` SHALL be the full conflict reports, as `conflicts --json` returns them, and `git.uncommitted` SHALL be the list of the files' paths.

The tool's description SHALL name `detail`.

#### Scenario: Status after an assert
- **WHEN** a claim is asserted in a git-tracked workspace and `workspace_status{detail: true}` is called
- **THEN** the result lists the new claim file and the index under `git.uncommitted` and reports `validate` with 0 errors

#### Scenario: Compact status counts uncommitted files
- **WHEN** a claim is asserted in a git-tracked workspace and `workspace_status` is called without `detail`
- **THEN** `git.uncommitted` is 2 and `validate` reports 0 errors

#### Scenario: Compact conflicts are bounded
- **WHEN** 55 particulars have reportable conflicts and `workspace_status` is called without `detail`
- **THEN** `conflicts.particulars` is 55, `conflicts.top` has 10 entries in priority order with counts and no claim ids, and `conflicts.omitted` is 45

#### Scenario: Detail restores the full reports
- **WHEN** `workspace_status{detail: true}` is called
- **THEN** `conflicts` equals the result of `conflicts --json` over the same workspace state
