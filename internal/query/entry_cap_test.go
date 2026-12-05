package query

import (
	"strings"
	"testing"
	"time"

	"github.com/nodelogicau/particulars-cli/internal/dkf"
)

// claimAt asserts a claim with its own timestamp and scope, for ordering
// within a cap tier.
func (f *fixture) claimAt(subject, content string, at time.Time, sc dkf.Scope) *dkf.Claim {
	f.t.Helper()
	c := &dkf.Claim{ID: dkf.NewID(dkf.TypeClaim), Subject: subject, Content: content, Evidential: dkf.EvidentialObserved, Source: dkf.Source{Author: "ben"}, Context: dkf.Context{Scope: sc}, Timestamp: at}
	if err := f.w.Create(c); err != nil {
		f.t.Fatal(err)
	}
	if err := f.w.UpsertIndex(c); err != nil {
		f.t.Fatal(err)
	}
	return c
}

func day(n int) time.Time { return ts.AddDate(0, 0, n) }

func idsOf(xs ...string) string { return strings.Join(xs, " ") }

// inLineage returns want in the order the uncapped recall lists them: the
// order a cap must keep.
func inLineage(f *fixture, opts RecallOptions, want ...string) string {
	set := map[string]bool{}
	for _, id := range want {
		set[id] = true
	}
	var out []string
	for _, e := range Recall(f.graph(), opts) {
		if set[e.ID] {
			out = append(out, e.ID)
		}
	}
	return strings.Join(out, " ")
}

func capped(t *testing.T, f *fixture, subject string, n int, opts RecallOptions) ([]Entry, int) {
	t.Helper()
	opts.Subject = subject
	return CapEntries(Recall(f.graph(), opts), n, false)
}

func TestCapBeliefSurvives(t *testing.T) {
	f := newFixture(t)
	p := f.particular("T")
	a := f.claimAt(p.ID, "a", day(0), dkf.ScopePersonal)
	syn := f.synthesisAt(p.ID, "belief", day(1), in(a.ID, dkf.RoleThesis))
	for i := 0; i < 10; i++ {
		f.claimAt(p.ID, "later", day(2+i), dkf.ScopePersonal)
	}
	kept, omitted := capped(t, f, p.ID, 1, RecallOptions{})
	if ids(kept) != syn.ID || !kept[0].Current || omitted != 11 {
		t.Fatalf("kept %s omitted %d; want only current %s and 11 omitted", ids(kept), omitted, syn.ID)
	}
}

func TestCapDisagreementBeforeHistory(t *testing.T) {
	f := newFixture(t)
	p := f.particular("T")
	var inputs []dkf.Input
	for i := 0; i < 5; i++ {
		inputs = append(inputs, in(f.claimAt(p.ID, "old", day(i), dkf.ScopePersonal).ID, dkf.RoleThesis))
	}
	syn := f.synthesisAt(p.ID, "belief", day(5), inputs...)
	c6 := f.claimAt(p.ID, "six", day(6), dkf.ScopePersonal)
	c7 := f.claimAt(p.ID, "seven", day(7), dkf.ScopePersonal)
	kept, omitted := capped(t, f, p.ID, 3, RecallOptions{})
	if ids(kept) != inLineage(f, RecallOptions{Subject: p.ID}, syn.ID, c6.ID, c7.ID) || omitted != 5 {
		t.Fatalf("kept %s omitted %d; want syn, clm_6, clm_7 and 5", ids(kept), omitted)
	}
	for _, e := range kept {
		if e.ID != syn.ID && !e.Unsynthesised {
			t.Errorf("%s lost its unsynthesised mark", e.ID)
		}
	}
}

func TestCapMostRecentWithinTier(t *testing.T) {
	f := newFixture(t)
	p := f.particular("T")
	f.claimAt(p.ID, "one", day(0), dkf.ScopePersonal)
	c2 := f.claimAt(p.ID, "two", day(1), dkf.ScopePersonal)
	c3 := f.claimAt(p.ID, "three", day(2), dkf.ScopePersonal)
	kept, omitted := capped(t, f, p.ID, 2, RecallOptions{})
	if ids(kept) != idsOf(c2.ID, c3.ID) || omitted != 1 {
		t.Fatalf("kept %s omitted %d; want clm_2, clm_3 and 1", ids(kept), omitted)
	}
}

func TestCapTieBreaksByID(t *testing.T) {
	f := newFixture(t)
	p := f.particular("T")
	a := f.claimAt(p.ID, "a", day(0), dkf.ScopePersonal)
	b := f.claimAt(p.ID, "b", day(0), dkf.ScopePersonal)
	want := a.ID
	if b.ID > a.ID {
		want = b.ID
	}
	kept, _ := capped(t, f, p.ID, 1, RecallOptions{})
	if ids(kept) != want {
		t.Fatalf("kept %s; want the higher id %s", ids(kept), want)
	}
}

func TestCapKeepsLineageOrder(t *testing.T) {
	f := newFixture(t)
	p := f.particular("T")
	early := f.claimAt(p.ID, "early, not cited", day(0), dkf.ScopePersonal)
	a := f.claimAt(p.ID, "cited", day(1), dkf.ScopePersonal)
	syn := f.synthesisAt(p.ID, "belief", day(2), in(a.ID, dkf.RoleThesis))
	late := f.claimAt(p.ID, "late", day(3), dkf.ScopePersonal)
	kept, omitted := capped(t, f, p.ID, 3, RecallOptions{})
	all := Recall(f.graph(), RecallOptions{Subject: p.ID})
	var want []string
	for _, e := range all {
		if e.ID == early.ID || e.ID == syn.ID || e.ID == late.ID {
			want = append(want, e.ID)
		}
	}
	if ids(kept) != strings.Join(want, " ") || omitted != 1 {
		t.Fatalf("kept %s omitted %d; want %v in lineage order and 1", ids(kept), omitted, want)
	}
}

func TestCapLargerThanLineage(t *testing.T) {
	f := newFixture(t)
	p := f.particular("T")
	for i := 0; i < 4; i++ {
		f.claimAt(p.ID, "c", day(i), dkf.ScopePersonal)
	}
	kept, omitted := capped(t, f, p.ID, 10, RecallOptions{})
	if len(kept) != 4 || omitted != 0 {
		t.Fatalf("kept %d omitted %d; want 4 and 0", len(kept), omitted)
	}
}

func TestCapIgnoresFilteredEntries(t *testing.T) {
	f := newFixture(t)
	p := f.particular("T")
	for i := 0; i < 3; i++ {
		f.claimAt(p.ID, "pub", day(i), dkf.ScopePublic)
	}
	for i := 0; i < 5; i++ {
		f.claimAt(p.ID, "mine", day(10+i), dkf.ScopePersonal)
	}
	kept, omitted := capped(t, f, p.ID, 2, RecallOptions{Scope: dkf.ScopePublic})
	if len(kept) != 2 || omitted != 1 {
		t.Fatalf("kept %d omitted %d; want 2 and 1", len(kept), omitted)
	}
}

func TestCapWithdrawnLast(t *testing.T) {
	f := newFixture(t)
	p := f.particular("T")
	a := f.claimAt(p.ID, "a", day(0), dkf.ScopePersonal)
	syn := f.synthesisAt(p.ID, "belief", day(1), in(a.ID, dkf.RoleThesis))
	u := f.claimAt(p.ID, "open", day(2), dkf.ScopePersonal)
	r := f.claimAt(p.ID, "withdrawn", day(3), dkf.ScopePersonal)
	f.retract(r.ID)
	kept, _ := capped(t, f, p.ID, 2, RecallOptions{IncludeRetracted: true})
	if ids(kept) != inLineage(f, RecallOptions{Subject: p.ID, IncludeRetracted: true}, syn.ID, u.ID) {
		t.Fatalf("kept %s; want the synthesis and the unsynthesised claim", ids(kept))
	}
}

func TestCapAcrossMerge(t *testing.T) {
	f := newFixture(t)
	pa, pb := f.particular("A"), f.particular("B")
	f.merge(pa.URI, pb.URI)
	f.claimAt(pa.ID, "a old", day(0), dkf.ScopePersonal)
	b1 := f.claimAt(pb.ID, "b", day(1), dkf.ScopePersonal)
	a2 := f.claimAt(pa.ID, "a new", day(2), dkf.ScopePersonal)
	kept, _ := capped(t, f, pa.ID, 2, RecallOptions{})
	if ids(kept) != idsOf(b1.ID, a2.ID) {
		t.Fatalf("kept %s; want the two most recent across the class", ids(kept))
	}
}

func TestCapByQuery(t *testing.T) {
	f := newFixture(t)
	p := f.particular("T")
	old := f.claimAt(p.ID, "the auth timeout was 30s", day(0), dkf.ScopePersonal)
	other := f.claimAt(p.ID, "unrelated", day(1), dkf.ScopePersonal)
	syn := f.synthesisAt(p.ID, "belief", day(2), in(old.ID, dkf.RoleThesis), in(other.ID, dkf.RoleAntithesis))
	r := recallQuery(t, f, "timeout", RecallOptions{EntryLimit: 2})
	if len(r.Particulars) != 1 {
		t.Fatalf("got %d particulars", len(r.Particulars))
	}
	got := r.Particulars[0]
	if ids(got.Entries) != idsOf(old.ID, syn.ID) || got.Omitted == nil || *got.Omitted != 1 {
		t.Fatalf("kept %s omitted %v; want the matched claim and current, 1 omitted", ids(got.Entries), got.Omitted)
	}
	if r := recallQuery(t, f, "timeout", RecallOptions{}); r.Particulars[0].Omitted != nil {
		t.Error("omitted must be absent without a cap")
	}
}

func TestCapDoesNotChangeQueryParticulars(t *testing.T) {
	f := newFixture(t)
	for _, l := range []string{"timeout alpha", "timeout beta", "gamma"} {
		p := f.particular(l)
		for i := 0; i < 3; i++ {
			f.claimAt(p.ID, "the timeout is long", day(i), dkf.ScopePersonal)
		}
	}
	a := recallQuery(t, f, "timeout", RecallOptions{Limit: 2})
	b := recallQuery(t, f, "timeout", RecallOptions{Limit: 2, EntryLimit: 1})
	if parts(a) != parts(b) || a.Omitted != b.Omitted {
		t.Fatalf("cap changed particulars: %s vs %s", parts(a), parts(b))
	}
}
