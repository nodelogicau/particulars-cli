## 1. Open listing

- [x] 1.1 Add `query.OpenList(g, OpenListOptions{Subject, Scope})`: walk `classTargets`, `Analyse` each class, and emit one entry per `r.Open` id with `particular`, `label`, `uri`, `members`, `synthesis`, `timestamp`, `current`, `inputs` and `unresolved`. Filter by effective scope, and sort by (`timestamp`, id).
- [x] 1.2 Add `particulars open [<particular>] [--scope <s>]`, with JSON `{entries, count}`, text lines marked `[current]`, `no open syntheses` when there are none, exit 3 for an unknown particular and exit 2 for an invalid scope.
- [x] 1.3 Tests for every scenario in `open-listing`.

## 2. Shared view layer

- [x] 2.1 Create `internal/view` with `Recall`, `Conflicts`, `Resolve`, `Lineage`, `Unresolved`, `Open`, `Topics` and `Status`, each taking the graph, the workspace and a typed parameter struct, and returning `(any, error)`. Validate `scope` once, here.
- [x] 2.2 Rewrite the MCP read tools as thin calls into `internal/view`, keeping their summary lines. Add `open_list` as a labelled extension tool.
- [x] 2.3 Confirm the existing MCP and CLI equality tests pass unchanged. Add tests for `open_list` and for the stricter scope check on `unresolved_list` and `topics_list`.

## 3. HTTP plumbing

- [x] 3.1 Move the bearer check, `/healthz`, stream ending and `RunHTTP` from `internal/mcp/http.go` into `internal/serve`. Build the mux from optional MCP and API handlers. Give the bearer check a responder, so `/api/` refusals are JSON. Refuse a non-loopback `Host` on a tokenless `/api/`.
- [x] 3.2 Keep `mcp.HTTPHandler` and `RunHTTP` as wrappers over `serve`, so the HTTP tests, which use the server's internals, stay in `internal/mcp` and pass unchanged.
- [x] 3.3 `serve`: add the `--api` flag, with the usage errors for neither `--mcp` nor `--api`, and for `--api` without `--http`. The startup line lists the paths served. Update the long help.

## 4. REST views

- [x] 4.1 Create `internal/api` with the route table: patterns, allowed parameters, which repeat, and the view each calls. Add strict parameter parsing, the method check (405 with `Allow`), and the JSON 404 for unknown `/api/` paths.
- [x] 4.2 Render each view as compact JSON into a buffer, with a body-hash `ETag`, `Cache-Control: no-cache`, 304 on a matching `If-None-Match`, and `HEAD` returning headers only.
- [x] 4.3 Error mapping: classify a load failure as runtime, then map codes to statuses.
- [x] 4.4 Embed `openapi.json` and fill in `info.version` at serve time.
- [x] 4.5 Tests:
  - for each route, the body parses to the same value as the CLI `--json`;
  - a URI with `%2F` as `{ref}`;
  - unknown and repeated parameters, `recall` with no selector;
  - 404, 405 and 401 bodies;
  - ETag, 304 and a changed ETag after a write;
  - `HEAD`;
  - the document's paths equal the route table;
  - `--api` disabled returns 404, and both protocols work on one listener.

## 5. Docs and feedback

- [x] 5.1 README:
  - the `open` verb;
  - `serve --api`;
  - a REST section listing the routes and conventions, with a note that it is a particulars extension.
- [x] 5.2 CHANGELOG entries for `open`, `open_list`, `serve --api`, and the stricter scope validation on two MCP tools.
- [x] 5.3 Skill text: mention `open_list` / `particulars open` for revisiting held tensions. Regenerate the installed copy with `skill install --force`.
- [x] 5.4 `SPEC-FEEDBACK.md`: the open listing as the answer to the deferred workspace-wide question, and REST as a candidate for the spec once all three stores have it.

## 6. Close out

- [x] 6.1 `go test ./...`, `golangci-lint run` and `openspec validate rest-read-views --strict` pass.
- [x] 6.2 Run `serve --mcp --api --http 127.0.0.1:<port>` against a dogfood workspace. Check `/api/v1/open`, `/api/v1/conflicts` and `/api/v1/status` against the CLI, then check a 304 on revalidation.
