## Context

`query.Find` (`internal/query/find.go`) collects the matching entries across the candidate classes. For each it records whether the whole query occurs and how many distinct terms do. It sorts on (whole, terms, timestamp, id), cuts at `Limit` (default 10), and builds each excerpt as the first 200 code points.

Matching runs on content folded with `cases.Fold`. Terms are deduplicated after folding, in query order (`parseQuery`).

## Goals / Non-Goals

**Goals:**
- Put the entries that contain the query's distinctive words first, without a stopword list.
- Make the excerpt show why the entry matched.
- Keep the order deterministic: the same workspace and query always give the same order and excerpts.

**Non-Goals:**
- Changing which entries match, or the output shape.
- Phrase proximity, stemming, or any model-based ranking.

## Decisions

### 1. Score by inverse document frequency over the matches

Over the matching entries after filters, with `N` entries in all and `df(t)` of them containing term `t`, an entry's score is the sum of `ln(N / df(t))` over the distinct query terms its folded content contains. The sum is taken in query-term order, in IEEE 754 double precision.

The full order is:
1. whole-query matches;
2. score, descending;
3. `timestamp`, most recent first;
4. id, descending.

**Why the matches and not the whole workspace:** `N` and `df` then come from the same set the caller is choosing among, and are cheap to compute (one pass over the hits). Filters change the set, so a `scope=public` find ranks by rarity among public entries. That's correct, because those are the entries it returns.

**Why `ln(N/df)` and not a count of rare terms:** a count needs a threshold (say, half), which is arbitrary, and at small `N` it flips. The log weighting is the standard one, and a term in every match weighs 0, which is exactly "tells you nothing".

**Why keep whole-query first:** a whole-phrase match is the strongest signal there is, and it's unaffected by rarity.

*Alternatives considered:*
- **Require at least half the terms.** This changes the match set, and it fails on the reported case: the latency claims contain 1–2 of 5 terms.
- **BM25.** It adds a length normalisation and two constants. For short claims, length barely varies, and the constants are one more thing to specify.
- **df over the whole workspace.** This needs a pass over every assertion per query, and it ranks by words the caller never sees.

### 2. Anchor the excerpt on the most informative occurrence

The anchor is:
- the first occurrence of the whole folded query, when the entry contains it;
- otherwise, the first occurrence of the entry's rarest contained term, meaning the lowest `df`, with ties going to the term that comes first in the query.

The window is computed in code points of the original content:
- **The anchor ends within the first 200 code points:** the excerpt is the first 200 code points, followed by `…` if the content is longer. This is today's excerpt, so short claims and early matches are unchanged.
- **Otherwise:** the window starts 60 code points before the anchor and runs for 200 code points. It begins with `…`, and ends with `…` if content remains. When fewer than 200 code points remain after the start, the start moves back so the window still holds 200 (or the whole content).

**Mapping from folded text back to the original:** `cases.Fold` can change length (`ß` → `ss`, `ﬁ` → `fi`), so a byte offset in the folded string isn't an offset in the content. Find folds the content one rune at a time, building the folded string together with a map from each folded byte to the index of the original rune it came from. The anchor's folded byte range maps to an original rune range.

Full case folding is context-free per code point, so the rune-by-rune fold equals the whole-string fold that matching uses. As a guard, if the two ever differ, the excerpt falls back to the leading 200 code points. It never fails.

*Alternative:* anchor on the first occurrence of any term. In the reported case that is often "mcp" or "tool", which says nothing about whether the entry is a duplicate.

### 3. Default limit 5

`DefaultFindLimit` goes from 10 to 5. With ranking that puts the informative matches first, 5 is enough for a duplicate check, and `omitted` tells the caller when to raise it.

The skill and the descriptions say "5 unless `--limit`".

## Risks / Trade-offs

- **A rare but irrelevant word wins.** In the simulation, "size" also occurs in a car claim and ranks it third. Rarity can't tell which rare word the caller meant. Mitigation: the skill already tells callers to pass the distinctive words of what they're about to write. An extra rare word costs a slot or two, not the result.
- **Float ties across implementations.** Two different term sets could sum to the same score. Ties fall through to timestamp and id, and the sum order is fixed, so a single implementation is always deterministic. A second implementation would need the same arithmetic, which the spec states.
- **Small N.** With 1–2 matches every weight is small or zero, and the order falls to recency, as today. That's harmless.
- **Callers relying on the order or the default of 10.** It was released a day ago and is an extension, and the CHANGELOG notes the change.

## Open Questions

None.
