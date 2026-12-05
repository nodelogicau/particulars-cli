## Context

An agent following the skill asserts in two rounds:
1. `claim_find "<distinctive words>"`;
2. after reading the result, `claim_assert`.

Under Claude Desktop each round costs the bridge round trip, plus the time the model takes to write its next call. Claude's own estimate is several seconds per round, the largest part of what memory adds to a turn. Most checks find nothing, so in the common case the first round only confirms that the second should go ahead.

`claim_find` (`query.Find`) already computes the match set, the order and the compact entries. `claim_assert` is a DKF tool: the spec's tool table is the interop surface, and particulars-cli keeps DKF tools as specified and adds extensions as separately labelled tools. `claim_find`, `open_list` and `workspace_status` are examples.

## Goals / Non-Goals

**Goals:**
- One call in the common case: nothing is recorded, so the claim is written.
- Never write a claim that is plainly already there, and when one is, return it in the same compact form `claim_find` uses.
- Keep `claim_assert` exactly as the DKF spec defines it.

**Non-Goals:**
- **Deciding for the agent.** When something is found, the agent still chooses: skip, assert anyway, retract and replace, or synthesise. This tool only stops the write and shows what's there.
- **A related-claims list on success.** It would grow every successful assert's payload, which is the cost being removed.
- **REST.** The REST API is read-only.
- **The same check for `synthesis_create`.** A synthesis is reasoned over its inputs, so the agent has already recalled.

## Decisions

### 1. A separate extension tool, `claim_assert_new`, not a parameter on `claim_assert`

The user chose this. A non-spec parameter on a DKF tool would make particulars-cli's `claim_assert` differ from every other implementation's, in a tool the spec's table defines. A separate tool keeps the line where it has been drawn for `claim_find`.

The name reads as "assert a new claim". The `unless_found` parameter makes the condition explicit at the call site.

The CLI is not the DKF tool surface, so there the operation is a flag on `claim assert` rather than a new verb. The preamble maps `particulars claim assert --unless-found` to `claim_assert_new`.

*Alternative:* a `check` parameter on `claim_assert`. This means one tool, but it diverges from the spec.

### 2. "Found" means every distinct word, on the subject's class

The match set for `find` is any word. That is right for browsing, and wrong for refusing a write: in the feedback's case, 92 entries matched "MCP tool latency payload size". Requiring every distinct folded term of `unless_found` makes the caller's words the definition of a duplicate. Two or three distinctive words state a fact closely enough that an entry containing all of them is very likely the same fact.

**The search is restricted to the subject's merge class.** That is where the agent would extend or reconcile: a synthesis needs the same particular. An entry on another particular is a different fact about a different thing, even when the words coincide.

**Every author and every scope counts; retracted entries do not.** A fact someone else recorded is still recorded. A retracted one is withdrawn, so asserting it again is legitimate.

*Alternatives considered:*
- **Any word.** This would block almost every write.
- **A score threshold.** A score depends on `N`, so the same claim would block in one workspace and not another.
- **Searching the whole workspace.** This blocks on coincidences across particulars, and when the agent picked the wrong particular it is better served by `claim_find`.

### 3. Validate first, then check, then write, in one critical section

Every input check `claim assert` makes runs before the search. A call with a bad `evidential` therefore fails the same way whether or not a match exists, and an agent never fixes an error only to be told the claim already exists.

In the MCP server the load, check and write all happen under `s.mu`, so two sessions can't both pass the check and both write. The CLI takes no lock across processes, the same as every other CLI write.

### 4. Not an error when something is found

`asserted: false` is a normal outcome. Treating it as an error would:
- make MCP clients show a failure;
- tempt retries;
- make the CLI exit non-zero, which in scripts reads as "broken".

The CLI exits 0, and a caller tells the outcomes apart by `asserted`. The text output and the MCP text line state plainly that nothing was written.

### 5. Shapes

- **Written:** `claim_assert`'s result unchanged (`claim`, `path`, `warnings`), plus `asserted: true`. A caller that ignores `asserted` reads a write exactly as before.
- **Not written:** `{asserted: false, found: {query, entries, count, omitted}}`. The entries are `FoundEntry`s, in `find` order, limited to 5. `particulars` (exactly named particulars) is left out, because the subject is already known.

**Implementation:** `query.Find` gains `AllTerms`. After `df` and the scores are computed over the whole match set, it keeps only the hits containing every term, then sorts and cuts as usual, at the default of 5. The excerpts and order are therefore exactly `find`'s, and the filter uses the same folding and term parsing as matching. `query.FindRecorded(g, subject, words)` wraps it.

### 6. Tool inputs

`claim_assert_new` takes the same input struct as `claim_assert` (embedding `assertIn`), plus `UnlessFound`, so the schema, shorthand and folding are identical. The handler shares one function with `claimAssert`, which takes an optional check, so the two can't diverge.

## Risks / Trade-offs

- **The words are too common, so the tool refuses a genuinely new claim.** The response lists what blocked it, and `claim_assert` writes anyway. That costs the same round as today, and only in this case.
- **The words are too specific, so a reworded duplicate is written.** This is no worse than today's check-first flow with the same words, and the conflict and synthesis workflow exists for it.
- **Two assert tools.** The descriptions direct the choice: `claim_assert_new` is the usual call, and `claim_assert` is for writing despite a match, or when the agent has already checked.
- **The CLI has no lock across processes.** This is unchanged from every other CLI write. MCP is where concurrent agents meet, and it is locked.
