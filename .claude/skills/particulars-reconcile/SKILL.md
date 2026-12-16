---
name: particulars-reconcile
description: Reconcile disputed knowledge in a DKF workspace with `particulars` syntheses. Use when `recall` or `conflicts` shows unsynthesised or disputed claims, when what you learned extends or contradicts a current synthesis, before you write a synthesis, when the user asks to reconcile, review, or settle what is believed, or when revisiting tensions held open.
license: MIT
compatibility: Requires the `particulars` binary on PATH and a DKF workspace (a directory containing dkf.yaml). Shell access required.
metadata:
  author: nodelogicau
  version: "0.26.0"
  format: dkf/0.1
---
<!-- installed by particulars 0.26.0; regenerate with: particulars skill install -->

This skill extends the `particulars` skill: it assumes that skill's loop
(register, resolve, recall, find, assert) and its setup, and covers what
comes after — reconciling claims that disagree, or that extend the current
belief, into a synthesis a reviewer can follow. If the `particulars` skill is
not already loaded, read it first: reconciling often means asserting a new
claim, and the rules for good claims are there.

`conflicts` reports what is not yet reconciled, `unresolved` what the current
belief admits is open, `open` what the person has chosen to keep in tension,
and `lineage` why something is believed. Read them, reason, then write the synthesis.

## Verbs

| Do | Command |
|---|---|
| Reconcile | `particulars synthesis create --subject "<thing>" --input <id>:thesis --input <id>:antithesis [--input <id>:thesis:qualifying] [--method positions --concludes true\|false] --unresolved "<what remains open>" --content "<resolution with reasoning>" --json` → `{synthesis, settles}` |
| Tensions held | `particulars open ["<thing>"] [--scope <s>] --json` → `{entries: [{particular, synthesis, timestamp, current, inputs, unresolved}]}`; every `positions` synthesis held open with `--concludes false`, longest held first — what the person is choosing to keep open, to revisit with them, not to settle |
| Why is it believed | `particulars lineage <id> [--depth <n>] --json` → nested tree of inputs with roles, and of each inferred claim's `basis` |
| Why was it withdrawn | `particulars show <id> --json` → the object whole, with `retraction: {timestamp, reason, source, kind, superseded_by}`; read it when a synthesis is stale, before you re-synthesise |

**In zsh, brace every id you follow with a colon:** write `--input "${id}:thesis"`,
not `--input "$id:thesis"`. Quoting is not enough — zsh applies the `:t` history
modifier inside double quotes too, so `"$id:thesis"` silently becomes
`clm_0191abchesis` and the call fails on an unparseable input. `"${id}"` and
`"$id":thesis` are both safe; bash is unaffected. Pass one `--input` per input.

## Rules for syntheses

- Roles say how inputs relate: the belief being challenged is `thesis`, the challenger is `antithesis`; supporting context is `thesis:qualifying`.
- `--method` names the kind of question at issue: `reconciliation` — the inputs
  disagreed about a fact, and this settles it (the default); `qualification` —
  each is true in a different context; `positions` — they disagree in a way no
  evidence settles. Two conflicting `held` claims still want a synthesis — a
  `positions` one. The label changes what the work is, not whether there is work.
- A `positions` synthesis must say whether it concludes. `--concludes true`
  when it reaches a judgement (and its `--unresolved` says what would change
  it); `--concludes false` when the person keeps the tension and has chosen
  nothing — a want and its opposite, both held. Never pick a side for them to
  make the conflict go away: holding it is an answer, and `conflicts` stops
  reporting it.
- A held-open synthesis stays in `open` even after a later, unrelated
  synthesis cites it. A `positions` synthesis with `--concludes true` that
  cites an open one **settles** it, and the result names it under `settles`.
  Before writing one over a synthesis recall marks `open: true`, check with the
  person — or write `--concludes false` to carry the tension forward.
- In recall, a `current` that is also `open: true` is **held open**: the latest
  word on the thing, not a belief about it. Say so rather than reporting it as
  what is believed.
- To revisit held tensions, `particulars open` lists them across the
  workspace. Raise one with the person; settling it is their judgement.
- A synthesis declares no `--evidential`: it is backed by argument from its
  inputs, which is what a synthesis is.
- The `content` carries the **reasoning**, not just the verdict — a future reader (or you) inherits the chain, not only the conclusion.
- `--unresolved` is mandatory. State what you could not settle, or use the exact conventional string `"None identified"` — never pad it.
- `current` is chosen by `--timestamp` then id, so a backdated synthesis does not displace a newer one.
- A synthesis is a claim: it can be cited as an input, recalled, and retracted. `conflicts` marks a synthesis **stale** when one of its inputs is retracted; re-synthesise rather than editing.
- **A synthesis does not inherit its inputs' scope.** If you reconcile
  `personal` claims into an `organisation` synthesis, the claims stay withheld
  but your reasoning is shared — and your `content` may restate them. This is
  permitted, not an error; `validate` warns (`scope_wider_than_inputs`) and so
  does `synthesis create`. Three ways out, in the order usually worth trying:
  **promote the inputs** (`particulars publish <id>… --scope <s>`), which keeps
  the conclusion shareable and its evidence with it; write the synthesis at the
  narrowest input's scope, which demotes the conclusion; or keep the wider
  synthesis free of what the narrower inputs actually say.
- The tool does not judge contradiction. `unsynthesised` means "not yet reconciled into the current belief"; you decide whether it conflicts or merely extends. `recall` marks each entry `current` or `unsynthesised` so you can see this without running `conflicts`.

## Example

```sh
# recall "Billing Service" showed clm_A (invoices generated on demand);
# you have just asserted clm_B (a nightly 02:00 UTC cron, observed in src/billing/cron.go).
particulars conflicts "Billing Service" --json
# → clm_B unsynthesised against the current belief.

particulars synthesis create --subject "Billing Service" \
  --input clm_A:thesis --input clm_B:antithesis \
  --unresolved "Whether on-demand generation was ever live, or the earlier claim was mistaken." \
  --content "Invoice generation moved from on-demand to a nightly 02:00 UTC cron (src/billing/cron.go:14). The earlier on-demand claim predates commit 3f9c2 which added the cron; treat nightly as current." \
  --json
```
