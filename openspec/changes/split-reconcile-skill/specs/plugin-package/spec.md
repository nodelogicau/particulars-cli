## MODIFIED Requirements

### Requirement: Plugin package contents
Each release SHALL attach `particulars-<version>-plugin.zip`, an Agent Plugins package whose root contains:
- `plugin.json`;
- `skills/particulars/SKILL.md`;
- `skills/particulars-reconcile/SKILL.md`;
- `skills/setup/SKILL.md`;
- `assets/icon.png`.

The package SHALL NOT contain `mcp.json`, a `.codex-plugin/` directory, or any executable binary. `checksums.txt` SHALL list the zip.

#### Scenario: Release asset
- **WHEN** a tag is released
- **THEN** the release includes `particulars-<version>-plugin.zip` and `checksums.txt` lists it

#### Scenario: Skills-only
- **WHEN** the zip is listed
- **THEN** it contains the five files above and no `mcp.json`, `.codex-plugin/`, or binary

### Requirement: Main skill matches the binary
For every skill in the binary's embedded skill set, `skills/<name>/SKILL.md` in the package SHALL be byte-identical to the output of `particulars skill show --skill <name>` from the binary built for the same release. That means each carries the release's version stamp and ownership marker, and its body is unchanged from `skills/<name>/SKILL.md` in the repository.

#### Scenario: Identical to skill show
- **WHEN** the packaged `skills/particulars/SKILL.md` is compared with `particulars skill show` from the same release
- **THEN** the two are identical

#### Scenario: Reconcile skill identical to skill show
- **WHEN** the packaged `skills/particulars-reconcile/SKILL.md` is compared with `particulars skill show --skill particulars-reconcile` from the same release
- **THEN** the two are identical

### Requirement: Build target
`make plugin` SHALL produce `dist/particulars-<version>-plugin.zip` from `plugin/plugin.json.tmpl`, `plugin/skills/setup/SKILL.md`, `bundle/icon.png`, and every skill in the set rendered by the binary. The build SHALL fail with a message, and SHALL NOT write a zip, when:
- the manifest does not parse;
- `version` differs from the build version;
- `requires_local_executor` is not `true`;
- a manifest path does not resolve;
- any skill lacks `name` or `description` frontmatter, or its `name` differs from its directory;
- a rendered skill is not stamped with the build version.

The release process SHALL run the same build.

#### Scenario: Local build
- **WHEN** `make plugin VERSION=v0.20.0` runs
- **THEN** `dist/particulars-0.20.0-plugin.zip` exists and satisfies the manifest and contents requirements

#### Scenario: Broken template
- **WHEN** `plugin/plugin.json.tmpl` references an onboarding skill path that does not exist
- **THEN** `make plugin` exits non-zero, names the missing path, and leaves no zip
