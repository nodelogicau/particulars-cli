## MODIFIED Requirements

### Requirement: Read-only views
With `serve --api --http <addr>`, the server SHALL serve the following `GET` views under `/api/v1/`. Each view's response body SHALL be compact JSON that parses to the same value as the `--json` output of the listed command, run against the same workspace state. That output is also the structured result of the matching MCP tool.

| Route | Query parameters | Equals |
|---|---|---|
| `/api/v1/particulars/{ref}` | `author`, `scope`, `topic` (repeatable), `include_retracted`, `limit`, `entry_limit` | `recall <ref> … --json` |
| `/api/v1/particulars/{ref}/conflicts` | none | `conflicts <ref> --json` |
| `/api/v1/conflicts` | none | `conflicts --json` |
| `/api/v1/recall` | `query`, `topic` (repeatable), `author`, `scope`, `include_retracted`, `limit`, `entry_limit` | `recall --query … --topic … --author … --json` |
| `/api/v1/resolve` | `ref` (required) | the `particular_resolve` result |
| `/api/v1/objects/{id}` | none | `show <id> --json` |
| `/api/v1/objects/{id}/lineage` | `depth` | `lineage <id> --json` |
| `/api/v1/unresolved` | `particular`, `scope`, `include_none` | `unresolved … --json` |
| `/api/v1/open` | `particular`, `scope` | `open … --json` |
| `/api/v1/find` | `query` (required), `particular`, `limit`, `scope`, `author`, `include_retracted` | `find <query> … --json` |
| `/api/v1/topics` | `particular`, `scope`, `include_retracted` | `topics … --json` |
| `/api/v1/status` | `detail` | the `workspace_status` result with the same `detail` |

`{ref}`, `ref`, `particular` and `author` SHALL accept an id, URI, label or alias, percent-encoded where needed, and resolve it as the CLI does. `/api/v1/recall` SHALL require at least one of `query`, `topic` or `author`, and SHALL combine them as `recall` combines its flags. `entry_limit` SHALL be accepted and refused exactly as `recall --entry-limit` is, a refusal being a usage error. A boolean parameter SHALL accept only `true` or `false`. An unknown query parameter, or a non-repeatable parameter given twice, SHALL be a usage error. No view SHALL write to the workspace.

#### Scenario: Recall over REST equals the CLI
- **WHEN** `GET /api/v1/particulars/Project%20X` is requested
- **THEN** the response is 200 with `Content-Type: application/json`, and its body parses to the same value as `particulars recall "Project X" --json`

#### Scenario: A URI as the reference
- **WHEN** `GET /api/v1/particulars/https%3A%2F%2Fexample.org%2Fx` is requested and a particular has that URI
- **THEN** the response is that particular's recall

#### Scenario: Workspace-wide held tensions
- **WHEN** `GET /api/v1/open?scope=public` is requested
- **THEN** the body equals `particulars open --scope public --json`

#### Scenario: Recall needs a selector
- **WHEN** `GET /api/v1/recall` is requested with no parameters
- **THEN** the response is 400 with `error.code: "usage"`

#### Scenario: Unknown parameter
- **WHEN** `GET /api/v1/unresolved?includeNone=true` is requested
- **THEN** the response is 400 with `error.code: "usage"`, and the message names `includeNone`

#### Scenario: Capped recall over REST equals the CLI
- **WHEN** `GET /api/v1/particulars/Project%20X?entry_limit=3` is requested
- **THEN** the body parses to the same value as `particulars recall "Project X" --entry-limit 3 --json`

#### Scenario: A non-positive cap is refused
- **WHEN** `GET /api/v1/recall?query=timeout&entry_limit=0` is requested
- **THEN** the response is 400 with `error.code: "usage"`

#### Scenario: Status is compact unless detail is asked for
- **WHEN** `GET /api/v1/status` and `GET /api/v1/status?detail=true` are requested
- **THEN** the first body equals `workspace_status` without `detail`, and the second equals `workspace_status{detail: true}`

#### Scenario: Find over REST equals the CLI
- **WHEN** `GET /api/v1/find?query=latency&limit=5` is requested
- **THEN** the body parses to the same value as `particulars find latency --limit 5 --json`

#### Scenario: Find needs a query
- **WHEN** `GET /api/v1/find` is requested with no `query`
- **THEN** the response is 400 with `error.code: "usage"`

#### Scenario: A retracted object over REST equals the CLI
- **WHEN** `GET /api/v1/objects/{id}` is requested for a retracted claim
- **THEN** the body parses to the same value as `particulars show <id> --json`, with the retraction's reason

#### Scenario: An unknown object
- **WHEN** `GET /api/v1/objects/{id}` is requested with a well-formed id that isn't in the workspace
- **THEN** the response is 404 with `error.code: "not_found"`
