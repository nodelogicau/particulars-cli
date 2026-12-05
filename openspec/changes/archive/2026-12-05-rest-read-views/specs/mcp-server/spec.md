## MODIFIED Requirements

### Requirement: MCP server bound to one workspace
`particulars serve [--mcp] [--api] [--workspace <dir>] [--author] [--harness] [--model] [--http <addr>] [--http-token-file <path>]` SHALL run a server bound at startup to exactly one workspace, resolved as every verb resolves it: the flag, then `DKF_WORKSPACE`, then `dkf.yaml`/`.dkf` discovery from the working directory. With `--mcp` it SHALL speak the Model Context Protocol. With `--api` it SHALL serve the REST views that `rest-api` defines. Without `--http`, the server SHALL speak MCP over stdio, and SHALL write nothing to stdout except JSON-RPC. With `--http` it SHALL serve whichever of MCP and the REST views were requested on the one listener, as *HTTP transport* requires, and SHALL write nothing to stdout. Without a workspace it SHALL exit with code 5 and a message on stderr, before speaking any transport.

The following SHALL be usage errors:

- `serve` with neither `--mcp` nor `--api`;
- `--api` without `--http`;
- `--http-token-file` without `--http`.

#### Scenario: Started in a project
- **WHEN** `particulars serve --mcp` is started in a directory whose ancestor has a `.dkf` pointing at a valid workspace
- **THEN** the server initialises over stdio and every tool operates on that workspace

#### Scenario: No workspace
- **WHEN** `particulars serve --mcp` is started with no resolvable workspace
- **THEN** the process exits with code 5 and stdout is empty

#### Scenario: No workspace over HTTP
- **WHEN** `particulars serve --mcp --http 127.0.0.1:8080` is started with no resolvable workspace
- **THEN** the process exits with code 5 without listening

#### Scenario: Neither protocol
- **WHEN** `particulars serve --http 127.0.0.1:8080` is started
- **THEN** it exits 2 with a message saying `serve` needs `--mcp` or `--api`

#### Scenario: Both on one listener
- **WHEN** `particulars serve --mcp --api --http 127.0.0.1:8080` is started
- **THEN** `/mcp` serves MCP and `/api/v1/` serves the REST views, over the one workspace

### Requirement: HTTP transport
With `--http <addr>`, where `addr` is `host:port` and a missing host means every interface, the server SHALL serve MCP Streamable HTTP at the path `/mcp` when `--mcp` is given, and the REST views under `/api/v1/` when `--api` is given. Every MCP session and every REST request SHALL be served against the one workspace the server is bound to. MCP tools, results, errors, instructions, prompts and resources SHALL be identical to those over stdio. Paths not served SHALL return 404, except `/healthz`. On startup the server SHALL write to stderr the version, the workspace root, the address it listens on, the paths it serves, and whether a token is required.

#### Scenario: The same result over both transports
- **WHEN** one client calls `knowledge_recall{particular_id: "Project X"}` over stdio and another calls it over HTTP, on the same workspace
- **THEN** both results equal `particulars recall "Project X" --json`

#### Scenario: Unknown path
- **WHEN** a request is sent to `/` on a server started with `--http`
- **THEN** the response is 404

#### Scenario: REST only
- **WHEN** a server started with `serve --api --http 127.0.0.1:8080` receives a request to `/mcp`
- **THEN** the response is 404

### Requirement: HTTP requires a token off loopback
The token SHALL be read from `DKF_HTTP_TOKEN`, or from the file named by `--http-token-file`, whose contents with surrounding whitespace trimmed are the token. The file SHALL win when both are set. An empty token SHALL count as none. When a token is configured, every request to `/mcp` and every request under `/api/` SHALL carry `Authorization: Bearer <token>`. The comparison SHALL be in constant time. A request without the token, or with a different one, SHALL get 401 and SHALL not reach the server. When no token is configured, the server SHALL listen only if `addr`'s host is `127.0.0.1`, `::1` or `localhost`. Otherwise it SHALL exit with a usage error before listening.

#### Scenario: Missing token
- **WHEN** a server started with `DKF_HTTP_TOKEN=s3cret --http :8080` receives an `initialize` request with no `Authorization` header
- **THEN** the response is 401 and no session is created

#### Scenario: Correct token
- **WHEN** the same server receives `initialize` with `Authorization: Bearer s3cret`
- **THEN** a session is created and the tools are listed as over stdio

#### Scenario: Tokenless on all interfaces
- **WHEN** `particulars serve --mcp --http :8080` is started with no token configured
- **THEN** it exits with a usage error saying a token is required off loopback, and does not listen

#### Scenario: Tokenless on loopback
- **WHEN** `particulars serve --mcp --http 127.0.0.1:8080` is started with no token configured
- **THEN** it listens, and serves requests without an `Authorization` header

#### Scenario: Token guards the REST views
- **WHEN** a server started with `DKF_HTTP_TOKEN=s3cret serve --api --http :8080` receives `GET /api/v1/status` with `Authorization: Bearer wrong`
- **THEN** the response is 401

## ADDED Requirements

### Requirement: Open listing tool
The server SHALL expose `open_list(particular_id?, scope?)` as a read-only tool whose description begins with "(particulars extension, not part of the DKF tool set)". Its structured result SHALL equal `particulars open [<particular>] [--scope <s>] --json`, with the entry shape and order that `open-listing` defines. `particular_id` SHALL accept an id, URI, label or alias. An unknown one SHALL be an error result with code `not_found`, and an invalid scope SHALL be an error result with code `usage`.

#### Scenario: Workspace-wide held tensions
- **WHEN** `open_list{}` is called in a workspace where two particulars each hold one synthesis open
- **THEN** the structured result has `count: 2`, ordered by the open syntheses' timestamps ascending

#### Scenario: Unknown particular
- **WHEN** `open_list{particular_id: "Nobody"}` is called
- **THEN** the result has `isError: true` and `error.code: "not_found"`
