## Context

The executive's architecture (nodelogicau/executive ADR 0006) splits memory access between two kinds of client:

- the executive, which reasons and calls memory over MCP;
- the planning app's backend, which calls memory over REST "for deterministic reads (lists, timelines) and for the person's own edits".

This change covers the read half of the REST side for particulars. Writes and the person's authorship come later.

Current state:

- `serve --mcp --http` mounts MCP Streamable HTTP at `/mcp` and `/healthz` on one `http.ServeMux`. A bearer check, a stream-ending wrapper for shutdown, and `RunHTTP` all live in `internal/mcp/http.go`.
- Each read tool in `internal/mcp/tools.go` loads the graph, resolves its `particular_id`, calls `internal/query`, and builds a map. The CLI builds the same maps in `internal/cli/cmd_query.go`, and tests hold the two equal.
- `query.Analyse` computes `open` per class, and `classTargets` enumerates the classes. Nothing yet lists `open` across classes.
- Errors are classified by `apperr.Classify` into codes: `usage`, `not_found`, `invalid`, `conflict`, `check_failed`, `no_workspace` and the runtime default.

## Goals / Non-Goals

**Goals:**

- A plain HTTP client gets every read the executive gets, with the same values, and without MCP framing.
- One process can serve both the executive (`/mcp`) and the app (`/api/v1/`) over one workspace.
- The REST conventions are general enough to carry over unchanged to the intentions and episodes CLIs.
- The planning app can list held tensions across the workspace.

**Non-Goals:**

- Writes over REST, and recording the person as `source.author`.
- Pagination. Every list view returns everything, as the CLI and MCP do.
- Change notifications or feeds.
- Caching the graph between requests. Each request loads the workspace, as each MCP call does.
- Moving REST into the DKF spec. It starts as a labelled extension.

## Decisions

**A shared view layer, not a third copy.** The read logic in `tools.go` moves into a new package, `internal/view`. Each view is a function from the graph, the workspace and a typed parameter struct to `(any, error)`: `Recall`, `Conflicts`, `Resolve`, `Lineage`, `Unresolved`, `Open`, `Topics` and `Status`. Each MCP read tool becomes a thin call into it, with its summary line. The REST handlers call the same functions. The CLI keeps its own code in this change. The existing CLI-equals-MCP tests, together with new API-equals-CLI tests, hold all three to one value. Writing the REST handlers against `tools.go` directly was rejected because it would leave three hand-built copies of each result.

**`internal/serve` owns the listener.** The bearer check, `/healthz`, stream ending and graceful shutdown move from `internal/mcp/http.go` into a new package, `internal/serve`. It builds one mux from the handlers it is given: MCP from `mcp.Server.StreamableHandler()` when `--mcp` is set, and the API from `api.Handler()` when `--api` is set. `Run` and the 30-second grace move with it. Behaviour over `/mcp` is unchanged. `mcp.Server.HTTPHandler` and `RunHTTP` remain as thin wrappers over `serve` for MCP alone. The existing HTTP tests stay in `internal/mcp`, because they reach into the server's sessions and write lock, and they pass unchanged against the wrappers. This keeps `internal/api` from depending on `internal/mcp`, and lets `serve --api` run without building an MCP server.

**Routing with Go's pattern mux, method checks of our own.**
- Routes are registered as path patterns such as `/api/v1/particulars/{ref}` without a method. Each handler checks the method itself, because the mux's built-in 405 reply is plain text, not the JSON error body.
- A catch-all `/api/` handler returns the JSON 404.
- Wildcards match against the escaped path, so `{ref}` may hold a percent-encoded URI with `%2F` and still be one segment. `PathValue` returns it decoded. A test covers this, because it is the one subtle routing case.

**Strict parameters.** Each route declares the query parameters it accepts and which can repeat. The rest is refused:

- an unknown parameter, a repeated non-repeatable one, a non-boolean value for a boolean, or a non-integer value for `limit` or `depth` is `usage`;
- an invalid `scope` is `usage` on every view. Today `unresolved_list` and `topics_list` pass an unknown scope through and return nothing, which is lenient. The view layer validates once, so MCP becomes strict here too. Over MCP that is an error result, and it is a fix.

Strictness is what keeps two requests that look the same from silently meaning different things.

**Values, not bytes.** The CLI indents its JSON, and REST sends compact JSON with HTML escaping off, as MCP's data text does. The contract is the same value. Tests compare parsed JSON. Go's encoder sorts map keys and the query functions order their slices, so a given workspace state always encodes to the same bytes.

**An ETag from the body.**
- The handler renders into a buffer and takes SHA-256 of it. The `ETag` is `"` plus the first 32 hex characters plus `"`.
- `If-None-Match` is compared against it, and a match returns 304.
- `Cache-Control: no-cache` makes clients revalidate.
- A content hash is correct by construction: the ETag changes exactly when the body does.

`Cache-Control: immutable` on objects was considered and rejected, because a retraction rewrites the retracted object's file. Deriving the ETag from the index or a git HEAD was also rejected: it would be wrong whenever the index drifts, or files change without a commit, and it would not save the cost of loading anyway. The saving is in bandwidth and client work, not in server work.

**Error mapping.** `apperr.Classify` gives the code, and a fixed table gives the status: `usage` and `invalid` → 400, `not_found` → 404, everything else → 500. The router adds codes of its own: `unauthorized` (401), `forbidden` (403) and `method_not_allowed` (405).

A workspace that fails to load is a server fault, not the caller's, so a load failure is classified as runtime (500) before the table applies. Without that, a parse problem in a file would come back as `invalid`, 400. The body is exactly the MCP error's structured content, `{"error": {"code", "message"}}`.

**Authentication.** The same token guards `/mcp` and `/api/`. The bearer check takes a responder, so `/api/` refusals are JSON with `unauthorized`, while `/mcp` keeps its current plain-text 401. Both send `WWW-Authenticate`.

The loopback rule is unchanged. Without a token, `--api` listens only on loopback.

Loopback alone doesn't protect a tokenless `/api/`. A web page can rebind its own domain to 127.0.0.1, and the browser then treats the API's responses as same-origin, so the page can read the person's knowledge. The MCP SDK guards `/mcp` against this by checking `Host`. The same check guards a tokenless `/api/`: a `Host` that isn't loopback gets 403 `forbidden`. With a token, the check is off, as it is for `/mcp`, because a proxy may forward with the public `Host` and the token already stops a rebinding page.

**Resolve keeps MCP's shape.** `GET /api/v1/resolve?ref=` returns `{"particular": null}` with 200 when nothing matches, as `particular_resolve` does, rather than 404. A lookup that finds nothing is an answer, not a missing resource. This differs from `/particulars/{ref}`, which is a resource and returns 404.

**The open listing.**
- `query.OpenList(g, opts)` walks `classTargets(g, subject)`, calls `Analyse` for each class, and builds one entry for each id in `r.Open`.
- Each entry carries the class key and that particular's `label` and `uri`, `members` when the class has more than one, the synthesis's `timestamp`, `inputs` and `unresolved`, and `current: id == r.Current`.
- `--scope` filters on `g.EffectiveScope(id)`. Entries sort by (`timestamp`, id).
- Because it reuses `Analyse`, the listing always agrees with `conflicts` and `recall`. The cost is one analysis per class, which `conflicts` already pays.

The CLI verb is `open`. It doesn't clash with the shell's `open`, because it is always called as `particulars open`.

**OpenAPI from an embedded file.** `internal/api/openapi.json` is written by hand and embedded with `go:embed`. A test walks the router's route table and the document's `paths` and requires them to be equal. Generating the document from code was rejected: ten routes don't justify a generator, and the test catches drift. `info.version` is filled in from the binary's version at serve time.

**Concurrency.** Views don't take the write lock, just as MCP read tools don't. A view loads the files, not the index, and each object is written in one step. So a read that runs during a write sees the workspace either with or without the new object, never a torn one.

## Risks / Trade-offs

- [Every request reloads the whole workspace] → This is acceptable for one person's workspace, and it is what MCP does today. The ETag spares clients the transfer but doesn't spare the server the load. A graph cache that writes invalidate is the next step if latency shows up, and it would serve MCP and REST alike.
- [No pagination] → List views on a large workspace return large bodies. The `{entries, count}` shape leaves room for a cursor later without breaking clients.
- [A labelled extension can diverge from what the spec later adopts] → The conventions are kept minimal, and the views mirror spec tools wherever one exists. If the spec adopts REST, the cost of conforming is renaming routes, not reshaping results.
- [Moving the HTTP plumbing touches tested code] → The existing HTTP tests move with it unchanged and must pass before any API code is added.
- [Stricter scope validation on two MCP tools] → A client passing an invalid scope now gets a `usage` error instead of an empty list. It's a fix, noted in the CHANGELOG.

## Migration Plan

Nothing to migrate. `serve --mcp` behaves as before. Release as a minor version. Then deploy with `--mcp --api` where the app and the executive share a workspace.

## Open Questions

- Whether REST should move into the DKF spec once the intentions and episodes CLIs have the same conventions. That's for upstream, after all three exist.
- Whether the open listing should become a DKF spec tool, with a name of upstream's choosing. It is raised in `SPEC-FEEDBACK.md` as the answer to the deferred question.
