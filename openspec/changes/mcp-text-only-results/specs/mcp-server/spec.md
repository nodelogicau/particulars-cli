## MODIFIED Requirements

### Requirement: Results carry their data as text
A successful tool result SHALL carry exactly two text blocks: its one-line summary, then its data as compact JSON. The result SHALL NOT carry `structuredContent`. The data is sent once, in the form every client passes to the model. Wherever this specification speaks of a tool's structured result, it means the JSON value of that second text block. Error results are unaffected: they keep the shape given in "Errors are tool results with CLI codes".

#### Scenario: Listing in a text-only client
- **WHEN** `unresolved_list` returns one entry
- **THEN** the first text block is `1 unresolved`, and the second parses as JSON naming that entry's synthesis

#### Scenario: No structured copy
- **WHEN** any tool returns successfully
- **THEN** the result has no `structuredContent`, and its second text block parses as a JSON object

#### Scenario: Data equals the CLI
- **WHEN** a client calls `knowledge_recall{particular_id: "Project X", entry_limit: 1}`
- **THEN** the second text block parses to the same value as `particulars recall "Project X" --entry-limit 1 --json`

#### Scenario: Errors keep their structured copy
- **WHEN** `unresolved_list{particular_id: "Nobody"}` is called
- **THEN** the result has `isError: true`, the text block `not_found: …`, and `structuredContent` `{"error": {"code": "not_found", …}}`
