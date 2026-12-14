package mcp

import (
	"cmp"
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nodelogicau/particulars-cli/internal/apperr"
	"github.com/nodelogicau/particulars-cli/internal/dkf"
	"github.com/nodelogicau/particulars-cli/internal/query"
	"github.com/nodelogicau/particulars-cli/internal/store"
	"github.com/nodelogicau/particulars-cli/internal/view"
)

func (s *Server) registerTools() {
	sdk.AddTool(s.srv, &sdk.Tool{Name: "particular_define", Annotations: idempotent,
		Description: "Create or update a particular (a specific, identifiable thing claims are about). A particular is a thing in the world — a person, project, place, system — never the document or feed being read; what you read belongs in claim_assert's source.document. Idempotent on URI: without uri one is minted from the label (<base-uri><slug> or urn:dkf:<workspace-id>:<slug>), and resolves to an existing particular only when the label matches its label or an alias (ignoring case); labels that only slug alike (C, C#, C++; Café, Cafe) are refused with a conflict naming the existing particular, so pass uri for a different thing or use the named id for the same one. Without uri define never relabels; rename by passing the particular's uri. Symbols and labels wholly in a non-Latin script (#, 東京) need uri. Prefer an existing global URI (Wikidata, an ORCID, a person's or project's GitHub page) when the thing has one."},
		s.particularDefine)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "particular_resolve", Annotations: readOnly,
		Description: "Find a particular by id, URI, label, or alias (label/alias case-insensitive). Returns particular: null when nothing matches. Call this before defining or asserting to avoid duplicates."},
		s.particularResolve)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "particular_merge", InputSchema: withSource[mergeIn](), Annotations: additive,
		Description: "Declare that two URIs denote the same particular. Writes a merge record; nothing is rewritten. Merged particulars form one class for knowledge_recall and conflict_detect. Undo with claim_retract on the merge id."},
		s.particularMerge)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "claim_assert", InputSchema: withSource[assertIn](), Annotations: additive,
		Description: "Record one falsifiable statement about a particular, with evidence in source.document and calibrated confidence. The statement is about the thing in the world; what you read goes in source.document (who produced it in document.author) — content that names an article or URL is a citation, not a claim. Check first so you extend or reconcile rather than duplicate: claim_assert_new does the check and the write in one call; use claim_assert after claim_find, or to write despite a match. An inferred claim names what it was inferred from in basis — a rule of thumb lists its instances. Claims are immutable; correct them with claim_retract + a new claim, or a synthesis."},
		s.claimAssert)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "claim_retract", InputSchema: withSource[retractIn](), Annotations: additive,
		Description: "Append a retracted block (reason, source, optional superseded_by) to a claim, synthesis, merge, or promotion record. Retracting a promotion returns the objects it covered to the scope they would have had without it. Never deletes; provenance is preserved. Syntheses that cite a retracted input become stale until re-synthesised."},
		s.claimRetract)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "synthesis_create", InputSchema: withSource[synthesisIn](), Annotations: additive,
		Description: "Record a synthesis you have already reasoned: inputs with roles (thesis = the belief challenged, antithesis = the challenger; weight primary|qualifying), content carrying the reasoning, and the mandatory unresolved — state what remains open, or exactly 'None identified'. A synthesis is itself a claim and becomes the current belief for its particular."},
		s.synthesisCreate)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "knowledge_recall", Annotations: readOnly,
		Description: "Retrieve claims and syntheses about a particular (by id, URI, label, or alias) and/or carrying every given topic, in lineage order (inputs before the syntheses citing them). Marks the current synthesis and each unsynthesised entry. Operates across merged particulars. With query (free text) instead of particular_id, resolves every particular whose label, alias, or content matches the query or any of its words, and returns each one's recall grouped by particular with its resolution (label, alias, lexical), exact names first and matching entries marked. Pass entry_limit (5 is a good default) to get the current belief and what disputes it without the whole history: it keeps current, then unsynthesised, then matched entries, most recent first, and omitted counts the rest; recall again without it, or use lineage_trace, when you need the history. To check whether something is already recorded before asserting, use claim_find: it returns only the matching entries, compactly."},
		s.knowledgeRecall)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "conflict_detect", Annotations: readOnly,
		Description: "Structural conflict sets for a particular (or a given set of claim ids): current synthesis, unsynthesised assertions not reconciled into it, stale syntheses citing a retracted input, and a priority. The tool does not judge contradiction — you do."},
		s.conflictDetect)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "lineage_trace", Annotations: readOnly,
		Description: "Provenance tree of a claim or synthesis: inputs with roles, recursively, including retracted ancestors and their superseded_by successors."},
		s.lineageTrace)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "knowledge_publish", InputSchema: withSource[publishIn](), Annotations: additive,
		Description: "Share claims and syntheses more widely by writing a promotion record. Claims are immutable, so scope is never rewritten: effective scope is the asserted scope widened by the promotions covering an object. Promotion may only widen — reduce exposure by retracting the promotion, not by promoting downwards — and never cascades, so promote a synthesis's inputs too when the chain should be traversable. Names objects by id only. Explicit and deliberate; not a default."},
		s.knowledgePublish)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "topics_list", Annotations: readOnly,
		Description: "(particulars extension, not part of the DKF tool set) List topic tags in use with counts, so you reuse existing tags rather than inventing near-duplicates."},
		s.topicsList)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "unresolved_list", Annotations: readOnly,
		Description: "(particulars extension, not part of the DKF tool set) What each current synthesis admits it could not settle, oldest first — the open questions of the current belief, with the number of unsynthesised assertions in each class so you can see where a question may already have new evidence. Entries saying \"None identified\" are hidden unless include_none."},
		s.unresolvedList)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "claim_find", Annotations: readOnly,
		Description: "(particulars extension, not part of the DKF tool set) The check to run before asserting: have I already recorded this? Returns only the claims and syntheses whose content contains the query or any of its words (matched as knowledge_recall's query matches), compact — id, subject and label, current/unsynthesised/open flags, topics, timestamp, and a 200-character excerpt centred on the match, without source, basis, inputs, or unresolved. Whole-query matches first, then entries containing the query's rarer words (words that most matches contain count for little), then most recent; limit (default 5) keeps the first N and omitted counts the rest. particulars lists the particulars the query names exactly. Pass the distinctive words of what you are about to write, not a question. Use knowledge_recall for what is believed about a thing. To check and assert in one call, use claim_assert_new."},
		s.claimFind)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "claim_show", Annotations: readOnly,
		Description: "(particulars extension, not part of the DKF tool set) One claim or synthesis whole, by id: full content, source, scope, topics, and basis or inputs. A retracted one also carries retraction: why it was withdrawn (reason, and kind when declared), when, by whom, and superseded_by. Use it to read an entry claim_find excerpted. It does not say whether the claim is current or unsynthesised; knowledge_recall does."},
		s.claimShow)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "claim_assert_new", InputSchema: withSource[assertNewIn](), Annotations: additive,
		Description: "(particulars extension, not part of the DKF tool set) claim_assert in one call with its check: asserts the claim unless an unretracted entry on the same particular (or one merged with it), by any author, already contains every word of unless_found. Then nothing is written, and the result is asserted: false with found: those entries, compact as claim_find returns them, at most 5 — not an error. Otherwise the claim is written exactly as claim_assert writes it, and the result is claim_assert's with asserted: true. Pass in unless_found the two or three distinctive words of the claim. When something is found, read it: skip, reconcile with a synthesis, or, if it is not the same fact, write anyway with claim_assert. Takes every claim_assert input."},
		s.claimAssertNew)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "open_list", Annotations: readOnly,
		Description: "(particulars extension, not part of the DKF tool set) The tensions held open, longest held first: every positions synthesis with concludes: false in the lineage of its particular's current synthesis that no concluding synthesis has settled. Each entry names its inputs (the positions held), its unresolved text, and whether it is the particular's current synthesis. Use it to revisit held tensions; settling one is a judgement for the person, not a default."},
		s.openList)
	sdk.AddTool(s.srv, &sdk.Tool{Name: "workspace_status", Annotations: readOnly,
		Description: "(particulars extension, not part of the DKF tool set) The bound workspace: root, id, base-uri, object counts, validate summary, open conflicts, and — when inside a git checkout — workspace files not yet committed. Compact by default: conflicts as totals plus the 10 highest-priority particulars with counts (omitted counts the rest), uncommitted as a count. Pass detail: true for every conflict report's ids and the uncommitted paths; prefer conflict_detect on one particular. Read-only; never runs a git command that writes."},
		s.workspaceStatus)
}

// --- helpers --------------------------------------------------------------

func (s *Server) load() (*store.Graph, error) { return view.Load(s.ws) }

func resolveOne(g *store.Graph, q string) (*dkf.Particular, error) { return view.ResolveOne(g, q) }

func (s *Server) scope(in string) (dkf.Scope, error) {
	sc := dkf.Scope(in)
	if sc == "" {
		sc = s.ws.Config.Defaults.Scope
	}
	if sc == "" {
		sc = dkf.ScopePersonal
	}
	if !dkf.ValidScope(sc) {
		return "", apperr.Usage("invalid scope %q: must be personal, organisation, or public", sc)
	}
	return sc, nil
}

func parseTS(in string) (time.Time, error) {
	if in == "" {
		return time.Now().UTC().Truncate(time.Second), nil
	}
	t, err := dkf.ParseTime(in)
	if err != nil {
		return time.Time{}, apperr.Usage("%v", err)
	}
	return t, nil
}

func confidence(f *float64) (*float64, error) {
	if f != nil && (*f < 0 || *f > 1) {
		return nil, apperr.Usage("confidence must be in [0, 1], got %v", *f)
	}
	return f, nil
}

func (s *Server) rel(id string) string {
	p, _ := s.ws.Path(id)
	return s.ws.Rel(p)
}

// --- particulars --------------------------------------------------------

type defineIn struct {
	URI     string   `json:"uri,omitempty" jsonschema:"canonical URI; minted from the label when omitted"`
	Label   string   `json:"label" jsonschema:"human-readable label (required)"`
	Aliases []string `json:"aliases,omitempty" jsonschema:"alternative names"`
}

func (s *Server) particularDefine(ctx context.Context, req *sdk.CallToolRequest, in defineIn) (*sdk.CallToolResult, any, error) {
	label := strings.TrimSpace(in.Label)
	if label == "" {
		return errResult(apperr.Usage("label is required")), nil, nil
	}
	uri := strings.TrimSpace(in.URI)
	define := s.ws.UpsertParticular
	if uri == "" {
		slug := dkf.Slugify(label)
		if slug == "" {
			return errResult(apperr.Usage("label %q yields no slug (symbols, or a script the slug drops); an explicit uri is required", label)), nil, nil
		}
		uri = dkf.MintURI(s.ws.Config.Workspace.BaseURI, s.ws.Config.Workspace.ID, slug)
		define = s.ws.DefineMinted
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p, created, err := define(uri, label, in.Aliases)
	if err != nil {
		return errResult(apperr.DefineRefusal(err, "uri")), nil, nil
	}
	verb := "Updated"
	if created {
		verb = "Created"
	}
	return okResult(fmt.Sprintf("%s %s (%s) %s", verb, p.ID, p.Label, p.URI)), map[string]any{"particular": p, "created": created}, nil
}

type resolveIn struct {
	Query string `json:"query" jsonschema:"id, URI, label, or alias"`
}

func (s *Server) particularResolve(ctx context.Context, req *sdk.CallToolRequest, in resolveIn) (*sdk.CallToolResult, any, error) {
	return s.withGraph(func(g *store.Graph) (view.Result, error) { return view.Resolve(g, in.Query) })
}

type mergeIn struct {
	URIA   string    `json:"uri_a" jsonschema:"a particular (id, URI, label, or alias) or a bare URI with no local particular"`
	URIB   string    `json:"uri_b" jsonschema:"the other side, same forms"`
	Reason string    `json:"reason,omitempty" jsonschema:"why the two are the same thing"`
	Source *sourceIn `json:"source,omitempty"`
}

func (s *Server) particularMerge(ctx context.Context, req *sdk.CallToolRequest, in mergeIn) (*sdk.CallToolResult, any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	g, err := s.load()
	if err != nil {
		return errResult(err), nil, nil
	}
	side := func(arg string) (uri, id string, err error) {
		matches := query.Resolve(g, arg)
		switch len(matches) {
		case 1:
			return matches[0].URI, matches[0].ID, nil
		case 0:
			if u, perr := url.Parse(strings.TrimSpace(arg)); perr == nil && u.Scheme != "" && !strings.ContainsAny(arg, " \t") {
				return strings.TrimSpace(arg), "", nil
			}
			return "", "", apperr.NotFound("%q matches no particular and is not a URI", arg)
		}
		_, e := resolveOne(g, arg)
		return "", "", e
	}
	ua, ida, err := side(in.URIA)
	if err != nil {
		return errResult(err), nil, nil
	}
	ub, idb, err := side(in.URIB)
	if err != nil {
		return errResult(err), nil, nil
	}
	if ua == ub {
		return errResult(apperr.Usage("both arguments resolve to %s; nothing to merge", ua)), nil, nil
	}
	if m := g.MergeBetween(ua, ub); m != nil {
		return errResult(apperr.Usage("%s and %s are already joined by %s", ua, ub, m.ID)), nil, nil
	}
	src, err := s.source(g, req, in.Source, false)
	if err != nil {
		return errResult(err), nil, nil
	}
	m, err := s.ws.CreateMerge(ua, ub, in.Reason, src, time.Now().UTC().Truncate(time.Second))
	if err != nil {
		return errResult(err), nil, nil
	}
	sides := []map[string]any{{"uri": ua, "particular": ida}, {"uri": ub, "particular": idb}}
	return okResult("Merged " + m.ID + ": " + ua + " = " + ub), map[string]any{"merge": m, "sides": sides, "path": s.rel(m.ID)}, nil
}

// --- promotion ---------------------------------------------------------------

type publishIn struct {
	ClaimIDs []string  `json:"claim_ids" jsonschema:"ids of the claims and syntheses to share more widely; ids only, never labels"`
	Scope    string    `json:"scope" jsonschema:"the scope to widen to: personal, organisation, or public"`
	Reason   string    `json:"reason,omitempty" jsonschema:"why these may be shared more widely"`
	Source   *sourceIn `json:"source,omitempty"`
}

func (s *Server) knowledgePublish(ctx context.Context, req *sdk.CallToolRequest, in publishIn) (*sdk.CallToolResult, any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(in.ClaimIDs) == 0 {
		return errResult(apperr.Usage("claim_ids: name at least one claim or synthesis to promote")), nil, nil
	}
	if !dkf.ValidScope(dkf.Scope(in.Scope)) {
		return errResult(apperr.Usage("invalid scope %q: must be personal, organisation, or public", in.Scope)), nil, nil
	}
	for _, id := range in.ClaimIDs {
		if !dkf.IsAssertionID(id) {
			return errResult(apperr.Usage("%q is not a claim or synthesis id; promotion names objects by id, never by label", id)), nil, nil
		}
	}
	gAuth, err := s.ws.Load()
	if err != nil {
		return errResult(err), nil, nil
	}
	src, err := s.source(gAuth, req, in.Source, false)
	if err != nil {
		return errResult(err), nil, nil
	}
	pr, err := s.ws.CreatePromotion(in.ClaimIDs, dkf.Scope(in.Scope), in.Reason, src, time.Now().UTC().Truncate(time.Second))
	if err != nil {
		return errResult(err), nil, nil
	}
	g, err := s.load()
	if err != nil {
		return errResult(err), nil, nil
	}
	warnings := query.ScopeFindingsForPromotion(g, pr)
	warnings = append(warnings, query.QuoteDisclosuresForPromotion(g, pr)...)
	out := map[string]any{"promotion": pr, "path": s.rel(pr.ID)}
	if len(warnings) > 0 {
		out["warnings"] = warnings
	}
	return okResult(fmt.Sprintf("Promoted %d object(s) to %s", len(pr.Claims), pr.Scope)), out, nil
}

// --- claims -----------------------------------------------------------------

type assertIn struct {
	ParticularID string     `json:"particular_id" jsonschema:"the subject: id, URI, label, or alias of the thing in the world the fact is about — never the document or feed it was read in"`
	Content      string     `json:"content" jsonschema:"one falsifiable statement about the world, not about a document; if it would name an article or URL, put that in source.document and state the fact instead"`
	Evidential   string     `json:"evidential" jsonschema:"what backs the claim (required, no default): observed = someone or something looked; inferred = reasoning from other claims; held = nothing external backs it, it is a position"`
	Basis        []string   `json:"basis,omitempty" jsonschema:"for an inferred claim only: ids of the claims and syntheses it was inferred from (recall them first). Its evidence, not synthesis inputs: the claim goes stale when one is retracted. A rule of thumb lists its instances. Ids, never labels"`
	Source       *sourceIn  `json:"source,omitempty"`
	Context      *contextIn `json:"context,omitempty"`
	Confidence   *float64   `json:"confidence,omitempty" jsonschema:"0..1; 0.9+ seen directly, 0.6-0.8 inferred"`
	Timestamp    string     `json:"timestamp,omitempty" jsonschema:"RFC 3339 assertion time; backdate when recording a dated document"`
	// flatIn carries the CLI's flags spelled as top-level arguments (scope,
	// topics, document, quote, …); foldContext and foldSource move them into
	// context and source.
	flatIn
}

// flatIn is the top-level shorthand claim_assert and synthesis_create share:
// the CLI's flags spelled as arguments, the shape a model sends when it
// copies the command line. Embedding keeps the wire shape and the schema
// flat, and one fold for both tools keeps them from drifting apart.
type flatIn struct {
	Scope                string     `json:"scope,omitempty" jsonschema:"shorthand for context.scope"`
	Topics               []string   `json:"topics,omitempty" jsonschema:"shorthand for context.topics; both are written, without duplicates"`
	Document             documentIn `json:"document,omitempty" jsonschema:"shorthand for source.document"`
	Quote                string     `json:"quote,omitempty" jsonschema:"shorthand for source.document's quote; needs a document"`
	Hash                 string     `json:"hash,omitempty" jsonschema:"shorthand for source.document's hash; needs a document"`
	DocumentAuthor       string     `json:"document_author,omitempty" jsonschema:"shorthand for source.document's author; needs a document"`
	DocumentAuthorHyphen string     `json:"document-author,omitempty" jsonschema:"the same as document_author"`
	Harness              string     `json:"harness,omitempty" jsonschema:"shorthand for source.harness (defaults to the connected client)"`
	Model                string     `json:"model,omitempty" jsonschema:"shorthand for source.model"`
}

// foldContext applies scope and topics to the nested context: context.scope
// wins, as one scope must, while topics are a set, so the two lists join.
func (f flatIn) foldContext(ctx *contextIn) (string, []string) {
	scope := f.Scope
	var topics []string
	if ctx != nil {
		if ctx.Scope != "" {
			scope = ctx.Scope
		}
		topics = slices.Clone(ctx.Topics)
	}
	for _, t := range f.Topics {
		if !slices.Contains(topics, t) {
			topics = append(topics, t)
		}
	}
	return scope, topics
}

// foldSource moves the top-level source fields into the nested source, so
// they meet the same checks as the nested form. A field given both ways is
// accepted when the values are equal and refused when they differ, as within
// source itself; two documents merge field by field, since a string document
// is only a mapping holding its ref.
func (f flatIn) foldSource(in *sourceIn) (*sourceIn, error) {
	if f.Document == nil && f.Quote == "" && f.Hash == "" && f.DocumentAuthor == "" && f.DocumentAuthorHyphen == "" && f.Harness == "" && f.Model == "" {
		return in, nil
	}
	src := sourceIn{}
	if in != nil {
		src = *in
	}
	if f.Document != nil {
		doc, err := mergeDocuments(f.Document, src.Document)
		if err != nil {
			return nil, err
		}
		src.Document = doc
	}
	for _, fl := range []struct {
		name, top string
		into      *string
	}{
		{"quote", f.Quote, &src.Quote},
		{"hash", f.Hash, &src.Hash},
		{"document_author", f.DocumentAuthor, &src.DocumentAuthor},
		{"document-author", f.DocumentAuthorHyphen, &src.DocumentAuthorHyphen},
		{"harness", f.Harness, &src.Harness},
		{"model", f.Model, &src.Model},
	} {
		if fl.top == "" {
			continue
		}
		if *fl.into != "" && *fl.into != fl.top {
			return nil, apperr.Usage("pass %s once: at the top level or in source, not both", fl.name)
		}
		*fl.into = fl.top
	}
	return &src, nil
}

// mergeDocuments combines a top-level document with source.document. Each is
// read as a document first, so "x" and {ref: "x", quote: …} agree; a field
// set on one side is kept, and one set differently on both is refused.
func mergeDocuments(top, nested documentIn) (documentIn, error) {
	if nested == nil {
		return top, nil
	}
	a, err := documentFrom(top)
	if err != nil {
		return nil, err
	}
	b, err := documentFrom(nested)
	if err != nil {
		return nil, err
	}
	merged := map[string]any{}
	for _, f := range []struct{ name, a, b string }{
		{"ref", a.Ref, b.Ref}, {"author", a.Author, b.Author}, {"hash", a.Hash, b.Hash}, {"quote", a.Quote, b.Quote},
	} {
		if f.a != "" && f.b != "" && f.a != f.b {
			return nil, apperr.Usage("pass document.%s once: at the top level and in source they differ", f.name)
		}
		if v := cmp.Or(f.a, f.b); v != "" {
			merged[f.name] = v
		}
	}
	return merged, nil
}

// assertNewIn is claim_assert's input plus the words that, all present in
// an entry on the subject, mean the claim is already recorded.
type assertNewIn struct {
	assertIn
	UnlessFound string `json:"unless_found" jsonschema:"the claim's distinctive words (required): when an entry on the subject already contains every one, nothing is written"`
}

func (s *Server) claimAssert(ctx context.Context, req *sdk.CallToolRequest, in assertIn) (*sdk.CallToolResult, any, error) {
	return s.assert(req, in, nil)
}

func (s *Server) claimAssertNew(ctx context.Context, req *sdk.CallToolRequest, in assertNewIn) (*sdk.CallToolResult, any, error) {
	if strings.TrimSpace(in.UnlessFound) == "" {
		return errResult(apperr.Usage("unless_found needs the claim's distinctive words")), nil, nil
	}
	return s.assert(req, in.assertIn, &in.UnlessFound)
}

// assert writes a claim; with unlessFound it first looks, under the same
// lock, for an entry that already says it, and writes nothing if one does.
func (s *Server) assert(req *sdk.CallToolRequest, in assertIn, unlessFound *string) (*sdk.CallToolResult, any, error) {
	if !dkf.ValidEvidential(dkf.Evidential(in.Evidential)) {
		if in.Evidential == "" {
			return errResult(apperr.Usage("evidential is required and has no default: observed (someone or something looked), inferred (reasoning from other claims), or held (nothing external backs it; it is a position)")), nil, nil
		}
		return errResult(apperr.Usage("invalid evidential %q: must be observed, inferred, or held", in.Evidential)), nil, nil
	}
	if dkf.Evidential(in.Evidential) == dkf.EvidentialHeld && in.Confidence != nil {
		return errResult(apperr.Usage("a held claim carries no confidence: a position is not mistaken in the way a probability describes")), nil, nil
	}
	if strings.TrimSpace(in.Content) == "" {
		return errResult(apperr.Usage("content is required")), nil, nil
	}
	folded, err := in.foldSource(in.Source)
	if err != nil {
		return errResult(err), nil, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	g, err := s.load()
	if err != nil {
		return errResult(err), nil, nil
	}
	p, err := resolveOne(g, in.ParticularID)
	if err != nil {
		return errResult(err), nil, nil
	}
	scopeIn, topics := in.foldContext(in.Context)
	sc, err := s.scope(scopeIn)
	if err != nil {
		return errResult(err), nil, nil
	}
	conf, err := confidence(in.Confidence)
	if err != nil {
		return errResult(err), nil, nil
	}
	ts, err := parseTS(in.Timestamp)
	if err != nil {
		return errResult(err), nil, nil
	}
	src, err := s.source(g, req, folded, false)
	if err != nil {
		return errResult(err), nil, nil
	}
	warnings, err := query.CheckBasis(g, dkf.Evidential(in.Evidential), "basis", in.Basis)
	if err != nil {
		return errResult(err), nil, nil
	}
	var basis []string
	if len(in.Basis) > 0 {
		basis = in.Basis
	}
	// Every input check has run: only now is anything looked up, so a bad
	// input fails the same way whether or not it is recorded.
	if unlessFound != nil {
		if found := query.FindRecorded(g, p.ID, *unlessFound); found.Count > 0 {
			n, what := found.Count+found.Omitted, "entries about %s already contain"
			if n == 1 {
				what = "entry about %s already contains"
			}
			return okResult(fmt.Sprintf("Not asserted: %d "+what+" every word of %q", n, p.Label, *unlessFound)),
				map[string]any{"asserted": false, "found": found}, nil
		}
	}
	c := &dkf.Claim{ID: dkf.NewID(dkf.TypeClaim), Subject: p.ID, Content: in.Content, Source: src, Context: dkf.Context{Scope: sc, Topics: topics}, Timestamp: ts, Evidential: dkf.Evidential(in.Evidential), Basis: basis, Confidence: conf}
	if err := s.ws.Create(c); err != nil {
		return errResult(err), nil, nil
	}
	if err := s.ws.UpsertIndex(c); err != nil {
		return errResult(err), nil, nil
	}
	out := map[string]any{"claim": c, "path": s.rel(c.ID)}
	if unlessFound != nil {
		out["asserted"] = true
	}
	if w := query.QuoteAbsentLocally(s.ws, src.Document); w != "" {
		warnings = append(warnings, w)
	}
	if len(basis) > 0 {
		if g2, err := s.load(); err == nil {
			if msg := query.ScopeWiderThanInputs(g2, c); msg != "" {
				warnings = append(warnings, msg)
			}
		}
	}
	if len(warnings) > 0 {
		out["warnings"] = warnings
	}
	return okResult("Asserted " + c.ID + " about " + p.Label), out, nil
}

type retractIn struct {
	ClaimID      string    `json:"claim_id" jsonschema:"a claim, synthesis, or merge record id"`
	Reason       string    `json:"reason" jsonschema:"why it is retracted (required)"`
	Source       *sourceIn `json:"source,omitempty"`
	Kind         string    `json:"kind,omitempty" jsonschema:"why it died: defect (the claim misread its source), supersession (the source was right then, the world moved on), or provenance-failure (the source itself was wrong); never inferred from superseded_by"`
	SupersededBy string    `json:"superseded_by,omitempty" jsonschema:"id of the claim or synthesis that replaces it (not for merges)"`
}

func (s *Server) claimRetract(ctx context.Context, req *sdk.CallToolRequest, in retractIn) (*sdk.CallToolResult, any, error) {
	if strings.TrimSpace(in.Reason) == "" {
		return errResult(apperr.Usage("reason is required")), nil, nil
	}
	if !dkf.IsRetractableID(in.ClaimID) {
		return errResult(apperr.Usage("%q is not a claim, synthesis, or merge id", in.ClaimID)), nil, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if in.SupersededBy != "" {
		if !dkf.IsAssertionID(in.SupersededBy) {
			return errResult(apperr.Usage("superseded_by %q is not a claim or synthesis id", in.SupersededBy)), nil, nil
		}
		if !s.ws.Exists(in.SupersededBy) {
			return errResult(apperr.NotFound("superseded_by %s does not exist", in.SupersededBy)), nil, nil
		}
	}
	gAuth, err := s.ws.Load()
	if err != nil {
		return errResult(err), nil, nil
	}
	src, err := s.source(gAuth, req, in.Source, false)
	if err != nil {
		return errResult(err), nil, nil
	}
	if in.Kind != "" && !dkf.ValidRetractionKind(dkf.RetractionKind(in.Kind)) {
		return errResult(apperr.Usage("invalid kind %q: must be defect, supersession, or provenance-failure", in.Kind)), nil, nil
	}
	r := &dkf.Retracted{Timestamp: time.Now().UTC().Truncate(time.Second), Reason: in.Reason, Source: src, Kind: dkf.RetractionKind(in.Kind), SupersededBy: in.SupersededBy}
	updated, err := s.ws.Retract(in.ClaimID, r)
	if err != nil {
		return errResult(err), nil, nil
	}
	if err := s.ws.UpsertIndex(updated); err != nil {
		return errResult(err), nil, nil
	}
	return okResult("Retracted " + in.ClaimID), map[string]any{"id": in.ClaimID, "type": updated.ObjectType(), "retracted": r}, nil
}

// --- syntheses --------------------------------------------------------------

type inputIn struct {
	ID     string `json:"id" jsonschema:"a claim or synthesis id"`
	Role   string `json:"role" jsonschema:"thesis | antithesis"`
	Weight string `json:"weight,omitempty" jsonschema:"primary (default) | qualifying"`
}

type synthesisIn struct {
	ParticularID string     `json:"particular_id" jsonschema:"the subject: id, URI, label, or alias"`
	Content      string     `json:"content" jsonschema:"the resolution, carrying the reasoning"`
	Inputs       []inputIn  `json:"inputs" jsonschema:"thesis/antithesis inputs (at least one)"`
	Unresolved   string     `json:"unresolved" jsonschema:"what could not be reconciled, or exactly 'None identified'"`
	Source       *sourceIn  `json:"source,omitempty" jsonschema:"harness is required (defaults to the connected client)"`
	Method       string     `json:"method,omitempty" jsonschema:"reconciliation (the inputs disagreed about a fact) | qualification (each true in a different context) | positions (no evidence settles this); default reconciliation"`
	Concludes    *bool      `json:"concludes,omitempty" jsonschema:"required with method positions and refused otherwise: true when the synthesis reaches a conclusion, false when the person keeps the tension and has chosen nothing; a concluding positions synthesis citing an open one settles it"`
	Context      *contextIn `json:"context,omitempty"`
	Confidence   *float64   `json:"confidence,omitempty"`
	Timestamp    string     `json:"timestamp,omitempty" jsonschema:"RFC 3339; current is chosen by timestamp then id"`
	// flatIn carries the same top-level shorthand as claim_assert; see
	// foldContext and foldSource.
	flatIn
}

func (s *Server) synthesisCreate(ctx context.Context, req *sdk.CallToolRequest, in synthesisIn) (*sdk.CallToolResult, any, error) {
	if strings.TrimSpace(in.Content) == "" {
		return errResult(apperr.Usage("content is required")), nil, nil
	}
	if strings.TrimSpace(in.Unresolved) == "" {
		return errResult(apperr.Usage("unresolved is required; state what remains, or \"None identified\"")), nil, nil
	}
	folded, err := in.foldSource(in.Source)
	if err != nil {
		return errResult(err), nil, nil
	}
	if len(in.Inputs) == 0 {
		return errResult(apperr.Usage("at least one input is required")), nil, nil
	}
	parsed := make([]dkf.Input, 0, len(in.Inputs))
	for _, i := range in.Inputs {
		w := dkf.Weight(i.Weight)
		if w == "" {
			w = dkf.WeightPrimary
		}
		input := dkf.Input{ID: strings.TrimSpace(i.ID), Role: dkf.Role(i.Role), Weight: w}
		switch {
		case !dkf.IsValidID(input.ID):
			return errResult(apperr.Usage("input %q is not a valid id", i.ID)), nil, nil
		case !dkf.IsAssertionID(input.ID):
			return errResult(apperr.Usage("input %s must be a claim or synthesis", i.ID)), nil, nil
		case !dkf.ValidRole(input.Role):
			return errResult(apperr.Usage("input %s: role must be thesis or antithesis", i.ID)), nil, nil
		case !dkf.ValidWeight(w):
			return errResult(apperr.Usage("input %s: weight must be primary or qualifying", i.ID)), nil, nil
		}
		parsed = append(parsed, input)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	g, err := s.load()
	if err != nil {
		return errResult(err), nil, nil
	}
	p, err := resolveOne(g, in.ParticularID)
	if err != nil {
		return errResult(err), nil, nil
	}
	warnings := []string{}
	for _, i := range parsed {
		child := g.Assertion(i.ID)
		if child == nil {
			return errResult(apperr.NotFound("input %s does not exist", i.ID)), nil, nil
		}
		if child.GetRetracted() != nil {
			warnings = append(warnings, "input "+i.ID+" is retracted")
		}
	}
	scopeIn, topics := in.foldContext(in.Context)
	sc, err := s.scope(scopeIn)
	if err != nil {
		return errResult(err), nil, nil
	}
	conf, err := confidence(in.Confidence)
	if err != nil {
		return errResult(err), nil, nil
	}
	ts, err := parseTS(in.Timestamp)
	if err != nil {
		return errResult(err), nil, nil
	}
	src, err := s.source(g, req, folded, true)
	if err != nil {
		return errResult(err), nil, nil
	}
	method := in.Method
	if method == "" {
		method = dkf.DefaultMethod
	}
	if !dkf.ValidMethod(method) {
		return errResult(apperr.Usage("invalid method %q: must be reconciliation, qualification, or positions", method)), nil, nil
	}
	if msg := dkf.ConcludesRefusal(method, in.Concludes); msg != "" {
		return errResult(apperr.Usage("%s", msg)), nil, nil
	}
	openBefore := query.Open(g, p.ID)
	syn := &dkf.Synthesis{ID: dkf.NewID(dkf.TypeSynthesis), Subject: p.ID, Content: in.Content, Inputs: parsed, Unresolved: in.Unresolved, Source: src, Method: method, Concludes: in.Concludes, Timestamp: ts, Context: dkf.Context{Scope: sc, Topics: topics}, Confidence: conf}
	if err := s.ws.Create(syn); err != nil {
		return errResult(err), nil, nil
	}
	if err := s.ws.UpsertIndex(syn); err != nil {
		return errResult(err), nil, nil
	}
	settles := []string{}
	if g2, err := s.load(); err == nil {
		settles = query.Settles(g2, syn, openBefore)
	}
	msg := fmt.Sprintf("Synthesised %s about %s from %d inputs", syn.ID, p.Label, len(parsed))
	if len(settles) > 0 {
		msg += "; settles " + strings.Join(settles, ", ")
	}
	return okResult(msg), map[string]any{"synthesis": syn, "path": s.rel(syn.ID), "warnings": warnings, "settles": settles}, nil
}

// --- queries ----------------------------------------------------------------

// viewResult turns a view's outcome into a tool result.
func viewResult(r view.Result, err error) (*sdk.CallToolResult, any, error) {
	if err != nil {
		return errResult(err), nil, nil
	}
	return okResult(r.Summary), r.Data, nil
}

// withGraph loads the graph and runs a view over it.
func (s *Server) withGraph(fn func(*store.Graph) (view.Result, error)) (*sdk.CallToolResult, any, error) {
	g, err := s.load()
	if err != nil {
		return errResult(err), nil, nil
	}
	return viewResult(fn(g))
}

type recallIn struct {
	ParticularID     string   `json:"particular_id,omitempty" jsonschema:"id, URI, label, or alias; omit to recall by topic only"`
	Query            string   `json:"query,omitempty" jsonschema:"free-text question or words; resolves particulars by label, alias, or content, then recalls each (exclusive with particular_id)"`
	Scope            string   `json:"scope,omitempty" jsonschema:"only this scope"`
	Topics           []string `json:"topics,omitempty" jsonschema:"all must match"`
	IncludeRetracted bool     `json:"include_retracted,omitempty"`
	Limit            int      `json:"limit,omitempty" jsonschema:"keep the most recent N in lineage order; with query, the first N particulars (default 10)"`
	Author           string   `json:"author,omitempty" jsonschema:"objects asserted by or reported from this particular (id, URI, label, or alias), each labelled with its relations"`
	EntryLimit       *int     `json:"entry_limit,omitempty" jsonschema:"cap the entries each particular returns (positive integer; with particular_id or query): keeps current, then unsynthesised, then matched, most recent first, and reports omitted. 5 is a good default; omit for the full history"`
}

func (s *Server) knowledgeRecall(ctx context.Context, req *sdk.CallToolRequest, in recallIn) (*sdk.CallToolResult, any, error) {
	params := view.RecallParams{Particular: in.ParticularID, Query: in.Query, Author: in.Author, Scope: in.Scope,
		Topics: in.Topics, IncludeRetracted: in.IncludeRetracted, Limit: in.Limit, EntryLimit: in.EntryLimit}
	if err := params.Check(); err != nil {
		return errResult(err), nil, nil
	}
	return s.withGraph(func(g *store.Graph) (view.Result, error) {
		return view.Recall(g, params)
	})
}

type conflictIn struct {
	ParticularID string   `json:"particular_id,omitempty" jsonschema:"id, URI, label, or alias"`
	ClaimIDs     []string `json:"claim_ids,omitempty" jsonschema:"alternatively, a set of claim/synthesis ids to analyse as a universe"`
}

func (s *Server) conflictDetect(ctx context.Context, req *sdk.CallToolRequest, in conflictIn) (*sdk.CallToolResult, any, error) {
	if (in.ParticularID == "") == (len(in.ClaimIDs) == 0) {
		return errResult(apperr.Usage("pass exactly one of particular_id or claim_ids")), nil, nil
	}
	return s.withGraph(func(g *store.Graph) (view.Result, error) {
		return view.Conflicts(g, view.ConflictParams{Particular: in.ParticularID, ClaimIDs: in.ClaimIDs})
	})
}

type lineageIn struct {
	ClaimID string `json:"claim_id" jsonschema:"a claim or synthesis id"`
	Depth   int    `json:"depth,omitempty" jsonschema:"levels to expand; 0 = unlimited"`
}

func (s *Server) lineageTrace(ctx context.Context, req *sdk.CallToolRequest, in lineageIn) (*sdk.CallToolResult, any, error) {
	if !dkf.IsValidID(in.ClaimID) {
		return errResult(apperr.Usage("%q is not a valid id", in.ClaimID)), nil, nil
	}
	return s.withGraph(func(g *store.Graph) (view.Result, error) { return view.Lineage(g, in.ClaimID, in.Depth) })
}

type unresolvedIn struct {
	ParticularID string `json:"particular_id,omitempty" jsonschema:"restrict to one particular's merge class (id, URI, label, or alias)"`
	Scope        string `json:"scope,omitempty" jsonschema:"only entries whose current synthesis has this effective scope"`
	IncludeNone  bool   `json:"include_none,omitempty" jsonschema:"include entries whose unresolved is exactly \"None identified\""`
}

func (s *Server) unresolvedList(ctx context.Context, req *sdk.CallToolRequest, in unresolvedIn) (*sdk.CallToolResult, any, error) {
	return s.withGraph(func(g *store.Graph) (view.Result, error) {
		return view.Unresolved(g, view.UnresolvedParams{Particular: in.ParticularID, Scope: in.Scope, IncludeNone: in.IncludeNone})
	})
}

type openIn struct {
	ParticularID string `json:"particular_id,omitempty" jsonschema:"restrict to one particular's merge class (id, URI, label, or alias)"`
	Scope        string `json:"scope,omitempty" jsonschema:"only entries whose open synthesis has this effective scope"`
}

func (s *Server) openList(ctx context.Context, req *sdk.CallToolRequest, in openIn) (*sdk.CallToolResult, any, error) {
	return s.withGraph(func(g *store.Graph) (view.Result, error) {
		return view.Open(g, view.OpenParams{Particular: in.ParticularID, Scope: in.Scope})
	})
}

type findIn struct {
	Query            string `json:"query" jsonschema:"the words to look for in claim and synthesis content: the distinctive words of what you are about to write"`
	ParticularID     string `json:"particular_id,omitempty" jsonschema:"restrict to one particular's merge class (id, URI, label, or alias)"`
	Limit            *int   `json:"limit,omitempty" jsonschema:"keep the first N matching entries (default 5, at least 1)"`
	Scope            string `json:"scope,omitempty" jsonschema:"only entries with this effective scope"`
	Author           string `json:"author,omitempty" jsonschema:"only entries asserted by or reported from this particular (id, URI, label, or alias)"`
	IncludeRetracted bool   `json:"include_retracted,omitempty" jsonschema:"include retracted claims and syntheses"`
}

func (s *Server) claimFind(ctx context.Context, req *sdk.CallToolRequest, in findIn) (*sdk.CallToolResult, any, error) {
	return s.withGraph(func(g *store.Graph) (view.Result, error) {
		return view.Find(g, view.FindParams{Query: in.Query, Particular: in.ParticularID, Limit: in.Limit, Scope: in.Scope, Author: in.Author, IncludeRetracted: in.IncludeRetracted})
	})
}

type showIn struct {
	ClaimID string `json:"claim_id" jsonschema:"a claim or synthesis id"`
}

func (s *Server) claimShow(ctx context.Context, req *sdk.CallToolRequest, in showIn) (*sdk.CallToolResult, any, error) {
	if err := view.CheckShowID(in.ClaimID); err != nil {
		return errResult(err), nil, nil
	}
	return s.withGraph(func(g *store.Graph) (view.Result, error) { return view.Show(g, in.ClaimID) })
}

type topicsIn struct {
	ParticularID     string `json:"particular_id,omitempty"`
	Scope            string `json:"scope,omitempty"`
	IncludeRetracted bool   `json:"include_retracted,omitempty"`
}

func (s *Server) topicsList(ctx context.Context, req *sdk.CallToolRequest, in topicsIn) (*sdk.CallToolResult, any, error) {
	return s.withGraph(func(g *store.Graph) (view.Result, error) {
		return view.Topics(g, view.TopicsParams{Particular: in.ParticularID, Scope: in.Scope, IncludeRetracted: in.IncludeRetracted})
	})
}
