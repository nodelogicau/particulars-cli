# Read-only REST views

`particulars serve --api --http <addr>` serves one workspace as plain `GET`
resources under `/api/v1/`. It is for a client that needs no model: an app
backend showing lists, timelines and held tensions without paying for an agent
to fetch them. An agent uses MCP (`--mcp`). The two can share one process:

```sh
DKF_HTTP_TOKEN=… particulars serve --mcp --api --workspace /data/kb --http :8080
```

The app reads `/api/v1/…` and the agent calls `/mcp`. Both work on one workspace,
one parsed graph per request, and one write lock. Running them as two
processes over two clones of the workspace would make their writes race.

The REST API is a particulars extension. It is not part of the DKF specification.

## Views

Every body is compact JSON with the same value as the named command's
`--json` output. That is also the structured result of the matching MCP tool,
so the three can be swapped freely. `{ref}`, `ref`, `particular` and `author`
accept an id, URI, label or alias, percent-encoded. A URI with `/` in it goes
in a path segment as `%2F`.

| Route | Query parameters | Same value as |
|---|---|---|
| `/api/v1/particulars/{ref}` | `author`, `scope`, `topic`…, `include_retracted`, `limit`, `entry_limit` | `recall <ref> --json` |
| `/api/v1/particulars/{ref}/conflicts` | — | `conflicts <ref> --json` |
| `/api/v1/conflicts` | — | `conflicts --json` |
| `/api/v1/recall` | `query`, `topic`…, `author`, `scope`, `include_retracted`, `limit`, `entry_limit` (at least one of `query`, `topic`, `author`) | `recall --query … --json` |
| `/api/v1/resolve` | `ref` (required) | `particular_resolve`: `{"particular": null}` when nothing matches |
| `/api/v1/objects/{id}` | — | `show <id> --json`: one claim or synthesis whole, with its `retraction` when it was withdrawn |
| `/api/v1/objects/{id}/lineage` | `depth` | `lineage <id> --json` |
| `/api/v1/unresolved` | `particular`, `scope`, `include_none` | `unresolved --json` |
| `/api/v1/open` | `particular`, `scope` | `open --json` |
| `/api/v1/find` | `query` (required), `particular`, `limit`, `scope`, `author`, `include_retracted` | `find <query> --json` |
| `/api/v1/topics` | `particular`, `scope`, `include_retracted` | `topics --json` |
| `/api/v1/status` | `detail` | `workspace_status`: compact unless `detail=true` |
| `/api/v1/openapi.json` | — | the OpenAPI 3.1 document for all of the above |

`topic` may repeat, and every listed topic must match. Booleans are `true` or `false`.

## Conventions

These are meant to be the same across the memory stores' servers.

- **Read-only.** `GET` and `HEAD` only. Anything else gets 405 with
  `Allow: GET, HEAD`. No view writes.
- **Strict parameters.** Each of these is a 400 `usage` error that names the
  parameter: an unknown parameter, a single-valued one given twice, a missing
  required one, a boolean other than `true`/`false`, a negative or non-integer
  `limit`/`depth`, or an invalid `scope`. A typo is never silently ignored.
- **Errors** are `{"error": {"code": "…", "message": "…"}}`. The codes are the
  CLI's, mapped to statuses:

  | Code | Status |
  |---|---|
  | `usage`, `invalid` | 400 |
  | `unauthorized` | 401 |
  | `forbidden` | 403 |
  | `not_found` | 404 (an unknown particular or id, or an unknown path under `/api/`) |
  | `method_not_allowed` | 405 |
  | `runtime` | 500 (also a workspace with an unreadable file) |

- **Caching.**
  - Every response carries an `ETag` hashed from its body, and
    `Cache-Control: no-cache`.
  - Send the `ETag` back as `If-None-Match` to get 304 when nothing changed.
  - The same view of an unchanged workspace is always the same bytes.
  - The server still reads the workspace for each request. What the ETag saves
    is the transfer and the client's work.
- **Lists are whole.** List views return every entry, as the CLI does.
  There is no pagination yet.

## Authentication

The token is the same one that guards `/mcp`: the trimmed contents of
`--http-token-file`, else `$DKF_HTTP_TOKEN`. When one is set, every request
under `/api/` needs `Authorization: Bearer <token>`, or it gets 401
`unauthorized`. `/healthz` never needs the token.

Without a token, the server listens only on loopback. It also answers `/api/`
only when the request is addressed to loopback (`Host` of `127.0.0.1`, `::1`
or `localhost`). Anything else gets 403 `forbidden`. That stops a web page
from using DNS rebinding to read your workspace through your browser. The MCP
SDK applies the same check to `/mcp`.

## Held tensions

`/api/v1/open` (also `particulars open` and the MCP tool `open_list`) lists
every tension the person is holding open across the workspace, longest held
first. A held tension is a `positions` synthesis with `concludes: false`, in
the lineage of its particular's current synthesis, that no concluding
synthesis has settled. Each entry names:

- the particular;
- the synthesis, its `timestamp` and its `inputs` (the positions held);
- its `unresolved` text;
- `current`: whether it is the particular's current synthesis, or one that a
  later synthesis carried forward.
