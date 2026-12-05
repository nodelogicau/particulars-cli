## ADDED Requirements

### Requirement: Assert-unless-found tool
The server SHALL expose `claim_assert_new` as an additive, non-destructive tool. Its description SHALL begin with "(particulars extension, not part of the DKF tool set)".

**Inputs:** every input `claim_assert` takes, with the same names, schema, shorthand and folding, plus a required `unless_found`, a string.

**Result:** its structured result SHALL equal `particulars claim assert --unless-found <unless_found> --json` with the corresponding flags, as `assert-unless-found` defines it, over the same workspace state:
- `"asserted": true` with the claim when nothing is found;
- `"asserted": false` with `found` when something is.

A result with `asserted: false` SHALL NOT be an error result. Its text SHALL say that nothing was written and how many entries were found.

**Errors:** refusals SHALL be error results carrying the CLI's codes. An empty `unless_found` SHALL be a `usage` error.

**Locking:** the check and the write SHALL run under the server's write lock, as one operation.

**Descriptions:**
- `claim_assert_new`'s description SHALL say that it asserts the claim unless an entry on the same particular already contains every word of `unless_found`, and that to write anyway the caller uses `claim_assert`.
- `claim_assert`'s and `claim_find`'s descriptions SHALL name `claim_assert_new` as the one-call form.

`claim_assert` SHALL be unchanged.

#### Scenario: One call writes a new claim
- **WHEN** `claim_assert_new{particular_id: "Project X", content: "The bridge adds 1–3 s of latency per call", evidential: "observed", unless_found: "bridge latency"}` is called, and no entry on Project X contains both words
- **THEN** the claim is written, and the result equals `claim_assert`'s with `asserted: true`

#### Scenario: One call reports the existing claim
- **WHEN** the same call is made and a claim on Project X contains both words
- **THEN** nothing is written, and the result is not an error and carries `asserted: false` and `found`

#### Scenario: Equal to the CLI
- **WHEN** `claim_assert_new` and `particulars claim assert --unless-found` are run with the same inputs over the same workspace state
- **THEN** their structured results are equal, apart from the minted id and the timestamp when a claim is written

#### Scenario: Missing unless_found
- **WHEN** `claim_assert_new` is called without `unless_found`
- **THEN** the result is an error result naming `unless_found`, and nothing is written

#### Scenario: Blank unless_found
- **WHEN** `claim_assert_new` is called with `unless_found: " "`
- **THEN** the result is an error result with code `usage`, and nothing is written
