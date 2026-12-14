## ADDED Requirements

### Requirement: Show tool
The server SHALL expose `claim_show(claim_id)` as a read-only tool whose description begins with "(particulars extension, not part of the DKF tool set)". The description SHALL say that it gives why a retracted claim was withdrawn, and that it doesn't say whether the claim is current. Its data SHALL equal `particulars show <id> --json`, as `object-show` defines it. `claim_id` SHALL accept the id of a claim or synthesis. Refusals SHALL be error results carrying the CLI's codes: `not_found` for an unknown id, and `usage` for a malformed id or one of another type.

#### Scenario: Why a claim was withdrawn
- **WHEN** `claim_show` is called over HTTP with the id of a retracted claim
- **THEN** the result has the retraction's `reason` and `source`, and equals `particulars show <id> --json` over the same workspace state

#### Scenario: Unknown id
- **WHEN** `claim_show` is called with a well-formed id that isn't in the workspace
- **THEN** the result has `isError: true` and `error.code: "not_found"`
