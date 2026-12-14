## Context

Every read verb builds its own shape. `recall` gives a flat entry with the source and everything else except the retraction's detail. `lineage` gives a tree of nodes without the source. Both reduce the `retracted` block to a boolean.

`internal/view` holds one function for each read, and the MCP server and the REST API both call it. Tests hold each equal to the CLI's `--json`.

## Goals / Non-Goals

**Goals:**
- A caller with an id gets the object whole, retraction included, over any of the three front-ends.
- A program can rely on the shape, because another tool in the family will parse it.

**Non-Goals:** as the proposal lists them.

## Decisions

**A verb of its own.** `episodes show <id>` is already the family's way to read one object, and it answers a question no other verb does.

Alternatives considered:
- *Put the retraction in `lineage` nodes.* It is the smallest change, and the place an MCP client already looks. But it adds a reason and a source to every retracted ancestor in a tree, and the tree still wouldn't have the object's own source. `lineage_trace` is also a DKF tool, and what it returns is better left alone.
- *Put it in `recall` entries.* Recall is what agents read most, and each entry is already large. The detail matters for one object at a time.
- *Leave it to the files.* A remote client has none, and each tool that read them would have to keep up with DKF's versions.

**The fields are a recall entry's, with one added.** `show` reuses `entryFor`, so the names, the effective scope and the time format are those a caller of `recall` knows. The marks that depend on the rest of the particular (`current`, `unsynthesised`, `open`) and on a search (`relations`, `matched`) are never set. Leaving them out silently could read as "not current", so the help and the tool's description say that they aren't given.

**`retracted` stays a boolean, and the detail is in `retraction`.** Every read verb uses `retracted` as a boolean. `retract --json` uses the same name for the block, as it echoes what it wrote, and stays as it is. Giving the name a second type in a read would break a caller that handles both. Inside `retraction` the pointer is `superseded_by`, as `lineage` spells it, and not `superseded-by` as in the file.

**`kind` is left out when it wasn't declared.** DKF says that it is never guessed.

**`superseded_by` is an id and isn't expanded.** A caller that wants the replacement shows it.

**It reads the graph, not one file.** The effective scope depends on promotions, so the whole workspace is loaded, as for `lineage`. An unreadable file elsewhere fails it in the same way. It is the same cost as the other reads.

**Claims and syntheses only.** An id of another kind is a usage error that names what to use instead. This is stricter than `lineage`, which says not found. A caller who passed a particular's id has made a mistake that can be named.

**`claim_show` for the tool.** Syntheses are claims in DKF, and the read tool next to it is `claim_find`. The CLI verb is the plain `show`, as `find` is.

## Risks / Trade-offs

- [One more tool in every MCP client's list] → The description is kept to a few lines. It replaces a recall of the whole particular when an agent wants one entry.
- [A retraction reason may hold what should not be shared] → It is already in the files. A REST or MCP client with access to the workspace can read all its content. The exposure is new over those two, though, and the changelog says so.
- [technes-cli comes to depend on the shape] → It is specified here field by field, and only additions are compatible.
