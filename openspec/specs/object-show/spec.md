# Object Show

## Purpose
Reading one claim or synthesis whole by id: the fields a recall entry has, without the marks that depend on the rest of the particular, and, when it was retracted, the retraction with its time, reason, source, kind and successor, served alike by `particulars show`, the MCP tool `claim_show` and `GET /api/v1/objects/{id}`. A particulars extension.
## Requirements
### Requirement: Show one claim or synthesis
`particulars show <id>` SHALL return the claim or synthesis with that id. In JSON mode the result SHALL be one object with the fields and values that a `recall --include-retracted` entry for the same object has, except `current`, `unsynthesised`, `open`, `relations` and `matched`, which SHALL NOT be present. `content` SHALL be given whole. The command's help SHALL say that it doesn't report whether the object is current, and name `recall`.

An unknown id SHALL exit 3. A malformed id, or one of another type, SHALL exit 2, and the message for a particular's id SHALL name `particular resolve`. The command SHALL NOT write to the workspace.

#### Scenario: A claim
- **WHEN** `show clm_A --json` is run for a claim by Ada with Claude, citing a document
- **THEN** the result has the claim's `content` whole, its `source` with the document, its `timestamp`, `scope` and `topics`, and `retracted: false`, and has no `retraction`

#### Scenario: A synthesis
- **WHEN** `show syn_B --json` is run
- **THEN** the result has the synthesis's `inputs` with their roles, its `unresolved` and its `method`

#### Scenario: A promoted claim
- **WHEN** a claim asserted as `personal` was promoted to `public`, and `show` is run on it
- **THEN** `scope` is `public`, as in `recall`

#### Scenario: The current synthesis isn't marked
- **WHEN** `show` is run on a particular's current synthesis
- **THEN** the result has no `current` field

#### Scenario: A particular's id
- **WHEN** `show par_X` is run
- **THEN** it exits 2, and the message names `particular resolve`

#### Scenario: Unknown id
- **WHEN** `show` is run with a well-formed claim id that isn't in the workspace
- **THEN** it exits 3

### Requirement: A retracted object is shown with its retraction
`show` SHALL return a retracted object without being asked to include it. In JSON mode the object SHALL carry `retracted: true` and a `retraction` object with `timestamp`, `reason` and `source`, and with `kind` and `superseded_by` when the file has them. `kind` SHALL NOT be inferred when it is absent. `superseded_by` SHALL be the id, and SHALL NOT be expanded.

#### Scenario: A superseded claim
- **WHEN** a claim was retracted with a reason, `--kind supersession` and `--superseded-by clm_B`, and `show` is run on it with `--json`
- **THEN** `retraction` has the time, the reason as written, who retracted it, `kind: "supersession"` and `superseded_by: "clm_B"`, and the claim's own `source` is still who asserted it

#### Scenario: No kind was declared
- **WHEN** a claim was retracted with `--superseded-by` and without `--kind`
- **THEN** `retraction` has `superseded_by` and no `kind`

### Requirement: The text form opens with a retraction
In text mode `show` SHALL print the object's fields and its content whole. For a retracted object, the retraction SHALL come before the content: that it was retracted, when, by whom, the reason, and what superseded it.

#### Scenario: Reading a retracted claim
- **WHEN** `show` is run without `--json` on a retracted claim
- **THEN** the reason is printed above the claim's content

