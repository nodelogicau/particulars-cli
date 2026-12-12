## Why

Every successful MCP tool result sends its data twice, once as `structuredContent` and once as a JSON text block. That doubles what goes over the wire: a `knowledge_recall` with `entry_limit: 5` sends 15–53 KB for 7–26 KB of data (#54). Each client gives the model only one of the copies, so the other is pure overhead:

- claude.ai, Desktop and opencode read the text.
- Claude Code reads `structuredContent`, and falls back to the text blocks when there is none. This was checked on #54 with a probe build.

No tool declares an `outputSchema`. Sending text only is therefore conformant, and every client checked reads it.

## What Changes

- **A successful tool result stops sending `structuredContent`.** It carries two text blocks: the one-line summary, then the JSON data. The data is unchanged and still equals the CLI verb's `--json` output.
- **"Structured result" in the `mcp-server` spec now means the data text block's JSON.** The requirements that compare a tool's structured result with the CLI's `--json` output keep their wording and their meaning.
- **Error results are unchanged:** `isError: true`, the text `<code>: <message>`, and `structuredContent` `{"error": {"code", "message"}}`. They are small, and their shape is specified separately.
- **What the model sees in Claude Code gains the summary line**, about 80 bytes. It now sees the two text blocks instead of the structured copy. The data in them is the same.
- **BREAKING for clients that read `structuredContent` programmatically.** No such client is known (#54), and none can be validating it against an output schema, because there isn't one.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `mcp-server`: the requirement "Results carry their data as text" changes. A successful result carries its data once, as JSON in its second text block, with no `structuredContent`, and that block is what the spec means by a tool's structured result.

## Impact

- **`internal/mcp/server.go`:** `withDataText` clears `StructuredContent` after writing the JSON text block. If encoding fails, it keeps the structured copy so the data is never lost.
- **Tests:** helpers that read `res.StructuredContent` on success read the data text block instead (`internal/mcp/server_test.go`, `http_test.go`, `internal/cli/api_test.go`). `datatext_test.go` checks that every tool sends exactly a summary and a JSON block, and no `structuredContent`.
- **Docs:** `docs/mcp.md`, on result shape.
- **No change to:** DKF, the CLI, the REST API, the Skills extension, tool input schemas or error results.
- **Wire size:** a successful result is roughly half its current size.
