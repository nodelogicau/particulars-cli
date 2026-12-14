# REST API

## Purpose
Read-only REST views of one workspace under `/api/v1/`, served by `serve --api` beside `/mcp`, for clients that need no model: the same values as the CLI's `--json` and the MCP read tools, strict parameters, JSON errors with the CLI's codes, body-hashed ETags, a self-describing OpenAPI document, and the same bearer token and loopback rules as MCP. A particulars extension, not part of the DKF specification.
## Requirements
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

### Requirement: Views are deterministic and cacheable
Two requests for the same view and parameters, against an unchanged workspace, SHALL return identical bodies. Every successful response SHALL carry a strong `ETag` derived from a hash of its body, and `Cache-Control: no-cache`. A request whose `If-None-Match` matches the current `ETag` SHALL get 304 with no body. `HEAD` SHALL return the headers `GET` would, with no body.

#### Scenario: Revalidation without a change
- **WHEN** a client requests `/api/v1/open`, then repeats the request with `If-None-Match` set to the returned `ETag`, and the workspace is unchanged
- **THEN** the second response is 304 with no body

#### Scenario: Revalidation after a write
- **WHEN** a claim about Project X is asserted between the two requests for `/api/v1/particulars/Project%20X`
- **THEN** the second response is 200 with a different `ETag`

### Requirement: Errors carry the CLI's codes
A failed view SHALL return a JSON body `{"error": {"code": <code>, "message": <text>}}`, using the CLI's error codes as MCP error results do, with this status:

| Code | Status |
|---|---|
| `usage`, `invalid` | 400 |
| `unauthorized` | 401 |
| `forbidden` | 403 |
| `not_found` | 404 |
| `method_not_allowed` | 405 |
| anything else, including a workspace that fails to load | 500 |

An unknown path under `/api/` SHALL return 404 with `error.code: "not_found"`. A method other than `GET` or `HEAD` SHALL return 405 with `Allow: GET, HEAD`.

#### Scenario: Unknown particular
- **WHEN** `GET /api/v1/particulars/Nobody` is requested
- **THEN** the response is 404 with `error.code: "not_found"`

#### Scenario: Ambiguous particular
- **WHEN** the reference matches two particulars
- **THEN** the response is 400 with `error.code: "usage"`, and the message lists both ids

#### Scenario: Writing is refused
- **WHEN** `POST /api/v1/particulars/Project%20X` is sent
- **THEN** the response is 405 with `Allow: GET, HEAD`, and the workspace is unchanged

### Requirement: The API describes itself
`GET /api/v1/openapi.json` SHALL return an OpenAPI 3.1 document describing every view in *Read-only views*: its path, its parameters, the error body, and the bearer security scheme. Every route the server serves under `/api/v1/` SHALL appear in the document, and the document SHALL list no route the server does not serve.

#### Scenario: The document matches the routes
- **WHEN** `openapi.json` is fetched
- **THEN** its `paths` are exactly the routes of *Read-only views* plus `/api/v1/openapi.json`, each with a `get` operation

### Requirement: The API is opt-in and authenticated
`/api/v1/` SHALL be served only when `serve` is given `--api`. `--api` SHALL require `--http`. Without `--api`, every path under `/api/` SHALL return 404, as any unknown path does. When a token is configured, every request under `/api/` SHALL carry `Authorization: Bearer <token>`, compared as for `/mcp`. A request without it SHALL get 401 with `error.code: "unauthorized"` and a `WWW-Authenticate` header, and SHALL not reach a view. When no token is configured, a request under `/api/` whose `Host` is not `127.0.0.1`, `::1` or `localhost` SHALL get 403 with `error.code: "forbidden"`. The server listens only on loopback in that case, so a foreign `Host` means a browser was steered there by DNS rebinding.

#### Scenario: Not enabled
- **WHEN** `GET /api/v1/status` is sent to a server started with `serve --mcp --http 127.0.0.1:8080`
- **THEN** the response is 404

#### Scenario: Missing token
- **WHEN** a server started with `DKF_HTTP_TOKEN=s3cret serve --api --http :8080` receives `GET /api/v1/status` without an `Authorization` header
- **THEN** the response is 401 with `error.code: "unauthorized"`

#### Scenario: Rebinding refused without a token
- **WHEN** a server started with `serve --api --http 127.0.0.1:8080` and no token receives `GET /api/v1/status` with `Host: evil.example`
- **THEN** the response is 403 with `error.code: "forbidden"`

#### Scenario: API without HTTP
- **WHEN** `particulars serve --api` is started without `--http`
- **THEN** it exits 2 with a message saying `--api` needs `--http`

