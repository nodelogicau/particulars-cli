# Claim Find

## Purpose
Checking before asserting whether the workspace already holds a claim: the claims and syntheses whose content matches a query, exactly as recall by query marks them matched, returned compactly (id, particular, flags, topics, a 200-code-point excerpt), ranked whole-query matches first and then by the rarity of the words matched, with the excerpt centred on the match and a default limit of 5 and an `omitted` count, alongside the particulars the query names exactly, served alike by `particulars find`, the MCP tool `claim_find` and `GET /api/v1/find`. A particulars extension.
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
- `excerpt`, as defined below;
- `relations`: present only when `--author` was given, as recall sets it.

An entry SHALL NOT carry `content`, `source`, `basis`, `inputs`, `unresolved`, `confidence`, `evidential`, `method` or `concludes`.

**The excerpt.** `excerpt` SHALL be `content` when `content` is at most 200 Unicode code points. Otherwise it SHALL be anchored on an occurrence in the folded content:
- the first occurrence of the whole folded query, when the content contains it;
- otherwise, the first occurrence of the rarest query term the content contains: the term with the lowest `df` as *Find order and limit* defines it, ties going to the term that comes first in the query.

Positions SHALL be counted in code points of the original content: an anchor covers the original code points whose folding produced it.
- When the anchor ends at or before code point 200, `excerpt` SHALL be the first 200 code points followed by `…`.
- Otherwise it SHALL be the 200 code points starting 60 code points before the anchor's first code point, or the last 200 code points of the content if fewer than 200 remain from there. It SHALL be preceded by `…`, and followed by `…` when content remains after it.

#### Scenario: A long synthesis is excerpted at its start when it matches early
- **WHEN** a matching synthesis has 900 code points of content, with the query term at code point 10, plus inputs and an `unresolved` paragraph
- **THEN** its entry's `excerpt` is the first 200 code points followed by `…`, and the entry has no `inputs`, `unresolved` or `source`

#### Scenario: A late match is shown in context
- **WHEN** a matching claim has 600 code points of content and the only query term first occurs at code point 400
- **THEN** its `excerpt` is `…`, then code points 340 to 539, then `…`, so it contains the term

#### Scenario: A match near the end
- **WHEN** a matching claim has 300 code points and the term first occurs at code point 280
- **THEN** its `excerpt` is `…` followed by the last 200 code points

#### Scenario: The rarest term anchors
- **WHEN** a 500-code-point claim contains "mcp" at code point 5 and "latency" at code point 350, and "latency" is in fewer matching entries than "mcp"
- **THEN** its `excerpt` is the window around "latency", not the opening

#### Scenario: Folding changes length
- **WHEN** a 400-code-point claim contains "Straße" before the query term "latency" at code point 300
- **THEN** the excerpt's window is placed by original code points and contains "latency"

#### Scenario: A short claim is whole
- **WHEN** a matching claim's content is 80 code points
- **THEN** its `excerpt` equals its content

### Requirement: Find order and limit
Let `N` be the number of matching entries after `--particular`, `--author`, `--scope` and `--include-retracted` have applied. For each distinct folded query term `t`, let `df(t)` be the number of those entries whose folded content contains `t`. An entry's score SHALL be the sum, taken in query-term order in IEEE 754 double precision, of `ln(N / df(t))` over the distinct terms its folded content contains.

Entries SHALL be ordered:
1. those whose folded content contains the whole folded query first;
2. then by score, descending;
3. then by `timestamp`, most recent first;
4. then by id, descending.

The set of matching entries SHALL NOT depend on the score.

`--limit <n>` SHALL keep the first `n` entries in that order, and SHALL default to 5. The result SHALL carry `omitted`, the number of matching entries `--limit` removed, `0` included. A limit below 1 SHALL be a usage error (exit 2).

#### Scenario: A whole-query match outranks a newer partial one
- **WHEN** claim A (older) contains "billing timeout" and claim B (newer) contains only "timeout", and `find "billing timeout"` is run
- **THEN** A is returned before B

#### Scenario: A rare word outranks common ones
- **WHEN** 20 entries match `find "mcp tool latency"`: 18 contain "mcp" and "tool" but not "latency", and 2 contain only "latency"
- **THEN** the 2 "latency" entries are returned first

#### Scenario: A word in every match weighs nothing
- **WHEN** `find "tool payload"` matches 6 entries, every one contains "tool", and only the oldest also contains "payload"
- **THEN** the oldest entry comes first, and the other five follow most recent first: "tool" adds 0 to every score

#### Scenario: Equal scores fall to recency
- **WHEN** two matching entries contain the same query terms
- **THEN** the more recent comes first, and with equal timestamps the higher id

#### Scenario: Default limit
- **WHEN** 14 entries match and `find` is run without `--limit`
- **THEN** 5 entries are returned and `omitted` is 9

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

