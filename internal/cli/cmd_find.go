package cli

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/nodelogicau/particulars-cli/internal/query"
	"github.com/nodelogicau/particulars-cli/internal/view"
)

func (a *app) findCmd() *cobra.Command {
	var (
		particular, scope, author string
		includeRetracted          bool
		limit                     int
	)
	cmd := &cobra.Command{
		Use:   "find <query> [--particular <p>] [--limit <n>] [--scope <s>] [--author <a>] [--include-retracted]",
		Short: "Find the claims and syntheses whose content matches a query, compact",
		Long: `Finds the claims and syntheses whose content contains the query or any of
its words, matched as recall --query matches (punctuation and spaces at the
edges trimmed, case folded). Only matching entries are returned, each with
its id, subject and label, the current/unsynthesised/open flags, topics,
timestamp, and a 200-character excerpt of its content: the opening, or the
part around the match when it falls later.

Use it before asserting, to check whether the workspace already holds what
you are about to write: pass the claim's distinctive words, not a question.
Use recall for what is believed about a thing.

Entries come whole-query matches first, then ranked by the query words they
contain, each weighted by how rare it is among the matches (a word every
match contains counts for nothing), then most recent first. --limit keeps
the first N (default 5) and omitted counts the rest. particulars lists the particulars whose
label or alias the query names exactly. A particulars extension, not part
of the DKF tool set.`,
		Args: cobra.ExactArgs(1),
		RunE: a.run(func(cmd *cobra.Command, args []string) error {
			in := view.FindParams{Query: args[0], Particular: particular, Author: author, Scope: scope, IncludeRetracted: includeRetracted}
			if cmd.Flags().Changed("limit") {
				in.Limit = &limit
			}
			if err := in.Check(); err != nil {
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
			r, err := view.Find(g, in)
			if err != nil {
				return err
			}
			res := r.Data.(query.FindResult)
			return a.emit(res, func(w io.Writer) {
				for _, p := range res.Particulars {
					fmt.Fprintf(w, "named: %s  %s [%s]\n", p.Label, p.Particular, p.Resolution)
				}
				if len(res.Entries) == 0 {
					fmt.Fprintln(w, "no matching claims or syntheses")
				}
				printFound(w, res.Entries)
				if res.Omitted > 0 {
					fmt.Fprintf(w, "(+%d more matching; raise --limit)\n", res.Omitted)
				}
			})
		}),
	}
	cmd.Flags().StringVar(&particular, "particular", "", "only entries about this particular's merge class (id, uri, label, or alias)")
	cmd.Flags().IntVar(&limit, "limit", 0, "keep the first N matching entries (default 5)")
	cmd.Flags().StringVar(&scope, "scope", "", "only entries with this scope")
	cmd.Flags().StringVar(&author, "author", "", "only entries asserted by or reported from this particular (id, uri, label, or alias)")
	cmd.Flags().BoolVar(&includeRetracted, "include-retracted", false, "include retracted claims and syntheses")
	return cmd
}

// printFound writes found entries one per line with their flags, then the
// excerpt: the text form find and claim assert --unless-found share.
func printFound(w io.Writer, entries []query.FoundEntry) {
	for _, e := range entries {
		flags := ""
		for _, f := range []struct {
			on   bool
			name string
		}{{e.Current, "current"}, {e.Unsynthesised, "unsynthesised"}, {e.Open, "open"}} {
			if f.on {
				flags += " [" + f.name + "]"
			}
		}
		fmt.Fprintf(w, "%s  %s%s\n  %s\n", e.ID, e.Label, flags, e.Excerpt)
	}
}
