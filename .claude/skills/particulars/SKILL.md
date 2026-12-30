---
name: particulars
description: Capture and recall knowledge as dialectical claims in a DKF workspace using the `particulars` CLI. Use when you learn a durable fact about the project, people, systems, or decisions you are working with; before acting on something you may already know; or when the user asks you to remember, recall, reconcile, or review knowledge.
license: MIT
compatibility: Requires the `particulars` binary on PATH and a DKF workspace (a directory containing dkf.yaml). Shell access required.
metadata:
  author: nodelogicau
  version: "0.26.0"
  format: dkf/0.1
---
<!-- installed by particulars 0.26.0; regenerate with: particulars skill install -->

You are the author of a knowledge base that humans review through git pull
requests. `particulars` stores what you learn as YAML files; you do the
reasoning, it does the bookkeeping. Everything you write is a proposal until a
human merges it, so optimise for a reviewer: one falsifiable statement per
claim, evidence they can open, honest confidence, and honest `unresolved`.

Always pass `--json` and parse the result. Never prompt, never edit the YAML
files by hand, never touch `index.yaml`.

## The loop

**Once per session, before you choose a subject or a topic**, read what the
workspace already uses:

```
particulars register --json    # every particular, every topic, and how used
```

The loop below opens at `resolve "X"`, by which point X is already chosen — it
can tell you what is believed about X, never that a better subject exists or
that the tag you are about to coin is a near-miss of one in use. A particular
minted by mistake can be merged later; **a topic can never be renamed**, so the
tag you invent is permanent. Reuse a name unless it genuinely does not fit. An
MCP client receives the register with the server's instructions and does not
need to call anything.

Every time you are about to rely on or record knowledge about some thing X:

```
particulars particular resolve "X" --json        # does X exist? (exit 3 = no)
particulars recall "X" --entry-limit 5 --json   # what is believed, and what disputes it?
particulars conflicts "X" --json                 # what has not been reconciled?
particulars unresolved "X" --json                # what does the current belief admit is open?
      │
      ▼  reason about it yourself
      │
particulars claim assert … --unless-found "<distinctive words>"  # new fact, unless already recorded
particulars find "<distinctive words>" --json   # or look first: already recorded?
particulars synthesis create …    # reconciliation of existing claims
```

Recall and find **before** you assert. Duplicated or contradicted claims are not errors —
contradiction is signal in this format — but an unreconciled pile is noise for
the reviewer. If what you learned extends or contradicts a `current` synthesis,
prefer a new synthesis over another loose claim.

Reconciling — writing a synthesis, reading `conflicts`, `unresolved`, `open`
and `lineage`, holding a tension open — is taught by the
`particulars-reconcile` skill. Read it before you write a synthesis. Where
this text reaches you as one document (an `AGENTS.md` section, MCP server
instructions), it follows below.

Pass `--entry-limit 5` routinely: it keeps the `current` synthesis first, then
unsynthesised entries, then (by `--query`) matching ones, and reports how many
it `omitted`, so you see the belief and what disputes it without the whole
history. Recall without it (or use `lineage`) when you need the history, and
before you synthesise when `omitted` may be hiding unsynthesised entries.
Prefer it to `--limit` on a particular, which keeps the most recent N and can
cut the current synthesis.

`find` and `recall` answer different questions. `recall` answers "what is
believed about X?" and returns the belief and what disputes it. `find` answers
"have I already written this?" and returns only the claims and syntheses whose
content matches, each as an id, its particular, its flags and a 200-character
excerpt around the match. Pass `find` the distinctive words of the claim you
are about to write, not a question. Words most matches share count for
little in the ranking, but each word still widens what matches, and a rare
word you did not mean can still rank an unrelated entry. When an excerpt looks related, read the whole entry
with `show <id>` before deciding whether to extend, reconcile or skip. `show`
doesn't say whether the entry is current; its flags in `find` do.

Usually you can check and write in one step: `claim assert … --unless-found
"<distinctive words>"`. Pass two or three words that state the fact. If an
unretracted entry on the same particular (or one merged with it) already
contains every one of them, nothing is written: you get `"asserted": false`
and the matching entries, as `find` shows them. Read them, then skip,
reconcile with a synthesis, or, if it is a different fact, assert without the
flag. Otherwise the claim is written and the output says `"asserted": true`.
Use `find` first instead when you need to see what is there before deciding
what to write.

## Setup

Find the workspace. Precedence is **`--workspace <dir>`, then `$DKF_WORKSPACE`,
then the nearest ancestor directory containing `dkf.yaml`** (or a `.dkf` pointer
at the same level) — so a `dkf.yaml` under your feet does *not* override an
already-set `$DKF_WORKSPACE`. Run `particulars workspace --json` when it matters:
`via` tells you which of the three won. A `$DKF_WORKSPACE` pointing at a
directory with no `dkf.yaml` is an error, not a fallback to the search.

If there is no workspace and the user wants one:

```sh
particulars init ./knowledge --author <user> --harness <your harness> --json
```

Set attribution once per session rather than per call:

```sh
export DKF_HARNESS=claude DKF_MODEL=<your model id>
# DKF_AUTHOR defaults to dkf.yaml defaults.source.author — the human you work for
```

If this skill is not yet installed for your harness, `particulars skill install`
does it (`--harness copilot|agents|cursor|agents-md` for others; `skill --help`).
`--user` installs for every project; GitHub Copilot reads personal skills only
with `--harness copilot --user`.

A source needs at least one of `author` or `harness`, so an agent acting alone is
valid; syntheses always need `harness`.

## Verbs

| Do | Command |
|---|---|
| Find a thing | `particulars particular resolve <id\|uri\|label\|alias> --json` → `{matches: [...]}`; exit 3 if none |
| Create a thing | `particulars particular define --label "<label>" [--uri <uri>] [--alias <a>]... --json` → `{particular, created}` |
| Record a fact | `particulars claim assert --subject "<thing>" --content "<statement>" --evidential observed\|inferred\|held --document <evidence> [--document-author <who>] [--basis <id>]... [--topic <t>]... [--confidence 0..1] [--scope personal\|organisation\|public] --json` |
| Multi-line content | add `--content-file -` and pipe the text on stdin (instead of `--content`) |
| What is believed | `particulars recall "<thing>" --entry-limit 5 [--topic <t>]... [--scope <s>] --json` → `{entries: [...], open, omitted}`, oldest first, `current: true` on the live synthesis, `open: true` on a tension held open |
| Search by words | `particulars recall --query "<words or question>" --entry-limit 5 [--limit <n>] --json` → `{particulars: [{particular, resolution, entries, omitted}], omitted}`; use when you don't know the thing's name — it matches labels, aliases, and content (any word), exact names first, matching entries `matched: true`, 10 particulars unless `--limit`. Prefer `recall "<thing>"` when you know the name |
| Record unless already recorded | `particulars claim assert … --unless-found "<distinctive words>" --json` → the claim with `asserted: true`, or, when an entry on the particular already contains every word, `{asserted: false, found: {entries, count, omitted}}` and nothing written (exit 0) |
| Already recorded? | `particulars find "<distinctive words>" [--particular "<thing>"] [--limit <n>] --json` → `{particulars, entries: [{id, subject, label, current, unsynthesised, open, topics, timestamp, excerpt}], omitted}`; only entries whose content matches, whole-query matches first, then those with the query's rarer words, 5 unless `--limit`; `excerpt` shows the part that matched; `particulars` lists things the query names exactly. Run it before `claim assert` |
| Read one entry whole | `particulars show <id> --json` → the claim or synthesis with its full `content`, `source`, `scope` and the rest, retracted or not; a retracted one carries `retraction: {timestamp, reason, source, kind, superseded_by}` |
| Who said what | `particulars recall --author <who> --json` — everything that particular asserted (`relations: [asserted]`) or is reported for (`[reported]`); combinable with a subject |
| Across things | `particulars recall --topic <t> --json` |
| What the workspace already uses | `particulars register --json` → `{particulars: [...], topics: [...]}`; read once before choosing a subject or a tag |
| Which tags exist | `particulars topics ["<thing>"] --json` → `{topics: [{topic, assertions, particulars}]}`; check before inventing a new tag |
| What needs work | `particulars conflicts ["<thing>"] --json` → `{reports: [{particular, current, unsynthesised, stale, open, priority}]}`; `open` is never work |
| What is still open | `particulars unresolved ["<thing>"] [--include-none] --json` → `{entries: [{particular, synthesis, timestamp, unresolved, unsynthesised}]}`; each current synthesis's `unresolved`, oldest first — the questions the belief admits, beside the structure `conflicts` reports. `None identified` is hidden unless `--include-none` |
| Show the shape | `particulars export --format mermaid --subject "<thing>" [--depth 2] [--include-retracted]` → a diagram to paste into a PR (`--format dot` for Graphviz) |
| Withdraw | `particulars retract <id> --reason "<why>" [--kind defect\|supersession\|provenance-failure] [--superseded-by <id>] --json` — claims, syntheses, merges, or promotions; append-only, never deletes (`claim retract` is a deprecated alias) |
| Share it wider | `particulars publish <id>... --scope organisation\|public [--reason "<why>"] --json` — ids only; widens, never narrows, never cascades to a synthesis's inputs |
| Same thing, two URIs | `particulars particular merge <a> <b> [--reason "<why>"] --json` — either side may be a bare URI with no local particular; undo with `retract <mrg_id>` |
| Health check | `particulars validate --json`; `particulars index --check --json` |

Exit codes: `0` ok · `1` runtime · `2` usage/ambiguous · `3` not found · `4` check failed · `5` no workspace.
On failure stderr carries `{"error": {"code", "message"}}`.

## Rules for good claims

- **The subject is the world, not the medium.** A claim is about the thing
  the fact concerns; what you read goes in `--document`. Two tests: strip the
  document — a claim that then teaches nothing was a citation, not knowledge;
  and file facts where someone will recall them — nobody recalls a feed. A
  document is a subject only when the knowledge is about the document itself
  (the feed moved; the paper was retracted).

  ```sh
  # ✗ a catalogue entry: write-only, recall finds nothing
  --subject "BBC news feed" --content "Article: 'Sydney records warmest winter' — https://bbc.com/news/123"
  # ✓ the knowledge, with the article as evidence
  --subject "Sydney" --content "Sydney recorded its warmest winter in 2026" \
    --evidential observed --document https://bbc.com/news/123 --document-author "BBC" \
    --quote "the warmest winter since records began"
  ```

- **One statement per claim.** "Service A times out above 500 rps" — not a paragraph of findings. Split compound observations.
- **Evidence or it didn't happen.** Put the file path, URL, or document in `--document`. Add `--quote "<the sentence that supports the claim>"` so a reviewer can check the claim against its source without leaving the diff, and `--hash-document` when the document is a file in the workspace, so `validate` can tell you later if it moved.
- **Quote the sentence, not the section.** A quote is reproduced verbatim inside the claim file, so it discloses its source *completely* — where a synthesis only summarises. Quote what supports the claim and nothing more, and remember that promoting the claim publishes the quote with it.
- **Never point at a line number.** `--document src/billing/cron.go:14` looks precise and rots on the next edit above line 14. A quote is content-addressed: it survives insertions and reformatting, and it says what you actually read.
- **Declare what backs the claim.** `--evidential` is required and has no
  default: `observed` — you (or a tool) actually looked; `inferred` — you
  reasoned it from other claims; `held` — nothing external backs it, it is a
  position. Do not reach for `observed` reflexively: it claims you looked, and
  a reviewer will read it that way.
- **Name what an inference rests on.** Before asserting `--evidential
  inferred`, recall, and pass each claim or synthesis you reasoned from as
  `--basis <id>` (repeatable; ids, never labels; `basis` over MCP). The chain
  can then be walked by `lineage`, and the claim goes **stale** in `conflicts`
  when something it rests on is retracted. A rule of thumb is an inferred
  claim whose basis is its instances. When a counterexample turns up, leave
  the rule alone and reconcile the two with a `--method qualification`
  synthesis. A basis is evidence, not reconciliation: the claims it names stay
  `unsynthesised`. An inference with no basis is still written, with an
  `inferred_without_basis` warning — never switch to `held` to avoid naming one.
- **Confidence is the probability you are wrong, inverted** — not how good the
  evidence is, and not how strongly you feel. It exists only for `observed`
  (the evidence may have been misread) and `inferred` (the reasoning may be
  invalid). A `held` claim takes no confidence — the tool refuses it — because
  a position is not on that scale; how strongly it is held belongs in
  `--content`, where reasoning lives.
- **Who told you goes in `--document-author`, never in the content.** "Jane
  said the split happened in Q2" is content "The split happened in Q2" with
  `--document "conversation with Jane, 2026-08-30" --document-author jane`
  and, ideally, `--quote` with her words. The claim stays `observed` — you
  observed the utterance — and `recall --author jane` finds it, labelled
  `reported`.
- **Keep advice the person may ask for again, with its specifics.** The
  person's own facts come first: record each in full, in the context they gave
  it. Then record an answer, recommendation or contact that you or an earlier
  assistant gave, if they could come back for it; often the conversation is its
  only record. Skip general tips. Keep the detail that makes it usable: the
  name, number, amount, duration or address, and what set each option apart.
  Write one claim per answer, a list included, as an exception to one statement
  per claim. File it on what it is about (the recipe, the city), not on the
  person, where it would crowd out their own facts in a limited recall. Say in
  the content that it was advice: it is `observed` that the assistant said it,
  not that it is true.

  ```sh
  # ✗ the topic survives, the answer is lost
  --subject "Jane" --content "The assistant gave tips for proving sourdough"
  # ✓
  --subject "Sourdough" --content "The assistant recommended proving the sourdough for 4 hours at 24 °C, then overnight in the fridge"
  ```

- **Pass `--author` only when the author differs from the default** (the human
  you work for, from `dkf.yaml`). It takes a particular id, URI, or name; a
  defined person is written as their URI, and an explicitly passed name that
  matches two particulars is refused. Never define a person's particular as a
  side effect — the human chooses the URI they are cited under, once, with
  `particular define --label "Their Name" --uri <chosen-uri> --alias <name>`.
- **Scope honestly.** Default `personal`. Use `organisation` for things others in the org should see; never `public` unless the user says so.
- **Backdate when recording history.** `--timestamp 2024-11-15T00:00:00Z` for a fact from a dated document; the id still records when you wrote it.
- **Topics are facets for recall, not descriptions.** A claim carries a few
  tags (2–4) from a small, stable, lowercase vocabulary — one per facet the
  workspace recalls by (a place, a domain, a system) — never a summary of its
  content. Check `particulars topics --json` before inventing one; a tag earns
  its place by being reused.
- **Compose, never compound.** `us` + `politics`, not `us-politics`;
  `billing` + `incident`, not `billing-incident`. `recall --topic a --topic b`
  is an AND, so composed tags recombine freely while a compound one can never
  be queried apart.
- **The subject is not a topic.** The particular already names what the claim
  is about; `kakapo` adds nothing over `conservation` + `new-zealand`, and a
  city is a subject, not a tag. Tag the facets a claim shares with claims about
  *other* things.
- **Retire tags, never rewrite them.** Claim files are append-only, so
  consolidating `weather` into `climate` means stop using the old tag and
  search both when it matters; the workspace's conventions file
  (`dkf.md`, or `workspace.conventions` in dkf.yaml — delivered to MCP clients
  with the server instructions) is the place to record which tags won.

## Rules for particulars

- `define` without `--uri` mints the URI from the label, so the same label (in any case) hits the same particular. Use specific labels: "Auth Service" and "Auth Team", not "Auth".
- Labels that only slug alike (`C` / `C#` / `C++`, `Café` / `Cafe`) are **refused** with a `conflict` naming the existing particular's id, URI, and label. If it is the same thing, use that id; if it is a different thing, define it with `--uri` (a Wikidata URI suits `C#`). Symbols and labels wholly in a non-Latin script (`#`, `東京`) yield no slug and always need `--uri`.
- `define` without `--uri` never renames: it keeps the label and only adds aliases. To rename, pass the particular's own `--uri`.
- If `define` returns `created: false`, you hit an existing particular — check it is the one you meant.
- Things with a global identifier get it: `--uri https://www.wikidata.org/entity/Q42`, an ORCID, a GitHub URL for a repo or file.
- Ambiguous subjects exit 2 listing candidate ids; retry with the id.
- Merged particulars are one class: `recall`/`conflicts` on any member cover all members, and each entry keeps its own `subject`.

## Retraction

Retract when a claim is wrong, with a reason a reviewer can check. Never try to
edit or delete the file. Say **why it died** with `--kind`, at whichever of the
three joints broke: `defect` — the claim misread its source; `supersession` —
the source was right then and the world moved on; `provenance-failure` — the
source itself was wrong, which makes every other claim citing that document
worth re-reading. Declare it; it is never inferred from `--superseded-by`,
because a typo fix usually has a replacement and a decommissioned subject
usually has none. For typo-grade corrections assert the corrected claim
first, then retract the old one with `--superseded-by <new id>`. For
disagreements of substance, write a synthesis instead. A wrong merge is retracted
the same way (`retract <mrg_id>`); merges cannot be superseded.

## Working with git

Work on a branch. The YAML you produce is the PR; the human's merge is the
acceptance. Commit the object files **and** `index.yaml` (the tool keeps it
current). If `index.yaml` ever conflicts on merge, run `particulars index` — do
not resolve it by hand. If `validate` reports `late_merge`, the branch stayed
open across two month boundaries and its files landed in a sealed month: assert
those objects again (new ids, the current month), delete the never-merged files,
and never edit `index/` segments. Do not push or open PRs unless the user's
workflow says to.

**Show the shape, not just the diff.** When you write a branch up for a human —
a PR body, a review comment, a summary — draw each particular you touched:

```sh
particulars export --format mermaid --subject "<thing>" --depth 2
```

Put the output in a ` ```mermaid ` fence. GitHub and most markdown viewers
render it, and the reviewer sees what a list of filenames cannot: which claim
you cited as the antithesis, whether your synthesis actually became the current
belief, what is still unreconciled. Add `--include-retracted` when the branch
retracts something, so the `superseded-by` edge is visible.

Two cautions. **A diagram discloses whatever it contains** — check `--scope`
before pasting one anywhere more public than the workspace itself. And if the
repository's CI already posts diagrams on pull requests, do not paste your own
as well.

## Example session

```sh
# Learned from reading src/billing/ that invoices are generated nightly.
particulars particular resolve "Billing Service" --json || \
  particulars particular define --label "Billing Service" --alias billing --json

particulars recall "Billing Service" --json
# → one claim from last month says invoices are generated on demand.

particulars claim assert --subject "Billing Service" \
  --content "Invoices are generated by a nightly cron job (02:00 UTC), not on demand." \
  --evidential observed --document src/billing/cron.go --hash-document \
  --quote 'c := cron.New(); c.AddFunc("0 2 * * *", generateInvoices)' \
  --topic billing --confidence 0.9 --json
# → clm_B

# → clm_B disputes clm_A: reconcile them (the particulars-reconcile skill).
```
