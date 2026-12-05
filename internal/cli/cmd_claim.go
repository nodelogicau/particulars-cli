package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/nodelogicau/particulars-cli/internal/dkf"
	"github.com/nodelogicau/particulars-cli/internal/query"
)

func (a *app) claimCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "claim",
		Short: "Assert and retract claims",
	}
	cmd.AddCommand(a.claimAssertCmd(), a.buildRetractCmd(true))
	return cmd
}

func (a *app) claimAssertCmd() *cobra.Command {
	var subject, content, contentFile, evidential, scope, confidence, timestamp, unlessFound string
	var topics, basis []string
	var prov provenanceFlags
	cmd := &cobra.Command{
		Use:   "assert --subject <particular> (--content <text> | --content-file <path|->) [flags]",
		Short: "Record a new claim about a particular",
		Long: `Records one falsifiable statement about a particular.

--unless-found "<words>" checks and asserts in one step: when an unretracted
entry on the subject, or on a particular merged with it, already contains
every one of the words (any author, any scope), nothing is written and the
command exits 0 with {"asserted": false, "found": {...}}, the found entries
compact and in find order, at most 5. Otherwise the claim is written and the
output carries "asserted": true. Pass the claim's distinctive words; to
write despite a match, assert without the flag. A particulars extension:
claim_assert_new over MCP.`,
		Args: cobra.NoArgs,
		RunE: a.run(func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(subject) == "" {
				return usageErr("--subject is required")
			}
			checking := cmd.Flags().Changed("unless-found")
			if checking && strings.TrimSpace(unlessFound) == "" {
				return usageErr("--unless-found needs the claim's distinctive words")
			}
			text, err := a.readContent(content, contentFile)
			if err != nil {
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
			p, err := resolveSubject(g, subject)
			if err != nil {
				return err
			}
			sc, err := resolveScope(ws, scope)
			if err != nil {
				return err
			}
			conf, err := parseConfidence(confidence)
			if err != nil {
				return err
			}
			ts, err := parseTimestamp(timestamp)
			if err != nil {
				return err
			}
			src, err := a.resolveSource(ws, g, prov)
			if err != nil {
				return err
			}
			if err := requireProvenance(src, false); err != nil {
				return err
			}
			if !dkf.ValidEvidential(dkf.Evidential(evidential)) {
				if evidential == "" {
					return usageErr("--evidential is required and has no default: observed (someone or something looked), inferred (reasoning from other claims), or held (nothing external backs it; it is a position)")
				}
				return usageErr("invalid --evidential %q: must be observed, inferred, or held", evidential)
			}
			if dkf.Evidential(evidential) == dkf.EvidentialHeld && conf != nil {
				return usageErr("a held claim carries no confidence: a position is not mistaken in the way a probability describes — put how strongly it is held in --content")
			}
			basisWarnings, err := query.CheckBasis(g, dkf.Evidential(evidential), "--basis", basis)
			if err != nil {
				return err
			}
			a.warnings = append(a.warnings, basisWarnings...)
			doc, err := a.resolveDocument(ws, g, prov)
			if err != nil {
				return err
			}
			src.Document = doc
			for i, t := range topics {
				topics[i] = strings.TrimSpace(t)
				if topics[i] == "" {
					return usageErr("--topic values must be non-empty")
				}
			}
			c := &dkf.Claim{
				ID: dkf.NewID(dkf.TypeClaim), Subject: p.ID, Content: text, Source: src,
				Context: dkf.Context{Scope: sc, Topics: topics}, Timestamp: ts,
				Evidential: dkf.Evidential(evidential), Basis: basis, Confidence: conf,
			}
			// Every input check has run: only now is anything looked up, so
			// a bad input fails the same way whether or not it is recorded.
			if checking {
				if found := query.FindRecorded(g, p.ID, unlessFound); found.Count > 0 {
					a.warnings = nil
					return a.emit(map[string]any{"asserted": false, "found": found}, func(w io.Writer) {
						n := found.Count + found.Omitted
						verb := "contain"
						if n == 1 {
							verb = "contains"
						}
						fmt.Fprintf(w, "Not asserted: %s about %s already %s every word of %q\n", plural(n, "entry"), p.Label, verb, unlessFound)
						printFound(w, found.Entries)
						if found.Omitted > 0 {
							fmt.Fprintf(w, "(+%d more)\n", found.Omitted)
						}
					})
				}
			}
			if err := ws.Create(c); err != nil {
				return err
			}
			if err := ws.UpsertIndex(c); err != nil {
				return err
			}
			// Evaluated at creation as well as during validate, as for a
			// synthesis: reported, never blocking.
			if len(basis) > 0 {
				if g2, err := loadGraph(ws); err == nil {
					if msg := query.ScopeWiderThanInputs(g2, c); msg != "" {
						a.warnings = append(a.warnings, msg)
					}
				}
			}
			path, _ := ws.Path(c.ID)
			out := map[string]any{"claim": c, "path": ws.Rel(path)}
			if checking {
				out["asserted"] = true
			}
			return a.emit(out, func(w io.Writer) {
				fmt.Fprintf(w, "Asserted %s about %s (%s)\n  %s\n", c.ID, p.Label, p.ID, ws.Rel(path))
			})
		}),
	}
	cmd.Flags().StringVar(&subject, "subject", "", "particular id, uri, label, or alias (required)")
	cmd.Flags().StringVar(&content, "content", "", "claim text")
	cmd.Flags().StringVar(&contentFile, "content-file", "", "read claim text from a file, or '-' for piped stdin")
	cmd.Flags().StringVar(&prov.author, "author", "", "source.author: a particular id, uri, or name (default: $DKF_AUTHOR, then dkf.yaml)")
	cmd.Flags().StringVar(&prov.harness, "harness", "", "source.harness (default: $DKF_HARNESS, then dkf.yaml)")
	cmd.Flags().StringVar(&prov.model, "model", "", "source.model (default: $DKF_MODEL, then dkf.yaml)")
	cmd.Flags().StringVar(&evidential, "evidential", "", "what backs the claim (required): observed|inferred|held")
	cmd.Flags().StringArrayVar(&basis, "basis", nil, "id of a claim or synthesis an inferred claim was inferred from (repeatable; inferred only; ids, never labels)")
	cmd.Flags().StringVar(&prov.document, "document", "", "source.document: URI or workspace-relative path of the evidence")
	cmd.Flags().StringVar(&prov.documentAuthor, "document-author", "", "who produced what was read (id, uri, or name of a particular) — for testimony: who told you")
	cmd.Flags().StringVar(&prov.documentHash, "document-hash", "", "sha256:<64 lowercase hex> of the document as you read it (CRLF normalised to LF)")
	cmd.Flags().BoolVar(&prov.hashDocument, "hash-document", false, "compute --document-hash from the local file the document resolves to")
	cmd.Flags().StringVar(&prov.quote, "quote", "", "the sentence in the document that supports this claim, verbatim")
	cmd.Flags().StringVar(&prov.quoteFile, "quote-file", "", "read the quote from a file, or - for stdin")
	cmd.Flags().StringVar(&scope, "scope", "", "personal|organisation|public (default: dkf.yaml defaults.scope)")
	cmd.Flags().StringArrayVar(&topics, "topic", nil, "topic tag (repeatable)")
	cmd.Flags().StringVar(&confidence, "confidence", "", "confidence in [0, 1]")
	cmd.Flags().StringVar(&timestamp, "timestamp", "", "assertion time, RFC 3339 (default: now)")
	cmd.Flags().StringVar(&unlessFound, "unless-found", "", "the claim's distinctive words: write nothing, and list what is recorded, if an unretracted entry on the subject (or a particular merged with it) contains every one (a particulars extension; claim_assert_new over MCP)")
	return cmd
}
