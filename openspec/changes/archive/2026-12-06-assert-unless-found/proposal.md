## Why

Agents following the skill check before asserting: `claim_find`, then read the result, then `claim_assert`. That's two rounds per claim. Each round goes through the bridge and waits for the agent to write the next call. Claude's own measurement on Claude Desktop puts this at several seconds each, and it is the largest part of the 10–30 s that saving a turn's knowledge adds. Usually nothing is found, so the first round only confirms that the second should go ahead. The feedback asked for one call that does both: "assert, or link to a matching claim". `claim_find` and its ranking (v0.23.0, v0.24.0) are the parts that make this possible.

## What Changes

- **New MCP extension tool `claim_assert_new`.** It takes `claim_assert`'s inputs plus a required `unless_found`: the distinctive words of the claim.
  - It looks for entries about the claim's subject (across its merge class) whose content contains every one of those words.
  - If any exist, it writes nothing. It returns `asserted: false` and the matching entries, in `claim_find`'s compact shape and order.
  - Otherwise it writes the claim exactly as `claim_assert` would, and returns `claim_assert`'s result with `asserted: true`.
  - Its description begins with the extension label.
  - `claim_assert` is unchanged.
- **CLI: `particulars claim assert --unless-found "<words>"`** does the same, with the same JSON. Finding a match is not an error: the command exits 0, with `asserted: false`.
- **Skill and tool descriptions:**
  - The skill's loop and table, `claim_assert`'s description and `claim_find`'s description name the one-call form as the usual way to assert.
  - The check-first form remains for when the agent needs to see what's recorded before deciding what to write.
- REST stays read-only; there is no REST equivalent.

## Capabilities

### New Capabilities
- `assert-unless-found`: the check-and-assert operation:
  - what counts as already recorded;
  - what is written, and what is returned in each case;
  - the CLI flag.

### Modified Capabilities
- `mcp-server`: a requirement for the `claim_assert_new` extension tool (labelled, additive, results equal to the CLI). `claim_find`'s description points to it, and the extension list includes it.

## Impact

- **Code:**
  - `internal/query/find.go`: a helper for the all-terms test;
  - `internal/cli/cmd_claim.go`: the flag and the blocked result;
  - `internal/mcp/tools.go` and `server.go`: the new tool, the descriptions, and the preamble mapping.
- **Tests:**
  - CLI and MCP tests;
  - tool counts go from 15 to 16;
  - the data-as-text test calls the new tool.
- **Docs:** `skills/particulars/SKILL.md` plus the installed copy, `README.md`, `docs/mcp.md`, `CHANGELOG.md`.
- **Compatibility:** not breaking. `claim_assert` and `claim assert` without the flag behave exactly as before.
