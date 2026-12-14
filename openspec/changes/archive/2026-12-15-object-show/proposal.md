## Why

A retraction records when, why and by whom a claim was withdrawn, and of what kind it was. Nothing reads that back. `recall --include-retracted` gives `retracted: true`, and `lineage` gives that and `superseded_by`. The reason is only in the claim's file. Someone at a shell can open the file. A client of the MCP server or the REST API can't, so it can be told that a claim was withdrawn and never why.

It came up in technes, whose skills rest on claims. When a claim is withdrawn, the person has to decide whether the skill still stands, and the technes README says that the retraction's `reason`, `kind` and `superseded-by` are what they will want to see. In a trial by hand, the agent that reported this best was given a report written from the files. Another was shown the retraction by `lineage_trace`, and went to the files on disk for the reason.

There is also no plain way to read one claim. The skill says that when an excerpt from `find` looks related, the agent should read the whole entry, and offers `recall` on its particular, which returns everything else as well, or `lineage`, which leaves out the source.

## What Changes

- **New: `particulars show <id>`** (CLI), **`claim_show`** (MCP) and **`GET /api/v1/objects/{id}`** (REST).
  - **Input:** the id of a claim or synthesis. There are no options.
  - **Output:** the object with the fields a `recall` entry has, and, when it is retracted, a `retraction` with its `timestamp`, `reason`, `source`, `kind` and `superseded_by`.
  - A retracted object is returned like any other. The caller named it, so nothing is filtered out.
- **The skills** point to `show` for reading one entry whole, and for why a claim was withdrawn.
- **Not changed:** `recall`, `lineage`, `find` and every DKF tool, in input and output.

## Non-goals

- **Showing a particular, merge or promotion.** `particular resolve` gives the first. The other two can be retracted too, and their reasons can't be read back either, but nothing needs them yet.
- **Whether the object is current, unsynthesised or stale.** Those are about the particular's other claims, and `recall` and `conflicts` answer them.
- **Several ids in one call.** The caller in view looks up a handful.
- **Redaction** (#23). When it is built, `show` returns a redacted object as its file stands.
- **A change to DKF.** This is a particulars extension, and is noted in `SPEC-FEEDBACK.md` as a candidate.

## Capabilities

### New Capabilities

- `object-show`: reading one claim or synthesis whole by id, with its retraction, by `particulars show`, the MCP tool `claim_show` and `GET /api/v1/objects/{id}`. A particulars extension.

### Modified Capabilities

- `mcp-server`: registers `claim_show` as a read-only tool.
- `rest-api`: serves `GET /api/v1/objects/{id}`.

## Impact

- **Code:**
  - `internal/query`: `Show`, built on the entry `recall` already makes.
  - `internal/view`, `internal/cli`, `internal/mcp` and `internal/api`, with `openapi.json`, one addition each.
- **Skills:** a line in each of the two, and the command-to-tool table. The installed copies are regenerated.
- **Docs:** README, `docs/mcp.md`, `docs/rest.md`, `SPEC-FEEDBACK.md` and the changelog.
- **No format change, and nothing breaking.** No file is written.
- **Who waits for it:** `technes stale` in `technes-cli` runs `particulars show <id> --json`. With an older `particulars` it falls back to `lineage` and says that the reason isn't available.
