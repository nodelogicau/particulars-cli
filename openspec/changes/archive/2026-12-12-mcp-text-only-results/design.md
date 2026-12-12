## Context

Since #15 (v0.15.0), the receiving middleware `withDataText` in `internal/mcp/server.go` appends a successful result's structured content to its content as a JSON text block. The SDK has already serialised `StructuredContent` (from the handler's `any` output) by the time the middleware runs. So the text block repeats the same bytes, and the wire carries the data twice.

#54 checked which copy each client gives the model. A probe build put a marker on the text copy and could drop `structuredContent`:

| Client | What it gives the model | With text only |
|---|---|---|
| claude.ai, Desktop | text (#15) | unchanged |
| opencode 1.18.23 | text | unchanged |
| Claude Code 2.1.346 | `structuredContent` only | both text blocks |

No tool declares an `outputSchema`: every handler's output type is `any`, and `tools/list` shows none. The spec requires structured content only from a tool that declares one.

## Goals / Non-Goals

**Goals:**
- Send each successful result's data once, in the text block every client reads.
- Keep the data byte-for-byte as it is: the JSON still equals the CLI verb's `--json` output.

**Non-Goals:**
- Changing error results.
- Changing the summary line or the JSON format, which stays compact with HTML escaping as the SDK writes it today.
- A server option to choose the result shape (option 3 on #54).
- Compact recall entries, which are nodelogicau/particulars#80 and a separate decision.

## Decisions

**Clear `StructuredContent` in `withDataText`, after writing the text.**
- The middleware already holds the serialised data and is the one place every tool result passes through. No handler changes.
- The alternative was to return nil output from every handler and build the text block in each one. That touches 17 handlers to get the same bytes.
- If encoding fails, which can't happen for a value the SDK has just marshalled, the middleware keeps `StructuredContent`, so the data is never dropped.

**Leave error results alone.**
- An error carries one text block, `<code>: <message>`, plus `structuredContent` `{"error": {...}}`. It is small, and "Errors are tool results with CLI codes" specifies it.
- Dropping its structured copy too would save a few dozen bytes. It would change a separately specified shape, and Claude Code would then show the model the text line instead of the JSON.
- The cost of leaving it is a rule with one exception: successes carry no `structuredContent`, errors still do.

**Redefine "structured result" in the spec rather than reword the 11 requirements that use it.**
- The modified requirement says that a tool's structured result is the JSON value of its data text block. Every "its structured result SHALL equal `particulars … --json`" keeps its meaning, and the tests check the same equality.

**Tests read data through one helper.**
- `harness.call` decodes the last text block of a successful result, and `structuredContent` of an error.
- `http_test` and `internal/cli/api_test` do the same inline.
- `datatext_test` changes from "text equals structured" to: exactly two text blocks, the second a JSON object, and no `structuredContent`, for every tool.

## Risks / Trade-offs

- **[Risk] A client reads only `structuredContent` and has no fallback to text.** → None is known. Text-only results were the only shape before 2025-06-18, and most servers still send only text, so such a client would fail with most servers. This should be called out in the CHANGELOG as a result-shape change, so anyone affected can pin v0.25.0.
- **[Risk] A client uses `structuredContent` for something besides the model, such as rendering.** → It loses that display. No client is known to do this for this server.
- **[Trade-off] Claude Code's model now also sees the summary line.** → About 80 bytes per call, against half the wire size saved.

## Migration Plan

Ships in the next release. Rollback is reverting the one-line clear in `withDataText`. Nothing is stored, so there is no data migration.
