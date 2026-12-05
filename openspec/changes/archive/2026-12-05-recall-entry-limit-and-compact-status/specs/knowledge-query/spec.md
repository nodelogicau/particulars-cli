## ADDED Requirements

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
