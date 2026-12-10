## 1. Split the skill text

- [x] 1.1 Create `skills/particulars-reconcile/SKILL.md`:
  - frontmatter: `name: particulars-reconcile`, a trigger `description` covering disputed or unsynthesised claims, writing a synthesis, reconcile/review requests and held tensions; `license`, `compatibility` and `metadata` (`author`, `version: "dev"`, `format`) matching core;
  - an opening paragraph saying it extends the `particulars` skill and assumes its loop and setup;
  - text moved from core without rewording: Rules for syntheses, the `Reconcile`, `Tensions held` and `Why is it believed` verb rows, the zsh `${id}:thesis` caution, and the synthesis half of the example session.
- [x] 1.2 In `skills/particulars/SKILL.md`:
  - remove the moved text;
  - keep `conflicts`, `unresolved` and `synthesis create` in the loop;
  - add the harness-neutral pointer (design D6);
  - keep the capture half of the example;
  - check that every phrase existing tests assert on (for example "Recall **before** you assert") is still in core.
- [x] 1.3 Diff the union of the two bodies against the old body. Every removed line must reappear in reconcile, apart from the pointer and the opening paragraph.

## 2. Embed the set

- [x] 2.1 Add a `skills` package that embeds `particulars/SKILL.md` and `particulars-reconcile/SKILL.md` and exposes the ordered set (`Set()`, `ByName(name)`), each entry with `Name`, `Raw`, `Body`, `Description`, `Render`, `RenderCursorRule`. Move the shared helpers there (marker, mask, splice, `NormaliseVersion`, `BodyEqual`, `HasMarker`, section find/splice).
- [x] 2.2 Add `RenderAgentsSection` for the whole set, per design D4: core body demoted one level, then the `### particulars-reconcile — reconciling knowledge` heading and the reconcile body demoted two levels.
- [x] 2.3 Retire or thin `skills/particulars/skill.go` and move its tests. Update imports in `internal/cli` and `internal/mcp`.
- [x] 2.4 Unit tests:
  - each skill's frontmatter `name` equals its directory;
  - version stamping and marker on both skills;
  - `BodyEqual` across versions;
  - the AGENTS.md section holds both bodies in order, with the expected heading levels.

## 3. CLI: show and install

- [x] 3.1 `skill show`: add `--skill <name>` (default `particulars`) and the `skill` field in JSON. Make an unknown skill, or `--skill` with `--harness agents-md`, a usage error.
- [x] 3.2 `skill install`: resolve (preset, skill) targets per design D2, with repeatable `--skill`.
  - `--dir` writes one skill; reject `--dir` with more than one `--skill`.
  - Reject `--skill` with `agents-md`.
  - Give `cursor` one `.mdc` per skill.
- [x] 3.3 Results: add `skill` to every target, and flatten to the top level only when there is exactly one target (design D3). Name the skill in the plain-text output lines.
- [x] 3.4 `--check` across the set, with `skill` in each JSON entry. A missing reconcile file reports `missing` and exits 4.
- [x] 3.5 Copilot duplicate warning per skill (design D8).
- [x] 3.6 Update `skill --help` and `install --help` text to describe the set and `--skill`.
- [x] 3.7 CLI tests for each scenario in the `skill-distribution` delta: fresh install of both skills, user scope, copilot, agents, several presets (four targets), one skill selected, `--dir`, conflicting flags, idempotent reinstall, upgrade from a single-skill installation, check ok/drift/missing/pre-split, Cursor reconcile rule, AGENTS.md section with both bodies, and the per-skill warning.

## 4. MCP instructions

- [x] 4.1 `instructions()` writes every body in set order after the preamble, before the register (design D7).
- [x] 4.2 Extend `server_test.go`: instructions contain the core body followed by the reconcile body, both before the register. The prompt still equals the instructions. Existing phrase and mapping tests still pass. Check `http_test.go` for any byte-equality assumptions about instructions.

## 5. Plugin, CI, build

- [x] 5.1 `scripts/build-plugin.sh`: render each skill in the set with `skill show --skill <name>` into `skills/<name>/SKILL.md`. Validate `name`, `description`, name equals directory, and the version stamp for each.
- [x] 5.2 `.github/workflows/ci.yml`: diff each packaged skill against `skill show --skill <name>`. The installed-copy `skill install --check` now covers both skills.
- [x] 5.3 `Makefile`: confirm `skill install --force` regenerates both installed copies.
- [x] 5.4 Regenerate `.claude/skills/particulars/SKILL.md` and create `.claude/skills/particulars-reconcile/SKILL.md` from a binary built from HEAD (`go build`, then `skill install --force`; never `cp`, never the release binary). Run `skill install --check`.

## 6. Docs

- [x] 6.1 README skill section: the set, install paths per preset, `--skill`, and the note that upgrading means re-running `skill install`.
- [x] 6.2 `docs/mcp.md`:
  - re-measure the token-cost row (idle: two descriptions; triggered: core alone, and core plus reconcile);
  - note that instructions carry both bodies;
  - add a short "future: MCP Skills extension" pointer if the doc tracks roadmap items.
- [x] 6.3 `docs/plugin.md`: add the reconcile skill to the package tree.
- [x] 6.4 CHANGELOG Unreleased:
  - the split;
  - the new `--skill` flag;
  - the **BREAKING** JSON shape of a default `skill install --json`;
  - the upgrade step for `--check` users.

## 7. Verify

- [x] 7.1 In a scratch directory, run install for each preset. Check the paths, then re-run for idempotence.
- [ ] 7.2 In Claude Code on a scratch copy of `particulars-knowledge`, ask a capture-only task and confirm only `particulars` loads. Ask to reconcile a reported conflict and confirm `particulars-reconcile` loads and produces a valid synthesis.
- [x] 7.3 `make plugin VERSION=<test>`: the zip lists five files and both skills diff clean against `skill show`.
- [x] 7.4 Run `go test ./...`, `golangci-lint run ./...`, `gofmt -l .` and `openspec validate split-reconcile-skill`.
- [ ] 7.5 After release, re-run `particulars skill install` in each dogfood workspace.
