## 1. Server

- [x] 1.1 In `withDataText` (`internal/mcp/server.go`), set `StructuredContent` to nil once the JSON text block has been appended. Keep it if encoding fails. Update the doc comment to say the data is sent once, as text, and why (#54).

## 2. Tests

- [x] 2.1 `harness.call` (`internal/mcp/server_test.go`): decode a successful result's data from its last text block, and an error's from `structuredContent`.
- [x] 2.2 `internal/mcp/http_test.go` and `internal/cli/api_test.go`: read MCP data from the last text block.
- [x] 2.3 `datatext_test.go`: for every tool, check for exactly two text blocks, the second a JSON object, and no `structuredContent`.
- [x] 2.4 Add a test that an error result still carries `structuredContent` `{"error": …}` and the `<code>: <message>` text.
- [x] 2.5 `go test ./...` and `golangci-lint run ./...` pass.

## 3. Docs and check

- [x] 3.1 `docs/mcp.md`: describe the result shape (summary, then the JSON data, with no `structuredContent`) and say that errors keep theirs.
- [x] 3.2 Re-measure over stdio on `particulars-knowledge`: the DKF recall with `entry_limit: 5` and the `compact status` query. Wire bytes should drop from about 15.3 KB and 53.2 KB to about half. Record the numbers on #54.
- [x] 3.3 Run headless Claude Code against the built binary and confirm the model receives the summary and JSON text blocks.
