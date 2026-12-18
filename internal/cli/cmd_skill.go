package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	skill "github.com/nodelogicau/particulars-cli/skills"
)

type targetKind int

const (
	kindSkillFile targetKind = iota
	kindCursorRule
	kindAgentsSection
)

// preset describes where and in what shape a harness reads the skills. In
// project and user, "{skill}" stands for each skill's name; a preset without
// it (agents-md) holds the whole set in one place.
type preset struct {
	name    string
	project string // relative to cwd
	user    string // relative to $HOME; "" = no user variant
	kind    targetKind
	note    string
}

var presets = []preset{
	{"claude", ".claude/skills/{skill}/SKILL.md", ".claude/skills/{skill}/SKILL.md", kindSkillFile, "Claude Code; GitHub Copilot in a project only"},
	{"copilot", ".github/skills/{skill}/SKILL.md", ".copilot/skills/{skill}/SKILL.md", kindSkillFile, "GitHub Copilot"},
	{"agents", ".agents/skills/{skill}/SKILL.md", ".agents/skills/{skill}/SKILL.md", kindSkillFile, "vendor-neutral Agent Skills location (read by Copilot, project and personal)"},
	{"cursor", ".cursor/rules/{skill}.mdc", "", kindCursorRule, "Cursor project rule"},
	{"agents-md", "AGENTS.md", "", kindAgentsSection, "section in AGENTS.md (Codex, Jules, Gemini CLI, Cursor, Copilot, …)"},
}

func forSkill(tmpl, name string) string { return strings.ReplaceAll(tmpl, "{skill}", name) }

// GitHub Copilot loads a skill from each of these locations, so installing one
// skill to more than one at the same scope loads it twice. See
// https://docs.github.com/en/copilot/concepts/agents/about-agent-skills.
//
// copilotLocations are the project paths, relative to the current directory.
func copilotLocations(name string) []string {
	return []string{forSkill(".claude/skills/{skill}/SKILL.md", name), forSkill(".github/skills/{skill}/SKILL.md", name), forSkill(".agents/skills/{skill}/SKILL.md", name)}
}

// copilotUserLocations are the personal paths, written with a leading "~/".
// Copilot does not read ~/.claude/skills.
func copilotUserLocations(name string) []string {
	return []string{forSkill("~/.copilot/skills/{skill}/SKILL.md", name), forSkill("~/.agents/skills/{skill}/SKILL.md", name)}
}

// skillsByName resolves --skill values (none = the whole set); an unknown
// name is a usage error.
func skillsByName(names []string) ([]*skill.Skill, error) {
	if len(names) == 0 {
		return skill.Set(), nil
	}
	var out []*skill.Skill
	seen := map[string]bool{}
	for _, n := range names {
		sk, ok := skill.ByName(n)
		if !ok {
			return nil, usageErr("unknown --skill %q; one of %s", n, strings.Join(skill.Names(), "|"))
		}
		if !seen[n] {
			seen[n] = true
			out = append(out, sk)
		}
	}
	return out, nil
}

func presetByName(name string) (preset, bool) {
	for _, p := range presets {
		if p.name == name {
			return p, true
		}
	}
	return preset{}, false
}

func presetNames() string {
	names := make([]string, len(presets))
	for i, p := range presets {
		names[i] = p.name
	}
	return strings.Join(names, "|")
}

func renderFor(kind targetKind, sk *skill.Skill) []byte {
	switch kind {
	case kindCursorRule:
		return sk.RenderCursorRule(version)
	case kindAgentsSection:
		return skill.RenderAgentsSection(version)
	}
	return sk.Render(version)
}

func (a *app) skillCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "skill",
		Short: "Show or install the agent-facing skills embedded in this binary",
		Long: `The skills teach an agent the verbs and the recall-before-assert discipline.
They ship inside the binary, stamped with this version, so skills and verbs
cannot drift. Neither subcommand needs a workspace.

Skills (--skill; install writes all of them unless narrowed):
  particulars            the loop: register, resolve, recall, find, assert
  particulars-reconcile  syntheses: conflicts, unresolved, held tensions

Harness presets (--harness), for each skill <s>:
  claude     .claude/skills/<s>/SKILL.md   (default; Claude Code; Copilot in a project only)
  copilot    .github/skills/<s>/SKILL.md   (GitHub Copilot; --user: ~/.copilot/skills)
  agents     .agents/skills/<s>/SKILL.md   (vendor-neutral; read by Copilot)
  cursor     .cursor/rules/<s>.mdc         (Cursor rule)
  agents-md  one bounded section in AGENTS.md holding every skill
             (Codex, Jules, Gemini CLI, Cursor, Copilot, …)

GitHub Copilot reads all three project skills directories, but only
~/.copilot/skills and ~/.agents/skills at personal (--user) scope, not
~/.claude/skills. Install to exactly one Copilot location at each scope;
install warns if it sees a second.`,
	}
	cmd.AddCommand(a.skillShowCmd(), a.skillInstallCmd())
	return cmd
}

func (a *app) skillShowCmd() *cobra.Command {
	var harness, name string
	cmd := &cobra.Command{
		Use:   "show [--harness <preset>] [--skill <name>]",
		Short: "Print a skill to stdout (exactly what install would write)",
		Args:  cobra.NoArgs,
		RunE: a.run(func(cmd *cobra.Command, args []string) error {
			p, ok := presetByName(harness)
			if !ok {
				return usageErr("unknown --harness %q; one of %s", harness, presetNames())
			}
			out := map[string]any{"version": skill.NormaliseVersion(version), "harness": p.name}
			sk := skill.Core()
			switch {
			case p.kind == kindAgentsSection && name != "":
				return usageErr("--skill cannot be combined with --harness agents-md: the section always holds every skill")
			case name != "":
				if sk, ok = skill.ByName(name); !ok {
					return usageErr("unknown --skill %q; one of %s", name, strings.Join(skill.Names(), "|"))
				}
				fallthrough
			case p.kind != kindAgentsSection:
				out["skill"] = sk.Name
			}
			content := renderFor(p.kind, sk)
			out["content"] = string(content)
			return a.emit(out, func(w io.Writer) {
				_, _ = w.Write(content)
			})
		}),
	}
	cmd.Flags().StringVar(&harness, "harness", "claude", "preset to render: "+presetNames())
	cmd.Flags().StringVar(&name, "skill", "", "skill to render: "+strings.Join(skill.Names(), "|")+" (default "+skill.CoreName+")")
	return cmd
}

type target struct {
	harness string
	skill   *skill.Skill // nil for agents-md: the section holds the whole set
	path    string
	kind    targetKind
	user    bool
}

func (a *app) skillInstallCmd() *cobra.Command {
	var user, force, check bool
	var dir, file string
	var harnesses, names []string
	cmd := &cobra.Command{
		Use:   "install [--harness <preset>]... [--skill <name>]... [--user | --dir <path>] [--file <path>] [--force] [--check]",
		Short: "Write the skills where a harness loads them (Claude Code project by default)",
		Long: `Writes every skill (or those named by --skill) for each selected preset
(see 'particulars skill --help'). --dir writes one skill, the core unless
--skill names another, to <path>/SKILL.md.
A file this tool did not write (no marker line) is never overwritten without
--force. For agents-md only a marker-bounded section of the file is owned;
everything else in AGENTS.md is left byte-for-byte as it was.
--user writes to the preset's location in your home directory, for every
project. With the default claude preset that reaches Claude Code only: for
GitHub Copilot use --harness copilot (both: --harness claude --harness copilot).
--check compares without writing and exits 4 on drift, ignoring the stamped
version — use it in CI.`,
		Args: cobra.NoArgs,
		RunE: a.run(func(cmd *cobra.Command, args []string) error {
			targets, err := resolveTargets(harnesses, names, user, dir, file)
			if err != nil {
				return err
			}
			v := skill.NormaliseVersion(version)
			var results []map[string]any
			var warnings []string
			failed := false
			for _, t := range targets {
				res := map[string]any{"path": t.path, "harness": t.harness, "version": v}
				if t.skill != nil {
					res["skill"] = t.skill.Name
				}
				if check {
					status, err := checkTarget(t)
					if err != nil {
						return err
					}
					res["status"] = status
					if status != "ok" {
						failed = true
					}
				} else {
					outcome, err := installTarget(t, force)
					if err != nil {
						return err
					}
					res[outcome] = true
					warnings = append(warnings, duplicateWarnings(t)...)
				}
				results = append(results, res)
			}
			out := map[string]any{"targets": results, "version": v}
			if len(results) == 1 { // the single-target shape: --dir, or one skill for one preset
				for k, val := range results[0] {
					out[k] = val
				}
			}
			if warnings == nil {
				warnings = []string{}
			}
			if !check {
				out["warnings"] = warnings
			}
			if err := a.emit(out, func(w io.Writer) {
				for _, r := range results {
					what := "skills"
					if name, ok := r["skill"].(string); ok {
						what = name + " skill"
					}
					switch {
					case check:
						fmt.Fprintf(w, "%s (%s): %s\n", r["path"], r["harness"], r["status"])
					case r["created"] == true:
						fmt.Fprintf(w, "Installed %s (particulars %s, %s) at %s\n", what, v, r["harness"], r["path"])
					case r["updated"] == true:
						fmt.Fprintf(w, "Updated %s (particulars %s, %s) at %s\n", what, v, r["harness"], r["path"])
					default:
						fmt.Fprintf(w, "Already up to date: %s (%s) at %s\n", what, r["harness"], r["path"])
					}
				}
				for _, wmsg := range warnings {
					fmt.Fprintf(w, "warning: %s\n", wmsg)
				}
			}); err != nil {
				return err
			}
			if check && failed {
				return checkFailedErr("installed skills are missing or out of date; run `particulars skill install`")
			}
			return nil
		}),
	}
	cmd.Flags().StringArrayVar(&harnesses, "harness", nil, "preset(s) to install: "+presetNames()+" (default claude; repeatable)")
	cmd.Flags().BoolVar(&user, "user", false, "install to the preset's personal location under $HOME")
	cmd.Flags().StringArrayVar(&names, "skill", nil, "skill(s) to install: "+strings.Join(skill.Names(), "|")+" (default all; repeatable)")
	cmd.Flags().StringVar(&dir, "dir", "", "install one skill's SKILL.md into <dir> (cannot combine with --harness/--user)")
	cmd.Flags().StringVar(&file, "file", "", "with --harness agents-md: the file to hold the section (default AGENTS.md)")
	cmd.Flags().BoolVar(&force, "force", false, "replace a skill file not written by particulars")
	cmd.Flags().BoolVar(&check, "check", false, "verify the installed skill without writing; exit 4 on drift")
	return cmd
}

func resolveTargets(harnesses, names []string, user bool, dir, file string) ([]target, error) {
	sks, err := skillsByName(names)
	if err != nil {
		return nil, err
	}
	if dir != "" {
		if len(harnesses) > 0 || user {
			return nil, usageErr("--dir cannot be combined with --harness or --user")
		}
		if file != "" {
			return nil, usageErr("--file is only valid with --harness agents-md")
		}
		if len(names) > 1 {
			return nil, usageErr("--dir writes one skill; name at most one --skill")
		}
		sk := skill.Core()
		if len(names) == 1 {
			sk = sks[0]
		}
		p, err := filepath.Abs(filepath.Join(dir, "SKILL.md"))
		if err != nil {
			return nil, err
		}
		return []target{{harness: "dir", skill: sk, path: p, kind: kindSkillFile}}, nil
	}
	if len(harnesses) == 0 {
		harnesses = []string{"claude"}
	}
	hasAgentsMD := false
	for _, h := range harnesses {
		if h == "agents-md" {
			hasAgentsMD = true
		}
	}
	if file != "" && !hasAgentsMD {
		return nil, usageErr("--file is only valid with --harness agents-md")
	}
	var out []target
	seen := map[string]bool{}
	for _, h := range harnesses {
		p, ok := presetByName(h)
		if !ok {
			return nil, usageErr("unknown --harness %q; one of %s", h, presetNames())
		}
		if seen[h] {
			continue
		}
		seen[h] = true
		if user && p.user == "" {
			return nil, usageErr("--harness %s has no personal (--user) location", p.name)
		}
		if p.kind == kindAgentsSection {
			if len(names) > 0 {
				return nil, usageErr("--skill cannot be combined with --harness agents-md: the section always holds every skill")
			}
			rel := filepath.FromSlash(p.project)
			if file != "" {
				rel = file
			}
			abs, err := filepath.Abs(rel)
			if err != nil {
				return nil, err
			}
			out = append(out, target{harness: p.name, path: abs, kind: p.kind})
			continue
		}
		for _, sk := range sks {
			rel := filepath.FromSlash(forSkill(p.project, sk.Name))
			if user {
				home, err := os.UserHomeDir()
				if err != nil {
					return nil, err
				}
				rel = filepath.Join(home, filepath.FromSlash(forSkill(p.user, sk.Name)))
			}
			abs, err := filepath.Abs(rel)
			if err != nil {
				return nil, err
			}
			out = append(out, target{harness: p.name, skill: sk, path: abs, kind: p.kind, user: user})
		}
	}
	return out, nil
}

// installTarget writes one target and reports created|updated|unchanged.
func installTarget(t target, force bool) (string, error) {
	rendered := renderFor(t.kind, t.skill)
	existing, err := os.ReadFile(t.path)
	exists := err == nil
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	var next []byte
	switch t.kind {
	case kindAgentsSection:
		if exists {
			start, end, ok, broken := skill.FindSection(existing)
			if broken {
				return "", &ExitError{Code: ExitRuntime, ErrCode: "conflict", Err: fmt.Errorf("%s: %v", t.path, skill.ErrBrokenSection)}
			}
			if ok && bytes.Equal(existing[start:end], rendered) {
				return "unchanged", nil
			}
		}
		spliced, err := skill.SpliceSection(existing, rendered)
		if err != nil {
			return "", err
		}
		next = spliced
	default:
		if exists && bytes.Equal(existing, rendered) {
			return "unchanged", nil
		}
		if exists && !skill.HasMarker(existing) && !force {
			return "", &ExitError{Code: ExitRuntime, ErrCode: "conflict", Err: fmt.Errorf("%s exists and was not written by particulars; pass --force to replace it", t.path)}
		}
		next = rendered
	}
	if err := os.MkdirAll(filepath.Dir(t.path), 0o755); err != nil {
		return "", err
	}
	if err := writeAtomicFile(t.path, next); err != nil {
		return "", err
	}
	if exists {
		return "updated", nil
	}
	return "created", nil
}

// checkTarget reports ok|missing|differs|foreign without writing.
func checkTarget(t target) (string, error) {
	rendered := renderFor(t.kind, t.skill)
	existing, err := os.ReadFile(t.path)
	if os.IsNotExist(err) {
		return "missing", nil
	}
	if err != nil {
		return "", err
	}
	if t.kind == kindAgentsSection {
		start, end, ok, broken := skill.FindSection(existing)
		switch {
		case broken:
			return "foreign", nil
		case !ok:
			return "missing", nil
		case !skill.BodyEqual(existing[start:end], rendered):
			return "differs", nil
		}
		return "ok", nil
	}
	switch {
	case !skill.HasMarker(existing):
		return "foreign", nil
	case !skill.BodyEqual(existing, rendered):
		return "differs", nil
	}
	return "ok", nil
}

// duplicateWarnings names other Copilot-readable locations at the target's
// scope (project, or personal for --user) that already hold the same skill,
// so the user does not load it twice. A target Copilot does not read at that
// scope, such as a claude --user install, gets no warning.
func duplicateWarnings(t target) []string {
	if t.kind != kindSkillFile || t.harness == "dir" {
		return nil
	}
	locs := copilotLocations(t.skill.Name)
	resolve := func(loc string) (string, error) { return filepath.Abs(filepath.FromSlash(loc)) }
	if t.user {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil
		}
		locs = copilotUserLocations(t.skill.Name)
		resolve = func(loc string) (string, error) {
			return filepath.Abs(filepath.Join(home, filepath.FromSlash(strings.TrimPrefix(loc, "~/"))))
		}
	}
	var others []string
	read := false
	for _, loc := range locs {
		abs, err := resolve(loc)
		if err != nil {
			continue
		}
		if abs == t.path {
			read = true
			continue
		}
		if _, err := os.Stat(abs); err == nil {
			others = append(others, loc)
		}
	}
	if !read {
		return nil
	}
	sort.Strings(others)
	if len(others) == 0 {
		return nil
	}
	return []string{fmt.Sprintf("GitHub Copilot also reads %s; it will load the %s skill more than once — keep one of %s", strings.Join(others, " and "), t.skill.Name, strings.Join(locs, ", "))}
}

func writeAtomicFile(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(name)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(name)
		return err
	}
	return os.Rename(name, path)
}
