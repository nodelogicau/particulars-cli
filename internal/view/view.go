// Package view holds the read-only views every remote front-end serves: the
// MCP read tools and the REST API call the same functions, so a view has one
// result whichever way it is reached. Each returns the structured data and a
// one-line summary; the data equals the CLI's --json output for the same
// request.
package view

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/nodelogicau/particulars-cli/internal/apperr"
	"github.com/nodelogicau/particulars-cli/internal/dkf"
	"github.com/nodelogicau/particulars-cli/internal/query"
	"github.com/nodelogicau/particulars-cli/internal/store"
)

// Result is a view's structured data and its one-line summary.
type Result struct {
	Summary string
	Data    any
}

// Load reads the workspace graph, failing when any file is unreadable.
func Load(ws *store.Workspace) (*store.Graph, error) {
	g, err := ws.Load()
	if err != nil {
		return nil, err
	}
	if err := g.Err(); err != nil {
		return nil, err
	}
	return g, nil
}

// ResolveOne resolves ref (id, URI, label, or alias) to exactly one
// particular: none is not_found, several is a usage error naming them.
func ResolveOne(g *store.Graph, ref string) (*dkf.Particular, error) {
	matches := query.Resolve(g, ref)
	switch len(matches) {
	case 0:
		return nil, apperr.NotFound("no particular matches %q", ref)
	case 1:
		return matches[0], nil
	}
	ids := make([]string, len(matches))
	for i, m := range matches {
		ids[i] = m.ID
	}
	return nil, apperr.Usage("%q is ambiguous; it matches %s — use an id or uri", ref, strings.Join(ids, ", "))
}

// Scope validates a scope filter; "" means any.
func Scope(s string) (dkf.Scope, error) {
	if s == "" {
		return "", nil
	}
	if !dkf.ValidScope(dkf.Scope(s)) {
		return "", apperr.Usage("invalid scope %q: must be personal, organisation, or public", s)
	}
	return dkf.Scope(s), nil
}

// subject resolves an optional particular reference to its id.
func subject(g *store.Graph, ref string) (string, error) {
	if ref == "" {
		return "", nil
	}
	p, err := ResolveOne(g, ref)
	if err != nil {
		return "", err
	}
	return p.ID, nil
}

func orNone(s string) string {
	if s == "" {
		return "(none)"
	}
	return s
}

// RecallParams selects a recall: by particular, by query, or by topics and
// author alone.
type RecallParams struct {
	Particular       string
	Query            string
	Author           string
	Scope            string
	Topics           []string
	IncludeRetracted bool
	Limit            int
}

// Check refuses a malformed recall before any workspace is read.
func (in RecallParams) Check() error {
	if in.Particular != "" && in.Query != "" {
		return apperr.Usage("pass particular_id or query, not both")
	}
	if in.Particular == "" && in.Query == "" && len(in.Topics) == 0 && in.Author == "" {
		return apperr.Usage("pass particular_id, query, topics, author, or a combination")
	}
	_, err := Scope(in.Scope)
	return err
}

// Recall is knowledge_recall / `recall --json`.
func Recall(g *store.Graph, in RecallParams) (Result, error) {
	if err := in.Check(); err != nil {
		return Result{}, err
	}
	sc, _ := Scope(in.Scope)
	opts := query.RecallOptions{Topics: in.Topics, IncludeRetracted: in.IncludeRetracted, Limit: in.Limit, Scope: sc}
	out := map[string]any{}
	if in.Particular != "" {
		p, err := ResolveOne(g, in.Particular)
		if err != nil {
			return Result{}, err
		}
		opts.Subject = p.ID
		out["subject"] = p.ID
		if class := g.ClassOf(p.ID); len(class) > 1 {
			out["class"] = class
		}
	}
	if in.Author != "" {
		var err error
		if opts.Author, err = subject(g, in.Author); err != nil {
			return Result{}, err
		}
		out["author"] = opts.Author
	}
	if in.Query != "" {
		res, err := query.RecallQuery(g, in.Query, opts)
		if err != nil {
			return Result{}, err
		}
		top := "(none)"
		if len(res.Particulars) > 0 {
			top = fmt.Sprintf("%s [%s]", res.Particulars[0].Label, res.Particulars[0].Resolution)
		}
		return Result{fmt.Sprintf("%d particulars (%d omitted); top: %s", res.Count, res.Omitted, top), res}, nil
	}
	entries := query.Recall(g, opts)
	out["entries"], out["count"] = entries, len(entries)
	if opts.Subject != "" {
		out["open"] = query.OpenEntries(entries)
	}
	cur := ""
	for _, e := range entries {
		if e.Current {
			cur = e.ID
		}
	}
	if cur != "" && query.HeldOpenCurrent(entries) == cur {
		cur += " (held open)"
	}
	return Result{fmt.Sprintf("%d entries; current: %s", len(entries), orNone(cur)), out}, nil
}

// ConflictParams selects a conflicts analysis: one particular's class, a
// claim set, or (neither) every reportable class.
type ConflictParams struct {
	Particular string
	ClaimIDs   []string
}

// Conflicts is conflict_detect / `conflicts --json`.
func Conflicts(g *store.Graph, in ConflictParams) (Result, error) {
	if in.Particular != "" && len(in.ClaimIDs) > 0 {
		return Result{}, apperr.Usage("pass exactly one of particular_id or claim_ids")
	}
	if len(in.ClaimIDs) > 0 {
		r, err := query.AnalyseSet(g, in.ClaimIDs)
		if err != nil {
			return Result{}, err
		}
		return Result{fmt.Sprintf("set of %d: current %s, %d unsynthesised, %d stale", len(r.Set), orNone(r.Current), len(r.Unsynthesised), len(r.Stale)), r}, nil
	}
	label := "the workspace"
	id := ""
	if in.Particular != "" {
		p, err := ResolveOne(g, in.Particular)
		if err != nil {
			return Result{}, err
		}
		id, label = p.ID, p.Label
	}
	reports := query.Conflicts(g, id)
	return Result{fmt.Sprintf("%d report(s) for %s", len(reports), label), map[string]any{"reports": reports, "count": len(reports)}}, nil
}

// Resolve is particular_resolve: {"particular": null} when nothing matches,
// a usage error when several do.
func Resolve(g *store.Graph, ref string) (Result, error) {
	matches := query.Resolve(g, ref)
	switch len(matches) {
	case 0:
		return Result{"no particular matches " + ref, map[string]any{"particular": nil}}, nil
	case 1:
		return Result{matches[0].ID + " " + matches[0].Label, map[string]any{"particular": matches[0]}}, nil
	}
	_, err := ResolveOne(g, ref)
	return Result{}, err
}

// Lineage is lineage_trace / `lineage --json`.
func Lineage(g *store.Graph, id string, depth int) (Result, error) {
	if !dkf.IsValidID(id) {
		return Result{}, apperr.Usage("%q is not a valid id", id)
	}
	tree, err := query.Lineage(g, id, depth)
	if err != nil {
		return Result{}, err
	}
	return Result{"lineage of " + id, tree}, nil
}

// UnresolvedParams narrows an unresolved listing.
type UnresolvedParams struct {
	Particular  string
	Scope       string
	IncludeNone bool
}

// Unresolved is unresolved_list / `unresolved --json`.
func Unresolved(g *store.Graph, in UnresolvedParams) (Result, error) {
	sc, err := Scope(in.Scope)
	if err != nil {
		return Result{}, err
	}
	subj, err := subject(g, in.Particular)
	if err != nil {
		return Result{}, err
	}
	entries := query.Unresolved(g, query.UnresolvedOptions{Subject: subj, Scope: sc, IncludeNone: in.IncludeNone})
	return Result{fmt.Sprintf("%d unresolved", len(entries)), map[string]any{"entries": entries, "count": len(entries)}}, nil
}

// OpenParams narrows an open listing.
type OpenParams struct {
	Particular string
	Scope      string
}

// Open is open_list / `open --json`.
func Open(g *store.Graph, in OpenParams) (Result, error) {
	sc, err := Scope(in.Scope)
	if err != nil {
		return Result{}, err
	}
	subj, err := subject(g, in.Particular)
	if err != nil {
		return Result{}, err
	}
	entries := query.OpenList(g, query.OpenListOptions{Subject: subj, Scope: sc})
	return Result{fmt.Sprintf("%d open", len(entries)), map[string]any{"entries": entries, "count": len(entries)}}, nil
}

// TopicsParams narrows a topic listing.
type TopicsParams struct {
	Particular       string
	Scope            string
	IncludeRetracted bool
}

// Topics is topics_list / `topics --json`.
func Topics(g *store.Graph, in TopicsParams) (Result, error) {
	sc, err := Scope(in.Scope)
	if err != nil {
		return Result{}, err
	}
	subj, err := subject(g, in.Particular)
	if err != nil {
		return Result{}, err
	}
	topics := query.Topics(g, query.RecallOptions{Subject: subj, Scope: sc, IncludeRetracted: in.IncludeRetracted})
	return Result{fmt.Sprintf("%d topics", len(topics)), map[string]any{"topics": topics, "count": len(topics)}}, nil
}

// Status is workspace_status. It loads the workspace itself, tolerating
// unreadable files, which it counts.
func Status(ctx context.Context, ws *store.Workspace) (Result, error) {
	g, err := ws.Load()
	if err != nil {
		return Result{}, err
	}
	findings, err := query.Validate(ws)
	if err != nil {
		return Result{}, err
	}
	errs, warns := 0, 0
	for _, f := range findings {
		if f.Severity == query.SeverityError {
			errs++
		} else {
			warns++
		}
	}
	claims, syntheses := 0, 0
	for _, a := range g.Assertions {
		if a.ObjectType() == "synthesis" {
			syntheses++
		} else {
			claims++
		}
	}
	out := map[string]any{
		"root": ws.Root, "id": ws.Config.Workspace.ID, "base_uri": ws.Config.Workspace.BaseURI,
		"counts":    map[string]int{"particulars": len(g.Particulars), "claims": claims, "syntheses": syntheses, "merges": len(g.Merges)},
		"validate":  map[string]any{"errors": errs, "warnings": warns, "unreadable": len(g.Problems)},
		"conflicts": query.Conflicts(g, ""),
	}
	summary := fmt.Sprintf("%s: %d particulars, %d claims, %d syntheses, %d merges; validate %d errors/%d warnings", ws.Root, len(g.Particulars), claims, syntheses, len(g.Merges), errs, warns)
	if gs := gitStatus(ctx, ws.Root); gs != nil {
		out["git"] = gs
		summary += fmt.Sprintf("; %d uncommitted file(s)", len(gs["uncommitted"].([]string)))
	}
	return Result{summary, out}, nil
}

// gitStatus returns {"checkout": <repo root>, "uncommitted": [paths]} when the
// workspace lies inside a git checkout and git is available; nil otherwise.
// It only ever runs read-only commands.
func gitStatus(ctx context.Context, root string) map[string]any {
	if _, err := exec.LookPath("git"); err != nil {
		return nil
	}
	top, err := exec.CommandContext(ctx, "git", "-C", root, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return nil
	}
	out, err := exec.CommandContext(ctx, "git", "-C", root, "status", "--porcelain", "--untracked-files=all", "--", ".").Output()
	if err != nil {
		return nil
	}
	files := []string{}
	for _, line := range strings.Split(strings.TrimRight(string(out), "\n"), "\n") {
		if len(line) < 4 {
			continue
		}
		p := strings.TrimSpace(line[3:])
		if i := strings.Index(p, " -> "); i >= 0 {
			p = p[i+4:]
		}
		files = append(files, filepath.ToSlash(p))
	}
	return map[string]any{"checkout": strings.TrimSpace(string(top)), "uncommitted": files}
}
