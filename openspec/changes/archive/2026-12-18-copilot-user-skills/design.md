## Context

`internal/cli/cmd_skill.go` defines five presets. Each has a project path and, for `claude`, `copilot` and `agents`, a personal (`--user`) path relative to `$HOME`. `copilotLocations(name)` lists the three project folders Copilot reads. `duplicateWarnings(t)` uses that list after a write: it names any other folder in the list that already holds the skill. It returns early for `--user` targets, so personal installs never warn.

Where Copilot reads skills, from GitHub's "About agent skills" (docs.github.com/en/copilot/concepts/agents/about-agent-skills) and VS Code's Agent Skills reference:

| Scope | Copilot reads | Not read by Copilot |
|---|---|---|
| Project | `.github/skills`, `.claude/skills`, `.agents/skills` | — |
| Personal | `~/.copilot/skills`, `~/.agents/skills` | `~/.claude/skills` (only VS Code's deprecated Local harness) |

Neither source says which copy wins when one skill name is in two folders. VS Code lists both copies on its Skills page.

The help text, the preset `note` field (set but never printed), the README and the core skill's setup line describe the project row only, and two of them attach "also read by Copilot" to the `claude` preset without a scope.

## Goals / Non-Goals

**Goals:**
- Every place that says which preset Copilot reads says it per scope.
- A personal install to one of Copilot's two personal folders warns when the other already holds the same skill.

**Non-Goals:**
- Changing where any preset writes, or adding a flag or a preset. Installing for Claude Code and Copilot at personal scope already works as `--user --harness claude --harness copilot`.
- Warning across scopes (the same skill in a project folder and a personal folder).
- Warning on a `claude --user` install that Copilot will not see. Claude Code users are the default audience, and the warning would fire on every personal install.

## Decisions

**1. A second list for personal scope, chosen by the target's scope.**
Add `copilotUserLocations(name)` returning `~/.copilot/skills/<s>/SKILL.md` and `~/.agents/skills/<s>/SKILL.md`, resolved against `os.UserHomeDir()`. `duplicateWarnings` drops its early return for `t.user` and picks the list by `t.user`. If the target's own path is not in the chosen list it returns nothing. That is what keeps `claude --user` silent, and it costs nothing at project scope, where every skills preset is in the list.
*Alternative:* one list holding both scopes. Rejected: it would warn across scopes, which is a non-goal.

**2. Warning text uses `~/` paths.**
The project warning names relative paths (`.claude/skills/particulars/SKILL.md`). The personal one names `~/.agents/skills/particulars/SKILL.md` rather than the absolute path, so the text reads the same on every machine and matches the docs. The sentence keeps the project warning's shape: Copilot also reads X; it will load the skill more than once; keep one of A, B.
*Alternative:* absolute paths. Rejected: the result already gives the target's absolute `path`, and `~` is what the docs and the user type.

**3. Help, README and skill wording say the scope.**
- The `skill --help` preset table labels `claude` as "Claude Code; Copilot in a project only". Its closing note becomes two sentences: Copilot reads all three project folders; at personal scope it reads `~/.copilot/skills` and `~/.agents/skills`; install to one of each.
- `skill install --help` says that `--user` with the default preset reaches Claude Code only, and names `--harness copilot --user`.
- The README table's "Read by" column splits by scope, and the examples add `--user --harness claude --harness copilot`.
- The core skill's setup line adds that `--user` installs for every project and that Copilot's personal folder is `--harness copilot --user`.
- The unused preset `note` strings are corrected to match, so they cannot mislead a later change that prints them.

**4. The skill text change rides on the normal regeneration.**
Editing `skills/particulars/SKILL.md` changes the embedded body, so the tracked installed copy `.claude/skills/particulars/SKILL.md` is regenerated with a binary built from HEAD, as for any skill edit. MCP instructions and the plugin package take the body from the binary at build time; `internal/mcp/testdata/preamble.golden` holds only the MCP preamble, so it does not change.

## Risks / Trade-offs

- [Copilot changes its personal folders] → both lists live next to each other in `cmd_skill.go`, with the docs URL in a comment, and the help text that names them sits in the same file, so one change keeps the warning and the help in step.
- [The skill-body change makes every user's `skill install --check` report drift] → the same as any release that edits the skill; the CHANGELOG says to run `skill install` again.
- [Copilot CLI reads a different personal set than documented] → the warning only ever adds information and never blocks an install, so a wrong list costs a spurious or missing warning, not a failure.

## Open Questions

None.
