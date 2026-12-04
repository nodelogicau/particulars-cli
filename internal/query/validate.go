package query

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/nodelogicau/particulars-cli/internal/dkf"
	"github.com/nodelogicau/particulars-cli/internal/store"
)

// contentURL is the catalogue smell: a scheme-prefixed web URL inside claim
// content. Deliberately narrow — urn: or bare hostnames in prose are not the
// pattern being chased.
var contentURL = regexp.MustCompile(`https?://`)

// Finding severities.
const (
	SeverityError   = "error"
	SeverityWarning = "warning"
	// SeverityInfo records something a reader may want to know that is not a
	// defect: provenance that could not be machine-checked, for instance.
	// Notes never affect the exit code.
	SeverityInfo = "info"
)

// Finding codes beyond the field-level ones in package dkf.
const (
	CodeParseError        = "parse_error"
	CodeIDMismatch        = "id_mismatch"
	CodeTypeMismatch      = "type_mismatch"
	CodeDanglingReference = "dangling_reference"
	CodeCycle             = "cycle"
	CodeDuplicateURI      = "duplicate_uri"
	CodeIndexStale        = "index_stale"
	CodeIndexMissing      = "index_missing"
	CodeStaleSynthesis    = "stale_synthesis"
	// CodeStaleClaim: a live claim rests, through its basis, on something
	// since retracted. Claims are immutable, so the way out is to retract it,
	// usually with superseded-by pointing at a rule with a revised basis.
	CodeStaleClaim = "stale_claim"
	// CodeDuplicateBasis: a basis names the same object twice. Writers refuse
	// it; the format does not forbid it, so a hand-written file is warned.
	CodeDuplicateBasis = "duplicate_basis"
	// CodeInferredWithoutBasis: an inferred claim that does not say what it
	// was inferred from. A corpus fact: every claim written before basis
	// existed carries it, and none can be given one.
	CodeInferredWithoutBasis = "inferred_without_basis"
	// CodePositionsWithoutConcludes: a positions synthesis written before
	// concludes existed. Read as concluding; the file can never be given the
	// field, so it is a fact about the corpus.
	CodePositionsWithoutConcludes = "positions_without_concludes"
	CodeOrphanParticular          = "orphan_particular"
	// CodeAuthorUnresolved / CodeAuthorAmbiguous: an author value that
	// resolves to no particular, or a bare name matching several. Both are
	// facts about the corpus, aggregated per value: the action that clears
	// each — define the particular, or add an alias or merge — is at the
	// workspace and clears every occurrence at once.
	CodeAuthorUnresolved = "author_unresolved"
	CodeAuthorAmbiguous  = "author_ambiguous"
	// CodeURLInContent: a claim's content carries a URL — the catalogue
	// smell: content naming its reading matter instead of stating a fact,
	// when the reference belongs in source.document. A note, never a
	// problem: claims about endpoints legitimately carry URLs.
	CodeURLInContent     = "url_in_content"
	CodeNonCanonical     = "non_canonical"
	CodeLegacyProducedBy = "legacy_produced_by"
	CodeLegacyID         = "legacy_id"
	// CodeUnsupportedFormat: dkf.yaml declares a format this release does
	// not read. CodeMisplacedFile: a dkf/0.2 file that is not where its id
	// derives (reported by store.Load).
	CodeUnsupportedFormat = "unsupported_format"
	CodeMisplacedFile     = "misplaced_file"
	// CodeLateMerge: a file in a sealed month's directories that its segment
	// lacks — a branch open across two month boundaries; re-mint on the
	// branch. CodeSealedRetraction: a sealed segment's retracted list and the
	// files disagree — a retraction dated into a sealed month. Either means a
	// sealed segment is no longer safe to cache.
	CodeLateMerge        = "late_merge"
	CodeSealedRetraction = "sealed_retraction"
	// CodeFutureTime: an id instant or timestamp after the validator's
	// clock — a warning, since either clock may be wrong. CodeFarFutureID: an
	// id two or more months ahead, which would seal the month correct writers
	// mint into; the place to catch it is a pull-request check.
	CodeFutureTime      = "future_time"
	CodeFarFutureID     = "far_future_id"
	CodeUnknownMergeURI = "unknown_merge_uri"
	CodeDuplicateMerge  = "duplicate_merge"
	// CodePromotionOfRetracted: a live promotion covers a withdrawn object. It
	// grants nothing, but it usually means the retraction came after.
	CodePromotionOfRetracted = "promotion_of_retracted"
	// CodeDuplicatePromotion: two live promotions grant the same object the
	// same scope. Valid — promotion may only widen, and this widens nothing —
	// but redundant.
	CodeDuplicatePromotion = "duplicate_promotion"
	// CodeForbiddenAlias: the object file uses a YAML anchor or alias. The
	// spec forbids them in object files for the resource-exhaustion reason —
	// alias expansion is the classic YAML bomb — not for signing: aliases
	// resolve before the data model exists and never affect a payload. They
	// are invisible after parsing, so the node walk here is the only place
	// they can be caught.
	CodeForbiddenAlias = "forbidden_alias"
	// CodeUndeclared: the claim predates the evidential. Not a fourth value
	// and not a defect — the warrant cannot now be established, and claims
	// are immutable, so the distinction ages out rather than being migrated.
	CodeUndeclared = "undeclared"
	// CodeConfidenceOnUndeclared: a probability whose meaning cannot be
	// established, because the warrant it would grade is unknown.
	CodeConfidenceOnUndeclared = "confidence_on_undeclared"
	// CodeUnknownMethod: a synthesis method outside the closed vocabulary.
	CodeUnknownMethod = "unknown_method"
	// CodeQuotedSource: a claim reproduces source text verbatim and is shared
	// more widely than the author's own notes.
	CodeQuotedSource = "quoted_source"
	// CodeEmptyQuote: a document mapping carries a quote that folds to
	// nothing. A malformed write, not a source event: the mapping is verified
	// as though it carried no quote, and — the file being immutable — this
	// warning is the only way anyone learns it is there.
	CodeEmptyQuote = "empty_quote"
	// CodeLegacyDocumentURI: a document mapping was read from the pre-rename
	// `uri` key. The file can never be rewritten, so a reader accepts it in
	// perpetuity and this is the only way anyone learns it is there.
	CodeLegacyDocumentURI = "legacy_document_uri"
	// CodeDefectUnverifiable: a retraction declares the claim misread its
	// source, and that source has since changed — so the text the claim is
	// said to have misread is no longer the text a reviewer can read.
	CodeDefectUnverifiable = "defect_unverifiable"
	CodeInvalidBaseURI     = "invalid_base_uri"
	// CodeHashMalformed: a document hash outside the grammar, or a registered
	// algorithm with a digest that is not hex or not the registered length.
	// The reference is verified as though it carried no hash; listed per
	// object, since the claim may want re-asserting with a correct hash.
	CodeHashMalformed = "hash_malformed"
	// CodeHashNoncanonical: a hash a reader accepts but a writer would refuse
	// (uppercase hex or name, sha-256). A corpus fact: compared by value, so
	// nothing is wrong, and the file cannot be rewritten.
	CodeHashNoncanonical = "hash_noncanonical"
)

// Finding is one validation result.
type Finding struct {
	Severity string `json:"severity"`
	Path     string `json:"path"`
	Code     string `json:"code"`
	Message  string `json:"message"`
}

// Findings is a sortable, summarisable list.
type Findings []Finding

// HasErrors reports whether any finding is an error.
func (fs Findings) HasErrors() bool {
	for _, f := range fs {
		if f.Severity == SeverityError {
			return true
		}
	}
	return false
}

// Validate checks the whole workspace. It never writes.
// IsCorpusFact reports whether a finding code records a fact about the corpus
// rather than a finding about an object someone might act on. A corpus fact is
// permanent — the files carrying it can never be rewritten, since appending a
// retraction is the only modification the format permits — so it can never be
// cleared, and its discovery value is spent the first time anyone sees it,
// while a per-object listing recurs on every run forever. Renderers report
// these in aggregate: one line carrying a count discovers exactly as well as
// eighty-eight.
//
// The classification is by condition, never by severity: severity was tried as
// a proxy and it aggregated defect_unverifiable — a rare, per-object finding a
// reviewer wants the path for — along with the wallpaper. A condition that
// straddles the line is classified by whether an object-level action exists,
// and over-listing errs toward visibility (the spec's condition-reporting
// rule): defect_unverifiable, drift under a retracted object, and
// quoted_source all name one file worth opening, so they list.
func IsCorpusFact(code string) bool {
	switch code {
	case CodeLegacyProducedBy, CodeLegacyID, CodeLegacyDocumentURI, CodeEmptyQuote, CodeHashNoncanonical,
		CodeUndeclared, CodeConfidenceOnUndeclared, CodeInferredWithoutBasis, CodePositionsWithoutConcludes, CodeUnverifiedDocument,
		CodeAuthorUnresolved, CodeAuthorAmbiguous, CodeURLInContent:
		return true
	}
	return false
}

func Validate(w *store.Workspace) (Findings, error) {
	g, err := w.Load()
	if err != nil {
		return nil, err
	}
	var fs Findings
	add := func(sev, path, code, msg string) {
		fs = append(fs, Finding{Severity: sev, Path: path, Code: code, Message: msg})
	}

	// Files that could not be loaded at all.
	for _, p := range g.Problems {
		add(SeverityError, p.Path, p.Code, p.Message)
	}

	// Field-level problems, legacy forms, and canonical form.
	for _, obj := range g.Objects() {
		path := g.Files[obj.ObjectID()]
		for _, p := range dkf.ValidateObject(obj) {
			add(SeverityError, path, p.Code, p.Error())
		}
		if !dkf.IsCanonicalID(obj.ObjectID()) {
			add(SeverityWarning, path, CodeLegacyID, fmt.Sprintf("id %s is not a canonical UUIDv7; it was written by another implementation", obj.ObjectID()))
		}
		if c, ok := obj.(*dkf.Claim); ok && contentURL.MatchString(c.Content) {
			add(SeverityInfo, path, CodeURLInContent,
				"content carries a URL; a fact states itself and the reading goes in source.document")
		}
		if c, ok := obj.(*dkf.Claim); ok && c.Evidential == "" {
			add(SeverityInfo, path, CodeUndeclared, "warrant undeclared: the claim predates the evidential field and cannot be backfilled")
			if c.Confidence != nil {
				add(SeverityInfo, path, CodeConfidenceOnUndeclared, "confidence on an undeclared claim cannot be interpreted: the warrant it would grade is unknown")
			}
		}
		if c, ok := obj.(*dkf.Claim); ok && c.Evidential == dkf.EvidentialInferred && c.Basis == nil {
			add(SeverityInfo, path, CodeInferredWithoutBasis, "inferred claim names no basis: what it was inferred from is stated, if at all, only in its content")
		}
		if syn, ok := obj.(*dkf.Synthesis); ok && syn.Method != "" && !dkf.ValidMethod(syn.Method) {
			add(SeverityWarning, path, CodeUnknownMethod, fmt.Sprintf("method %q is outside the vocabulary (reconciliation, qualification, positions); read leniently", syn.Method))
		}
		if syn, ok := obj.(*dkf.Synthesis); ok && syn.Method == dkf.MethodPositions && syn.Concludes == nil && syn.StrayConcludes == nil {
			add(SeverityInfo, path, CodePositionsWithoutConcludes, "positions synthesis predates concludes and is read as concluding; a held-open tension is recorded by a new synthesis with concludes: false")
		}
		if s, ok := obj.(*dkf.Synthesis); ok && s.StrayConcludes != nil {
			continue // invalid_enum on concludes names the cause; the encoder drops the value
		}
		if s, ok := obj.(*dkf.Synthesis); ok && s.LegacyProducedBy {
			add(SeverityWarning, path, CodeLegacyProducedBy, "provenance was read from a legacy produced-by block; new syntheses write source")
			continue // its bytes necessarily differ from the canonical form
		}
		if a, ok := obj.(dkf.Assertion); ok && a.GetSource().Document.LegacyURI() {
			// Reported once, by the finding that names the cause: a legacy
			// `uri` key necessarily differs from the canonical form, and
			// saying so twice tells the reader nothing the first said.
			add(SeverityWarning, path, CodeLegacyDocumentURI,
				"document was read from a legacy `uri` key; new documents write `ref`, which also holds a workspace path or an unfetchable source")
			continue
		}
		if canon, err := dkf.Encode(obj); err == nil && !bytes.Equal(canon, g.Raw[obj.ObjectID()]) {
			add(SeverityWarning, path, CodeNonCanonical, "file differs from canonical serialisation; rewrite is not required but diffs will be noisier")
		}
	}

	// Merge records: unknown URIs and duplicate pairs.
	pairs := map[[2]string][]string{}
	for _, m := range g.SortedMerges() {
		if m.Retracted != nil || len(m.URIs) != 2 {
			continue
		}
		path := g.Files[m.ID]
		for _, u := range m.URIs {
			if g.ParticularByURI(u) == nil {
				add(SeverityWarning, path, CodeUnknownMergeURI, fmt.Sprintf("uri %q has no local particular; the merge bridges to another source", u))
			}
		}
		a, b := m.URIs[0], m.URIs[1]
		if a > b {
			a, b = b, a
		}
		pairs[[2]string{a, b}] = append(pairs[[2]string{a, b}], m.ID)
	}
	// Promotions: the record's own fields are checked by dkf.ValidatePromotion
	// on load; here we check what needs the workspace.
	type promoKey struct{ id, scope string }
	promoted := map[promoKey][]string{}
	for _, pr := range g.SortedPromotions() {
		if pr.Retracted != nil {
			continue
		}
		path := g.Files[pr.ID]
		for _, id := range pr.Claims {
			a := g.Assertion(id)
			if a == nil {
				if dkf.IsAssertionID(id) {
					add(SeverityError, path, CodeDanglingReference, fmt.Sprintf("promoted object %s does not exist", id))
				}
				continue
			}
			// Widen-only is measured against the ASSERTED scope, so that a
			// record's validity never depends on what else has been written.
			if asserted := a.GetContext().Scope; dkf.ScopeRank(pr.Scope) < dkf.ScopeRank(asserted) {
				add(SeverityError, path, dkf.CodeInvalidPromotion, fmt.Sprintf(
					"promotion may only widen: %s is asserted %s, wider than this record's %s", id, asserted, pr.Scope))
			}
			if a.GetRetracted() != nil {
				add(SeverityWarning, path, CodePromotionOfRetracted, fmt.Sprintf(
					"%s is retracted, so this promotion grants nothing; retract the promotion too if that was intended", id))
			}
			k := promoKey{id, string(pr.Scope)}
			promoted[k] = append(promoted[k], pr.ID)
		}
	}
	for k, ids := range promoted {
		if len(ids) > 1 {
			for _, id := range ids {
				add(SeverityWarning, g.Files[id], CodeDuplicatePromotion, fmt.Sprintf(
					"%s is promoted to %s by %d records: %v", k.id, k.scope, len(ids), ids))
			}
		}
	}

	for pair, ids := range pairs {
		if len(ids) > 1 {
			for _, id := range ids {
				add(SeverityWarning, g.Files[id], CodeDuplicateMerge, fmt.Sprintf("uris %q and %q are joined by %d merges: %v", pair[0], pair[1], len(ids), ids))
			}
		}
	}

	// Anchors and aliases, which only a node walk can see: a struct decode
	// silently expands them, so the parsed object is indistinguishable from
	// one written plainly.
	for _, obj := range g.Objects() {
		raw, ok := g.Raw[obj.ObjectID()]
		if !ok {
			continue
		}
		if hasAliasOrAnchor(raw) {
			add(SeverityError, g.Files[obj.ObjectID()], CodeForbiddenAlias,
				"YAML anchors and aliases are forbidden in object files; write the value out")
		}
	}

	// Provenance. Verification is offline: a document is checked only when it
	// resolves to a file in this workspace, and everything else is reported as
	// not checked rather than as a problem.
	for _, a := range g.SortedAssertions() {
		doc := a.GetSource().Document
		if doc.IsZero() {
			continue
		}
		path := g.Files[a.ObjectID()]
		if doc.Quote != "" && !doc.HasQuote() {
			add(SeverityWarning, path, CodeEmptyQuote, "document carries a quote that is empty or only whitespace; it is verified as though it carried no quote")
		}
		if doc.Hash != "" {
			switch dkf.ParseHash(doc.Hash).Form {
			case dkf.HashMalformed:
				add(SeverityWarning, path, CodeHashMalformed, fmt.Sprintf(
					"document hash %q is malformed; the document is verified as though it carried no hash", doc.Hash))
			case dkf.HashNoncanonical:
				// Uniform, so text output aggregates it to one line with its
				// message; --json still names each object.
				add(SeverityWarning, path, CodeHashNoncanonical,
					"document hash is not in canonical form (uppercase hex, an uppercase algorithm name, or sha-256/sha-512); it is compared by value, and writers write lowercase")
			}
		}
		// Retracted objects are checked too: the unverifiable-defect finding
		// below is about the retraction, not about a live claim.
		st := VerifyDocument(w, doc)
		retracted := a.GetRetracted()
		switch {
		case st.Code == "":
		case st.Code == CodeUnverifiedDocument:
			add(SeverityInfo, path, st.Code, st.Message)
		case retracted != nil:
			// Drift under a withdrawn claim is an observation, not something
			// to act on — the claim is already gone.
			add(SeverityInfo, path, st.Code, st.Message)
		default:
			add(SeverityWarning, path, st.Code, st.Message)
		}
		// Drift is reported alongside a declared kind, never checked against
		// it — except in the one direction that is a statement about what can
		// be checked rather than a guess at intent.
		if retracted != nil && retracted.Kind == dkf.KindDefect && st.Drifted() {
			add(SeverityInfo, path, CodeDefectUnverifiable, fmt.Sprintf(
				"retracted as a defect, but %s has changed since the claim was written, so the text it is said to have misread is no longer the text a reviewer can read",
				doc.Ref))
		}
		if retracted != nil {
			continue
		}
		// A quote reproduces its source completely, where a synthesis only
		// summarises. Say so where the exposure is wider than the author's
		// own notes, so a reviewer weighing scope can see it.
		if doc.HasQuote() && dkf.ScopeRank(g.EffectiveScope(a.ObjectID())) > dkf.ScopeRank(dkf.ScopePersonal) {
			add(SeverityInfo, path, CodeQuotedSource, fmt.Sprintf(
				"carries a verbatim quote from %s and is %s, so that source text is disclosed in full",
				doc.Ref, g.EffectiveScope(a.ObjectID())))
		}
	}

	// Deliberately absent: the spec SHOULDs cross-checking retracted.kind
	// against document drift — a supersession over an unchanged hash being
	// "suspect". Drift is a signal about the source joint and supersession is
	// the world joint, so the check only holds for documents that describe
	// current state. Fifteen claims in the reference workspace cite
	// commit-pinned URLs whose hash cannot change by construction, and every
	// one would be flagged the day it is superseded — penalising the best
	// sourcing discipline available. Raised on particulars-cli#3; awaiting a
	// ruling. If one is wanted, the sound direction is the opposite: a defect
	// against a drifted document is unverifiable, not suspect.

	// Author references, resolved best-effort and leniently: unresolved and
	// ambiguous are facts about the corpus, one aggregate line per value in
	// text output. attributed collects every class something is asserted by
	// or reported from, which exempts a person's particular from
	// orphan_particular below.
	attributed := map[string]bool{}
	authorRef := func(path, value string) {
		if strings.TrimSpace(value) == "" {
			return
		}
		p, candidates := ResolveAuthor(g, value)
		switch {
		case p != nil:
			for _, id := range g.ClassOf(p.ID) {
				attributed[id] = true
			}
		case len(candidates) > 0:
			add(SeverityWarning, path, CodeAuthorAmbiguous, fmt.Sprintf(
				"author %q is ambiguous; it matches %s — add an alias or a merge, or write a URI", value, strings.Join(candidates, ", ")))
		default:
			add(SeverityInfo, path, CodeAuthorUnresolved, fmt.Sprintf(
				"author %q matches no particular; defining one attributes every object carrying it", value))
		}
	}
	for _, a := range g.SortedAssertions() {
		src := a.GetSource()
		authorRef(g.Files[a.ObjectID()], src.Author)
		authorRef(g.Files[a.ObjectID()], src.Document.Author)
	}
	for _, m := range g.SortedMerges() {
		authorRef(g.Files[m.ID], m.Source.Author)
	}
	for _, pr := range g.SortedPromotions() {
		authorRef(g.Files[pr.ID], pr.Source.Author)
	}

	// Referential integrity.
	uriOwners := map[string][]string{}
	for _, p := range g.SortedParticulars() {
		uriOwners[p.URI] = append(uriOwners[p.URI], p.ID)
		if len(g.BySubject[p.ID]) == 0 && !attributed[p.ID] {
			add(SeverityWarning, g.Files[p.ID], CodeOrphanParticular, fmt.Sprintf("particular %s has no claims and nothing attributed to it", p.ID))
		}
	}
	for uri, ids := range uriOwners {
		if len(ids) > 1 {
			sort.Strings(ids)
			for _, id := range ids {
				add(SeverityError, g.Files[id], CodeDuplicateURI, fmt.Sprintf("uri %q is shared by %v", uri, ids))
			}
		}
	}
	staleMemo := map[string]bool{}
	for _, a := range g.SortedAssertions() {
		path := g.Files[a.ObjectID()]
		if a.SubjectID() != "" && g.Particular(a.SubjectID()) == nil {
			add(SeverityError, path, CodeDanglingReference, fmt.Sprintf("subject %s does not exist", a.SubjectID()))
		}
		if r := a.GetRetracted(); r != nil && r.SupersededBy != "" && g.Assertion(r.SupersededBy) == nil {
			add(SeverityError, path, CodeDanglingReference, fmt.Sprintf("retracted.superseded-by %s does not exist", r.SupersededBy))
		}
		if c, ok := a.(*dkf.Claim); ok {
			seen := map[string]bool{}
			for _, id := range c.Basis {
				if seen[id] {
					add(SeverityWarning, path, CodeDuplicateBasis, fmt.Sprintf("basis lists %s more than once", id))
				}
				seen[id] = true
				if g.Assertion(id) == nil && dkf.IsAssertionID(id) { // other ids are already reported as invalid_id
					add(SeverityError, path, CodeDanglingReference, fmt.Sprintf("basis member %s does not exist", id))
				}
			}
			if msg := ScopeWiderThanInputs(g, c); msg != "" {
				add(SeverityWarning, path, CodeScopeWiderThanInputs, msg)
			}
			if c.Retracted == nil && len(c.Basis) > 0 && CitesRetracted(g, c, staleMemo) {
				add(SeverityWarning, path, CodeStaleClaim, fmt.Sprintf("claim %s rests on a retracted object (directly or transitively); consider retracting it with superseded-by pointing at a revised claim", c.ID))
			}
			continue
		}
		s, ok := a.(*dkf.Synthesis)
		if !ok {
			continue
		}
		for _, in := range s.Inputs {
			if g.Assertion(in.ID) == nil && dkf.IsAssertionID(in.ID) { // other ids are already reported as invalid_id
				add(SeverityError, path, CodeDanglingReference, fmt.Sprintf("input %s does not exist", in.ID))
			}
		}
		if msg := ScopeWiderThanInputs(g, s); msg != "" {
			add(SeverityWarning, path, CodeScopeWiderThanInputs, msg)
		}
		if s.Retracted == nil && CitesRetracted(g, s, staleMemo) {
			add(SeverityWarning, path, CodeStaleSynthesis, fmt.Sprintf("synthesis %s cites a retracted input (directly or transitively); consider re-synthesis", s.ID))
		}
	}

	// Cycles.
	for _, id := range findCycles(g) {
		add(SeverityError, g.Files[id], CodeCycle, fmt.Sprintf("%s participates in a cycle of inputs or basis", id))
	}

	// Time the validator cannot have seen.
	now := Now().UTC()
	for _, obj := range g.Objects() {
		path := g.Files[obj.ObjectID()]
		for _, f := range timeFindings(obj, now) {
			add(f.sev, path, f.code, f.msg)
		}
	}

	// Index consistency.
	diff, err := w.CheckIndex()
	if err != nil {
		return nil, err
	}
	// A late-merged file is also missing from its segment; it is reported
	// once, as what it is, since `particulars index` cannot repair it.
	late := map[string]bool{}
	for _, id := range diff.LateMerge {
		late[id] = true
		add(SeverityError, g.Files[id], CodeLateMerge, fmt.Sprintf("%s arrived in a sealed month: %s does not list it, and a sealed segment is never rewritten; re-mint it on its branch before merging", id, store.SegmentFor(id)))
	}
	stale := diff
	stale.LateMerge, stale.Missing = nil, slices.DeleteFunc(slices.Clone(diff.Missing), func(id string) bool { return late[id] })
	if _, _, rerr := w.ReadIndex(); errors.Is(rerr, store.ErrNotFound) {
		add(SeverityWarning, store.IndexFile, CodeIndexMissing, "index.yaml is absent; run `particulars index`")
	} else if !stale.Clean() {
		add(SeverityError, store.IndexFile, CodeIndexStale, fmt.Sprintf("the index differs from a rebuild (missing %d, extra %d, changed %d, retracted %d, segments %d); run `particulars index`",
			len(stale.Missing), len(stale.Extra), len(stale.Changed), len(stale.RetractedMissing)+len(stale.RetractedExtra), len(stale.SegmentsMissing)+len(stale.SegmentsExtra)))
	}
	sealed, err := w.SealedRetractions(g)
	if err != nil {
		return nil, err
	}
	for _, m := range sealed {
		path := g.Files[m.ID]
		if path == "" {
			path = m.Segment
		}
		msg := fmt.Sprintf("%s is retracted in a sealed month but %s does not list it: the retraction was dated into a sealed month or merged late", m.ID, m.Segment)
		if !m.InFiles {
			msg = fmt.Sprintf("%s lists %s as retracted that month, but the files do not", m.Segment, m.ID)
		}
		add(SeverityError, path, CodeSealedRetraction, msg)
	}

	sortFindings(fs)
	return fs, nil
}

// findCycles returns the ids of claims and syntheses that lie on a cycle of
// synthesis inputs and claim bases together. A claim naming itself in its
// basis is left to self_basis, whose fix is the claim, not the graph.
func findCycles(g *store.Graph) []string {
	const (
		white = 0
		grey  = 1
		black = 2
	)
	colour := map[string]int{}
	onCycle := map[string]bool{}
	var visit func(id string, stack []string)
	visit = func(id string, stack []string) {
		colour[id] = grey
		stack = append(stack, id)
		if a := g.Assertion(id); a != nil {
			for _, cid := range dkf.Cited(a) {
				if cid == id {
					continue
				}
				switch colour[cid] {
				case white:
					if g.Assertion(cid) != nil {
						visit(cid, stack)
					}
				case grey:
					for i := len(stack) - 1; i >= 0; i-- {
						onCycle[stack[i]] = true
						if stack[i] == cid {
							break
						}
					}
				}
			}
		}
		colour[id] = black
	}
	for _, a := range g.SortedAssertions() {
		if colour[a.ObjectID()] == white {
			visit(a.ObjectID(), nil)
		}
	}
	out := make([]string, 0, len(onCycle))
	for id := range onCycle {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// hasAliasOrAnchor reports whether a document uses YAML anchors or aliases.
func hasAliasOrAnchor(data []byte) bool {
	var n yaml.Node
	if err := yaml.Unmarshal(data, &n); err != nil {
		return false // unparseable files are already reported
	}
	var walk func(*yaml.Node) bool
	walk = func(nd *yaml.Node) bool {
		if nd == nil {
			return false
		}
		if nd.Kind == yaml.AliasNode || nd.Anchor != "" {
			return true
		}
		for _, c := range nd.Content {
			if walk(c) {
				return true
			}
		}
		return false
	}
	return walk(&n)
}

// sortFindings orders findings by path, then code, keeping report order within each.
func sortFindings(fs Findings) {
	sort.SliceStable(fs, func(i, j int) bool {
		if fs[i].Path != fs[j].Path {
			return fs[i].Path < fs[j].Path
		}
		return fs[i].Code < fs[j].Code
	})
}

// Now is the validator's clock; tests replace it.
var Now = time.Now

type timeFinding struct{ sev, code, msg string }

// timeFindings reports time obj carries that the validator cannot have seen:
// an id instant or a timestamp after now warns, and an id whose month is two
// or more months after now's fails, because accepting it would seal the
// month every correct writer is minting into.
func timeFindings(obj dkf.Object, now time.Time) []timeFinding {
	var out []timeFinding
	var ahead []string
	if minted, ok := dkf.MintedAt(obj.ObjectID()); ok {
		if months(minted)-months(now) >= 2 {
			out = append(out, timeFinding{SeverityError, CodeFarFutureID, fmt.Sprintf("id %s was minted in %s, two or more months after this validator's clock (%s); it would seal the months writers are minting into", obj.ObjectID(), minted.Format("2006-01"), now.Format("2006-01-02"))})
		} else if minted.After(now) {
			ahead = append(ahead, "id ("+minted.Format(time.RFC3339)+")")
		}
	}
	if ts, ok := objectTimestamp(obj); ok && ts.After(now) {
		ahead = append(ahead, "timestamp ("+ts.UTC().Format(time.RFC3339)+")")
	}
	if r, ok := obj.(dkf.Retractable); ok && r.GetRetracted() != nil && r.GetRetracted().Timestamp.After(now) {
		ahead = append(ahead, "retracted.timestamp ("+r.GetRetracted().Timestamp.UTC().Format(time.RFC3339)+")")
	}
	if len(ahead) > 0 {
		out = append(out, timeFinding{SeverityWarning, CodeFutureTime, fmt.Sprintf("%s is later than this validator's clock (%s); one of the two clocks is wrong", strings.Join(ahead, ", "), now.Format(time.RFC3339))})
	}
	return out
}

// months counts calendar months, so the difference of two is how many month
// boundaries lie between them.
func months(t time.Time) int {
	t = t.UTC()
	return t.Year()*12 + int(t.Month())
}

// objectTimestamp returns an object's own timestamp; particulars carry none.
func objectTimestamp(obj dkf.Object) (time.Time, bool) {
	switch o := obj.(type) {
	case dkf.Assertion:
		return o.GetTimestamp(), true
	case *dkf.Merge:
		return o.Timestamp, true
	case *dkf.Promotion:
		return o.Timestamp, true
	}
	return time.Time{}, false
}
