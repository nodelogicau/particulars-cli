package cli

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/nodelogicau/particulars-cli/internal/dkf"
	"github.com/nodelogicau/particulars-cli/internal/query"
	"github.com/nodelogicau/particulars-cli/internal/store"
	"github.com/nodelogicau/particulars-cli/internal/view"
)

func (a *app) recallCmd() *cobra.Command {
	var includeRetracted bool
	var limit, entryLimit int
	var scope, author, queryText string
	var topics []string
	cmd := &cobra.Command{
		Use:   "recall [<particular> | --query <text>] [--author <who>] [--topic <t>]... [--scope <s>] [--include-retracted] [--limit <n> | --entry-limit <n>]",
		Short: "Retrieve claims and syntheses in lineage order",
		Long: `Returns claims and syntheses about a particular (by id, uri, label, or alias)
and/or carrying every given --topic, oldest first so that inputs precede the
syntheses that cite them. The most recent non-retracted synthesis about a
particular is marked current. --limit keeps the most recent N.

--query <text> recalls by free text instead of a particular: it resolves every
particular whose label, alias, or claim/synthesis content contains the query or
any of its words (punctuation and spaces at the edges trimmed, case folded),
then recalls each as above. Results are grouped per particular with how it
was resolved (label, alias, lexical), exact names first, longest first;
content matches are marked. With --query, --limit counts particulars
(default 10).

--entry-limit <n> caps the entries each particular returns, keeping the
current synthesis first, then unsynthesised entries, then (with --query)
matching ones, most recent first, and reports how many it omitted. Use it
for the belief and what disputes it without the whole history. Unlike
--limit on a particular, it never cuts the current synthesis.`,
		Args: cobra.MaximumNArgs(1),
		RunE: a.run(func(cmd *cobra.Command, args []string) error {
			querying := cmd.Flags().Changed("query")
			if querying && len(args) == 1 {
				return usageErr("pass a particular or --query, not both")
			}
			if len(args) == 0 && len(topics) == 0 && author == "" && !querying {
				return usageErr("pass a particular, --query, one or more --topic, --author, or a combination")
			}
			var capN *int
			if cmd.Flags().Changed("entry-limit") {
				capN = &entryLimit
			}
			if err := view.CheckEntryLimit(capN, len(args) == 1, querying, limit); err != nil {
				return err
			}
			ws, err := a.openWorkspace()
			if err != nil {
				return err
			}
			g, err := loadGraph(ws)
			if err != nil {
				return err
			}
			opts := query.RecallOptions{Topics: topics, IncludeRetracted: includeRetracted, Limit: limit, EntryLimit: entryLimit}
			var subjectLabel string
			if len(args) == 1 {
				p, err := resolveSubject(g, args[0])
				if err != nil {
					return err
				}
				opts.Subject = p.ID
				subjectLabel = p.Label
			}
			if scope != "" {
				if !dkf.ValidScope(dkf.Scope(scope)) {
					return usageErr("invalid --scope %q", scope)
				}
				opts.Scope = dkf.Scope(scope)
			}
			if author != "" {
				p, err := resolveSubject(g, author)
				if err != nil {
					return err
				}
				opts.Author = p.ID
			}
			if querying {
				return a.recallByQuery(g, queryText, opts)
			}
			entries := query.Recall(g, opts)
			out := map[string]any{"entries": entries, "count": len(entries)}
			if opts.Author != "" {
				out["author"] = opts.Author
			}
			if opts.Subject != "" {
				out["subject"] = opts.Subject
				if class := g.ClassOf(opts.Subject); len(class) > 1 {
					out["class"] = class
				}
				out["open"] = query.OpenEntries(entries)
			}
			entries = view.CapRecall(out, entries, capN)
			return a.emit(out, func(w io.Writer) {
				if len(entries) == 0 {
					fmt.Fprintln(w, "(nothing recalled)")
					return
				}
				if subjectLabel != "" {
					fmt.Fprintf(w, "%s (%s): %s\n", subjectLabel, opts.Subject, plural(len(entries), "entry"))
				}
				printEntries(w, entries, opts.Subject)
				if o, ok := out["omitted"]; ok && o.(int) > 0 {
					fmt.Fprintf(w, "(+%d entries omitted; raise --entry-limit)\n", o)
				}
			})
		}),
	}
	cmd.Flags().BoolVar(&includeRetracted, "include-retracted", false, "include retracted claims and syntheses")
	cmd.Flags().IntVar(&limit, "limit", 0, "keep only the most recent N entries (with --query: the first N particulars, default 10)")
	cmd.Flags().IntVar(&entryLimit, "entry-limit", 0, "cap the entries each particular returns, keeping current, then unsynthesised, then matched, most recent first; reports omitted")
	cmd.Flags().StringVar(&scope, "scope", "", "only entries with this scope")
	cmd.Flags().StringVar(&author, "author", "", "only entries asserted by or reported from this particular (id, uri, label, or alias)")
	cmd.Flags().StringArrayVar(&topics, "topic", nil, "only entries carrying this topic (repeatable; all must match)")
	cmd.Flags().StringVar(&queryText, "query", "", "recall by free text: particulars whose label, alias, or content matches the query or any of its words")
	return cmd
}

// recallByQuery runs recall by query and emits it grouped per particular.
func (a *app) recallByQuery(g *store.Graph, text string, opts query.RecallOptions) error {
	res, err := query.RecallQuery(g, text, opts)
	if err != nil {
		return err
	}
	return a.emit(res, func(w io.Writer) {
		if len(res.Particulars) == 0 {
			fmt.Fprintln(w, "(nothing recalled)")
			return
		}
		for i, p := range res.Particulars {
			if i > 0 {
				fmt.Fprintln(w)
			}
			fmt.Fprintf(w, "%s (%s) [%s]: %s\n", p.Label, p.Particular, p.Resolution, plural(len(p.Entries), "entry"))
			printEntries(w, p.Entries, p.Particular)
			if p.Omitted != nil && *p.Omitted > 0 {
				fmt.Fprintf(w, "(+%d entries omitted; raise --entry-limit)\n", *p.Omitted)
			}
		}
		if res.Omitted > 0 {
			fmt.Fprintf(w, "(+%d more; raise --limit)\n", res.Omitted)
		}
	})
}

// printEntries renders recalled entries; subject, when set, flags entries
// about another member of its merge class.
func printEntries(w io.Writer, entries []query.Entry, subject string) {
	for _, e := range entries {
		flags := ""
		switch {
		case e.Current && e.Open:
			flags += " [current, held open]"
		case e.Current:
			flags += " [current]"
		case e.Open:
			flags += " [open]"
		}
		if e.Unsynthesised {
			flags += " [unsynthesised]"
		}
		if e.Retracted {
			flags += " [retracted]"
		}
		if e.Matched {
			flags += " [matched]"
		}
		for _, r := range e.Relations {
			flags += " [" + r + "]"
		}
		if subject != "" && e.Subject != subject {
			flags += " [subject " + e.Subject + "]"
		}
		fmt.Fprintf(w, "%s  %-9s %s  conf=%s%s\n    %s\n", e.ID, e.Type, e.Timestamp, fmtConfidence(e.Confidence), flags, oneLine(e.Content, 160))
		if len(e.Basis) > 0 {
			fmt.Fprintf(w, "    basis: %s\n", strings.Join(e.Basis, ", "))
		}
		if e.Type == dkf.TypeSynthesis {
			ids := make([]string, len(e.Inputs))
			for i, in := range e.Inputs {
				ids[i] = fmt.Sprintf("%s(%s)", in.ID, in.Role)
			}
			fmt.Fprintf(w, "    inputs: %s\n    unresolved: %s\n", strings.Join(ids, ", "), oneLine(e.Unresolved, 120))
		}
	}
}

func (a *app) lineageCmd() *cobra.Command {
	var depth int
	cmd := &cobra.Command{
		Use:   "lineage <id> [--depth <n>]",
		Short: "Show the provenance tree of a claim or synthesis",
		Args:  cobra.ExactArgs(1),
		RunE: a.run(func(cmd *cobra.Command, args []string) error {
			if !dkf.IsValidID(args[0]) {
				return usageErr("%q is not a valid id", args[0])
			}
			ws, err := a.openWorkspace()
			if err != nil {
				return err
			}
			g, err := loadGraph(ws)
			if err != nil {
				return err
			}
			tree, err := query.Lineage(g, args[0], depth)
			if err != nil {
				return err
			}
			return a.emit(tree, func(w io.Writer) { printTree(w, tree, "", true) })
		}),
	}
	cmd.Flags().IntVar(&depth, "depth", 0, "maximum levels to expand (0 = unlimited)")
	return cmd
}

func printTree(w io.Writer, n *query.Node, prefix string, root bool) {
	printNode(w, n, prefix, root, false)
}

// printNode renders one node; isBasis labels a basis member, which carries no
// role, so "argued from" and "inferred from" read differently.
func printNode(w io.Writer, n *query.Node, prefix string, root, isBasis bool) {
	label := n.ID
	if isBasis {
		label = n.ID + " (basis)"
	}
	if n.Role != "" {
		label = fmt.Sprintf("%s (%s", n.ID, n.Role)
		if n.Weight != "" && n.Weight != dkf.WeightPrimary {
			label += ", " + string(n.Weight)
		}
		label += ")"
	}
	var marks []string
	if n.Retracted {
		if n.SupersededBy != "" {
			marks = append(marks, "retracted → "+n.SupersededBy)
		} else {
			marks = append(marks, "retracted")
		}
	}
	if n.Missing {
		marks = append(marks, "missing")
	}
	if n.Cycle {
		marks = append(marks, "cycle")
	}
	if n.Repeated {
		marks = append(marks, "shown above")
	}
	if n.Truncated {
		marks = append(marks, "…")
	}
	if len(marks) > 0 {
		label += " [" + strings.Join(marks, ", ") + "]"
	}
	if !n.Missing && !n.Cycle && !n.Repeated {
		label += "  " + oneLine(n.Content, 100)
	}
	fmt.Fprintf(w, "%s%s\n", prefix, label)
	childPrefix := prefix
	if !root {
		childPrefix = prefix
	}
	children := len(n.Inputs) + len(n.Basis)
	for i := 0; i < children; i++ {
		c, isBasis := n.Inputs, false
		j := i
		if i >= len(n.Inputs) {
			c, isBasis, j = n.Basis, true, i-len(n.Inputs)
		}
		connector := "├── "
		next := childPrefix + "│   "
		if i == children-1 {
			connector = "└── "
			next = childPrefix + "    "
		}
		printTreeChild(w, c[j], isBasis, childPrefix+connector, next)
	}
}

func printTreeChild(w io.Writer, n *query.Node, isBasis bool, linePrefix, childPrefix string) {
	var sb strings.Builder
	printNode(&sb, n, "", true, isBasis)
	lines := strings.Split(strings.TrimRight(sb.String(), "\n"), "\n")
	fmt.Fprintf(w, "%s%s\n", linePrefix, lines[0])
	for _, l := range lines[1:] {
		fmt.Fprintf(w, "%s%s\n", childPrefix, l)
	}
}

func (a *app) conflictsCmd() *cobra.Command {
	var failOn bool
	cmd := &cobra.Command{
		Use:   "conflicts [<particular>] [--fail-on-conflicts]",
		Short: "Report unsynthesised claims and stale syntheses (structural, not semantic)",
		Long: `For each particular: current is the most recent non-retracted synthesis;
unsynthesised are non-retracted claims and syntheses not reconciled into it;
stale are syntheses citing a retracted input. The tool does not judge whether
contents contradict — that is the agent's job.`,
		Args: cobra.MaximumNArgs(1),
		RunE: a.run(func(cmd *cobra.Command, args []string) error {
			ws, err := a.openWorkspace()
			if err != nil {
				return err
			}
			g, err := loadGraph(ws)
			if err != nil {
				return err
			}
			subject := ""
			if len(args) == 1 {
				p, err := resolveSubject(g, args[0])
				if err != nil {
					return err
				}
				subject = p.ID
			}
			reports := query.Conflicts(g, subject)
			if err := a.emit(map[string]any{"reports": reports, "count": len(reports)}, func(w io.Writer) {
				if len(reports) == 0 {
					fmt.Fprintln(w, "No conflicts.")
					return
				}
				for _, r := range reports {
					fmt.Fprintf(w, "%s  %s  priority=%d\n", r.Particular, r.Label, r.Priority)
					if len(r.Members) > 1 {
						fmt.Fprintf(w, "  members:       %s\n", strings.Join(r.Members, ", "))
					}
					if r.Current != "" {
						held := ""
						if slices.Contains(r.Open, r.Current) {
							held = " (held open)"
						}
						fmt.Fprintf(w, "  current:       %s%s\n", r.Current, held)
					} else {
						fmt.Fprintf(w, "  current:       (none)\n")
					}
					if len(r.Unsynthesised) > 0 {
						fmt.Fprintf(w, "  unsynthesised: %s\n", strings.Join(r.Unsynthesised, ", "))
					}
					if len(r.Stale) > 0 {
						fmt.Fprintf(w, "  stale:         %s\n", strings.Join(r.Stale, ", "))
					}
					if len(r.Open) > 0 {
						fmt.Fprintf(w, "  open:          %s\n", strings.Join(r.Open, ", "))
					}
				}
			}); err != nil {
				return err
			}
			if failOn && len(reports) > 0 {
				return checkFailedErr("%s reported", plural(len(reports), "conflict"))
			}
			return nil
		}),
	}
	cmd.Flags().BoolVar(&failOn, "fail-on-conflicts", false, "exit 4 if any particular is reported (for CI)")
	return cmd
}

func (a *app) unresolvedCmd() *cobra.Command {
	var includeNone bool
	var scope string
	cmd := &cobra.Command{
		Use:   "unresolved [<particular>] [--include-none] [--scope <s>]",
		Short: "List what each current synthesis admits it could not settle, oldest first",
		Long: `For every particular (or merge class) with a current synthesis, prints that
synthesis's unresolved text — the open questions the current belief admits.
Superseded syntheses are history and are not listed. Entries whose unresolved
is exactly "None identified" are hidden unless --include-none is given. Each
entry carries the number of unsynthesised assertions in the class, so you can
see where an open question may already have new evidence.`,
		Args: cobra.MaximumNArgs(1),
		RunE: a.run(func(cmd *cobra.Command, args []string) error {
			ws, err := a.openWorkspace()
			if err != nil {
				return err
			}
			g, err := loadGraph(ws)
			if err != nil {
				return err
			}
			opts := query.UnresolvedOptions{IncludeNone: includeNone}
			if len(args) == 1 {
				p, err := resolveSubject(g, args[0])
				if err != nil {
					return err
				}
				opts.Subject = p.ID
			}
			if scope != "" {
				if !dkf.ValidScope(dkf.Scope(scope)) {
					return usageErr("invalid --scope %q", scope)
				}
				opts.Scope = dkf.Scope(scope)
			}
			entries := query.Unresolved(g, opts)
			return a.emit(map[string]any{"entries": entries, "count": len(entries)}, func(w io.Writer) {
				if len(entries) == 0 {
					fmt.Fprintln(w, "Nothing unresolved.")
					return
				}
				for _, e := range entries {
					fmt.Fprintf(w, "%s  %s  %s\n", e.Particular, e.Label, e.Timestamp.UTC().Format("2006-01-02"))
					fmt.Fprintf(w, "  synthesis:     %s\n", e.Synthesis)
					fmt.Fprintf(w, "  unresolved:    %s\n", e.Unresolved)
					if len(e.Members) > 1 {
						fmt.Fprintf(w, "  members:       %s\n", strings.Join(e.Members, ", "))
					}
					if e.Unsynthesised > 0 {
						fmt.Fprintf(w, "  unsynthesised: %d\n", e.Unsynthesised)
					}
				}
			})
		}),
	}
	cmd.Flags().BoolVar(&includeNone, "include-none", false, `include entries whose unresolved is "None identified"`)
	cmd.Flags().StringVar(&scope, "scope", "", "only entries whose current synthesis has this effective scope")
	return cmd
}

func (a *app) openCmd() *cobra.Command {
	var scope string
	cmd := &cobra.Command{
		Use:   "open [<particular>] [--scope <s>]",
		Short: "List the tensions held open, longest held first",
		Long: `Lists every held-open synthesis: a positions synthesis with concludes: false
in the lineage of its particular's current synthesis, not yet settled by a
synthesis that carries concludes and cites it directly. These are the
tensions a person has chosen to keep open. Each entry names its inputs (the
positions held) and its unresolved text; [current] marks a tension that is
its particular's current synthesis rather than one carried forward.`,
		Args: cobra.MaximumNArgs(1),
		RunE: a.run(func(cmd *cobra.Command, args []string) error {
			ws, err := a.openWorkspace()
			if err != nil {
				return err
			}
			g, err := loadGraph(ws)
			if err != nil {
				return err
			}
			opts := query.OpenListOptions{}
			if len(args) == 1 {
				p, err := resolveSubject(g, args[0])
				if err != nil {
					return err
				}
				opts.Subject = p.ID
			}
			if scope != "" {
				if !dkf.ValidScope(dkf.Scope(scope)) {
					return usageErr("invalid --scope %q", scope)
				}
				opts.Scope = dkf.Scope(scope)
			}
			entries := query.OpenList(g, opts)
			return a.emit(map[string]any{"entries": entries, "count": len(entries)}, func(w io.Writer) {
				if len(entries) == 0 {
					fmt.Fprintln(w, "no open syntheses")
					return
				}
				for _, e := range entries {
					mark := ""
					if e.Current {
						mark = "  [current]"
					}
					fmt.Fprintf(w, "%s  %s  %s%s\n", e.Label, e.Synthesis, e.Timestamp.UTC().Format("2006-01-02"), mark)
					fmt.Fprintf(w, "  inputs:     %s\n", strings.Join(e.Inputs, ", "))
					fmt.Fprintf(w, "  unresolved: %s\n", e.Unresolved)
				}
			})
		}),
	}
	cmd.Flags().StringVar(&scope, "scope", "", "only entries whose open synthesis has this effective scope")
	return cmd
}
