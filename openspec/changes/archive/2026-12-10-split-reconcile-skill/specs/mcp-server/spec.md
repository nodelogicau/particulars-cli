## MODIFIED Requirements

### Requirement: Instructions and prompt carry the skill
The `initialize` response SHALL include `instructions` consisting of a short header naming the bound workspace (root and id) and stating that writes land as files for human review, followed by an MCP preamble, followed by the body of every skill in the embedded skill set in set order (`particulars` first, then `particulars-reconcile`). The preamble SHALL state that the skills' commands are not run over MCP — there is no shell and no `particulars` tool, and `--json` does not apply — and SHALL map each `particulars` command the skills name either to the tool that serves it or to having no MCP equivalent, including how `claim assert`'s document flags map to `source` parameters and that the register needs no call because the instructions carry it. Every tool the server registers SHALL appear in that mapping, and the mapping SHALL name no tool the server does not register. The instructions SHALL then carry the workspace register (per the `workspace-register` capability) under a heading naming it, so that a client which never reads the repository can see which particulars and topics the workspace already uses before it chooses either. When the workspace carries a conventions document (per the `workspace` capability), the instructions SHALL additionally carry its content after the register, under a heading naming the file — last, so that a human's stated convention is read after the facts it comments on and takes precedence over them. When the server limits what it delivers it SHALL deliver at least the first 16 KiB of the document's UTF-8 encoding, SHALL cut only on a character boundary — advancing past a character that straddles the limit, never cutting short of it — and SHALL append a note saying the text was truncated and naming the file. A configured conventions file that cannot be read SHALL be reported on stderr and omitted, never failing startup. The server SHALL also expose a prompt named `particulars-discipline` returning the same text.

#### Scenario: Instructions present
- **WHEN** a client initialises
- **THEN** `instructions` contains the workspace root and the phrase "Recall **before** you assert"

#### Scenario: Every skill body is carried
- **WHEN** a client initialises
- **THEN** `instructions` contains the `particulars` body followed by the `particulars-reconcile` body, both before the register section

#### Scenario: The preamble maps commands to tools
- **WHEN** a client initialises
- **THEN** `instructions` contains, before the skill bodies, a statement that there is no `particulars` tool, a mapping naming `particular_resolve` for `particular resolve` and `knowledge_recall` for `recall`, and a statement that the register is already included

#### Scenario: Every registered tool is mapped
- **WHEN** the server's registered tools are listed
- **THEN** each tool name appears in the preamble's mapping, and every tool the mapping names is registered

#### Scenario: Workspace conventions delivered
- **WHEN** the workspace root holds `dkf.md` and a client initialises
- **THEN** `instructions` contains a heading naming `dkf.md` followed by the file's content, after the skill bodies

#### Scenario: No conventions, no section
- **WHEN** the workspace has no conventions document
- **THEN** `instructions` contains no conventions heading

#### Scenario: Truncation lands on a character boundary and honours the floor
- **WHEN** the document is longer than 16 KiB and a multi-byte character begins before and ends after the 16 KiB mark
- **THEN** the delivered text is valid UTF-8, contains that whole character, is at least 16 KiB long, and is followed by a note naming the file

#### Scenario: Prompt available
- **WHEN** a client lists prompts and gets `particulars-discipline`
- **THEN** the prompt's message text equals the instructions body

#### Scenario: The register travels with the instructions
- **WHEN** a client initializes against a workspace holding 39 particulars and 195 topics
- **THEN** `instructions` carries a register section listing them, between the skill bodies and any conventions document

#### Scenario: A workspace with no conventions document
- **WHEN** the workspace carries no conventions document
- **THEN** `instructions` still carries the register, because it is derived rather than authored
