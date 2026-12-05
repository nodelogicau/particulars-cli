# Claim Find

## Purpose
Checking before asserting whether the workspace already holds a claim: the claims and syntheses whose content matches a query, exactly as recall by query marks them matched, returned compactly (id, particular, flags, topics, a 200-code-point excerpt), ranked by their own match with a default limit of 10 and an `omitted` count, alongside the particulars the query names exactly, served alike by `particulars find`, the MCP tool `claim_find` and `GET /api/v1/find`. A particulars extension.
## Requirements
### Requirement: Find matching claims and syntheses
`particulars find <query>` SHALL return the claims and syntheses whose `content` matches the query under the lexical baseline of *Recall by query* in `knowledge-query`: the query and its content are case-folded in the same way, and an entry matches when its content contains the whole query or any of its terms. It SHALL return exactly the entries that `recall --query <query>`, with the same `author`, `scope` and `include_retracted` and no limits, marks `matched: true`, before `--limit` applies.

`--particular <p>` SHALL restrict the search to the merge class of `<p>` (an id, URI, label or alias). `--author`, `--scope` and `--include-retracted` SHALL filter entries exactly as they filter `recall`. Matching on a particular's label or alias SHALL NOT by itself return any entry.

#### Scenario: Only matching entries are returned
- **WHEN** Project X has a current synthesis about pricing, two claims about cost and one claim containing "latency", and `find latency` is run
- **THEN** exactly the one claim containing "latency" is returned

#### Scenario: Matching agrees with recall by query
- **WHEN** `find "billing timeout"` is run
- **THEN** the set of returned ids, before `--limit`, equals the set of entries marked `matched: true` across all particulars of `recall --query "billing timeout" --json`

#### Scenario: Restricted to one particular
- **WHEN** Project X and Project Y each have a claim containing "latency" and `find latency --particular "Project X"` is run
- **THEN** only Project X's claim is returned

#### Scenario: Filters apply as in recall
- **WHEN** a matching claim is retracted and another is `personal`, and `find latency --scope public` is run
- **THEN** neither is returned, and `omitted` does not count them

### Requirement: Found entries are compact
Each returned entry SHALL carry, in this order:
- `id`, `type`, `subject`;
- `label`: the label of the entry's `subject`;
- `current`, `unsynthesised`, `open`: as recall sets them, each present only when `true`;
- `topics`: present only when non-empty;
- `timestamp`;
- `excerpt`: `content` when it is at most 200 Unicode code points, otherwise its first 200 code points followed by `…`;
- `relations`: present only when `--author` was given, as recall sets it.

An entry SHALL NOT carry `content`, `source`, `basis`, `inputs`, `unresolved`, `confidence`, `evidential`, `method` or `concludes`.

#### Scenario: A long synthesis is excerpted
- **WHEN** a matching synthesis has 900 code points of content, inputs and an `unresolved` paragraph
- **THEN** its entry's `excerpt` is the first 200 code points followed by `…`, and the entry has no `inputs`, `unresolved` or `source`

#### Scenario: A short claim is whole
- **WHEN** a matching claim's content is 80 code points
- **THEN** its `excerpt` equals its content

### Requirement: Find order and limit
Entries SHALL be ordered:
1. those whose folded content contains the whole folded query first;
2. then by the number of distinct query terms their content contains, descending;
3. then by `timestamp`, most recent first;
4. then by id, descending.

`--limit <n>` SHALL keep the first `n` entries in that order, and SHALL default to 10. The result SHALL carry `omitted`, the number of matching entries `--limit` removed, `0` included. A limit below 1 SHALL be a usage error (exit 2).

#### Scenario: A whole-query match outranks a newer partial one
- **WHEN** claim A (older) contains "billing timeout" and claim B (newer) contains only "timeout", and `find "billing timeout"` is run
- **THEN** A is returned before B

#### Scenario: Default limit
- **WHEN** 14 entries match and `find` is run without `--limit`
- **THEN** 10 entries are returned and `omitted` is 4

#### Scenario: Nothing cut
- **WHEN** 3 entries match
- **THEN** 3 entries are returned and `omitted` is 0

#### Scenario: Limit below 1
- **WHEN** `find latency --limit 0` is run
- **THEN** it exits 2 with error code `usage`

### Requirement: Exactly named particulars are reported
The result SHALL carry `particulars`: one `{particular, label, resolution}` for each merge class whose label or alias the query names exactly (the whole query, apart from edge characters, as *Recall by query* defines an exact match), with `resolution` set to `label` or `alias` as *Recall by query* resolves it, and in the order *Recall by query* gives those resolutions. `particular` SHALL be the class's lowest id. A class SHALL be listed whether or not any of its entries matched, and regardless of `--scope` and `--author`. Classes found only through content or a partial label SHALL NOT be listed. With `--particular`, `particulars` SHALL be empty.

#### Scenario: A named particular without claims
- **WHEN** "Billing Service" is defined with no claims and `find "billing service"` is run
- **THEN** `particulars` contains `{particular: <its id>, label: "Billing Service", resolution: "label"}`

#### Scenario: Content-only matches are not listed
- **WHEN** only a claim about Project X contains "latency", and `find latency` is run
- **THEN** `particulars` is empty and the claim's entry names Project X in `subject` and `label`

### Requirement: Find input and output
An empty or all-whitespace query SHALL be a usage error (exit 2). An unknown `--particular` or `--author` SHALL exit 3. An invalid `--scope` SHALL be a usage error.

`find --json` SHALL return `{query, particulars, entries, count, omitted}`, where `count` is the number of returned entries. With no match it SHALL return empty arrays, `count: 0`, and exit 0. The text output SHALL print one line per entry (its id, label, flags and excerpt) and, when `omitted` is non-zero, a line giving the count.

#### Scenario: No match
- **WHEN** `find zyzzyva --json` is run and nothing matches
- **THEN** it returns `{"query": "zyzzyva", "particulars": [], "entries": [], "count": 0, "omitted": 0}` and exits 0

#### Scenario: Empty query
- **WHEN** `find "  "` is run
- **THEN** it exits 2 with error code `usage`

