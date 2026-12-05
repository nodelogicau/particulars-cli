# Knowledge Query

## Purpose

Recalling claims and syntheses in lineage order with filters, and tracing the provenance tree of any assertion.
## Requirements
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

### Requirement: Recall by topic
`particulars recall --topic <t>` without a particular SHALL return all non-retracted claims and syntheses whose `context.topics` contains `t`, across all particulars, ordered by ascending id. When combined with a particular, results SHALL satisfy both filters.

#### Scenario: Topic across particulars
- **WHEN** claims about two different particulars both carry topic `architecture` and `recall --topic architecture` is run
- **THEN** both claims are returned

### Requirement: Scope filter
`--scope <s>` SHALL restrict results to objects whose **effective** scope equals `s` — the widest scope named by a non-retracted promotion covering the object, or its asserted `context.scope` when none does. The `scope` reported on each entry SHALL be the effective scope. In a workspace with no promotion records this SHALL be identical to filtering on `context.scope`.

#### Scenario: Filtering by scope
- **WHEN** `recall "Project X" --scope public` is run
- **THEN** only objects whose effective scope is `public` are returned

#### Scenario: A promoted claim becomes visible to a wider filter
- **WHEN** a claim asserted `personal` is promoted to `organisation` and `recall --scope organisation` is run
- **THEN** the claim is returned and its reported `scope` is `organisation`

#### Scenario: Topics honour effective scope
- **WHEN** `topics --scope organisation` is run in a workspace where a `personal` claim carrying topic `billing` has been promoted to `organisation`
- **THEN** `billing` is counted

### Requirement: Lineage trace
`particulars lineage <id> [--depth <n>]` SHALL return the provenance tree rooted at the given claim or synthesis, recursively expanding each synthesis's `inputs` (with their `role` and `weight`) and each claim's `basis` up to `depth` levels (default unlimited), with a basis edge and an input edge each counting as one level. Basis children SHALL be listed under `basis`, separately from `inputs`, and SHALL carry no `role` or `weight`; in text mode they SHALL be labelled `basis`. Every node SHALL carry both lists, empty when there is nothing to list. Traversal SHALL expand each object at most once: a later occurrence of an object already expanded elsewhere in the tree SHALL appear as a node carrying its `id` and `type` and `repeated: true`, and SHALL NOT be expanded, while an occurrence of an object still on the current path SHALL carry `cycle: true`. Retracted ancestors SHALL be included and marked `retracted: true`; when a retracted node's block names a `superseded-by`, the node SHALL carry `superseded_by` with that id, which SHALL NOT be expanded as an input. In JSON mode the result SHALL be a nested object; in text mode an indented tree. An unknown id SHALL exit 3. The MCP `lineage_trace` tool SHALL return the same tree.

#### Scenario: Two-level tree
- **WHEN** `syn_D` cites `syn_C` (thesis) and `clm_E` (antithesis), and `syn_C` cites `clm_A` and `clm_B`, and `lineage syn_D` is run
- **THEN** the tree shows `syn_D` → `syn_C` (thesis) → `clm_A`, `clm_B`, and `syn_D` → `clm_E` (antithesis)

#### Scenario: Depth limited
- **WHEN** `lineage syn_D --depth 1` is run for the structure above
- **THEN** the tree shows `syn_D` with children `syn_C` and `clm_E` and no grandchildren

#### Scenario: Claim has no lineage
- **WHEN** `lineage clm_A` is run for a claim with no basis
- **THEN** the result is the claim alone with empty `inputs` and `basis` lists

#### Scenario: Walking from a rule to its instances
- **WHEN** `lineage clm_rule` is run on a claim whose basis lists `clm_a`, `clm_b` and `clm_c`
- **THEN** the tree shows the three claims under `basis`, and its `inputs` list is empty

#### Scenario: Through a synthesis to a rule's instances
- **WHEN** `syn_1` cites `clm_rule` as `thesis`, `clm_rule`'s basis lists `clm_a`, and `lineage syn_1` is run
- **THEN** the tree shows `syn_1` → `clm_rule` (thesis) → `clm_a` (basis)

#### Scenario: An object reached twice
- **WHEN** `syn_D` cites `syn_C` and `clm_A`, and `syn_C` also cites `clm_A`
- **THEN** `clm_A` is expanded once, and its other occurrence carries `repeated: true` with no children

#### Scenario: Superseded node
- **WHEN** `clm_A` was retracted with `superseded-by: clm_Y` and `lineage syn_C` (which cites `clm_A`) is run
- **THEN** the `clm_A` node has `retracted: true` and `superseded_by: clm_Y`, and `clm_Y` does not appear as a child of `clm_A`

### Requirement: Topic listing
`particulars topics [<particular>] [--scope <s>] [--include-retracted]` SHALL list every topic carried by claims and syntheses in the workspace (or about the resolved particular), with the number of assertions carrying it and the number of distinct particulars among them, sorted by topic name. Retracted assertions SHALL be excluded unless `--include-retracted` is given.

#### Scenario: Topics across particulars
- **WHEN** a claim about Project X carries topics `architecture` and `db`, a claim about Project Y carries `architecture`, and `topics` is run
- **THEN** the result lists `architecture` (2 assertions, 2 particulars) and `db` (1 assertion, 1 particular)

#### Scenario: Retracted excluded
- **WHEN** the only claim carrying `db` is retracted and `topics` is run
- **THEN** `db` is absent; with `--include-retracted` it is present

#### Scenario: Per particular
- **WHEN** `topics "Project Y"` is run
- **THEN** only topics carried by assertions about Project Y are listed

### Requirement: Recall entries carry the warrant
Each recall entry for a claim SHALL include `evidential` when the file declares one, and SHALL omit it when the file predates the field — so a consumer sees exactly the three-values-or-absent that the file says, and `undeclared` remains a validator's report rather than a value that travels. An entry for a claim that carries `basis` SHALL include `basis` as written, and SHALL omit it otherwise. Lineage order SHALL treat basis members as predecessors of the claim citing them, as inputs are of a synthesis, so a recalled rule follows the instances it rests on.

#### Scenario: Declared and undeclared side by side
- **WHEN** `recall` returns one claim carrying `evidential: held` and one written before the field existed
- **THEN** the first entry carries `"evidential": "held"` and the second carries no `evidential` key

#### Scenario: A rule and its instances
- **WHEN** `recall` returns `clm_rule` with `basis: [clm_a]` and also returns `clm_a`
- **THEN** the `clm_rule` entry carries `"basis": ["clm_a"]` and comes after the `clm_a` entry

### Requirement: Recall by author
`particulars recall [--author <id|uri|label|alias>]` SHALL return the non-retracted claims and syntheses asserted by or reported from the resolved particular's merge equivalence class — an object is asserted by the particular its `source.author` resolves to and reported from the particular its `source.document.author` resolves to, per `source-attribution`. Each returned entry SHALL carry `relations`, a list containing `asserted`, `reported`, or both, never empty. `--author` SHALL be a sufficient selector on its own and SHALL be combinable with a subject, `--topic`, `--scope`, and `--include-retracted`, results satisfying every filter given. An author query resolving to no particular SHALL exit 3; one matching several SHALL exit 2 listing the candidate ids. Entries returned without `--author` SHALL NOT carry `relations`.

#### Scenario: Everything Jane said
- **WHEN** `recall --author jane` is run where one claim's `source.author` and another claim's `source.document.author` resolve to Jane's class
- **THEN** both are returned, the first with `relations: [asserted]`, the second with `relations: [reported]`

#### Scenario: Both relations on one object
- **WHEN** a claim's `source.author` and `source.document.author` both resolve to Ben's class and `recall --author ben` is run
- **THEN** that entry carries `relations: [asserted, reported]`

#### Scenario: Author with a subject
- **WHEN** `recall "Project X" --author jane` is run
- **THEN** only objects whose subject is in Project X's class and which are asserted by or reported from Jane are returned

#### Scenario: Attribution across a merge
- **WHEN** a person's URN and ORCID are merged, a claim carries the URN as `source.author`, and `recall --author <ORCID>` is run
- **THEN** the claim is returned, its file unchanged

### Requirement: Recall by query
`particulars recall --query <text> [--author <who>] [--topic <t>]... [--scope <s>] [--include-retracted] [--limit <n>]` SHALL implement DKF `recall-query`'s lexical baseline:
- **Particulars resolved.** It SHALL resolve the particulars whose label, an alias, or the `content` of a claim or synthesis about them matches the query, ignoring every filter.
- **Response per particular.** It SHALL then return, for each resolved merge class, exactly what `recall <lowest member id>` would return with the same `--author`, `--topic`, `--scope`, and `--include-retracted`. A class with nothing left after filtering SHALL be omitted.
- **Terms.** A term SHALL be a maximal run of characters without the Unicode `White_Space` property. Leading and trailing characters that are of Unicode general category P or have the Unicode `White_Space` property SHALL be removed from the whole query and from each term, as written and before case folding, and interior characters SHALL be kept. A term empty after removal SHALL be ignored.
- **Matching.** Matching SHALL be under full Unicode case folding. A text SHALL match when the trimmed whole query or any one trimmed term is a substring of it.
- **Empty query.** A query empty after removal SHALL produce an empty result and exit 0.

`--query` SHALL be a usage error together with a positional particular.

The JSON result SHALL carry:
- `query`;
- `particulars`, a list of `{particular, label, resolution, entries}`, plus `class` when the class has more than one member, where `particular` is the lowest id in the class;
- `count`, the number of particulars returned;
- `omitted`, the number of non-empty resolved classes not returned because of the limit;
- `author` when `--author` is given.

Entries SHALL be as in recall by particular. An entry whose `content` matches SHALL carry `matched: true`.

`resolution` SHALL be:
- `label` when a member's label, case-folded, occurs in the case-folded query with every query character outside that occurrence of category P or `White_Space`;
- otherwise `alias`, on the same test against aliases;
- otherwise `lexical`.

Particulars SHALL be ordered by `resolution` in that order. Within each value they SHALL be ordered by:
1. within `label` and `alias` only, the length in code points, after case folding, of the longest label or alias that makes the particular exact, longer first;
2. whether the trimmed whole query matches a member's label, an alias, or an entry's `content`, matches first;
3. the number of distinct case-folded trimmed terms that match any of those, more first;
4. ascending `particular`.

`--limit` SHALL count particulars, keeping the first in this order with their entries whole. It SHALL default to 10 when omitted or `0`, and SHALL be a usage error when negative.

#### Scenario: A query matches a superseded claim
- **WHEN** `clm_1` about Project T contains "auth timeout", `syn_1` about Project T synthesises `clm_1` without the phrase, and `recall --query "auth timeout" --json` is run
- **THEN** Project T's entry lists `clm_1` with `matched: true` and `syn_1` with `current: true`

#### Scenario: A question mark does not hide a term
- **WHEN** a claim reads "The session timeout is 30 minutes." and `recall --query "timeout?"` is run
- **THEN** its subject is returned with `resolution: lexical` and the claim is `matched`

#### Scenario: An identifier at the end of a sentence
- **WHEN** a claim contains `PROJ-1234` and `recall --query "the ticket was PROJ-1234."` is run
- **THEN** the claim's subject is returned

#### Scenario: Interior punctuation is kept
- **WHEN** a claim's only matching text is "v1.2" and `recall --query "v1.2.3?"` is run
- **THEN** its subject is not returned

#### Scenario: Full case folding
- **WHEN** a claim contains "Straße" and `recall --query STRASSE` is run
- **THEN** the claim's subject is returned

#### Scenario: A name asked about is exact
- **WHEN** particulars are labelled `Project X` and `C#`, and the queries are `Project X?`, `"Project X"`, and `C#?`
- **THEN** each named particular has `resolution: label`

#### Scenario: A prefix is not exact
- **WHEN** a particular is labelled `C#`, a claim about it contains "C", and the query is `C`
- **THEN** its `resolution` is `lexical`

#### Scenario: Exact alias
- **WHEN** a particular has alias `DKF` and the query is `dkf`
- **THEN** its `resolution` is `alias`

#### Scenario: Punctuation alone
- **WHEN** the query is `?!`, even with a particular labelled `?`
- **THEN** `particulars` is empty and the command exits 0

#### Scenario: Retracted match
- **WHEN** the only match for the query is a retracted claim about Project A, which has other claims, and `--include-retracted` is not given
- **THEN** Project A is returned, but the retracted claim is not among its entries and does not count toward its terms

#### Scenario: Nothing in scope
- **WHEN** the query resolves Project P, all of whose objects are `personal`, and `--scope public` is given
- **THEN** Project P is not returned and is not counted in `omitted`

#### Scenario: A merge class appears once
- **WHEN** Project A and Project B are merged and the query matches a claim about each
- **THEN** one particular is returned, under the lower id, with `class` listing both and entries about both

#### Scenario: More terms matched ranks first
- **WHEN** the query is `auth timeout`, Project A's entries contain "auth" and "timeout" in separate claims, Project B's contain only "auth", and `--limit 1` is given
- **THEN** Project A is returned and `omitted` is 1

#### Scenario: The whole query ranks first
- **WHEN** the query is `auth timeout`, Project A has a claim containing "auth timeout", and Project B has "auth" and "timeout" in separate claims
- **THEN** Project A is ordered before Project B

#### Scenario: Exact before lexical under a limit
- **WHEN** one particular is labelled `Billing` and has a claim, twelve others have claims containing "billing", and `recall --query billing` is run
- **THEN** ten particulars are returned, the first with `resolution: label`, and `omitted` is 3

#### Scenario: Query and particular together
- **WHEN** `recall "Project X" --query timeout` is run
- **THEN** the command exits with the usage code

#### Scenario: Filters combine with a query
- **WHEN** `recall --query timeout --topic auth` is run
- **THEN** every returned entry carries topic `auth`

#### Scenario: Whitespace beside a name is still exact
- **WHEN** a particular is labelled `Project X` and the queries are `Project X ?` and a space, `Project X`, and a line feed
- **THEN** its `resolution` is `label` for each

#### Scenario: Interior whitespace is kept
- **WHEN** a particular is labelled `Project X` and the query is `Project  X` with two spaces
- **THEN** its `resolution` is not `label`

#### Scenario: Whitespace alone
- **WHEN** the query is three spaces
- **THEN** `particulars` is empty and the command exits 0

#### Scenario: Edge whitespace does not change the order
- **WHEN** the query is `auth timeout ` with a trailing space, Project A's only claim ends with "auth timeout", and Project B has "auth" and "timeout" in separate claims
- **THEN** Project A is ordered before Project B

#### Scenario: The longer exact name ranks first
- **WHEN** `C` and `C#` are labels, `C` has the lower id, the query is `C#`, and `--limit 1` is given
- **THEN** both are `label`, `C#` is returned, and `omitted` is 1

### Requirement: Recall can cap the entries each particular returns
`particulars recall <particular>` and `particulars recall --query <text>` SHALL accept `--entry-limit <n>`, implementing DKF `recall-entry-limit`. When `--entry-limit` is omitted, the result SHALL be unchanged. When it is given and a particular's part of the result, after `--author`, `--scope`, `--topic` and `--include-retracted` are applied, has more than `n` entries, exactly `n` SHALL be kept. Each entry belongs to the first of these tiers that applies, and entries SHALL be taken in tier order:

1. the entry marked `current`, if it is in the result;
2. entries marked `unsynthesised`;
3. in recall by query only, entries marked `matched`;
4. every other entry.

Within a tier, entries SHALL be taken most recent first, by descending `timestamp`, with ties broken by descending id. The kept entries SHALL be returned in lineage order. Every mark on a kept entry (`current`, `unsynthesised`, `matched`, `open`) SHALL be the mark it carries without the cap. The top-level `open` of recall by particular SHALL list the returned entries marked `open: true`, as without the cap. In recall by query, the cap SHALL apply to each returned particular after the particulars are ranked and `--limit` is applied, and SHALL NOT change which particulars are returned.

When `--entry-limit` is given, the JSON result of recall by particular, and each element of `particulars` in recall by query, SHALL carry `omitted`: the number of entries the cap removed, `0` when it removed none. `omitted` SHALL NOT count entries removed by `--author`, `--scope`, `--topic` or `--include-retracted`. Without `--entry-limit`, no `omitted` field SHALL be added to recall by particular, and the per-particular elements of recall by query SHALL carry no `omitted`. The top-level `omitted` of recall by query, which counts particulars cut by `--limit`, SHALL be unchanged.

#### Scenario: The belief survives the cap
- **WHEN** `par_T` has `syn_1` as `current`, followed in lineage order by ten later claims, and `recall par_T --entry-limit 1 --json` is run
- **THEN** the result contains `syn_1` with `current: true`, and `omitted` is 10

#### Scenario: Disagreement is kept before history
- **WHEN** `par_T` has `current` `syn_2`, which synthesises `clm_1` to `clm_5`, later claims `clm_6` and `clm_7` are unsynthesised, and `recall par_T --entry-limit 3 --json` is run
- **THEN** the result contains `syn_2`, `clm_6` and `clm_7`, and `omitted` is 5

#### Scenario: Most recent first within a tier
- **WHEN** `par_T` has no synthesis and claims `clm_1`, `clm_2` and `clm_3` with ascending timestamps, and `recall par_T --entry-limit 2 --json` is run
- **THEN** the result contains `clm_2` then `clm_3`, and `omitted` is 1

#### Scenario: Equal timestamps break by id
- **WHEN** two unsynthesised claims about `par_T` have the same `timestamp`, and the cap has room for only one of them
- **THEN** the one with the higher id is kept

#### Scenario: Kept entries keep lineage order
- **WHEN** a cap keeps `current` and two unsynthesised claims, one of which precedes `current` in lineage order
- **THEN** the three are returned in lineage order, not in the order they were selected

#### Scenario: A cap larger than the lineage
- **WHEN** `par_T`'s result has four entries and `--entry-limit 10` is given
- **THEN** all four are returned and `omitted` is 0

#### Scenario: No cap, no count
- **WHEN** `recall par_T --json` is run without `--entry-limit`
- **THEN** the result is `par_T`'s whole lineage and carries no `omitted`

#### Scenario: Filtered entries are not counted as omitted
- **WHEN** `par_T` has three `public` entries and five `personal` ones, and `recall par_T --scope public --entry-limit 2 --json` is run
- **THEN** two `public` entries are returned and `omitted` is 1

#### Scenario: Withdrawn entries come last
- **WHEN** `recall par_T --include-retracted --entry-limit 2 --json` is run, `par_T` has a `current` synthesis and an unsynthesised claim, and its most recent entry is a retracted claim
- **THEN** the synthesis and the unsynthesised claim are kept and the retracted claim is not

#### Scenario: The cap applies across a merge class
- **WHEN** `par_A` and `par_B` are merged, unsynthesised claims about each exist, and `recall par_A --entry-limit 2 --json` is run
- **THEN** the two most recent unsynthesised claims across both are kept, whichever particular they are about

#### Scenario: Matched entries before history by query
- **WHEN** `par_T` has `current` `syn_1`, no unsynthesised entries, and a superseded claim matching "timeout", and `recall --query timeout --entry-limit 2 --json` is run
- **THEN** `par_T`'s element contains `syn_1` and the matching claim with `matched: true`, and carries `omitted`

#### Scenario: The cap does not change which particulars a query returns
- **WHEN** `recall --query timeout --limit 3 --json` and `recall --query timeout --limit 3 --entry-limit 1 --json` are run
- **THEN** both return the same particulars in the same order

### Requirement: `--entry-limit` is a positive integer used with a particular or a query
`--entry-limit` SHALL be an integer of at least 1. Any other value SHALL be a usage error (exit 2), never an empty or uncapped result. `--entry-limit` SHALL be a usage error in recall that has neither a positional particular nor `--query`, and in recall by particular together with `--limit`.

#### Scenario: Zero is refused
- **WHEN** `recall par_T --entry-limit 0` is run
- **THEN** the command exits 2

#### Scenario: A negative cap is refused
- **WHEN** `recall --query timeout --entry-limit -1` is run
- **THEN** the command exits 2

#### Scenario: Topic-only recall refuses the cap
- **WHEN** `recall --topic billing --entry-limit 5` is run
- **THEN** the command exits 2

#### Scenario: Two caps on one particular are refused
- **WHEN** `recall par_T --limit 5 --entry-limit 5` is run
- **THEN** the command exits 2

