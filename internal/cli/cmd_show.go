package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/nodelogicau/particulars-cli/internal/dkf"
	"github.com/nodelogicau/particulars-cli/internal/query"
	"github.com/nodelogicau/particulars-cli/internal/view"
)

func (a *app) showCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <id>",
		Short: "Show one claim or synthesis whole, with its retraction",
		Long: `Shows the claim or synthesis with this id: its content whole, its source, and
the other fields a recall entry has. A retracted object is shown like any
other, with its retraction: when, why and by whom it was withdrawn, and the
kind and what superseded it when those were recorded.

It doesn't report whether the object is current, unsynthesised or open: those
depend on the particular's other claims, and recall answers them. For a
particular, use particular resolve. A particulars extension, not part of the
DKF tool set.`,
		Args: cobra.ExactArgs(1),
		RunE: a.run(func(cmd *cobra.Command, args []string) error {
			if err := view.CheckShowID(args[0]); err != nil {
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
			r, err := view.Show(g, args[0])
			if err != nil {
				return err
			}
			s := r.Data.(query.Shown)
			return a.emit(s, func(w io.Writer) { printShown(w, s) })
		}),
	}
}

// printShown writes the object's fields and then its content whole. A
// retraction comes first, so nobody reads a withdrawn claim as a live one.
func printShown(w io.Writer, s query.Shown) {
	field := func(name, value string) {
		if value != "" {
			fmt.Fprintf(w, "%-12s %s\n", name+":", value)
		}
	}
	fmt.Fprintf(w, "%s  %s\n", s.ID, s.Type)
	if r := s.Retraction; r != nil {
		fmt.Fprintf(w, "\nRETRACTED %s\n", r.Timestamp)
		field("reason", r.Reason)
		field("kind", string(r.Kind))
		field("superseded", r.SupersededBy)
		printSource(field, r.Source)
		fmt.Fprintln(w)
	}
	field("subject", s.Subject)
	field("timestamp", s.Timestamp)
	printSource(field, s.Source)
	field("evidential", string(s.Evidential))
	if s.Confidence != nil {
		field("confidence", fmtConfidence(s.Confidence))
	}
	field("scope", string(s.Scope))
	field("topics", strings.Join(s.Topics, ", "))
	field("basis", strings.Join(s.Basis, ", "))
	for _, in := range s.Inputs {
		role := string(in.Role)
		if in.Weight != "" && in.Weight != dkf.WeightPrimary {
			role += ", " + string(in.Weight)
		}
		field("input", fmt.Sprintf("%s (%s)", in.ID, role))
	}
	field("method", s.Method)
	if s.Concludes != nil {
		field("concludes", fmt.Sprint(*s.Concludes))
	}
	field("unresolved", s.Unresolved)
	fmt.Fprintf(w, "\n%s\n", strings.TrimRight(s.Content, "\n"))
}

func printSource(field func(name, value string), src dkf.Source) {
	field("author", src.Author)
	field("harness", src.Harness)
	field("model", src.Model)
	field("document", src.Document.Ref)
	field("doc author", src.Document.Author)
	field("doc hash", src.Document.Hash)
	field("quote", src.Document.Quote)
}
