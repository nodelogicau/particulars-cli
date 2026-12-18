## MODIFIED Requirements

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
