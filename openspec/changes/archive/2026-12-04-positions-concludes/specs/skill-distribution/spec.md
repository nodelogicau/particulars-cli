## ADDED Requirements

### Requirement: The skill teaches when a positions synthesis concludes
The embedded skill body SHALL tell its reader:
- to write `--concludes false` (or `concludes: false` over MCP) when the person keeps the tension and has chosen nothing, and `--concludes true` when a `positions` synthesis reaches a conclusion;
- that a concluding `positions` synthesis citing an open synthesis settles it, so before writing one over an open synthesis it should check with the person, or write `--concludes false` to carry the tension forward;
- that a `current` marked `open: true` in recall is held open and is not the current belief.

The installed copy at `.claude/skills/particulars/SKILL.md` SHALL be regenerated from the binary so the CI check passes.

#### Scenario: A tension the person keeps
- **WHEN** a reader following the skill records two `held` claims that the person keeps in tension without choosing
- **THEN** it creates a synthesis with `--method positions --concludes false`

#### Scenario: Concluding over an open synthesis
- **WHEN** a reader following the skill is about to write a `positions` synthesis with `--concludes true` that cites a synthesis recall marks `open: true`
- **THEN** it confirms with the person first, or writes `--concludes false` instead
