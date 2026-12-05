## ADDED Requirements

### Requirement: Find tool
The server SHALL expose `claim_find(query, particular_id?, limit?, scope?, author?, include_retracted?)` as a read-only tool whose description begins with "(particulars extension, not part of the DKF tool set)". The description SHALL say it is the check to run before asserting. Its structured result SHALL equal `particulars find <query>` with the corresponding flags and `--json`, as `claim-find` defines it. Refusals SHALL be error results carrying the CLI's codes: `usage` for an empty query, a limit below 1 or an invalid scope, and `not_found` for an unknown particular or author.

`knowledge_recall`'s description SHALL point to `claim_find` for checking whether a claim is already recorded.

#### Scenario: Find over MCP equals the CLI
- **WHEN** `claim_find{query: "latency", limit: 5}` is called
- **THEN** its structured result equals `particulars find latency --limit 5 --json` over the same workspace state

#### Scenario: Empty query
- **WHEN** `claim_find{query: ""}` is called
- **THEN** the result is an error result with code `usage`
