## Context

Today `skills/particulars/SKILL.md` is the only agent skill. The Go package `skills/particulars` embeds it and renders four shapes from it: SKILL.md with a version stamp and marker, a Cursor `.mdc` rule, an `AGENTS.md` section, and the raw body for MCP instructions. `skill install` maps each harness preset to exactly one path. `--check` compares one file per preset. CI checks the installed copy and diffs the plugin's copy against `skill show`.

The plugin package already ships two skills (`particulars` and `setup`), so a multi-skill package has precedent. `setup` is hand-written plugin onboarding, though, and is not embedded in the binary. This change makes the *binary's* skill a set.

The body splits cleanly along its existing sections:

| Section (current lines) | Goes to |
|---|---|
| Intro, The loop (L21) | core. `conflicts`/`unresolved` stay in the loop; one pointer added |
| Setup (L87), except the zsh `--input` caution | core |
| zsh `${id}:thesis` caution | reconcile (only `--input` uses `id:role`) |
| Verbs (L121) | core keeps capture/recall/find/register/topics/conflicts/unresolved/retract/publish/merge/export/health rows. `Reconcile`, `Tensions held` and `Why is it believed` move to reconcile |
| Rules for good claims (L151), Rules for particulars (L227) | core |
| Rules for syntheses (L236) | reconcile |
| Retraction (L278), Working with git (L292) | core |
| Example session (L321) | capture half in core; synthesis half becomes reconcile's example |

## Goals / Non-Goals

**Goals:**
- Two embedded skills, `particulars` and `particulars-reconcile`, rendered and installed as a set for every preset.
- The full discipline still reaches every channel. Harnesses that disclose progressively load reconcile on demand. Channels without progressive disclosure (AGENTS.md, MCP instructions) get both bodies.
- A layout that a third skill can join by adding a directory and one list entry.

**Non-Goals:**
- MCP Skills extension (`skills/list`, `skills/get`, `skill://`). That is future work after a go-sdk spike.
- `particulars-curate` or use-case skills.
- Changing the substance of any rule. Text moves; it is not rewritten, except for the pointer and the reconcile skill's short opening.

## Decisions

### D1. One embedding package for the set

Move the embed to a package at `skills/` that holds `//go:embed particulars/SKILL.md particulars-reconcile/SKILL.md` and an ordered `Set` (`particulars` first). The existing render, marker, mask and splice helpers become functions of a skill (`(Skill) Render(version)`, `Body()`, `Description()`, …). Package-level wrappers for the core skill stay where callers need them (`skill.Body()` in `internal/mcp`), or the callers move to the set.

*Alternative:* one Go package per skill directory. Rejected: the helpers would be duplicated or need a third shared package, and a hyphenated directory needs a package name that differs from it. *Alternative:* embed reconcile from the `skills/particulars` package. Rejected: `go:embed` cannot reach `../`.

### D2. Install the set by default; `--skill` narrows

Each preset target becomes a (preset, skill) pair:

| Preset | Path for skill `<s>` |
|---|---|
| `claude` | `.claude/skills/<s>/SKILL.md` (`--user`: `~/.claude/skills/<s>/SKILL.md`) |
| `copilot` | `.github/skills/<s>/SKILL.md` (`--user`: `~/.copilot/skills/<s>/SKILL.md`) |
| `agents` | `.agents/skills/<s>/SKILL.md` (`--user`: same under `~`) |
| `cursor` | `.cursor/rules/<s>.mdc` |
| `agents-md` | one section for the whole set (see D4) |

`--skill <name>` (repeatable) restricts install, check and show to the named skills. An unknown name is a usage error (exit 2). `skill show` without `--skill` shows `particulars` only, so existing `skill show | diff` and plugin pipelines keep working. `--dir <path>` writes one skill to `<path>/SKILL.md`: core unless `--skill` names exactly one other. `--dir` with more than one `--skill` is a usage error.

*Why install the set by default:* a core skill that points to a skill which isn't installed is worse than one extra directory. *Alternative:* opt-in `--skill all`. Rejected: users who re-run the documented command would silently keep the old split-less experience, minus the moved text.

### D3. Result shape

Every target result gains `"skill"`. The top-level flattening of a single target's fields is kept only when exactly one target results (`--dir`, or `--skill` with one preset). This is the one breaking JSON change, and it is called out in the CHANGELOG.

### D4. AGENTS.md carries both bodies in one section

AGENTS.md has no progressive disclosure, so splitting it into two sections would gain nothing and would double the marker bookkeeping. The section keeps its single start/end markers and its `## particulars — capturing knowledge` heading, then the core body. That is followed by `### particulars-reconcile — reconciling knowledge` and the reconcile body, with headings demoted two levels so they nest under that sub-heading. `--skill` with `agents-md` is a usage error, because the section is always the whole set.

### D5. Cursor gets one rule per skill

Cursor's `alwaysApply: false` rules are "agent requested" by description, which is the same progressive disclosure, so each skill becomes its own `.mdc` with its own description.

### D6. Pointer text is harness-neutral

The core body gains one short paragraph where the loop mentions synthesis, roughly:

> Reconciling — writing a synthesis, reading `conflicts`, `unresolved` and `open`, holding a tension open — is taught by the `particulars-reconcile` skill. Read it before you write a synthesis. Where this text reaches you as one document (AGENTS.md, MCP instructions), it follows below.

The reconcile body opens by saying it extends `particulars` and assumes its loop and setup. Neither body names a harness-specific loading mechanism.

### D7. MCP instructions concatenate the set

`instructions()` writes the preamble, then each body in set order, then the register and conventions as now. The `particulars-discipline` prompt keeps returning the same text. The CLI→tool preamble remains a single block before all bodies, and its tests (every registered tool is mapped) are unchanged. The existing scenario phrases ("Recall **before** you assert") stay in core.

### D8. Copilot warning per skill

`copilotLocations` is derived per skill from the three skill-file presets. A warning is emitted per skill whose directory already exists in another Copilot-readable location, and each message names the skill.

### D9. Check covers the set

`--check` evaluates every (preset, skill) target. A prior installation without the reconcile directory reports `missing` for it and exits 4. That is intended: it is how CI and dogfood repos learn they need to reinstall.

## Risks / Trade-offs

- [A harness loads core but never triggers reconcile, then writes a careless synthesis] → The core keeps `synthesis create` in the loop with the pointer "read it before you write a synthesis". The reconcile description names synthesis creation explicitly as a trigger.
- [Duplicate load in Copilot, which reads three locations, now per skill] → The warning covers each skill. Docs already say to install to exactly one location.
- [Downstream CI breaks on upgrade (`--check` exit 4)] → CHANGELOG and release notes say "re-run `particulars skill install`". The failure message already says so.
- [JSON consumers read top-level `path` from a default install] → Breaking-change note. The only known consumers are the repo's own scripts, which use `skill show` and `--check`.
- [Token cost claims in docs/mcp.md (~86 tokens idle, ~2,300 on trigger)] → Re-measure and update both rows. Idle cost roughly doubles (two descriptions), and the triggered cost for capture drops.

## Migration Plan

1. Release with both skills. A user re-runs `particulars skill install` with the same flags as before. The core file updates in place (it carries the marker), and the reconcile file is created alongside it.
2. This repo: regenerate both installed copies from a binary built from HEAD (`go build` then `skill install --force`), never by copying.
3. Dogfood workspaces: re-run install after upgrading.
4. Rollback: an older binary's `skill install` rewrites the core with the full text. The leftover `particulars-reconcile` directory duplicates rules but is harmless, and deleting it is enough.

## Open Questions

- Should the reconcile skill's `compatibility` field repeat core's ("Requires the `particulars` binary…") or say "Requires the `particulars` skill"? The leaning is to repeat core's and add a requirement on the core skill.
- Should `skill show --json` without `--skill` gain a `skills` list of the set's names, for discovery? This is cheap and optional.
