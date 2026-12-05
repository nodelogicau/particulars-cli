## Why

The reflective planning app reads memory directly, without the executive, so that deterministic views such as lists, timelines and held tensions cost no model calls (executive ADR 0006). Today particulars is reachable remotely only over MCP, which requires a session handshake and JSON-RPC framing that plain application code shouldn't need. The app's first need is to list the tensions a person is holding open. The upstream spec deferred a workspace-wide view of `open` "until a harness needs it" (nodelogicau/particulars `2026-12-04-positions-concludes`, design, open questions). The planning app is that harness.

## What Changes

- **`serve --api`**: read-only REST views at `/api/v1/` on the same `--http` listener as `/mcp`.
  - They use the same token, the same loopback rule, the same health endpoint and the same shutdown.
  - `--api` can run with or without `--mcp`. One process can serve both, so the app and the executive share one workspace, one graph and one write lock.
- **Views** (every one is `GET`):
  - recall by particular;
  - the conflicts report for a particular, and for the whole workspace;
  - recall by query, topic or author;
  - resolving a particular;
  - lineage;
  - unresolved questions;
  - topics;
  - workspace status;
  - the new open listing.
- **Every response body has the same JSON value as the CLI's `--json` output** for the same request, which is also the MCP tool's structured result. The REST layer adds no shapes of its own.
- **Shared conventions** for the three memory stores:
  - Errors are `{"error": {"code", "message"}}` with the CLI's error codes, mapped to HTTP statuses.
  - Each response carries an `ETag` computed from its body, and `If-None-Match` returns 304.
  - Methods other than `GET` and `HEAD` get 405.
  - `GET /api/v1/openapi.json` describes the views.
- **The open listing:**
  - CLI: `particulars open [<particular>] [--scope <s>]`.
  - MCP: the extension tool `open_list`.
  - REST: `GET /api/v1/open`.
  - It returns one entry per open synthesis in the workspace, or in one particular's class, longest-held first.
- **All of this is a labelled particulars extension**, as `unresolved_list` and the HTTP transport are. The open listing goes upstream as the answer to the deferred question.

Not in this change: writes over REST, author attribution for the person, pagination, and change notifications.

No breaking change. `serve --mcp` without `--api` behaves exactly as before.

## Capabilities

### New Capabilities

- `rest-api`: the `/api/v1/` read-only views and the conventions they follow: routes, payload identity with `--json`, error mapping, ETags, methods, the OpenAPI document, and authentication.
- `open-listing`: `particulars open`, listing the held-open syntheses in the workspace or a class, with their entry shape and ordering.

### Modified Capabilities

- `mcp-server`:
  - *MCP server bound to one workspace*: `serve` accepts `--api` alongside or instead of `--mcp`.
  - *HTTP transport*: `/api/v1/` is served when `--api` is given.
  - *HTTP requires a token off loopback*: the token also guards `/api/v1/`.
  - A new requirement for the `open_list` extension tool.

## Impact

- New package `internal/api`: the router, the views and the conventions. It calls `internal/query` and the same input resolution the MCP tools use.
- `internal/mcp/http.go`: mounts the API handler on the shared mux behind the same bearer check.
- `internal/cli/cmd_serve.go`: the `--api` flag and its usage rules.
- `internal/cli`: the new `open` verb. `internal/query`: a workspace-wide open listing built on `openSet`.
- `internal/mcp/tools.go`: the `open_list` tool.
- README, CHANGELOG and skill text for `open`. `SPEC-FEEDBACK.md` records the open listing as the answer to the upstream deferral.
- The planning app gets a stable read API. The same conventions are expected to be proposed for the intentions and episodes CLIs.
- No new dependency. Routing uses `net/http` patterns from Go 1.22.
