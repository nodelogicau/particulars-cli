# Assert Unless Found

## Purpose
Checking and asserting in one step: `particulars claim assert --unless-found <words>` writes the claim unless an unretracted entry on the same particular or its merge class already contains every word, and otherwise writes nothing and returns the found entries compactly, in find order. Served over MCP by the extension tool `claim_assert_new`. A particulars extension; `claim_assert` is unchanged.
## Requirements
### Requirement: Assert unless already recorded
`particulars claim assert` SHALL accept `--unless-found <words>`: the distinctive words of the claim being asserted.

Every check that `claim assert` applies to its inputs SHALL run first. These include the required subject and content, `--evidential`, a held claim with a confidence, `--basis`, the scope, the timestamp and the provenance. An input that fails one SHALL be refused exactly as without the flag, whether or not anything is found.

With valid inputs, the command SHALL take as *found* every entry that meets all of the following:
- it matches recall by query for `<words>` on the claim's subject, as `find <words> --particular <subject>` computes it;
- it is not retracted;
- any author and any scope;
- its folded content contains every distinct folded term of `<words>`.

The check SHALL be made against the graph the command loaded to validate its inputs. Like every other CLI write, it takes no lock across processes. Within one MCP server, the check and the write run under the write lock, as `mcp-server` requires.

- **When nothing is found:** the command SHALL write the claim exactly as without the flag, and SHALL output that result with `"asserted": true` added.
- **When something is found:** it SHALL write nothing, and SHALL exit 0 with `{"asserted": false, "found": {"query", "entries", "count", "omitted"}}`:
  - `entries`: the found entries in the compact shape and order that `claim-find` defines, at most 5;
  - `count`: the number of entries returned;
  - `omitted`: how many found entries the 5 left out.

`<words>` that are empty or only whitespace SHALL be a usage error (exit 2).

#### Scenario: Nothing recorded, so the claim is written
- **WHEN** Project X has no entry containing both "latency" and "bridge", and `claim assert --subject "Project X" --content "The bridge adds 1–3 s of latency per call" --evidential observed --unless-found "bridge latency" --json` is run
- **THEN** the claim is written, and the output is `claim assert`'s with `"asserted": true`

#### Scenario: Already recorded, so nothing is written
- **WHEN** a claim on Project X reads "Each call through the bridge adds latency", and the same command is run
- **THEN** no file is written, the command exits 0, and the output has `"asserted": false` and `found.entries` holding that claim with its excerpt

#### Scenario: Some of the words is not enough
- **WHEN** Project X's only matching claim contains "latency" but not "bridge"
- **THEN** the claim is written: a partial match is not found

#### Scenario: Another particular's entry does not block
- **WHEN** a claim containing "bridge" and "latency" is about Project Y, not Project X
- **THEN** asserting on Project X with `--unless-found "bridge latency"` writes the claim

#### Scenario: A merged particular's entry blocks
- **WHEN** Project X is merged with Project X Prime, and a claim on Project X Prime contains both words
- **THEN** nothing is written, and that claim is in `found.entries`

#### Scenario: A retracted entry does not block
- **WHEN** the only claim containing both words is retracted
- **THEN** the claim is written

#### Scenario: Invalid input is refused before the check
- **WHEN** `--evidential` is missing and a matching claim exists
- **THEN** the command exits 2 with code `usage`, as without the flag

#### Scenario: Empty words
- **WHEN** `--unless-found "  "` is given
- **THEN** the command exits 2 with code `usage`

#### Scenario: Many found
- **WHEN** 7 entries on the subject contain every word
- **THEN** `found.entries` holds the first 5 in find order, `found.count` is 5, and `found.omitted` is 2

#### Scenario: Text output
- **WHEN** something is found and `--json` is not given
- **THEN** the output says nothing was asserted, then lists each found entry as `find` does
