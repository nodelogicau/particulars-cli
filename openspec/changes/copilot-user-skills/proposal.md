## Why

The `--harness` help, the README and the preset table say the `claude` preset is "also read by GitHub Copilot", and present `skill install --user` as "the personal location". That holds only in a project: Copilot reads `.claude/skills`, `.github/skills` and `.agents/skills` in a repository. At personal scope it reads `~/.copilot/skills` and `~/.agents/skills`; `~/.claude/skills` is read only by VS Code's deprecated Local harness. So `particulars skill install --user` looks as though it covers Copilot everywhere, and it does not. The CLI already writes the right Copilot folder (`--harness copilot --user`), but nothing points a user to it.

Personal scope has the same double-loading problem as project scope, with nothing to catch it: Copilot reads both `~/.copilot/skills` and `~/.agents/skills`, and the duplicate-location warning skips `--user` installs.

## What Changes

- The `skill --help` preset list, the `skill install --help` text and the README say which folders Copilot reads at each scope:
  - In a project: `.claude/skills`, `.github/skills`, `.agents/skills`, so the default `claude` preset covers Claude Code and Copilot.
  - Personal (`--user`): `~/.copilot/skills` and `~/.agents/skills`. `--user` with the default `claude` preset reaches Claude Code only; `--harness copilot --user` (or `agents --user`) reaches Copilot.
  - The README shows installing for both tools at personal scope in one command: `skill install --user --harness claude --harness copilot`.
- `skill install --user` warns when it installs a skill to one of Copilot's personal locations (`copilot` or `agents` preset) and the other already holds that skill. The install still happens. The warning names the skill and the other location, as the project-scope warning does.
- `--user` with the `claude` preset gets no warning: Copilot does not read `~/.claude/skills`.
- The core skill's setup line says which preset reaches Copilot globally.

Not changed: where any preset writes, the result's shape (warnings already appear in `warnings`), exit codes, and project-scope behaviour. Nothing is breaking.

Out of scope: a warning when the same skill sits both in a project folder and a personal folder. GitHub documents no precedence between them, and this repository itself tracks `.claude/skills/particulars` beside any personal install, so a warning there would fire for the common, intended setup.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
- `skill-distribution`: the Copilot duplicate-location warning gains a personal-scope case over `~/.copilot/skills/<s>/SKILL.md` and `~/.agents/skills/<s>/SKILL.md`, and states that a `claude --user` install is not among Copilot's locations.

## Impact

- `internal/cli/cmd_skill.go`: the duplicate check gains a list of Copilot's personal locations and runs for `--user` targets; the help text for `skill` and `skill install` changes.
- `internal/cli/cli_test.go`: personal-scope warning cases in `TestSkillHarnessPresets`.
- `skills/particulars/SKILL.md` (setup line) and its regenerated installed copy `.claude/skills/particulars/SKILL.md`. MCP instructions and the plugin package pick up the new body from the binary.
- `README.md` skill section, `CHANGELOG.md`.
- No change to the MCP tools, REST API or DKF format.
