## MODIFIED Requirements

### Requirement: Index structure
`index.yaml` SHALL contain `format: dkf/0.1` and an `entries` list sorted by ascending id. Each entry SHALL carry `id` and `type`; particulars add `uri`; claims add `subject`, `scope`, `topics` (omitted when empty), `timestamp`, and `basis` as a list of ids when the claim carries one (omitted otherwise); syntheses add the claim fields plus `inputs` as a list of input ids, and `concludes`, after `inputs`, when the synthesis carries a boolean `concludes` (omitted otherwise, including when the file's value is not a boolean); merges add `uris` (two) and `timestamp`; promotions add `claims` (the covered ids) and `scope`, plus `timestamp`; any retracted object or record adds `retracted: true`. A claim entry SHALL NOT carry `inputs`, so that "has `inputs`" continues to mean "is a synthesis". Claim and synthesis entries SHALL additionally carry `author` and `document-author` (omitted when empty), serialised after `subject`, mirroring the object's `source.author` and `source.document.author` **as written** — never resolved. A claim or synthesis entry's `scope` SHALL be its **asserted** scope, so that the index remains a faithful cache of the files; effective scope is derived by combining those entries with the promotion entries, which is why promotions carry `claims` and `scope`. The file SHALL be serialised deterministically.

In a `dkf/0.2` workspace the index SHALL be the documents `workspace-layout` and `index-manifest` define, each carrying `format: dkf/0.2`: the root `index.yaml` with, in order, `format`, `segments` (each `{path, count}`, `index/legacy.yaml` first when it exists, then one per sealed month in ascending order), `entries` (objects minted in an open month), and `retracted` (sorted ids of objects whose `retracted.timestamp` falls in an open month or later); one `index/<YYYY-MM>.yaml` per sealed month that has mints or retractions, with `format`, `entries` (that month's mints) and `retracted` (that month's retractions, `[]` when none); and `index/legacy.yaml`, with `format` and `entries` for ids from which no month derives, present only when such ids exist. The current month SHALL be the month of the newest UUIDv7 id, the open months it and the month before, and every earlier month sealed; a workspace with no UUIDv7 id has no sealed month and its root carries every retraction. A segment's `count` SHALL equal its number of entries. Entries in a `dkf/0.2` index SHALL NOT carry `retracted`; every other entry field is as in `dkf/0.1`. The documents SHALL be a function of the files alone.

#### Scenario: Synthesis entry
- **WHEN** synthesis `syn_C` with inputs A and B and topic `architecture` is indexed
- **THEN** its entry is `{id: syn_C, type: synthesis, subject: <par>, author: …, scope: ..., topics: [architecture], timestamp: ..., inputs: [clm_A, clm_B]}`

#### Scenario: Inferred claim entry
- **WHEN** claim `clm_rule` with `basis: [clm_a, clm_b]` is indexed
- **THEN** its entry carries `basis: [clm_a, clm_b]` after `timestamp` and carries no `inputs`

#### Scenario: Staleness from the index
- **WHEN** a claim entry carries `basis` and one of the listed entries carries `retracted: true`
- **THEN** a consumer can report the claim as stale without opening its file

#### Scenario: Author mirrored as written
- **WHEN** a claim carries `author: ben` unresolved and is indexed
- **THEN** its entry carries `author: ben`, not a URI

#### Scenario: Merge entry
- **WHEN** merge `mrg_M` joining two URIs is indexed
- **THEN** its entry is `{id: mrg_M, type: merge, uris: [<a>, <b>], timestamp: ...}`

#### Scenario: Effective scope is computable from the index alone
- **WHEN** a consumer reads only `index.yaml`
- **THEN** it can compute every object's effective scope without opening an object file

#### Scenario: Shape of a sharded index
- **WHEN** a `dkf/0.2` workspace holds objects minted in August, September and October 2026, the newest in October, and an August claim retracted in September
- **THEN** `index.yaml` lists `{path: index/2026-08.yaml, count: <August's objects>}` under `segments`, carries September's and October's entries, and its `retracted` names the August claim; `index/2026-08.yaml` carries August's entries and `retracted: []`

#### Scenario: A month of retractions only
- **WHEN** objects are retracted in November 2026, none is minted that month, and the newest id is from January 2027
- **THEN** `index/2026-11.yaml` exists with empty `entries` and November's retractions

#### Scenario: No retracted flag on sharded entries
- **WHEN** a claim is retracted in a `dkf/0.2` workspace
- **THEN** its entry carries no `retracted` field and its id is in the `retracted` list of the document for the retraction's month

#### Scenario: Held-open synthesis entry
- **WHEN** a synthesis with `method: positions` and `concludes: false` is indexed
- **THEN** its entry carries `concludes: false` after `inputs`

#### Scenario: Legacy positions entry
- **WHEN** a `positions` synthesis without `concludes` is indexed
- **THEN** its entry carries no `concludes` field
