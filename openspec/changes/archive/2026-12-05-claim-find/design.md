## Context

Recall by query (`internal/query/recall_query.go`) works in two stages:

- **Stage one** (`resolveQuery`) resolves a query to merge classes. A class is a candidate if its label or alias matches, or if any claim's or synthesis's content matches.
- **Stage two** runs `Recall` for each class under the caller's filters, marks matching entries `matched`, and ranks the classes.

The parts `find` needs already exist:
- the query parser and `matches`, which fold case and match any term;
- the stage-one resolution;
- `Recall`, which applies `author`, `scope` and `include_retracted` and sets `current`, `unsynthesised` and `open`.

What's missing is a way to pick out the matched entries across classes and return them compactly.

`workspace_status` and `open_list` set the pattern for particulars extensions: a `view` function shared by the CLI, MCP and REST, a spec of its own in this repo, and nothing added to a DKF tool.

## Goals / Non-Goals

**Goals:**
- A duplicate check whose output grows with the number of matching entries, not with the size of the particulars they belong to.
- The same result from `particulars find --json`, `claim_find` and `GET /api/v1/find`, as `open` and `status` already work.
- Matching that agrees exactly with recall by query, so an entry `find` returns is one recall by query would mark `matched`.

**Non-Goals:**
- Changing `knowledge_recall`, its ranking or its cap.
- Semantic or fuzzy matching.
- Asserting or linking from inside `find`.

## Decisions

### 1. Built on the recall-by-query stages, filtered to matched entries

`query.Find(g, text, opts)`:
1. Runs `resolveQuery` to get the candidate classes. With `particular` given, it uses only that particular's class.
2. Runs `Recall` for each class with the caller's `author`, `scope` and `include_retracted`.
3. Keeps the entries whose folded `content` `matches` the query.

Every entry whose content matches has its subject's class in stage one, so nothing is missed. Using `Recall` rather than reading `g.Assertions` directly means the filters, `current`, `unsynthesised` and `open` come out exactly as recall computes them.

*Alternative:* scan every assertion directly and compute the flags separately. That would repeat logic `Recall` already owns, and the two copies could drift apart.

### 2. Entries ranked by their own match, not by their particular's

The order is:
1. entries whose content contains the whole folded query;
2. then the number of distinct query terms the content contains, most first;
3. then the most recent `timestamp`;
4. then the higher id.

This is the order *Recall by query* uses for particulars (whole query, then distinct terms), applied to each entry. It's computed from the entry alone, so an entry from a large particular doesn't outrank a better match from a small one.

`limit` (default 10) keeps the first N in this order. `omitted` counts the matched entries beyond it, and is always present, `0` included. Unlike `entry_limit`, a default is fine here: `find` is our tool, and the DKF rule against a default cap applies to `knowledge_recall`.

*Alternative:* order by particular rank and then recency, like recall's output. That puts every match from the top-ranked particular ahead of a better match elsewhere, which is the problem this change exists to fix.

### 3. A compact entry shape

Each entry is:

```
{id, type, subject, label, current?, unsynthesised?, open?, topics?, timestamp, excerpt, relations?}
```

- `label` is the label of the entry's own `subject`.
- `relations` appears only when `author` was given, as in recall.
- The boolean flags and `topics` are left out when false or empty.
- `excerpt` is `content` when it's 200 code points or fewer. Otherwise it's the first 200 code points followed by `…`.

Cutting at a fixed number of code points means every implementation that follows the spec returns the same excerpt. The full entry is one `knowledge_recall` or `lineage_trace` away.

*Alternative:* return the matched sentence or a window around the match. That's better for reading, but it makes matching positional, and for a check over short claims the start of the content is usually enough. It can be added later without changing the shape.

### 4. Exactly named particulars come back too

`particulars` lists the classes the query names exactly by label or alias (resolution `label` or `alias`) as `{particular, label, resolution}`. They're ordered as recall by query orders them: label before alias, then the longest exact name, then id.

This answers "does X already exist?" in the same call, so the loop doesn't need a separate `particular resolve`. They're listed even when no entry matched, because a particular with no claims is still the subject to reuse. Particulars carry no scope, and `particular_resolve` already reveals them, so listing them under a `scope` filter leaks nothing that wasn't already available.

Particulars that matched only by content aren't listed: their matching entries already name them through `subject` and `label`.

### 5. One view function and three front ends

`view.Find(ctx, ws, FindParams)` returns the result and a summary line, the way `view.Open` does. `FindParams.Check()` refuses:
- an empty or all-whitespace query (`usage`);
- a `limit` below 1 (`usage`);
- an unknown `particular` (`not_found`, exit 3).

The three front ends:
- **CLI:** `particulars find <query> [--particular P] [--limit N] [--scope S] [--author A] [--include-retracted] [--json]`. The text output prints one line per entry (id, label, flags, excerpt) and then the omitted count.
- **MCP:** `claim_find`, annotated read-only. It always returns JSON through the existing `withDataText` path.
- **REST:** `GET /api/v1/find?query=…&particular=…&limit=…&scope=…&author=…&include_retracted=…`. It returns the same value as `find --json`.

The tool is named `claim_find` because the other MCP tools are named noun-then-verb, and because it finds claims (syntheses are claims). The CLI command is plain `find`, matching `open`, `conflicts` and `recall`.

## Risks / Trade-offs

- **Two tools both match text.** Agents could use `find` when they need the belief. Mitigation: the skill and the tool descriptions give each its question. `find` is for "have I written this?"; `recall` is for "what is believed?".
- **Lexical OR still matches common words.** A query like "how does billing work" matches nearly everything on "how". Ranking whole-query and multi-term matches first, plus `limit`, keeps the output small, but the top results can still be noise. Mitigation: the skill tells agents to pass the distinctive words of the claim they're about to write, not a question. #38 point 2 (document-frequency ranking) would help both tools if the spec adopts it.
- **Excerpts can hide a contradiction later in the text.** The check is about whether to write. When an excerpt looks related, the agent reads the full entry before deciding, and the skill says so.
- **Cost.** `find` runs `Recall` for every candidate class, as recall by query already does without a particular limit. Server time stays within what recall by query already costs; the scale benchmarks will show a regression if not.

## Open Questions

None blocking. Whether to add excerpt windows around the match, or document-frequency ranking, can wait for usage data.
