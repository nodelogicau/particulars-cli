package query

import (
	"sort"
	"strings"
	"testing"

	"github.com/nodelogicau/particulars-cli/internal/dkf"
)

func foundIDs(r FindResult) string {
	var out []string
	for _, e := range r.Entries {
		out = append(out, e.ID)
	}
	return strings.Join(out, " ")
}

func TestFindOnlyMatchingEntries(t *testing.T) {
	f := newFixture(t)
	p := f.particular("Project X")
	a := f.claimAt(p.ID, "costs are high", day(0), dkf.ScopePersonal)
	f.synthesisAt(p.ID, "pricing is the concern", day(1), in(a.ID, dkf.RoleThesis))
	f.claimAt(p.ID, "cost per seat doubled", day(2), dkf.ScopePersonal)
	l := f.claimAt(p.ID, "p95 latency is 2s", day(3), dkf.ScopePersonal)
	r := Find(f.graph(), "latency", FindOptions{})
	if foundIDs(r) != l.ID || r.Count != 1 || r.Omitted != 0 {
		t.Fatalf("want only %s, got %s (%+v)", l.ID, foundIDs(r), r)
	}
	e := r.Entries[0]
	if e.Label != "Project X" || e.Subject != p.ID || !e.Unsynthesised || e.Excerpt != "p95 latency is 2s" {
		t.Errorf("entry shape: %+v", e)
	}
}

func TestFindAgreesWithRecallQuery(t *testing.T) {
	f := newFixture(t)
	x, y := f.particular("Billing"), f.particular("Timeouts", "TO")
	f.claim(x.ID, "billing timeout at 30s")
	f.claim(x.ID, "invoices go out monthly")
	f.claim(y.ID, "a timeout retries twice")
	f.claim(y.ID, "unrelated")
	g := f.graph()
	rq, err := RecallQuery(g, "billing timeout", RecallOptions{Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, qp := range rq.Particulars {
		for _, e := range qp.Entries {
			if e.Matched {
				want = append(want, e.ID)
			}
		}
	}
	got := strings.Fields(foundIDs(Find(g, "billing timeout", FindOptions{Limit: 100})))
	sort.Strings(want)
	sort.Strings(got)
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("find %v, recall matched %v", got, want)
	}
}

func TestFindRestrictedToParticular(t *testing.T) {
	f := newFixture(t)
	x, y := f.particular("Project X"), f.particular("Project Y")
	cx := f.claim(x.ID, "latency spikes")
	f.claim(y.ID, "latency is fine")
	r := Find(f.graph(), "latency", FindOptions{Subject: x.ID})
	if foundIDs(r) != cx.ID || len(r.Particulars) != 0 {
		t.Fatalf("want only %s and no particulars, got %s %+v", cx.ID, foundIDs(r), r.Particulars)
	}
}

func TestFindFilters(t *testing.T) {
	f := newFixture(t)
	p := f.particular("P")
	gone := f.claimAt(p.ID, "latency old", day(0), dkf.ScopePublic)
	f.retract(gone.ID)
	f.claimAt(p.ID, "latency private", day(1), dkf.ScopePersonal)
	pub := f.claimAt(p.ID, "latency public", day(2), dkf.ScopePublic)
	r := Find(f.graph(), "latency", FindOptions{Scope: dkf.ScopePublic, Limit: 1})
	if foundIDs(r) != pub.ID || r.Omitted != 0 {
		t.Fatalf("want only %s and 0 omitted, got %s omitted %d", pub.ID, foundIDs(r), r.Omitted)
	}
	if r := Find(f.graph(), "latency", FindOptions{Scope: dkf.ScopePublic, IncludeRetracted: true}); r.Count != 2 {
		t.Errorf("include_retracted should admit the retracted claim: %s", foundIDs(r))
	}
}

func TestFindExcerpt(t *testing.T) {
	long := strings.Repeat("é", 900)
	if got := Excerpt(long); got != strings.Repeat("é", ExcerptLength)+"…" {
		t.Errorf("long excerpt has %d code points", len([]rune(got)))
	}
	short := strings.Repeat("a", 80)
	if Excerpt(short) != short {
		t.Error("short content should be whole")
	}
	exact := strings.Repeat("a", ExcerptLength)
	if Excerpt(exact) != exact {
		t.Error("content of exactly the limit should be whole")
	}

	f := newFixture(t)
	p := f.particular("P")
	a := f.claim(p.ID, "a")
	f.synthesisAt(p.ID, "latency "+long, day(1), in(a.ID, dkf.RoleThesis))
	e := Find(f.graph(), "latency", FindOptions{}).Entries[0]
	if !e.Current || !strings.HasSuffix(e.Excerpt, "…") || len([]rune(e.Excerpt)) != ExcerptLength+1 {
		t.Errorf("synthesis entry: current %v excerpt %d code points", e.Current, len([]rune(e.Excerpt)))
	}
}

func TestFindOrder(t *testing.T) {
	f := newFixture(t)
	p := f.particular("P")
	whole := f.claimAt(p.ID, "a billing timeout", day(0), dkf.ScopePersonal)
	both := f.claimAt(p.ID, "timeout in billing", day(1), dkf.ScopePersonal)
	one := f.claimAt(p.ID, "a timeout", day(2), dkf.ScopePersonal)
	r := Find(f.graph(), "billing timeout", FindOptions{})
	if foundIDs(r) != idsOf(whole.ID, both.ID, one.ID) {
		t.Fatalf("want whole, both terms, one term; got %s", foundIDs(r))
	}

	tie1 := f.claimAt(p.ID, "zz", day(5), dkf.ScopePersonal)
	tie2 := f.claimAt(p.ID, "zz", day(5), dkf.ScopePersonal)
	hi, lo := tie1.ID, tie2.ID
	if lo > hi {
		hi, lo = lo, hi
	}
	if got := foundIDs(Find(f.graph(), "zz", FindOptions{})); got != idsOf(hi, lo) {
		t.Errorf("tie should break by descending id: %s", got)
	}
}

func TestFindLimit(t *testing.T) {
	f := newFixture(t)
	p := f.particular("P")
	for i := 0; i < 14; i++ {
		f.claimAt(p.ID, "latency", day(i), dkf.ScopePersonal)
	}
	if r := Find(f.graph(), "latency", FindOptions{}); r.Count != 5 || r.Omitted != 9 {
		t.Fatalf("default limit: count %d omitted %d", r.Count, r.Omitted)
	}
	if r := Find(f.graph(), "latency", FindOptions{Limit: 20}); r.Count != 14 || r.Omitted != 0 {
		t.Fatalf("nothing cut: count %d omitted %d", r.Count, r.Omitted)
	}
}

func TestFindNamedParticulars(t *testing.T) {
	f := newFixture(t)
	b := f.particular("Billing Service")
	r := Find(f.graph(), "Billing Service", FindOptions{})
	if len(r.Particulars) != 1 || r.Particulars[0] != (NamedParticular{b.ID, "Billing Service", ResolutionLabel}) || r.Count != 0 {
		t.Fatalf("want the named particular without entries, got %+v", r)
	}

	x := f.particular("Project X")
	c := f.claim(x.ID, "latency spikes")
	r = Find(f.graph(), "latency", FindOptions{})
	if len(r.Particulars) != 0 || foundIDs(r) != c.ID || r.Entries[0].Label != "Project X" {
		t.Fatalf("content-only match should not be listed: %+v", r)
	}
}

func TestFindNoMatch(t *testing.T) {
	f := newFixture(t)
	f.claim(f.particular("P").ID, "something")
	r := Find(f.graph(), "zyzzyva", FindOptions{})
	if r.Entries == nil || r.Particulars == nil || r.Count != 0 || r.Omitted != 0 {
		t.Fatalf("want empty arrays: %+v", r)
	}
}

func TestFindRareWordFirst(t *testing.T) {
	f := newFixture(t)
	p := f.particular("P")
	for i := 0; i < 18; i++ {
		f.claimAt(p.ID, "mcp tool registered", day(10+i), dkf.ScopePersonal)
	}
	l1 := f.claimAt(p.ID, "p95 latency is 2s", day(0), dkf.ScopePersonal)
	l2 := f.claimAt(p.ID, "latency budget", day(1), dkf.ScopePersonal)
	r := Find(f.graph(), "mcp tool latency", FindOptions{})
	if r.Count != 5 || r.Omitted != 15 || r.Entries[0].ID != l2.ID || r.Entries[1].ID != l1.ID {
		t.Fatalf("want the two latency claims first, newest first; got %s", foundIDs(r))
	}
}

func TestFindUbiquitousWordWeighsNothing(t *testing.T) {
	f := newFixture(t)
	p := f.particular("P")
	old := f.claimAt(p.ID, "tool payload", day(0), dkf.ScopePersonal)
	var rest []string
	for i := 1; i <= 5; i++ {
		rest = append([]string{f.claimAt(p.ID, "tool", day(i), dkf.ScopePersonal).ID}, rest...)
	}
	got := foundIDs(Find(f.graph(), "tool payload", FindOptions{Limit: 10}))
	// "tool payload" is the whole query, so old leads anyway; check with
	// the terms reversed, which no entry contains whole.
	if got != idsOf(append([]string{old.ID}, rest...)...) {
		t.Fatalf("whole query: %s", got)
	}
	got = foundIDs(Find(f.graph(), "payload tool", FindOptions{Limit: 10}))
	if got != idsOf(append([]string{old.ID}, rest...)...) {
		t.Fatalf("want the payload entry first, then the rest newest first: %s", got)
	}
}

func TestFindExcerptAnchored(t *testing.T) {
	pad := func(n int) string { return strings.Repeat("x", n) }
	cases := []struct {
		name, content, query, want string
	}{
		{"early", "latency" + pad(893), "latency", "latency" + pad(193) + "…"},
		{"late", pad(400) + "latency" + pad(193), "latency", "…" + pad(60) + "latency" + pad(133) + "…"},
		{"near end", pad(280) + "latency" + pad(13), "latency", "…" + pad(180) + "latency" + pad(13)},
		{"short", pad(70) + "latency", "latency", pad(70) + "latency"},
		{"folding", "Straße" + pad(294) + "latency" + pad(300), "latency", "…" + pad(60) + "latency" + pad(133) + "…"},
	}
	for _, c := range cases {
		f := newFixture(t)
		p := f.particular("P")
		f.claim(p.ID, c.content)
		r := Find(f.graph(), c.query, FindOptions{})
		if r.Count != 1 || r.Entries[0].Excerpt != c.want {
			t.Errorf("%s: got %q", c.name, r.Entries[0].Excerpt)
		}
	}
}

func TestFindExcerptRarestTerm(t *testing.T) {
	f := newFixture(t)
	p := f.particular("P")
	for i := 0; i < 3; i++ {
		f.claim(p.ID, "mcp only")
	}
	c := f.claim(p.ID, "mcp "+strings.Repeat("y", 346)+"latency"+strings.Repeat("y", 143))
	r := Find(f.graph(), "mcp latency", FindOptions{})
	if r.Entries[0].ID != c.ID || !strings.Contains(r.Entries[0].Excerpt, "latency") || !strings.HasPrefix(r.Entries[0].Excerpt, "…") {
		t.Fatalf("want a window around latency: %+v", r.Entries[0])
	}
}

func recordedIDs(r Found) string {
	var out []string
	for _, e := range r.Entries {
		out = append(out, e.ID)
	}
	return strings.Join(out, " ")
}

func TestFindRecordedNeedsEveryWord(t *testing.T) {
	f := newFixture(t)
	p := f.particular("Project X")
	f.claimAt(p.ID, "latency is high", day(0), dkf.ScopePersonal)
	both := f.claimAt(p.ID, "each call through the Bridge adds latency", day(1), dkf.ScopePublic)
	if r := FindRecorded(f.graph(), p.ID, "bridge latency"); recordedIDs(r) != both.ID || r.Count != 1 || r.Omitted != 0 || r.Query != "bridge latency" {
		t.Fatalf("want only %s, got %+v", both.ID, r)
	}
	if r := FindRecorded(f.graph(), p.ID, "bridge latency jitter"); r.Count != 0 || len(r.Entries) != 0 || r.Entries == nil {
		t.Fatalf("a partial match is not recorded, and entries is [] not null: %+v", r)
	}
	if r := FindRecorded(f.graph(), p.ID, "latency LATENCY bridge"); r.Count != 1 {
		t.Errorf("duplicate words count once: %+v", r)
	}
}

func TestFindRecordedFolds(t *testing.T) {
	f := newFixture(t)
	p := f.particular("P")
	c := f.claim(p.ID, "die Straße ist gesperrt")
	if r := FindRecorded(f.graph(), p.ID, "STRASSE gesperrt"); recordedIDs(r) != c.ID {
		t.Fatalf("folding: %+v", r)
	}
}

func TestFindRecordedScope(t *testing.T) {
	f := newFixture(t)
	x, y, xp := f.particular("Project X"), f.particular("Project Y"), f.particular("Project X Prime")
	f.claim(y.ID, "bridge latency")
	if r := FindRecorded(f.graph(), x.ID, "bridge latency"); r.Count != 0 {
		t.Fatalf("another particular's entry must not count: %+v", r)
	}
	gone := f.claim(x.ID, "bridge latency, retracted")
	f.retract(gone.ID)
	if r := FindRecorded(f.graph(), x.ID, "bridge latency"); r.Count != 0 {
		t.Fatalf("a retracted entry must not count: %+v", r)
	}
	f.merge(x.URI, xp.URI)
	merged := f.claim(xp.ID, "the bridge adds latency")
	if r := FindRecorded(f.graph(), x.ID, "bridge latency"); recordedIDs(r) != merged.ID {
		t.Fatalf("a merged particular's entry counts: %+v", r)
	}
}

func TestFindRecordedLimit(t *testing.T) {
	f := newFixture(t)
	p := f.particular("P")
	var ids []string
	for i := range 7 {
		ids = append(ids, f.claimAt(p.ID, "bridge latency", day(i), dkf.ScopePersonal).ID)
	}
	f.claimAt(p.ID, "bridge only", day(9), dkf.ScopePersonal)
	r := FindRecorded(f.graph(), p.ID, "bridge latency")
	want := strings.Join([]string{ids[6], ids[5], ids[4], ids[3], ids[2]}, " ")
	if recordedIDs(r) != want || r.Count != 5 || r.Omitted != 2 {
		t.Fatalf("want newest 5 and 2 omitted, got %s count %d omitted %d", recordedIDs(r), r.Count, r.Omitted)
	}
}
