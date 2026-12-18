## 1. Personal-scope warning

- [x] 1.1 `internal/cli/cmd_skill.go`: add `copilotUserLocations(name)` (`~/.copilot/skills/<s>/SKILL.md`, `~/.agents/skills/<s>/SKILL.md`) beside `copilotLocations`, with a comment citing GitHub's Agent Skills docs for both lists.
- [x] 1.2 `duplicateWarnings`: drop the early return for `--user`, choose the list by scope, resolve personal entries against `os.UserHomeDir()`, return nothing when the target's own path is not in the chosen list, and name personal locations with a leading `~/`.
- [x] 1.3 Tests in a new `TestSkillUserCopilotWarning`, with its own `$HOME` so case order cannot leak between tests: the four scenarios in the spec delta (project duplicate unchanged; `copilot --user` with `~/.agents` present warns once; `claude --user` with `~/.copilot` present does not warn; a project `.github` copy does not make a `copilot --user` install warn). Plus one warning per skill for a whole-set install. `TestSkillHarnessPresets` passes unchanged, including its `agents --user` case with no warning.

## 2. Help text

- [x] 2.1 `skill --help` preset list: `claude` is "Claude Code; Copilot in a project only". Replace the closing line with one that gives Copilot's project folders and its personal folders (`~/.copilot/skills`, `~/.agents/skills`), and says to install to one of each.
- [x] 2.2 `skill install --help`: `--user` with the default preset reaches Claude Code only; name `--harness copilot --user` for Copilot.
- [x] 2.3 Correct the unused preset `note` strings to match.

## 3. Docs and skill

- [x] 3.1 README skill section: split the "Read by" column by scope, add `particulars skill install --user --harness claude --harness copilot` to the examples, and reword the "reads all three skills directories" paragraph to cover personal scope and the new warning.
- [x] 3.2 `skills/particulars/SKILL.md` setup line: `--user` installs for every project; Copilot's personal folder is `--harness copilot --user`.
- [x] 3.3 Regenerate `.claude/skills/particulars/SKILL.md` with `skill install --force` from a binary built from HEAD, and verify both skills with `skill install --check`.
- [x] 3.4 CHANGELOG entry under Unreleased: the corrected guidance, the personal-scope warning, and that the skill changed, so run `skill install` again.

## 4. Verify

- [x] 4.1 `go test ./...`, `golangci-lint run ./...`, `gofmt -l .` and `openspec validate copilot-user-skills --strict`.
- [x] 4.2 In a throwaway `$HOME`, run `skill install --user --harness agents` then `--harness copilot` and confirm one warning per skill naming `~/.agents/skills/...`; run `skill install --user` and confirm none.
