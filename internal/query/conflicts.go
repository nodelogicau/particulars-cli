package query

import (
	"encoding/json"
	"fmt"
	"sort"

	"github.com/nodelogicau/particulars-cli/internal/dkf"
	"github.com/nodelogicau/particulars-cli/internal/store"
)

// Report is the structural conflict summary for one particular (or merge
// equivalence class, keyed by the queried or lowest particular).
type Report struct {
	Particular    string   `json:"particular"`
	Label         string   `json:"label"`
	URI           string   `json:"uri"`
	Members       []string `json:"members,omitempty"` // all class members when > 1
	Set           []string `json:"set,omitempty"`     // the given claim set, for AnalyseSet
	Current       string   `json:"current,omitempty"`
	Unsynthesised []string `json:"unsynthesised"`
	Stale         []string `json:"stale"`
	// Open is the held-open syntheses in the lineage of current. It is
	// returned, never reported: it does not count toward Priority and does
	// not make a particular reportable. Omitted for a claim set, which has
	// no class for open to be defined over.
	Open     []string `json:"open"`
	Priority int      `json:"priority"`

	claimSet bool
}

// MarshalJSON omits open from a claim-set report and keeps it, as [] when
// empty, on every particular report.
func (r Report) MarshalJSON() ([]byte, error) {
	type plain Report
	if r.claimSet {
		return json.Marshal(struct {
			plain
			Open []string `json:"open,omitempty"`
		}{plain: plain(r)})
	}
	return json.Marshal(plain(r))
}

// Analyse computes the conflict structure for the class containing p,
// regardless of whether it meets the reporting threshold.
func Analyse(g *store.Graph, p *dkf.Particular) Report {
	members := g.ClassOf(p.ID)
	r := Report{Particular: p.ID, Label: p.Label, URI: p.URI, Unsynthesised: []string{}, Stale: []string{}}
	if len(members) > 1 {
		r.Members = members
	}
	cur := CurrentForClass(g, members)
	reconciled := map[string]bool{}
	if cur != nil {
		r.Current = cur.ID
		closure(g, cur, reconciled)
	}
	r.Open = openSet(g, members, cur, reconciled)
	memo := map[string]bool{}
	for _, a := range g.ClassAssertions(members) {
		if a.GetRetracted() != nil {
			continue
		}
		id := a.ObjectID()
		if cur == nil || (id != cur.ID && !reconciled[id]) {
			r.Unsynthesised = append(r.Unsynthesised, id)
		}
		if CitesRetracted(g, a, memo) {
			r.Stale = append(r.Stale, id)
		}
	}
	sort.Strings(r.Unsynthesised)
	sort.Strings(r.Stale)
	r.Priority = len(r.Unsynthesised) + len(r.Stale)
	return r
}

// AnalyseSet treats the given claim/synthesis ids as the whole universe:
// current is the most recent non-retracted synthesis in the set, unsynthesised
// the members outside its transitive inputs, stale the members citing a
// retracted object — followed through objects outside the set, since what a
// member rests on is not limited to what the caller named. Unknown ids are an
// error.
func AnalyseSet(g *store.Graph, ids []string) (Report, error) {
	r := Report{Unsynthesised: []string{}, Stale: []string{}, claimSet: true}
	var members []dkf.Assertion
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		a := g.Assertion(id)
		if a == nil {
			return r, fmt.Errorf("%s: %w", id, store.ErrNotFound)
		}
		members = append(members, a)
		r.Set = append(r.Set, id)
	}
	sort.Strings(r.Set)
	var cur *dkf.Synthesis
	for _, a := range members {
		if s, ok := a.(*dkf.Synthesis); ok && s.Retracted == nil && (cur == nil || newer(s, cur)) {
			cur = s
		}
	}
	reconciled := map[string]bool{}
	if cur != nil {
		r.Current = cur.ID
		closure(g, cur, reconciled)
	}
	memo := map[string]bool{}
	for _, a := range members {
		if a.GetRetracted() != nil {
			continue
		}
		id := a.ObjectID()
		if cur == nil || (id != cur.ID && !reconciled[id]) {
			r.Unsynthesised = append(r.Unsynthesised, id)
		}
		if CitesRetracted(g, a, memo) {
			r.Stale = append(r.Stale, id)
		}
	}
	sort.Strings(r.Unsynthesised)
	sort.Strings(r.Stale)
	r.Priority = len(r.Unsynthesised) + len(r.Stale)
	return r, nil
}

// CitesRetracted reports whether a cites, directly or transitively through
// synthesis inputs and claim bases, a retracted object. memo caches results
// across calls; cycles are guarded.
func CitesRetracted(g *store.Graph, a dkf.Assertion, memo map[string]bool) bool {
	id := a.ObjectID()
	if v, ok := memo[id]; ok {
		return v
	}
	memo[id] = false // cycle guard: assume not stale while exploring
	stale := false
	for _, cid := range dkf.Cited(a) {
		child := g.Assertion(cid)
		if child == nil {
			continue
		}
		if child.GetRetracted() != nil || CitesRetracted(g, child, memo) {
			stale = true
			break
		}
	}
	memo[id] = stale
	return stale
}

// Open returns the held-open syntheses for the class containing subject:
// see openSet.
func Open(g *store.Graph, subject string) []string {
	members := g.ClassOf(subject)
	cur := CurrentForClass(g, members)
	reconciled := map[string]bool{}
	if cur != nil {
		closure(g, cur, reconciled)
	}
	return openSet(g, members, cur, reconciled)
}

// Settles names what writing s settled: the members of before (open for s's
// class before the write) that are no longer open in g, the graph after it,
// and that s cites directly. Only a synthesis with concludes: true settles.
// An open synthesis that left the lineage because s does not reach it is not
// settled — it is unsynthesised and reported — and a backdated s that did not
// become current settles nothing, since open is unchanged. Never nil.
func Settles(g *store.Graph, s *dkf.Synthesis, before []string) []string {
	out := []string{}
	if s.Concludes == nil || !*s.Concludes {
		return out
	}
	after := map[string]bool{}
	for _, id := range Open(g, s.Subject) {
		after[id] = true
	}
	cites := map[string]bool{}
	for _, in := range s.Inputs {
		cites[in.ID] = true
	}
	for _, id := range before {
		if !after[id] && cites[id] {
			out = append(out, id)
		}
	}
	return out
}

// openSet computes open for a class whose current is cur and whose
// reconciled set (the transitive inputs of cur) is given. The lineage L is
// cur plus reconciled. A synthesis is open when it is in L, is not
// retracted, has its subject in the class, carries concludes: false, and is
// cited directly by no synthesis in L that carries concludes. A citer counts
// by the field, not by its method (the index carries no method), and counts
// even when retracted: L is defined by inputs alone. The result is sorted and
// never nil.
func openSet(g *store.Graph, members []string, cur *dkf.Synthesis, reconciled map[string]bool) []string {
	open := []string{}
	if cur == nil {
		return open
	}
	lineage := []*dkf.Synthesis{cur}
	for id := range reconciled {
		if s, ok := g.Assertion(id).(*dkf.Synthesis); ok {
			lineage = append(lineage, s)
		}
	}
	cited := map[string]bool{}
	for _, s := range lineage {
		if s.Concludes == nil {
			continue
		}
		for _, in := range s.Inputs {
			cited[in.ID] = true
		}
	}
	inClass := map[string]bool{}
	for _, m := range members {
		inClass[m] = true
	}
	for _, s := range lineage {
		if s.HeldOpen() && s.Retracted == nil && inClass[s.Subject] && !cited[s.ID] {
			open = append(open, s.ID)
		}
	}
	sort.Strings(open)
	return open
}

// Closure marks every transitive input of s in seen.
func Closure(g *store.Graph, s *dkf.Synthesis, seen map[string]bool) { closure(g, s, seen) }

// closure marks every transitive input of s.
func closure(g *store.Graph, s *dkf.Synthesis, seen map[string]bool) {
	for _, in := range s.Inputs {
		if seen[in.ID] {
			continue
		}
		seen[in.ID] = true
		if child, ok := g.Assertion(in.ID).(*dkf.Synthesis); ok {
			closure(g, child, seen)
		}
	}
}

// Reportable applies the threshold: a current synthesis with anything
// unsynthesised, or no current and two or more unsynthesised, or any stale.
func Reportable(r Report) bool {
	if len(r.Stale) > 0 {
		return true
	}
	if r.Current != "" {
		return len(r.Unsynthesised) > 0
	}
	return len(r.Unsynthesised) >= 2
}

// Conflicts returns reports for the class of the given particular id (or,
// when subject is "", one report per class keyed by its lowest particular),
// filtered by the threshold and ordered by priority descending, then id.
func Conflicts(g *store.Graph, subject string) []Report {
	out := []Report{}
	for _, p := range classTargets(g, subject) {
		r := Analyse(g, p)
		if Reportable(r) {
			out = append(out, r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Priority != out[j].Priority {
			return out[i].Priority > out[j].Priority
		}
		return out[i].Particular < out[j].Particular
	})
	return out
}
