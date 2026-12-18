# Skill Distribution

## Purpose

The agent-facing skill set embedded in the binary — `particulars` (the loop) and `particulars-reconcile` (syntheses) — with `skill show` and `skill install` (`--skill` to select one), per-harness presets (Claude Code, GitHub Copilot, the neutral `.agents/skills` location, Cursor rules, and an `AGENTS.md` section), version stamping and ownership markers, the never-overwrite-a-foreign-file rule, and the `--check` drift mode for CI.
## Requirements
### Requirement: The skill is embedded in the binary
The binary SHALL embed every skill in the set at build time. Each embedded text, rendered for output, SHALL have its frontmatter `metadata.version` set to the binary version (without a leading `v`) and SHALL carry, immediately after the frontmatter's closing `---`, a marker line of the form `<!-- installed by particulars <version>; regenerate with: particulars skill install -->`. Each rendered body SHALL otherwise be byte-identical to its repository file. Every skill in the set SHALL carry the same version.

#### Scenario: Version stamped
- **WHEN** a binary built as version `0.2.1` renders each skill
- **THEN** each frontmatter contains `version: "0.2.1"` and the line after each frontmatter is `<!-- installed by particulars 0.2.1; regenerate with: particulars skill install -->`

#### Scenario: Body unchanged
- **WHEN** each rendered skill is compared with `skills/<name>/SKILL.md` after removing the marker and masking the version line
- **THEN** the two are identical

### Requirement: Show the skill
`particulars skill show [--skill <name>]` SHALL print the rendered skill to stdout: the named skill, or `particulars` when `--skill` is absent. With `--json` it SHALL emit `{"version": <string>, "skill": <string>, "content": <string>}`. An unknown `--skill` SHALL be a usage error (exit 2). It SHALL NOT require a workspace.

#### Scenario: Plain show
- **WHEN** `particulars skill show` is run outside any workspace
- **THEN** stdout begins with `---` and contains `name: particulars`, and the exit code is 0

#### Scenario: Show the reconcile skill
- **WHEN** `particulars skill show --skill particulars-reconcile` is run
- **THEN** stdout begins with `---` and contains `name: particulars-reconcile`

#### Scenario: JSON show
- **WHEN** `particulars skill show --json` is run
- **THEN** the object's `content` equals the plain output, `skill` is `particulars`, and `version` equals the binary version

#### Scenario: Unknown skill
- **WHEN** `particulars skill show --skill nope` is run
- **THEN** the command exits with code 2

### Requirement: Install the skill
`particulars skill install [--harness <preset>]... [--skill <name>]... [--user | --dir <path>] [--file <path>] [--force] [--check]` SHALL write every skill in the set (or only those named by `--skill`) for each selected preset (default `claude`), creating directories as needed and writing atomically. For skill `<s>`, preset targets are: `claude` → `./.claude/skills/<s>/SKILL.md` (`--user`: `$HOME/.claude/skills/<s>/SKILL.md`); `copilot` → `./.github/skills/<s>/SKILL.md` (`--user`: `$HOME/.copilot/skills/<s>/SKILL.md`); `agents` → `./.agents/skills/<s>/SKILL.md` (`--user`: `$HOME/.agents/skills/<s>/SKILL.md`); `cursor` → `./.cursor/rules/<s>.mdc`. The `agents-md` preset writes one bounded section, in `./AGENTS.md` or the file named by `--file`, holding the whole set. `--dir` writes one skill to `<path>/SKILL.md`: `particulars`, or the single skill named by `--skill`. These SHALL be usage errors: `--dir` combined with `--harness` or `--user`; `--dir` with more than one `--skill`; `--user` with `cursor` or `agents-md`; `--skill` with `agents-md`; `--file` with any preset other than `agents-md`; and an unknown `--skill`. The result SHALL list in `targets`, per target, the absolute `path`, the `harness`, the `skill`, the `version`, and exactly one of `created`, `updated` or `unchanged` set to true. When exactly one target results, those fields SHALL also appear at the top level. It SHALL NOT require a workspace.

#### Scenario: Fresh project install
- **WHEN** `skill install --json` is run in a directory with no `.claude/skills/`
- **THEN** `.claude/skills/particulars/SKILL.md` and `.claude/skills/particulars-reconcile/SKILL.md` are created, each equal to `skill show --skill <name>`, and `targets` lists two entries with `created: true`

#### Scenario: User install
- **WHEN** `skill install --user` is run
- **THEN** `$HOME/.claude/skills/particulars/SKILL.md` and `$HOME/.claude/skills/particulars-reconcile/SKILL.md` are written

#### Scenario: Copilot preset
- **WHEN** `skill install --harness copilot` is run
- **THEN** `./.github/skills/particulars/SKILL.md` and `./.github/skills/particulars-reconcile/SKILL.md` are written with content identical to the `claude` preset's

#### Scenario: Neutral skills location, user scope
- **WHEN** `skill install --harness agents --user` is run
- **THEN** `$HOME/.agents/skills/particulars/SKILL.md` and `$HOME/.agents/skills/particulars-reconcile/SKILL.md` are written

#### Scenario: Several presets at once
- **WHEN** `skill install --harness claude --harness cursor --json` is run
- **THEN** four targets are written (two skill files, two `.mdc` rules) and the result lists four entries

#### Scenario: One skill selected
- **WHEN** `skill install --skill particulars-reconcile --json` is run
- **THEN** only `.claude/skills/particulars-reconcile/SKILL.md` is written and the result carries its `path` at the top level

#### Scenario: Explicit directory
- **WHEN** `skill install --dir ./tmp/skills` is run
- **THEN** `./tmp/skills/SKILL.md` is written with the `particulars` skill

#### Scenario: Conflicting flags
- **WHEN** `skill install --user --dir x` is run, or `skill install --harness cursor --user`, or `skill install --file AGENTS.md` without `--harness agents-md`, or `skill install --harness agents-md --skill particulars`, or `skill install --dir x --skill particulars --skill particulars-reconcile`
- **THEN** the command exits with code 2 and writes nothing

#### Scenario: Reinstall is idempotent
- **WHEN** `skill install` is run twice with the same binary
- **THEN** the second run reports `unchanged: true` for every target and modifies no file

#### Scenario: Upgrade from a single-skill installation
- **WHEN** `.claude/skills/particulars/SKILL.md` was written by an earlier binary and `skill install` is run
- **THEN** that file is `updated` and `.claude/skills/particulars-reconcile/SKILL.md` is `created`

### Requirement: Never overwrite a foreign skill file
If the target exists and does not contain the marker line, `skill install` SHALL refuse with exit code 1 and an error naming the path, unless `--force` is given, in which case it SHALL overwrite and report `updated: true`. A target that contains the marker SHALL be overwritten without `--force` when its content differs.

#### Scenario: Hand-written file protected
- **WHEN** `.claude/skills/particulars/SKILL.md` exists with content that lacks the marker and `skill install` is run
- **THEN** the command exits with code 1, the file is unchanged, and the message mentions `--force`

#### Scenario: Force overwrite
- **WHEN** the same situation occurs and `skill install --force` is run
- **THEN** the file is replaced and the result has `updated: true`

#### Scenario: Own file updated
- **WHEN** the target carries the marker from an older version and `skill install` is run with a newer binary
- **THEN** the file is replaced and the result has `updated: true`

### Requirement: Check mode for CI
With `--check`, `skill install` SHALL NOT write. For each selected target (every skill in the set, per preset, unless narrowed by `--skill`) it SHALL compare what it owns — the whole file for SKILL.md and `.mdc` targets, the marker-bounded section for `agents-md` — with the rendered variant, ignoring the stamped version. It SHALL exit 0 when every target matches, and exit 4 when any target is missing, differs, or (for file targets) lacks the marker. With `--json` the result SHALL list per target `{"path", "harness", "skill", "status": "ok" | "missing" | "differs" | "foreign"}`. For `agents-md`, a file without the section SHALL report `missing`, not `foreign`.

#### Scenario: Up to date
- **WHEN** every target was written by `skill install` from a binary whose bodies match and `skill install --check` is run
- **THEN** the command exits 0 with `status: ok` for each, even if the stamped versions differ

#### Scenario: Drift
- **WHEN** one target's body differs from its embedded skill and `skill install --check` is run
- **THEN** the command exits with code 4, that target has `status: differs`, and no file is changed

#### Scenario: Missing
- **WHEN** no target exists and `skill install --check` is run
- **THEN** the command exits with code 4 and every target has `status: missing`

#### Scenario: Installed before the split
- **WHEN** only `.claude/skills/particulars/SKILL.md` exists and its body matches the current core skill, and `skill install --check` is run
- **THEN** the command exits with code 4 and `particulars-reconcile` has `status: missing`

#### Scenario: AGENTS.md without a section
- **WHEN** `AGENTS.md` exists with user content but no particulars section and `skill install --harness agents-md --check` is run
- **THEN** the result has `status: missing` and the exit code is 4

### Requirement: Cursor rule rendering
For the `cursor` preset the CLI SHALL render each skill as its own Cursor rule: frontmatter containing `description` (that skill's description, verbatim) and `alwaysApply: false`, then the ownership marker line naming the preset, then that skill's body unchanged. The file extension SHALL be `.mdc`.

#### Scenario: Cursor rule shape
- **WHEN** `skill show --harness cursor` is run
- **THEN** the output starts with a frontmatter block whose keys are exactly `description` and `alwaysApply`, followed by a line matching `<!-- installed by particulars …; regenerate with: particulars skill install --harness cursor -->`, followed by the body that begins `You are the author of a knowledge base`

#### Scenario: Reconcile rule
- **WHEN** `skill show --harness cursor --skill particulars-reconcile` is run
- **THEN** the frontmatter `description` equals the reconcile skill's description and the body is the reconcile body

### Requirement: AGENTS.md section
For the `agents-md` preset the CLI SHALL own only a region bounded by `<!-- particulars:skill:start … -->` and `<!-- particulars:skill:end -->`. The region SHALL contain a `## particulars — capturing knowledge` heading and the `particulars` body with every Markdown heading (outside fenced code) demoted one level. It SHALL then contain a `### particulars-reconcile — reconciling knowledge` heading and the `particulars-reconcile` body with every heading (outside fenced code) demoted two levels. Install SHALL create the file with only the section when absent, append the section when the file exists without markers, and replace exactly the bounded region when markers exist. Content outside the markers SHALL be byte-identical before and after. A start marker without an end marker SHALL be refused with exit code 1.

#### Scenario: Fresh AGENTS.md
- **WHEN** `skill install --harness agents-md` is run with no `AGENTS.md`
- **THEN** `AGENTS.md` is created containing only the bounded section, which holds both skills' bodies, core first

#### Scenario: Existing content preserved
- **WHEN** `AGENTS.md` has user text above and below a previously installed section and `skill install --harness agents-md` is run with a newer binary
- **THEN** only the bounded region changes and the text above and below is byte-identical

#### Scenario: Appended to a file without markers
- **WHEN** `AGENTS.md` exists with user content and no markers
- **THEN** the section is appended after a blank line and the existing content is unchanged

#### Scenario: Broken markers refused
- **WHEN** `AGENTS.md` contains a start marker but no end marker
- **THEN** the command exits with code 1 and the file is unchanged

#### Scenario: Retarget with --file
- **WHEN** `skill install --harness agents-md --file GEMINI.md` is run
- **THEN** the section is written to `GEMINI.md`

### Requirement: Copilot duplicate-location warning
The CLI SHALL treat as Copilot-readable the three project locations GitHub Copilot reads, `.claude/skills/<s>/SKILL.md`, `.github/skills/<s>/SKILL.md` and `.agents/skills/<s>/SKILL.md`, and its two personal locations, `$HOME/.copilot/skills/<s>/SKILL.md` and `$HOME/.agents/skills/<s>/SKILL.md`. `$HOME/.claude/skills` is not among them.

When `skill install` writes a skill to one of the project locations and another project location already holds that skill, the CLI SHALL still install but SHALL emit a warning naming the skill and the other location(s), because Copilot would load the skill more than once.

When `skill install --user` writes a skill to one of the two personal locations (the `copilot` or `agents` preset) and the other personal location already holds that skill, the CLI SHALL likewise install and SHALL emit a warning naming the skill and the other location, written with a leading `~/` (for example `~/.agents/skills/particulars/SKILL.md`).

The CLI SHALL NOT warn about a `claude --user` install, which Copilot does not read, and SHALL NOT compare a project location with a personal one.

#### Scenario: Second Copilot-readable location
- **WHEN** `.claude/skills/particulars/SKILL.md` and `.claude/skills/particulars-reconcile/SKILL.md` exist and `skill install --harness copilot --json` is run
- **THEN** both skills are written under `.github/skills/` and the result's `warnings` names `.claude/skills/particulars/SKILL.md` and `.claude/skills/particulars-reconcile/SKILL.md`

#### Scenario: Second personal Copilot location
- **WHEN** `$HOME/.agents/skills/particulars/SKILL.md` exists and `skill install --harness copilot --user --skill particulars --json` is run
- **THEN** `$HOME/.copilot/skills/particulars/SKILL.md` is written, the exit code is 0, and the result's `warnings` has one entry, which names `particulars` and `~/.agents/skills/particulars/SKILL.md`

#### Scenario: Personal Claude install does not warn
- **WHEN** `$HOME/.copilot/skills/particulars/SKILL.md` exists and `skill install --user --skill particulars --json` is run (the default `claude` preset)
- **THEN** `$HOME/.claude/skills/particulars/SKILL.md` is written and the result's `warnings` is empty

#### Scenario: Project and personal copies are not compared
- **WHEN** `.github/skills/particulars/SKILL.md` exists in the current directory and `skill install --harness copilot --user --skill particulars --json` is run with no other personal copy
- **THEN** the result's `warnings` is empty

### Requirement: Show a harness variant
`particulars skill show --harness <preset> [--skill <name>]` SHALL print exactly what `install` would write for that preset and skill (for `agents-md`, the section holding the whole set; `--skill` with `agents-md` is a usage error). With `--json` it SHALL emit `{"version", "harness", "skill", "content"}`, where `skill` is omitted for `agents-md`.

#### Scenario: Show the AGENTS.md section
- **WHEN** `skill show --harness agents-md` is run
- **THEN** stdout begins with the start marker, ends with the end marker, and contains both `## particulars — capturing knowledge` and `### particulars-reconcile — reconciling knowledge`

### Requirement: The skill directs a reader to the register before a subject is chosen
The embedded skill body SHALL direct its reader to read the workspace register once, before choosing a subject or a topic for a new assertion, and SHALL state that an MCP client receives it with the server's instructions and does not need to ask. The existing per-subject loop — resolve, recall, conflicts, unresolved — SHALL be unchanged, because it answers what is believed about a subject already chosen and cannot reveal what else the workspace uses.

#### Scenario: The register precedes the loop
- **WHEN** a reader follows the skill to record a fact in a workspace it has not written to this session
- **THEN** it reads the register before choosing the subject, and then follows the per-subject loop unchanged

#### Scenario: An MCP client does not call the verb
- **WHEN** a client has received the register in the server's instructions
- **THEN** the skill tells it no call is needed

### Requirement: The skill teaches an inference to name its basis
The embedded skill body SHALL direct its reader, before asserting an `inferred` claim, to recall what the workspace holds and to pass the claims and syntheses it reasoned from as `--basis` (or `basis` over MCP). It SHALL state that a rule of thumb is an inferred claim whose basis is its instances, that a later counterexample is reconciled as a `qualification` synthesis citing the rule and the counterexample rather than by changing the rule, and that a basis is evidence and does not synthesise what it names. It SHALL NOT tell the reader to choose `held` to avoid naming a basis. The installed copy at `.claude/skills/particulars/SKILL.md` SHALL be regenerated from the binary so the CI check passes.

#### Scenario: An inference after recall
- **WHEN** a reader following the skill concludes something from three claims it recalled
- **THEN** it asserts the conclusion with `--evidential inferred` and those three ids as `--basis`

#### Scenario: A counterexample
- **WHEN** a reader following the skill finds a claim that contradicts a rule of thumb
- **THEN** it creates a `qualification` synthesis citing both, and leaves the rule unchanged

### Requirement: The skill teaches when a positions synthesis concludes
The `particulars-reconcile` skill body SHALL tell its reader:
- to write `--concludes false` (or `concludes: false` over MCP) when the person keeps the tension and has chosen nothing, and `--concludes true` when a `positions` synthesis reaches a conclusion;
- that a concluding `positions` synthesis citing an open synthesis settles it, so before writing one over an open synthesis it should check with the person, or write `--concludes false` to carry the tension forward;
- that a `current` marked `open: true` in recall is held open and is not the current belief.

The installed copy at `.claude/skills/particulars-reconcile/SKILL.md` SHALL be regenerated from the binary so the CI check passes.

#### Scenario: A tension the person keeps
- **WHEN** a reader following the reconcile skill records two `held` claims that the person keeps in tension without choosing
- **THEN** it creates a synthesis with `--method positions --concludes false`

#### Scenario: Concluding over an open synthesis
- **WHEN** a reader following the reconcile skill is about to write a `positions` synthesis with `--concludes true` that cites a synthesis recall marks `open: true`
- **THEN** it confirms with the person first, or writes `--concludes false` instead

### Requirement: The skill set
The binary SHALL embed an ordered set of agent skills, `particulars` first and then `particulars-reconcile`, each from `skills/<name>/SKILL.md`. Each file's frontmatter SHALL carry `name` equal to its directory name, a non-empty `description`, and `metadata.version`. The `particulars` skill SHALL teach the register, the per-subject loop, setup, recording and finding knowledge, the rules for claims and particulars, retraction, and working with git. The `particulars-reconcile` skill SHALL teach creating syntheses and their rules, reading `conflicts`, `unresolved`, `open` and `lineage`, and holding tensions open. Its description SHALL name, as triggers, disputed or unsynthesised claims, writing a synthesis, a request to reconcile or review what is believed, and revisiting held tensions.

#### Scenario: Two skills embedded
- **WHEN** the set is listed
- **THEN** it names `particulars` then `particulars-reconcile`, and each renders with frontmatter whose `name` equals its directory name

#### Scenario: Reconcile rules live in the reconcile skill
- **WHEN** the two bodies are searched for `## Rules for syntheses`
- **THEN** only the `particulars-reconcile` body contains it

### Requirement: The core skill points to the reconcile skill
The `particulars` body SHALL keep `conflicts`, `unresolved` and `synthesis create` in its loop, and SHALL state that reconciling is taught by the `particulars-reconcile` skill, which should be read before writing a synthesis. The pointer SHALL NOT name a harness-specific loading mechanism. The `particulars-reconcile` body SHALL state that it extends the `particulars` skill and assumes its loop and setup, and SHALL direct its reader to read the `particulars` skill first when it is not already loaded, because reconciling often means asserting a new claim.

#### Scenario: Pointer present
- **WHEN** the `particulars` body is read
- **THEN** it names `particulars-reconcile` and says to read it before writing a synthesis

#### Scenario: Reconcile defers to core
- **WHEN** the `particulars-reconcile` body is read
- **THEN** its opening paragraph names the `particulars` skill as the one it extends, and says to read it first when it is not already loaded

